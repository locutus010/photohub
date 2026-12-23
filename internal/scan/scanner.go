// Package scan liest die Bildordner ein und gleicht sie mit der Datenbank ab.
// Dateien unter dem Medienordner werden ausschließlich gelesen.
package scan

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/locutus010/photohub/internal/db"
	"github.com/locutus010/photohub/internal/media"
	"github.com/locutus010/photohub/internal/places"
)

// skipDirs sind Ordner von NAS und Vorschauprogrammen, die nie eingelesen werden.
var skipDirs = map[string]bool{"@eaDir": true, "#recycle": true, ".thumbnails": true}

// Scanner gleicht MediaRoot mit der Datenbank ab.
type Scanner struct {
	DB        *db.DB
	MediaRoot string
	ExifTool  string
	Log       *slog.Logger
	// OnDone wird von Loop nach jedem Scanlauf aufgerufen (auch bei Fehler), z. B. um die
	// Vorschau-Warteschlange zu wecken. Optional.
	OnDone func()
	// OnRemoved wird für Bilder aufgerufen, die ein Lauf neu als fehlend markiert hat (nicht
	// für verschobene), z. B. um deren HEIC-Ansichtsbild zu löschen. Optional.
	OnRemoved func(id int64)
	// OnChanged wird für bekannte Bilder aufgerufen, deren Größe oder Änderungszeit sich
	// geändert hat, z. B. um ein veraltetes HEIC-Ansichtsbild zu löschen. Optional.
	OnChanged func(id int64)

	mu       sync.Mutex
	running  bool
	lastTime time.Time
	last     Result

	// readExif liest die EXIF-Daten; nil = media.ReadExif. Für Tests.
	readExif func(ctx context.Context, exiftool string, paths []string) ([]media.ExifResult, error)
}

// Result fasst einen Lauf zusammen.
type Result struct {
	Added, Updated, Moved, Missing, Errors int
	SkippedRoots                           []string
}

// ErrRunning meldet, dass bereits ein Lauf aktiv ist.
var ErrRunning = errors.New("Scan läuft bereits")

func (s *Scanner) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

func (s *Scanner) LastRun() (time.Time, Result) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastTime, s.last
}

func (s *Scanner) logger() *slog.Logger {
	if s.Log != nil {
		return s.Log
	}
	return slog.Default()
}

type newFile struct {
	root, rel, abs string
	size           int64
	mtime          time.Time
	id             int64  // 0 = neuer Pfad, sonst geändertes bekanntes Bild
	fp, fpErr      string // Fingerabdruck bzw. Fehlertext
	info           media.Info
	exifErr        string
}

// Run scannt alle Wurzelordner. Zwei Läufe gleichzeitig sind nicht möglich.
func (s *Scanner) Run(ctx context.Context) (Result, error) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return Result{}, ErrRunning
	}
	s.running = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()

	res, err := s.run(ctx)
	if err == nil {
		s.mu.Lock()
		s.lastTime, s.last = time.Now(), res
		s.mu.Unlock()
	}
	return res, err
}

func (s *Scanner) run(ctx context.Context) (Result, error) {
	var res Result
	log := s.logger()
	// Vorhandene Bilder ohne (aktuelle) Ortszuordnung zuerst: nach einem Update des Servers.
	var loc locator
	if err := loc.update(ctx, s.DB); err != nil {
		return res, err
	}
	entries, err := os.ReadDir(s.MediaRoot)
	if err != nil {
		return res, fmt.Errorf("Medienordner lesen: %w", err)
	}
	var roots []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") && !skipDirs[e.Name()] { // Symlinks zeigen IsDir()==false
			roots = append(roots, e.Name())
		}
	}

	seen := map[string]map[int64]bool{}
	found := map[string]int{}
	var fresh []newFile

	// Phase 1: bekannte Dateien abgleichen, neue sammeln.
	for _, root := range roots {
		seen[root] = map[int64]bool{}
		base := filepath.Join(s.MediaRoot, root)
		err := filepath.WalkDir(base, func(p string, d fs.DirEntry, werr error) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			if werr != nil {
				log.Warn("Eintrag nicht lesbar", "pfad", p, "fehler", werr)
				res.Errors++
				if d != nil && d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if p == base {
				return nil
			}
			name := d.Name()
			if strings.HasPrefix(name, ".") || (d.IsDir() && skipDirs[name]) {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if d.IsDir() || !supported(name) {
				return nil
			}
			st, err := os.Stat(p) // folgt Dateilinks; Verzeichnislinks werden verworfen
			if err != nil || !st.Mode().IsRegular() {
				return nil
			}
			rel, _ := filepath.Rel(base, p)
			rel = filepath.ToSlash(rel)
			found[root]++
			v, ok, err := s.DB.ImageByPath(root, rel)
			if err != nil {
				return fmt.Errorf("Datenbank: %w", err)
			}
			if !ok {
				fresh = append(fresh, newFile{root: root, rel: rel, abs: p, size: st.Size(), mtime: st.ModTime()})
				return nil
			}
			seen[root][v.ID] = true
			changed := v.Size != st.Size() || !v.MTime.Equal(st.ModTime())
			if changed {
				fresh = append(fresh, newFile{root: root, rel: rel, abs: p, size: st.Size(), mtime: st.ModTime(), id: v.ID})
			}
			if v.Missing { // am alten Pfad wieder aufgetaucht
				if err := s.DB.MoveImage(v.ID, root, rel); err != nil {
					return fmt.Errorf("Datenbank: %w", err)
				}
				if !changed {
					res.Updated++
				}
			}
			return nil
		})
		if err != nil {
			return res, err
		}
	}

	// Phase 2: Verschwundenes als fehlend markieren (außer bei leerem Wurzelordner). Braucht
	// keine EXIF-Daten; verschobene Bilder sind danach als fehlend bekannt und werden in
	// Phase 3 über den Fingerabdruck wiedergefunden.
	newlyMissing := map[int64]bool{}
	for _, root := range roots {
		if found[root] == 0 {
			n, err := s.DB.CountByRoot(root)
			if err != nil {
				return res, fmt.Errorf("Datenbank: %w", err)
			}
			if n > 0 {
				log.Warn(fmt.Sprintf("Wurzelordner %q ist leer – nicht eingehängt? Bilder bleiben erhalten", root), "wurzel", root, "bilder", n)
				res.SkippedRoots = append(res.SkippedRoots, root)
				continue
			}
		}
		ids, err := s.DB.MarkMissingExceptIDs(root, seen[root])
		if err != nil {
			return res, fmt.Errorf("Datenbank: %w", err)
		}
		for _, id := range ids {
			newlyMissing[id] = true
		}
	}
	sort.Strings(res.SkippedRoots)
	res.Missing = len(newlyMissing)

	// Phase 3: neue und geänderte Dateien stapelweise – Fingerabdruck, EXIF, eintragen.
	// Jeder Stapel steht sofort in der Datenbank: die Galerie füllt sich während des Laufs,
	// und ein Neustart behält die erledigte Arbeit.
	moved := map[int64]bool{}
	for start := 0; start < len(fresh); start += chunkSize {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		chunk := fresh[start:min(start+chunkSize, len(fresh))]
		if err := s.processChunk(ctx, chunk, newlyMissing, moved, &res); err != nil {
			return res, err
		}
		if err := loc.update(ctx, s.DB); err != nil {
			return res, err
		}
	}
	if s.OnRemoved != nil {
		ids := make([]int64, 0, len(newlyMissing))
		for id := range newlyMissing {
			if !moved[id] {
				ids = append(ids, id)
			}
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		for _, id := range ids {
			s.OnRemoved(id)
		}
	}
	log.Info("Scan abgeschlossen", "neu", res.Added, "geändert", res.Updated, "verschoben", res.Moved,
		"fehlend", res.Missing, "fehler", res.Errors, "übersprungen", res.SkippedRoots)
	return res, nil
}

// locator ordnet Bildern ihren Ort zu. Die Ortsliste lädt er erst beim ersten Bild mit GPS und
// hält sie nur für die Dauer eines Laufs.
type locator struct {
	index *places.Index
	err   error
}

func (l *locator) find(lat, lon float64) places.Place {
	if l.index == nil && l.err == nil {
		l.index, l.err = places.Load()
	}
	if l.err != nil {
		return places.Place{}
	}
	return l.index.Find(lat, lon)
}

func (l *locator) update(ctx context.Context, d *db.DB) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := d.UpdatePlaces(places.Version, chunkSize, l.find)
		if l.err != nil {
			return l.err
		}
		if err != nil {
			return fmt.Errorf("Datenbank: %w", err)
		}
		if n == 0 {
			return nil
		}
	}
}

// chunkSize ist die Zahl der Dateien, die je Stapel gelesen und eingetragen werden.
const chunkSize = 200

// processChunk liest Fingerabdrücke und EXIF-Daten eines Stapels und trägt ihn ein:
// geänderte bekannte Bilder werden aktualisiert, neue als verschoben erkannt oder angelegt.
func (s *Scanner) processChunk(ctx context.Context, chunk []newFile, newlyMissing, moved map[int64]bool, res *Result) error {
	log := s.logger()
	for i := range chunk {
		f := &chunk[i]
		f.fp, f.fpErr = s.fingerprint(f.abs)
	}
	if err := s.loadExif(ctx, chunk); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		log.Warn("EXIF-Stapel nicht lesbar", "dateien", len(chunk), "fehler", err)
		msg := "EXIF konnte nicht gelesen werden: " + err.Error()
		for i := range chunk {
			if chunk[i].fpErr == "" {
				chunk[i].exifErr = msg
				chunk[i].info = media.Info{Format: chunk[i].info.Format}
			}
		}
	}
	for _, f := range chunk {
		if f.fpErr != "" || f.exifErr != "" {
			res.Errors++
		} else if f.info.Width == 0 || f.info.Height == 0 {
			// exiftool kennt die Maße nicht (z. B. abgeschnittene Datei): aufnehmen, Maße bleiben 0.
			log.Warn("Bildmaße nicht lesbar", "pfad", f.abs)
			res.Errors++
		}
	}
	for _, f := range chunk {
		if f.id != 0 {
			if err := s.DB.UpdateFile(f.id, f.size, f.mtime, f.fp, f.info, f.errText()); err != nil {
				return fmt.Errorf("Datenbank: %w", err)
			}
			res.Updated++
			if s.OnChanged != nil {
				s.OnChanged(f.id)
			}
			continue
		}
		if f.fpErr == "" {
			if old, ok, err := s.DB.MissingByFingerprint(f.fp); err != nil {
				return fmt.Errorf("Datenbank: %w", err)
			} else if ok {
				if err := s.DB.MoveImage(old.ID, f.root, f.rel); err != nil {
					return fmt.Errorf("Datenbank: %w", err)
				}
				log.Info("Bild verschoben", "von", old.Root+"/"+old.RelPath, "nach", f.root+"/"+f.rel)
				res.Moved++
				moved[old.ID] = true
				if newlyMissing[old.ID] {
					res.Missing-- // in diesem Lauf als fehlend markiert und gleich wieder gefunden
				}
				continue
			}
		}
		v := &db.Image{Root: f.root, RelPath: f.rel, Size: f.size, MTime: f.mtime, Fingerprint: f.fp,
			Info: f.info, ExifError: f.errText()}
		if err := s.DB.InsertImage(v); err != nil {
			return fmt.Errorf("Datenbank: %w", err)
		}
		res.Added++
	}
	return nil
}

// fingerprint bildet den Fingerabdruck; bei Fehler ist er leer und der Text gesetzt.
func (s *Scanner) fingerprint(p string) (string, string) {
	fp, err := media.Fingerprint(p)
	if err != nil {
		s.logger().Warn("Fingerabdruck fehlgeschlagen", "pfad", p, "fehler", err)
		return "", err.Error()
	}
	return fp, ""
}

func supported(name string) bool {
	_, ok := media.FormatOf(name)
	return ok
}

func (f newFile) errText() string {
	if f.fpErr != "" {
		return f.fpErr
	}
	return f.exifErr
}

// loadExif liest die EXIF-Daten aller Dateien ohne Fingerabdruck-Fehler.
// Fehler einzelner Dateien landen in exifErr; scheitert exiftool selbst, kommt ein Fehler zurück.
func (s *Scanner) loadExif(ctx context.Context, files []newFile) error {
	var idx []int
	var paths []string
	for i := range files {
		files[i].info.Format, _ = media.FormatOf(files[i].rel)
		if files[i].fpErr == "" {
			idx = append(idx, i)
			paths = append(paths, files[i].abs)
		}
	}
	if len(paths) == 0 {
		return nil
	}
	read := s.readExif
	if read == nil {
		read = media.ReadExif
	}
	out, err := read(ctx, s.ExifTool, paths)
	if err != nil {
		return fmt.Errorf("EXIF lesen: %w", err)
	}
	if len(out) != len(paths) {
		return fmt.Errorf("EXIF lesen: %d Antworten für %d Dateien", len(out), len(paths))
	}
	for k, r := range out {
		f := &files[idx[k]]
		if r.Err != "" {
			s.logger().Warn("EXIF lesen fehlgeschlagen", "pfad", f.abs, "fehler", r.Err)
			f.exifErr = r.Err
			continue
		}
		f.info = r.Info
	}
	return nil
}

// Loop scannt beim Start, dann alle interval oder auf trigger, bis ctx endet.
// Die Läufe erfolgen nacheinander, nie gleichzeitig.
func Loop(ctx context.Context, s *Scanner, interval time.Duration, trigger <-chan struct{}) {
	var tick <-chan time.Time
	if interval > 0 {
		t := time.NewTicker(interval)
		defer t.Stop()
		tick = t.C
	}
	for {
		if _, err := s.Run(ctx); err != nil && ctx.Err() == nil {
			s.logger().Error("Scan fehlgeschlagen", "fehler", err)
		}
		if s.OnDone != nil {
			s.OnDone()
		}
		select {
		case <-ctx.Done():
			return
		case <-tick:
		case <-trigger:
		}
	}
}
