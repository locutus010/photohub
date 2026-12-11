package preview

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/locutus010/photohub/internal/media"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newHEIC(t *testing.T, w, h, rot int) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "a.heic")
	media.MakeTestImage(t, p, media.TestImageOpts{Format: "heic", Width: w, Height: h, Rotation: rot})
	return p
}

func newCache(t *testing.T, max int64) *HEICCache {
	t.Helper()
	return &HEICCache{Vips: "vips", Dir: filepath.Join(t.TempDir(), "heic"), MaxBytes: max,
		Log: slog.New(slog.DiscardHandler)}
}

func isJPEG(t *testing.T, p string) bool {
	t.Helper()
	b, err := os.ReadFile(p)
	require.NoError(t, err)
	return len(b) > 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF
}

func TestHEICGetOnce(t *testing.T) {
	src := newHEIC(t, 400, 300, 0)
	c := newCache(t, 1<<30)
	var n atomic.Int32
	c.convert = func(ctx context.Context, s, dst string) error {
		n.Add(1)
		time.Sleep(200 * time.Millisecond)
		return c.vipsConvert(ctx, s, dst)
	}
	mt := time.Now().Add(-time.Hour)
	paths := make([]string, 5)
	var wg sync.WaitGroup
	for i := range paths {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p, err := c.Get(context.Background(), 7, src, mt)
			assert.NoError(t, err)
			paths[i] = p
		}()
	}
	wg.Wait()
	assert.EqualValues(t, 1, n.Load())
	for _, p := range paths {
		assert.Equal(t, paths[0], p)
	}
	assert.Equal(t, filepath.Join(c.Dir, "7.jpg"), paths[0])
	assert.True(t, isJPEG(t, paths[0]))
	w, h := dims(t, paths[0])
	assert.Equal(t, 400, w)
	assert.Equal(t, 300, h)
}

func TestHEICGetRotated(t *testing.T) {
	src := newHEIC(t, 400, 300, 90)
	c := newCache(t, 1<<30)
	p, err := c.Get(context.Background(), 1, src, time.Now().Add(-time.Hour))
	require.NoError(t, err)
	w, h := dims(t, p)
	assert.Equal(t, 300, w)
	assert.Equal(t, 400, h, "hochkant, irot angewandt")
}

func TestHEICStaleRegenerates(t *testing.T) {
	src := newHEIC(t, 200, 100, 0)
	c := newCache(t, 1<<30)
	var n atomic.Int32
	c.convert = func(ctx context.Context, s, dst string) error {
		n.Add(1)
		return c.vipsConvert(ctx, s, dst)
	}
	old := time.Now().Add(-time.Hour)
	_, err := c.Get(context.Background(), 1, src, old)
	require.NoError(t, err)
	_, err = c.Get(context.Background(), 1, src, old)
	require.NoError(t, err)
	assert.EqualValues(t, 1, n.Load(), "unverändert: kein neuer Lauf")
	_, err = c.Get(context.Background(), 1, src, time.Now().Add(time.Hour))
	require.NoError(t, err)
	assert.EqualValues(t, 2, n.Load(), "Quelle neuer: neu erzeugt")
}

func TestHEICEvictsOldest(t *testing.T) {
	src := newHEIC(t, 200, 100, 0)
	probe := newCache(t, 1<<30)
	mt := time.Now().Add(-time.Hour)
	p, err := probe.Get(context.Background(), 1, src, mt)
	require.NoError(t, err)
	fi, err := os.Stat(p)
	require.NoError(t, err)
	c := newCache(t, 2*fi.Size()+fi.Size()/2)
	get := func(id int64) {
		_, err := c.Get(context.Background(), id, src, mt)
		require.NoError(t, err)
		time.Sleep(20 * time.Millisecond)
	}
	get(1)
	get(2)
	get(1) // Abruf: 2 ist jetzt am längsten nicht abgerufen
	get(3)
	_, err = os.Stat(filepath.Join(c.Dir, "2.jpg"))
	assert.True(t, os.IsNotExist(err), "2 gelöscht")
	_, err = os.Stat(filepath.Join(c.Dir, "1.jpg"))
	assert.NoError(t, err)
	_, err = os.Stat(filepath.Join(c.Dir, "3.jpg"))
	assert.NoError(t, err)
}

func TestHEICCorrupt(t *testing.T) {
	src := filepath.Join(t.TempDir(), "bad.heic")
	require.NoError(t, os.WriteFile(src, []byte("kein heic"), 0o644))
	c := newCache(t, 1<<30)
	_, err := c.Get(context.Background(), 1, src, time.Now())
	assert.Error(t, err)
	ents, _ := os.ReadDir(c.Dir)
	assert.Empty(t, ents)
}

func TestHEICForget(t *testing.T) {
	src := newHEIC(t, 200, 100, 0)
	c := newCache(t, 1<<30)
	p, err := c.Get(context.Background(), 1, src, time.Now().Add(-time.Hour))
	require.NoError(t, err)
	require.NoError(t, c.Forget(1))
	_, err = os.Stat(p)
	assert.True(t, os.IsNotExist(err))
	assert.NoError(t, c.Forget(1), "fehlende Datei ist kein Fehler")
}

func TestHEICNeverWritesNextToSource(t *testing.T) {
	src := newHEIC(t, 200, 100, 0)
	before, _ := os.ReadDir(filepath.Dir(src))
	srcInfo, _ := os.Stat(src)
	c := newCache(t, 1<<30)
	_, err := c.Get(context.Background(), 1, src, time.Now().Add(-time.Hour))
	require.NoError(t, err)
	after, _ := os.ReadDir(filepath.Dir(src))
	assert.Equal(t, len(before), len(after))
	srcInfo2, _ := os.Stat(src)
	assert.Equal(t, srcInfo.ModTime(), srcInfo2.ModTime())
}

func TestHEICCancelledLeaderDoesNotFailWaiters(t *testing.T) {
	src := newHEIC(t, 200, 100, 0)
	c := newCache(t, 1<<30)
	started := make(chan struct{})
	release := make(chan struct{})
	c.convert = func(ctx context.Context, s, dst string) error {
		close(started)
		select {
		case <-release:
		case <-ctx.Done():
			return ctx.Err()
		}
		return c.vipsConvert(ctx, s, dst)
	}
	mt := time.Now().Add(-time.Hour)
	leaderCtx, cancel := context.WithCancel(context.Background())
	leaderErr := make(chan error, 1)
	go func() {
		_, err := c.Get(leaderCtx, 1, src, mt)
		leaderErr <- err
	}()
	<-started
	type res struct {
		p   string
		err error
	}
	waiter := make(chan res, 1)
	go func() {
		p, err := c.Get(context.Background(), 1, src, mt)
		waiter <- res{p, err}
	}()
	time.Sleep(50 * time.Millisecond) // Waiter hängt am laufenden Lauf
	cancel()
	select {
	case err := <-leaderErr:
		assert.ErrorIs(t, err, context.Canceled)
	case <-time.After(5 * time.Second):
		t.Fatal("abgebrochener Aufrufer kehrt nicht zurück")
	}
	close(release)
	select {
	case r := <-waiter:
		require.NoError(t, r.err)
		assert.True(t, isJPEG(t, r.p))
	case <-time.After(10 * time.Second):
		t.Fatal("Waiter bekommt kein Ergebnis")
	}
}
