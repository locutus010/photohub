package api_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/locutus010/photohub/internal/api"
	"github.com/locutus010/photohub/internal/auth"
	"github.com/locutus010/photohub/internal/db"
	"github.com/locutus010/photohub/internal/media"
	"github.com/locutus010/photohub/internal/preview"
	"github.com/locutus010/photohub/internal/scan"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type imgEnv struct {
	h      http.Handler
	db     *db.DB
	cookie *http.Cookie
	cache  string
	media  string
	heic   *preview.HEICCache
}

func newImgEnv(t *testing.T) *imgEnv {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	require.NoError(t, err)
	t.Cleanup(func() { d.Close() })
	cache, mediaRoot := t.TempDir(), t.TempDir()
	heic := &preview.HEICCache{Vips: "vips", Dir: filepath.Join(cache, "heic"), MaxBytes: 1 << 30}
	svc := &auth.Service{DB: d, Sleep: func(time.Duration) {}}
	h := api.NewRouter(api.Deps{Auth: svc, DB: d, Scanner: &scan.Scanner{DB: d}, CacheDir: cache,
		MediaRoot: mediaRoot, HEIC: heic,
		PreviewStats: func() api.PreviewStats {
			p, dn, f, _ := d.PreviewCounts()
			return api.PreviewStats{Pending: p, Done: dn, Failed: f}
		}})
	require.Equal(t, 204, do(h, "POST", "/api/setup", `{"password":"geheim1"}`, nil).Code)
	cookie := do(h, "POST", "/api/login", `{"password":"geheim1"}`, nil).Result().Cookies()[0]
	return &imgEnv{h: h, db: d, cookie: cookie, cache: cache, media: mediaRoot, heic: heic}
}

// addFile legt ein echtes Bild unter Root "R" an und trägt es in die Datenbank ein.
func (e *imgEnv) addFile(t *testing.T, rel, format string) *db.Image {
	t.Helper()
	p := filepath.Join(e.media, "R", rel)
	require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
	media.MakeTestImage(t, p, media.TestImageOpts{Format: format, Width: 64, Height: 48})
	return e.insert(t, rel, format, p)
}

func (e *imgEnv) insert(t *testing.T, rel, format, p string) *db.Image {
	t.Helper()
	st, err := os.Stat(p)
	require.NoError(t, err)
	v := &db.Image{Root: "R", RelPath: rel, Fingerprint: "fp-" + rel, MTime: st.ModTime(), Size: st.Size(),
		Info: media.Info{Format: format, Width: 64, Height: 48}}
	require.NoError(t, e.db.InsertImage(v))
	return v
}

func (e *imgEnv) get(path string, hdr ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	r.AddCookie(e.cookie)
	for i := 0; i+1 < len(hdr); i += 2 {
		r.Header.Set(hdr[i], hdr[i+1])
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, r)
	return rec
}

func imgPath(id int64, suffix string) string {
	return "/api/images/" + strconv.FormatInt(id, 10) + suffix
}

func TestThumbRoute(t *testing.T) {
	e := newImgEnv(t)
	v := e.addFile(t, "a.jpg", "jpeg")
	path := imgPath(v.ID, "/thumb")
	assert.Equal(t, 404, e.get(path).Code, "404, solange keine Vorschau da ist")

	dir := preview.Dir(e.cache, v.ID)
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "thumb.webp"), []byte("WEBP"), 0o644))
	rec := e.get(path)
	assert.Equal(t, 200, rec.Code)
	assert.Equal(t, "image/webp", rec.Header().Get("Content-Type"))
	assert.Equal(t, "private, no-cache", rec.Header().Get("Cache-Control"))
	assert.Equal(t, "WEBP", rec.Body.String())
	lm := rec.Header().Get("Last-Modified")
	require.NotEmpty(t, lm)
	assert.Equal(t, 304, e.get(path, "If-Modified-Since", lm).Code)

	assert.Equal(t, 404, e.get("/api/images/9999/thumb").Code)
	assert.Equal(t, 404, e.get("/api/images/abc/thumb").Code)
	assert.Equal(t, 401, do(e.h, "GET", path, "", nil).Code)
	assert.Contains(t, e.get("/api/status").Body.String(), `"pending":1`)
}

func TestFileServesOriginalWithRange(t *testing.T) {
	e := newImgEnv(t)
	v := e.addFile(t, "Sub/a.jpg", "jpeg")
	orig, err := os.ReadFile(filepath.Join(e.media, "R", "Sub", "a.jpg"))
	require.NoError(t, err)

	rec := e.get(imgPath(v.ID, "/file"))
	assert.Equal(t, 200, rec.Code)
	assert.Equal(t, "image/jpeg", rec.Header().Get("Content-Type"))
	assert.Equal(t, "private, max-age=86400", rec.Header().Get("Cache-Control"))
	assert.Equal(t, orig, rec.Body.Bytes())
	assert.Equal(t, "bytes", rec.Header().Get("Accept-Ranges"))

	rec = e.get(imgPath(v.ID, "/file"), "Range", "bytes=0-9")
	assert.Equal(t, 206, rec.Code)
	assert.Len(t, rec.Body.Bytes(), 10)
	assert.Equal(t, orig[:10], rec.Body.Bytes())
}

func TestFileContentTypes(t *testing.T) {
	e := newImgEnv(t)
	for format, ct := range map[string]string{"png": "image/png", "webp": "image/webp", "jpeg": "image/jpeg"} {
		v := e.addFile(t, "x."+format, format)
		assert.Equal(t, ct, e.get(imgPath(v.ID, "/file")).Header().Get("Content-Type"), format)
	}
	// GIF: Inhalt egal, es zählt die Zuordnung des Formats.
	p := filepath.Join(e.media, "R", "x.gif")
	require.NoError(t, os.WriteFile(p, []byte("GIF89a"), 0o644))
	v := e.insert(t, "x.gif", "gif", p)
	assert.Equal(t, "image/gif", e.get(imgPath(v.ID, "/file")).Header().Get("Content-Type"))
}

func TestFileETag(t *testing.T) {
	e := newImgEnv(t)
	v := e.addFile(t, "a.jpg", "jpeg")
	rec := e.get(imgPath(v.ID, "/file"))
	etag := rec.Header().Get("ETag")
	require.NotEmpty(t, etag)
	cond := e.get(imgPath(v.ID, "/file"), "If-None-Match", etag)
	assert.Equal(t, 304, cond.Code)
	assert.Empty(t, cond.Body.Bytes())
	assert.Equal(t, 200, e.get(imgPath(v.ID, "/file"), "If-None-Match", `"anders"`).Code)
	// Neuer mtime: neues ETag.
	require.NoError(t, e.db.UpdateFile(v.ID, v.Size, v.MTime.Add(time.Hour), v.Fingerprint, v.Info, ""))
	assert.NotEqual(t, etag, e.get(imgPath(v.ID, "/file")).Header().Get("ETag"))
}

func TestFileHEICServesJPEG(t *testing.T) {
	e := newImgEnv(t)
	v := e.addFile(t, "a.heic", "heic")
	rec := e.get(imgPath(v.ID, "/file"))
	require.Equal(t, 200, rec.Code, rec.Body.String())
	assert.Equal(t, "image/jpeg", rec.Header().Get("Content-Type"))
	b := rec.Body.Bytes()
	require.Greater(t, len(b), 2)
	assert.Equal(t, []byte{0xFF, 0xD8}, b[:2])
	// Auch mit Range und aus dem Cache.
	assert.Equal(t, 206, e.get(imgPath(v.ID, "/file"), "Range", "bytes=0-9").Code)
	// Nach einem Verdrängen wird neu erzeugt.
	require.NoError(t, e.heic.Forget(v.ID))
	assert.Equal(t, 200, e.get(imgPath(v.ID, "/file")).Code)
}

func TestFileMissingImage404(t *testing.T) {
	e := newImgEnv(t)
	v := e.addFile(t, "a.jpg", "jpeg")
	keep := e.addFile(t, "keep.jpg", "jpeg")

	// Datei von der Platte verschwunden.
	require.NoError(t, os.Remove(filepath.Join(e.media, "R", "a.jpg")))
	rec := e.get(imgPath(v.ID, "/file"))
	assert.Equal(t, 404, rec.Code)
	assert.Contains(t, rec.Header().Get("Content-Type"), "application/json")
	assert.Contains(t, rec.Body.String(), `"error"`)

	// Als fehlend markiert, Datei liegt noch da.
	n, err := e.db.MarkMissingExcept("R", map[int64]bool{keep.ID: true})
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	w := e.addFile(t, "w.jpg", "jpeg")
	_, err = e.db.MarkMissingExcept("R", map[int64]bool{keep.ID: true})
	require.NoError(t, err)
	assert.Equal(t, 404, e.get(imgPath(w.ID, "/file")).Code)

	assert.Equal(t, 404, e.get("/api/images/9999/file").Code)
	assert.Equal(t, 404, e.get("/api/images/abc/file").Code)
}

func TestFileCorruptHEIC500(t *testing.T) {
	e := newImgEnv(t)
	p := filepath.Join(e.media, "R", "kaputt.heic")
	require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
	require.NoError(t, os.WriteFile(p, []byte("das ist kein HEIC"), 0o644))
	v := e.insert(t, "kaputt.heic", "heic", p)
	rec := e.get(imgPath(v.ID, "/file"))
	assert.Equal(t, 500, rec.Code)
	assert.Contains(t, rec.Header().Get("Content-Type"), "application/json")
	assert.JSONEq(t, `{"error":"Das Bild konnte nicht umgewandelt werden"}`, rec.Body.String())
}
