package preview

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// HEICCache hält JPEG-Ansichtsbilder von HEIC-Dateien (volle Auflösung,
// Qualität 90), die erst bei Bedarf entstehen. Die Größe ist begrenzt; was am
// längsten nicht abgerufen wurde, wird zuerst gelöscht. Geschrieben wird nur
// in Dir, nie neben die Quelldatei.
type HEICCache struct {
	Vips     string // Programm, leer = "vips"
	Dir      string
	MaxBytes int64
	Log      *slog.Logger

	// convert wandelt src nach dst um; nil = vips copy. Hook für Tests.
	convert func(ctx context.Context, src, dst string) error

	mu       sync.Mutex
	inflight map[int64]*heicRun
}

// heicTimeout begrenzt eine einzelne Umwandlung.
const heicTimeout = 5 * time.Minute

type heicRun struct {
	done chan struct{}
	path string
	err  error
}

func (c *HEICCache) logger() *slog.Logger {
	if c.Log != nil {
		return c.Log
	}
	return slog.Default()
}

func (c *HEICCache) file(id int64) string {
	return filepath.Join(c.Dir, strconv.FormatInt(id, 10)+".jpg")
}

// vipsConvert ruft "vips copy <src> <dst>[Q=90]" auf; libheif wendet die HEIF-Drehung selbst an.
func (c *HEICCache) vipsConvert(ctx context.Context, src, dst string) error {
	prog := c.Vips
	if prog == "" {
		prog = "vips"
	}
	out, err := exec.CommandContext(ctx, prog, "copy", src, dst+"[Q=90]").CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("vips fehlgeschlagen: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Get liefert den Pfad des JPEGs zu id und erzeugt es, wenn es fehlt oder älter
// als srcMTime ist. Gleichzeitige Aufrufe für dieselbe id teilen sich einen Lauf.
func (c *HEICCache) Get(ctx context.Context, id int64, src string, srcMTime time.Time) (string, error) {
	c.mu.Lock()
	r, ok := c.inflight[id]
	if !ok {
		r = &heicRun{done: make(chan struct{})}
		if c.inflight == nil {
			c.inflight = map[int64]*heicRun{}
		}
		c.inflight[id] = r
		// Der Lauf gehört keinem einzelnen Aufrufer: bricht dieser ab, laufen die Wartenden weiter.
		runCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), heicTimeout)
		go func() {
			defer cancel()
			defer func() {
				c.mu.Lock()
				delete(c.inflight, id)
				c.mu.Unlock()
				close(r.done)
			}()
			r.path, r.err = c.fetch(runCtx, id, src, srcMTime)
		}()
	}
	c.mu.Unlock()
	select {
	case <-r.done:
		return r.path, r.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (c *HEICCache) fetch(ctx context.Context, id int64, src string, srcMTime time.Time) (string, error) {
	path := c.file(id)
	now := time.Now()
	if fi, err := os.Stat(path); err == nil && !fi.ModTime().Before(srcMTime) {
		if err := os.Chtimes(path, now, now); err != nil { // nur die Cache-Datei
			c.logger().Warn("HEIC-Cache: Abrufzeit setzen fehlgeschlagen", "id", id, "fehler", err)
		}
		return path, nil
	}
	if err := os.MkdirAll(c.Dir, 0o755); err != nil {
		return "", fmt.Errorf("HEIC-Cache-Ordner anlegen: %w", err)
	}
	tmp, err := os.CreateTemp(c.Dir, ".conv-*.jpg")
	if err != nil {
		return "", fmt.Errorf("Zwischendatei anlegen: %w", err)
	}
	tmpPath := tmp.Name()
	tmp.Close()
	defer os.Remove(tmpPath)
	conv := c.convert
	if conv == nil {
		conv = c.vipsConvert
	}
	if err := conv(ctx, src, tmpPath); err != nil {
		return "", err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return "", fmt.Errorf("HEIC-Ansichtsbild speichern: %w", err)
	}
	c.evict(path)
	return path, nil
}

// evict löscht die am längsten nicht abgerufenen JPEGs, bis die Summe ≤ MaxBytes ist.
// keep (die eben gelieferte Datei) bleibt in jedem Fall.
func (c *HEICCache) evict(keep string) {
	if c.MaxBytes <= 0 {
		return
	}
	ents, err := os.ReadDir(c.Dir)
	if err != nil {
		return
	}
	type f struct {
		path string
		size int64
		mt   time.Time
	}
	var files []f
	var total int64
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".jpg") || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, f{filepath.Join(c.Dir, e.Name()), fi.Size(), fi.ModTime()})
		total += fi.Size()
	}
	sort.Slice(files, func(i, j int) bool { return files[i].mt.Before(files[j].mt) })
	for _, x := range files {
		if total <= c.MaxBytes {
			return
		}
		if x.path == keep {
			continue
		}
		if err := os.Remove(x.path); err != nil && !os.IsNotExist(err) {
			c.logger().Warn("HEIC-Cache: Löschen fehlgeschlagen", "datei", x.path, "fehler", err)
			continue
		}
		total -= x.size
	}
}

// Forget löscht das JPEG zu id; eine fehlende Datei ist kein Fehler.
func (c *HEICCache) Forget(id int64) error {
	if err := os.Remove(c.file(id)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
