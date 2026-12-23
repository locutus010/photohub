package scan

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/locutus010/photohub/internal/db"
	"github.com/locutus010/photohub/internal/media"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newScanner(t *testing.T) (*Scanner, string) {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	require.NoError(t, err)
	t.Cleanup(func() { d.Close() })
	root := t.TempDir()
	return &Scanner{DB: d, MediaRoot: root, ExifTool: "exiftool", Log: slog.New(slog.DiscardHandler)}, root
}

func mk(t *testing.T, root, rel string, opts media.TestImageOpts) string {
	t.Helper()
	p := filepath.Join(root, rel)
	require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
	if opts.Format == "" {
		opts.Format = "jpeg"
	}
	if opts.Width == 0 {
		opts.Width, opts.Height = 64, 48
	}
	media.MakeTestImage(t, p, opts)
	return p
}

func run(t *testing.T, s *Scanner) Result {
	t.Helper()
	r, err := s.Run(context.Background())
	require.NoError(t, err)
	return r
}

func TestScanAddsImages(t *testing.T) {
	s, root := newScanner(t)
	mk(t, root, "Fotos/a.jpg", media.TestImageOpts{})
	mk(t, root, "Fotos/Urlaub/ä ö #1 & 'x'.png", media.TestImageOpts{})
	mk(t, root, "Reisen/b.webp", media.TestImageOpts{Format: "webp"})
	require.NoError(t, os.WriteFile(filepath.Join(root, "Fotos", "notiz.txt"), []byte("x"), 0o644))

	r := run(t, s)
	assert.Equal(t, 3, r.Added)
	assert.Equal(t, 0, r.Errors)

	v, ok, err := s.DB.ImageByPath("Fotos", "Urlaub/ä ö #1 & 'x'.png")
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, "Urlaub", v.Dir)
	assert.Equal(t, "ä ö #1 & 'x'.png", v.Name)
	assert.NotEmpty(t, v.Fingerprint)
	assert.Greater(t, v.Info.Width, 0)

	v, ok, _ = s.DB.ImageByPath("Fotos", "a.jpg")
	require.True(t, ok)
	assert.Equal(t, "", v.Dir)
	_, ok, _ = s.DB.ImageByPath("Fotos", "notiz.txt")
	assert.False(t, ok)
}

func TestScanIsIdempotent(t *testing.T) {
	s, root := newScanner(t)
	mk(t, root, "Fotos/a.jpg", media.TestImageOpts{})
	mk(t, root, "Reisen/b.jpg", media.TestImageOpts{})
	run(t, s)
	r := run(t, s)
	assert.Equal(t, Result{}, r)
	last, lr := s.LastRun()
	assert.False(t, last.IsZero())
	assert.Equal(t, r, lr)
	assert.False(t, s.Running())
}

func TestScanUpdatesChangedFile(t *testing.T) {
	s, root := newScanner(t)
	p := mk(t, root, "Fotos/a.jpg", media.TestImageOpts{})
	run(t, s)
	require.NoError(t, os.Remove(p))
	mk(t, root, "Fotos/a.jpg", media.TestImageOpts{Width: 80, Height: 48})
	r := run(t, s)
	assert.Equal(t, 1, r.Updated)
	assert.Equal(t, 0, r.Added)
}

func TestScanDetectsMove(t *testing.T) {
	s, root := newScanner(t)
	p := mk(t, root, "Fotos/a.jpg", media.TestImageOpts{})
	run(t, s)
	before, _, _ := s.DB.ImageByPath("Fotos", "a.jpg")

	require.NoError(t, os.MkdirAll(filepath.Join(root, "Reisen"), 0o755))
	require.NoError(t, os.Rename(p, filepath.Join(root, "Reisen", "neu.jpg")))
	mk(t, root, "Fotos/andere.jpg", media.TestImageOpts{Width: 80, Height: 48}) // hält "Fotos" nicht leer
	r := run(t, s)
	assert.Equal(t, 1, r.Moved)
	assert.Equal(t, 1, r.Added)
	assert.Equal(t, 0, r.Missing)

	after, ok, err := s.DB.ImageByPath("Reisen", "neu.jpg")
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, before.ID, after.ID)
	assert.False(t, after.Missing)
	_, ok, _ = s.DB.ImageByPath("Fotos", "a.jpg")
	assert.False(t, ok)
}

func TestScanMarksMissing(t *testing.T) {
	s, root := newScanner(t)
	p := mk(t, root, "Fotos/a.jpg", media.TestImageOpts{})
	mk(t, root, "Fotos/b.jpg", media.TestImageOpts{Width: 80, Height: 48})
	run(t, s)
	require.NoError(t, os.Remove(p))
	r := run(t, s)
	assert.Equal(t, 1, r.Missing)
	v, _, _ := s.DB.ImageByPath("Fotos", "a.jpg")
	assert.True(t, v.Missing)

	// Wieder auftauchen am selben Pfad hebt "fehlend" auf.
	mk(t, root, "Fotos/a.jpg", media.TestImageOpts{})
	run(t, s)
	v, _, _ = s.DB.ImageByPath("Fotos", "a.jpg")
	assert.False(t, v.Missing)
}

func TestScanEmptyRootBrake(t *testing.T) {
	s, root := newScanner(t)
	a := mk(t, root, "Fotos/a.jpg", media.TestImageOpts{})
	b := mk(t, root, "Fotos/b.jpg", media.TestImageOpts{Width: 80, Height: 48})
	mk(t, root, "Reisen/c.jpg", media.TestImageOpts{})
	run(t, s)
	require.NoError(t, os.Remove(a))
	require.NoError(t, os.Remove(b))
	r := run(t, s)
	assert.Equal(t, 0, r.Missing)
	assert.Equal(t, []string{"Fotos"}, r.SkippedRoots)
	v, _, _ := s.DB.ImageByPath("Fotos", "a.jpg")
	assert.False(t, v.Missing)
}

func TestScanCorruptFile(t *testing.T) {
	s, root := newScanner(t)
	good := mk(t, root, "Fotos/gut.jpg", media.TestImageOpts{})
	data, err := os.ReadFile(good)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(root, "Fotos", "kaputt.jpg"), data[:100], 0o644))

	r, err := s.Run(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 2, r.Added)
	assert.Equal(t, 1, r.Errors)
	v, ok, _ := s.DB.ImageByPath("Fotos", "kaputt.jpg")
	require.True(t, ok)
	assert.True(t, v.ExifError != "" || v.Info.Width == 0)
	g, _, _ := s.DB.ImageByPath("Fotos", "gut.jpg")
	assert.Empty(t, g.ExifError)
	assert.Equal(t, "pending", g.PreviewState)
}

func TestScanSkipsUnsupported(t *testing.T) {
	s, root := newScanner(t)
	for _, rel := range []string{"a.cr2", "b.mp4", ".hidden.jpg", "@eaDir/x.jpg", "#recycle/y.jpg", ".thumbnails/z.jpg"} {
		p := filepath.Join(root, "Fotos", rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte("x"), 0o644))
	}
	mk(t, root, "Fotos/C.JPG", media.TestImageOpts{})
	mk(t, root, "Fotos/d.HEIC", media.TestImageOpts{Format: "heic", Width: 64, Height: 48})
	mk(t, root, "Fotos/e.png", media.TestImageOpts{Format: "png"})
	r := run(t, s)
	assert.Equal(t, 3, r.Added)
	assert.Equal(t, 0, r.Errors)
	for _, n := range []string{"C.JPG", "d.HEIC", "e.png"} {
		_, ok, _ := s.DB.ImageByPath("Fotos", n)
		assert.True(t, ok, n)
	}
}

func TestScanBatchesExif(t *testing.T) {
	s, root := newScanner(t)
	base := mk(t, root, "Fotos/base.jpg", media.TestImageOpts{})
	data, err := os.ReadFile(base)
	require.NoError(t, err)
	for i := 0; i < 450; i++ {
		// unterschiedliche Größen, damit die Fingerabdrücke verschieden sind
		b := append(append([]byte{}, data...), make([]byte, i)...)
		require.NoError(t, os.WriteFile(filepath.Join(root, "Fotos", fmt.Sprintf("f%03d.jpg", i)), b, 0o644))
	}
	calls := 0
	s.readExif = func(ctx context.Context, exiftool string, paths []string) ([]media.ExifResult, error) {
		calls++
		return media.ReadExif(ctx, exiftool, paths)
	}
	r := run(t, s)
	assert.Equal(t, 451, r.Added)
	assert.LessOrEqual(t, calls, 3)
}

func TestScanSpecialNames(t *testing.T) {
	s, root := newScanner(t)
	mk(t, root, "Fotos/Urlaub 2024/ä #%&'/bild.jpg", media.TestImageOpts{})
	r := run(t, s)
	assert.Equal(t, 1, r.Added)
	assert.Equal(t, 0, r.Errors)
	v, ok, _ := s.DB.ImageByPath("Fotos", "Urlaub 2024/ä #%&'/bild.jpg")
	require.True(t, ok)
	assert.Equal(t, "Urlaub 2024/ä #%&'", v.Dir)
	assert.Greater(t, v.Info.Width, 0)
}

func TestScanSkipsHiddenAndSymlinkedDirs(t *testing.T) {
	s, root := newScanner(t)
	mk(t, root, "Fotos/a.jpg", media.TestImageOpts{})
	mk(t, root, "Fotos/.versteckt/b.jpg", media.TestImageOpts{})
	mk(t, root, ".Papierkorb/c.jpg", media.TestImageOpts{})
	other := t.TempDir()
	mk(t, other, "d.jpg", media.TestImageOpts{})
	require.NoError(t, os.Symlink(other, filepath.Join(root, "Fotos", "link")))
	require.NoError(t, os.Symlink(other, filepath.Join(root, "Verlinkt")))
	assert.Equal(t, 1, run(t, s).Added)
}

func TestScanDoesNotWriteMedia(t *testing.T) {
	s, root := newScanner(t)
	mk(t, root, "Fotos/a.jpg", media.TestImageOpts{})
	mk(t, root, "Reisen/x/b.png", media.TestImageOpts{})
	snap := func() map[string]string {
		m := map[string]string{}
		require.NoError(t, filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			require.NoError(t, err)
			info, err := d.Info()
			require.NoError(t, err)
			m[p] = info.ModTime().String() + "|" + info.Mode().String() + "|" + time.Duration(info.Size()).String()
			return nil
		}))
		return m
	}
	before := snap()
	run(t, s)
	run(t, s)
	assert.Equal(t, before, snap())
}

func TestRunWithCancelledContextFails(t *testing.T) {
	s, root := newScanner(t)
	mk(t, root, "Fotos/a.jpg", media.TestImageOpts{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := s.Run(ctx)
	assert.Error(t, err)
	assert.False(t, s.Running())
}

func TestLoopRunsOnStartAndTrigger(t *testing.T) {
	s, root := newScanner(t)
	mk(t, root, "Fotos/a.jpg", media.TestImageOpts{})
	ctx, cancel := context.WithCancel(context.Background())
	trigger := make(chan struct{}, 1)
	done := make(chan struct{})
	go func() { Loop(ctx, s, time.Hour, trigger); close(done) }()

	require.Eventually(t, func() bool { t, _ := s.LastRun(); return !t.IsZero() }, 10*time.Second, 20*time.Millisecond)
	first, _ := s.LastRun()
	mk(t, root, "Fotos/b.jpg", media.TestImageOpts{Width: 80, Height: 48})
	trigger <- struct{}{}
	require.Eventually(t, func() bool { t, r := s.LastRun(); return t.After(first) && r.Added == 1 }, 10*time.Second, 20*time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Loop endet nicht")
	}
}

func TestScanMoveAfterEarlierMissing(t *testing.T) {
	s, root := newScanner(t)
	p := mk(t, root, "Fotos/a.jpg", media.TestImageOpts{})
	mk(t, root, "Fotos/b.jpg", media.TestImageOpts{Width: 80, Height: 48})
	run(t, s)
	before, _, _ := s.DB.ImageByPath("Fotos", "a.jpg")

	require.NoError(t, os.Rename(p, filepath.Join(root, "Fotos", "versteckt.tmp")))
	assert.Equal(t, 1, run(t, s).Missing)

	require.NoError(t, os.Rename(filepath.Join(root, "Fotos", "versteckt.tmp"), filepath.Join(root, "Fotos", "c.jpg")))
	r := run(t, s)
	assert.Equal(t, 1, r.Moved)
	assert.Equal(t, 0, r.Missing, "darf nicht negativ werden")
	after, ok, _ := s.DB.ImageByPath("Fotos", "c.jpg")
	require.True(t, ok)
	assert.Equal(t, before.ID, after.ID)
}

func TestScanUnreadableFileIsNotMatchedAsMove(t *testing.T) {
	s, root := newScanner(t)
	p := mk(t, root, "Fotos/a.jpg", media.TestImageOpts{})
	mk(t, root, "Fotos/b.jpg", media.TestImageOpts{Width: 80, Height: 48})
	run(t, s)
	require.NoError(t, os.Remove(p))
	run(t, s) // a.jpg ist jetzt fehlend

	bad := filepath.Join(root, "Fotos", "gesperrt.jpg")
	require.NoError(t, os.WriteFile(bad, []byte("x"), 0o000))
	if f, err := os.Open(bad); err == nil {
		f.Close()
		t.Skip("Datei trotz Modus 000 lesbar (root?)")
	}
	r := run(t, s)
	assert.Equal(t, 0, r.Moved)
	assert.Equal(t, 1, r.Added)
	v, _, _ := s.DB.ImageByPath("Fotos", "gesperrt.jpg")
	assert.Empty(t, v.Fingerprint)
	assert.NotEmpty(t, v.ExifError)
	a, _, _ := s.DB.ImageByPath("Fotos", "a.jpg")
	assert.True(t, a.Missing)
}

func TestLoopCallsOnDoneAfterEachRun(t *testing.T) {
	s, root := newScanner(t)
	mk(t, root, "a/a.jpg", media.TestImageOpts{})
	var n atomic.Int32
	s.OnDone = func() { n.Add(1) }
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	trigger := make(chan struct{}, 1)
	go Loop(ctx, s, time.Hour, trigger)
	require.Eventually(t, func() bool { return n.Load() == 1 }, 10*time.Second, 20*time.Millisecond)
	trigger <- struct{}{}
	require.Eventually(t, func() bool { return n.Load() == 2 }, 10*time.Second, 20*time.Millisecond)
}

func TestOnRemovedCalledForNewlyMissing(t *testing.T) {
	s, root := newScanner(t)
	p := mk(t, root, "Fotos/a.jpg", media.TestImageOpts{})
	mk(t, root, "Fotos/b.jpg", media.TestImageOpts{Width: 80, Height: 48})
	run(t, s)
	a, _, _ := s.DB.ImageByPath("Fotos", "a.jpg")
	var got []int64
	s.OnRemoved = func(id int64) { got = append(got, id) }
	require.NoError(t, os.Remove(p))
	run(t, s)
	assert.Equal(t, []int64{a.ID}, got)
	run(t, s)
	assert.Equal(t, []int64{a.ID}, got, "bereits fehlende Bilder nicht erneut melden")
}

func TestOnRemovedNotCalledForMove(t *testing.T) {
	s, root := newScanner(t)
	p := mk(t, root, "Fotos/a.jpg", media.TestImageOpts{})
	mk(t, root, "Fotos/b.jpg", media.TestImageOpts{Width: 80, Height: 48})
	run(t, s)
	called := 0
	s.OnRemoved = func(int64) { called++ }
	require.NoError(t, os.MkdirAll(filepath.Join(root, "Reisen"), 0o755))
	require.NoError(t, os.Rename(p, filepath.Join(root, "Reisen", "neu.jpg")))
	run(t, s)
	assert.Equal(t, 0, called)
}

// makeMany legt n unterschiedliche JPEGs unter Fotos/ an (f000.jpg …).
func makeMany(t *testing.T, root string, n int) {
	t.Helper()
	base := mk(t, root, "Fotos/base.jpg", media.TestImageOpts{})
	data, err := os.ReadFile(base)
	require.NoError(t, err)
	for i := 0; i < n; i++ {
		b := append(append([]byte{}, data...), make([]byte, i+1)...)
		require.NoError(t, os.WriteFile(filepath.Join(root, "Fotos", fmt.Sprintf("f%03d.jpg", i)), b, 0o644))
	}
}

func TestScanCommitsChunkBeforeNextExifCall(t *testing.T) {
	s, root := newScanner(t)
	makeMany(t, root, 250) // 251 Dateien: zwei Stapel
	var seenBefore []int
	s.readExif = func(ctx context.Context, exiftool string, paths []string) ([]media.ExifResult, error) {
		n, err := s.DB.CountByRoot("Fotos")
		require.NoError(t, err)
		seenBefore = append(seenBefore, n)
		return media.ReadExif(ctx, exiftool, paths)
	}
	r := run(t, s)
	assert.Equal(t, 251, r.Added)
	assert.Equal(t, []int{0, 200}, seenBefore, "erster Stapel ist vor dem zweiten EXIF-Aufruf eingetragen")
}

func TestScanFailingExifChunkDoesNotAbort(t *testing.T) {
	s, root := newScanner(t)
	makeMany(t, root, 250)
	calls := 0
	s.readExif = func(ctx context.Context, exiftool string, paths []string) ([]media.ExifResult, error) {
		calls++
		if calls == 1 {
			return nil, fmt.Errorf("kaputt")
		}
		return media.ReadExif(ctx, exiftool, paths)
	}
	r := run(t, s)
	assert.Equal(t, 251, r.Added)
	assert.Equal(t, 200, r.Errors)
	bad, ok, _ := s.DB.ImageByPath("Fotos", "base.jpg") // erste Datei im ersten Stapel
	require.True(t, ok)
	assert.Contains(t, bad.ExifError, "EXIF konnte nicht gelesen werden")
	assert.Contains(t, bad.ExifError, "kaputt")
	good, ok, _ := s.DB.ImageByPath("Fotos", "f249.jpg")
	require.True(t, ok)
	assert.Empty(t, good.ExifError)
	assert.Greater(t, good.Info.Width, 0)
}

func TestScanDetectsMoveInLaterChunk(t *testing.T) {
	s, root := newScanner(t)
	p := mk(t, root, "Alt/a.jpg", media.TestImageOpts{Width: 90, Height: 60})
	mk(t, root, "Alt/b.jpg", media.TestImageOpts{Width: 80, Height: 48}) // hält "Alt" nicht leer
	run(t, s)
	before, _, _ := s.DB.ImageByPath("Alt", "a.jpg")

	makeMany(t, root, 250) // Fotos/… liegt im Lauf vor Zz/
	require.NoError(t, os.MkdirAll(filepath.Join(root, "Zz"), 0o755))
	require.NoError(t, os.Rename(p, filepath.Join(root, "Zz", "a.jpg")))
	var removed []int64
	s.OnRemoved = func(id int64) { removed = append(removed, id) }
	r := run(t, s)
	assert.Equal(t, 1, r.Moved)
	assert.Equal(t, 251, r.Added)
	assert.Equal(t, 0, r.Missing)
	assert.Empty(t, removed)
	after, ok, _ := s.DB.ImageByPath("Zz", "a.jpg")
	require.True(t, ok)
	assert.Equal(t, before.ID, after.ID)
}

func TestOnChangedCalledForChangedFile(t *testing.T) {
	s, root := newScanner(t)
	p := mk(t, root, "Fotos/a.jpg", media.TestImageOpts{})
	mk(t, root, "Fotos/b.jpg", media.TestImageOpts{Width: 80, Height: 48})
	run(t, s)
	a, _, _ := s.DB.ImageByPath("Fotos", "a.jpg")
	var got []int64
	s.OnChanged = func(id int64) { got = append(got, id) }
	run(t, s)
	assert.Empty(t, got, "unverändert: kein Aufruf")

	require.NoError(t, os.Remove(p))
	mk(t, root, "Fotos/a.jpg", media.TestImageOpts{Width: 90, Height: 60})
	// Ältere Änderungszeit als zuvor: zählt trotzdem als geändert.
	old := time.Now().Add(-48 * time.Hour)
	require.NoError(t, os.Chtimes(p, old, old))
	mk(t, root, "Fotos/c.jpg", media.TestImageOpts{Width: 70, Height: 40}) // neu: kein Aufruf
	run(t, s)
	assert.Equal(t, []int64{a.ID}, got)
}

func TestScanFindsPlaces(t *testing.T) {
	s, root := newScanner(t)
	p := mk(t, root, "Fotos/tempel.jpg", media.TestImageOpts{})
	require.NoError(t, exec.Command("exiftool", "-q", "-overwrite_original", "-GPSLatitude=35.0116", "-GPSLatitudeRef=N",
		"-GPSLongitude=135.7681", "-GPSLongitudeRef=E", p).Run())
	// Bestand von vor dem Update: schon eingelesen, aber noch ohne Ort.
	old := &db.Image{Root: "Leer", RelPath: "alt.jpg", Info: media.Info{HasGPS: true, Lat: 48.1372, Lon: 11.5756}}
	require.NoError(t, s.DB.InsertImage(old))
	require.NoError(t, os.MkdirAll(filepath.Join(root, "Leer"), 0o755))

	run(t, s)
	v, _, err := s.DB.ImageByPath("Fotos", "tempel.jpg")
	require.NoError(t, err)
	assert.Equal(t, []string{"Kyoto", "Kyoto", "Japan"}, []string{v.Place.City, v.Place.Region, v.Place.CountryName})
	v, err = s.DB.GetImage(old.ID)
	require.NoError(t, err)
	assert.Equal(t, "München", v.Place.City)
	_, total, err := s.DB.ListImages(db.Query{Text: "munich"})
	require.NoError(t, err)
	assert.Equal(t, 1, total)
}
