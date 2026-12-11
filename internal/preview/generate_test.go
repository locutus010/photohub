package preview

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/locutus010/photohub/internal/media"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// dims liest Breite und Höhe mit vipsheader.
func dims(t *testing.T, path string) (w, h int) {
	t.Helper()
	get := func(field string) int {
		out, err := exec.Command("vipsheader", "-f", field, path).Output()
		require.NoError(t, err)
		n, err := strconv.Atoi(strings.TrimSpace(string(out)))
		require.NoError(t, err)
		return n
	}
	return get("width"), get("height")
}

// pixel liest die Kanäle des Pixels (x, y) mit vips getpoint.
func pixel(t *testing.T, path string, x, y int) []float64 {
	t.Helper()
	out, err := exec.Command("vips", "getpoint", path, strconv.Itoa(x), strconv.Itoa(y)).Output()
	require.NoError(t, err)
	var vals []float64
	for _, f := range strings.Fields(string(out)) {
		v, err := strconv.ParseFloat(f, 64)
		require.NoError(t, err)
		vals = append(vals, v)
	}
	require.GreaterOrEqual(t, len(vals), 3)
	return vals
}

func assertRed(t *testing.T, p []float64) {
	t.Helper()
	assert.Greater(t, p[0], 180.0, "rot: %v", p)
	assert.Less(t, p[1], 80.0, "rot: %v", p)
	assert.Less(t, p[2], 80.0, "rot: %v", p)
}

func gen() Generator { return Generator{VipsThumbnail: "vipsthumbnail", Nice: 10} }

func TestGenerateThumbUpright(t *testing.T) {
	src := filepath.Join(t.TempDir(), "a.jpg")
	media.MakeTestImage(t, src, media.TestImageOpts{Format: "jpeg", Width: 800, Height: 600, Orientation: 6})
	out := t.TempDir()
	require.NoError(t, gen().Generate(context.Background(), src, out))
	thumb := filepath.Join(out, "thumb.webp")
	w, h := dims(t, thumb)
	assert.Equal(t, 480, h)
	assert.Equal(t, 360, w)
	assertRed(t, pixel(t, thumb, w/2, 5))
	ents, _ := os.ReadDir(out)
	assert.Len(t, ents, 1, "kein Zwischenstand übrig")
}

func TestGenerateHEIC(t *testing.T) {
	src := filepath.Join(t.TempDir(), "a.heic")
	media.MakeTestImage(t, src, media.TestImageOpts{Format: "heic", Width: 1200, Height: 800})
	out := t.TempDir()
	require.NoError(t, gen().Generate(context.Background(), src, out))
	w, h := dims(t, filepath.Join(out, "thumb.webp"))
	assert.Equal(t, 480, w)
	assert.Equal(t, 320, h)
}

func TestGenerateHEICRotated(t *testing.T) {
	src := filepath.Join(t.TempDir(), "a.heic")
	media.MakeTestImage(t, src, media.TestImageOpts{Format: "heic", Width: 1200, Height: 800, Rotation: 90})
	out := t.TempDir()
	require.NoError(t, gen().Generate(context.Background(), src, out))
	w, h := dims(t, filepath.Join(out, "thumb.webp"))
	assert.Equal(t, 480, h)
	assert.Less(t, w, h, "hochkant")
}

func TestGenerateGIF(t *testing.T) {
	dir := t.TempDir()
	png := filepath.Join(dir, "a.png")
	media.MakeTestImage(t, png, media.TestImageOpts{Format: "png", Width: 600, Height: 400})
	src := filepath.Join(dir, "a.gif")
	if out, err := exec.Command("vips", "copy", png, src).CombinedOutput(); err != nil {
		t.Fatalf("GIF erzeugen: %v\n%s", err, out)
	}
	out := t.TempDir()
	require.NoError(t, gen().Generate(context.Background(), src, out))
	w, _ := dims(t, filepath.Join(out, "thumb.webp"))
	assert.Equal(t, 480, w)
}

func TestGenerateCorrupt(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.jpg")
	media.MakeTestImage(t, good, media.TestImageOpts{Format: "jpeg", Width: 800, Height: 600})
	data, err := os.ReadFile(good)
	require.NoError(t, err)
	bad := filepath.Join(dir, "bad.jpg")
	require.NoError(t, os.WriteFile(bad, data[:40], 0o644))
	out := t.TempDir()
	assert.Error(t, gen().Generate(context.Background(), bad, out))
	ents, _ := os.ReadDir(out)
	assert.Empty(t, ents, "weder thumb.webp noch Zwischenstand")
}

func TestGenerateThumbDoesNotUpscale(t *testing.T) {
	src := filepath.Join(t.TempDir(), "klein.jpg")
	media.MakeTestImage(t, src, media.TestImageOpts{Format: "jpeg", Width: 200, Height: 100})
	out := t.TempDir()
	require.NoError(t, gen().Generate(context.Background(), src, out))
	w, h := dims(t, filepath.Join(out, "thumb.webp"))
	assert.Equal(t, 200, w)
	assert.Equal(t, 100, h)
}
