package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/locutus010/photohub/internal/api"
	"github.com/locutus010/photohub/internal/auth"
	"github.com/locutus010/photohub/internal/db"
	"github.com/locutus010/photohub/internal/media"
	"github.com/locutus010/photohub/internal/scan"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type libEnv struct {
	h       http.Handler
	db      *db.DB
	cookie  *http.Cookie
	trigger chan struct{}
}

func newLibEnv(t *testing.T) *libEnv {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	require.NoError(t, err)
	t.Cleanup(func() { d.Close() })
	svc := &auth.Service{DB: d, Sleep: func(time.Duration) {}}
	trigger := make(chan struct{}, 1)
	h := api.NewRouter(api.Deps{Auth: svc, DB: d, Scanner: &scan.Scanner{DB: d}, ScanTrigger: trigger})
	require.Equal(t, 204, do(h, "POST", "/api/setup", `{"password":"geheim1"}`, nil).Code)
	login := do(h, "POST", "/api/login", `{"password":"geheim1"}`, nil)
	require.Equal(t, 204, login.Code)
	return &libEnv{h: h, db: d, cookie: login.Result().Cookies()[0], trigger: trigger}
}

func (e *libEnv) do(method, path, body string) (int, []byte) {
	rec := do(e.h, method, path, body, e.cookie)
	return rec.Code, rec.Body.Bytes()
}

func (e *libEnv) add(t *testing.T, root, rel string) int64 {
	t.Helper()
	v := &db.Image{Root: root, RelPath: rel, Fingerprint: root + rel, MTime: time.Unix(1700000000, 0),
		Info: media.Info{Format: "jpeg", Width: 3840, Height: 2160}}
	require.NoError(t, e.db.InsertImage(v))
	return v.ID
}

type node struct {
	Name, Root, Dir string
	Count           int
	Children        []node
}

func TestFoldersTree(t *testing.T) {
	e := newLibEnv(t)
	e.add(t, "Filme", "Urlaub/Sommer/x.jpg")
	e.add(t, "Filme", "top.jpg")
	code, body := e.do("GET", "/api/folders", "")
	require.Equal(t, 200, code)
	var tree []node
	require.NoError(t, json.Unmarshal(body, &tree))
	require.Len(t, tree, 1)
	assert.Equal(t, node{Name: "Filme", Root: "Filme", Dir: "", Count: 1, Children: tree[0].Children}, tree[0])
	require.Len(t, tree[0].Children, 1)
	urlaub := tree[0].Children[0]
	assert.Equal(t, "Urlaub", urlaub.Name)
	assert.Equal(t, "Urlaub", urlaub.Dir)
	assert.Equal(t, 0, urlaub.Count)
	require.Len(t, urlaub.Children, 1)
	sommer := urlaub.Children[0]
	assert.Equal(t, "Sommer", sommer.Name)
	assert.Equal(t, "Urlaub/Sommer", sommer.Dir)
	assert.Equal(t, 1, sommer.Count)
	assert.Contains(t, string(body), `"children":[]`)
}

func TestImagesPaging(t *testing.T) {
	e := newLibEnv(t)
	for i := 0; i < 130; i++ {
		e.add(t, "R", fmt.Sprintf("v%03d.jpg", i))
	}
	type page struct {
		Items []map[string]any
		Total int
	}
	get := func(q string) page {
		code, body := e.do("GET", "/api/images"+q, "")
		require.Equal(t, 200, code)
		var p page
		require.NoError(t, json.Unmarshal(body, &p))
		return p
	}
	p := get("?limit=60")
	assert.Len(t, p.Items, 60)
	assert.Equal(t, 130, p.Total)
	assert.Len(t, get("").Items, 60, "Standardlimit 60")
	assert.Len(t, get("?offset=120&limit=60").Items, 10)
	assert.Len(t, get("?limit=5000").Items, 130, "höchstens 200")
	code, _ := e.do("GET", "/api/images?limit=abc", "")
	assert.Equal(t, 400, code)

	item := p.Items[0]
	for _, k := range []string{"id", "root", "dir", "name", "size", "mtime", "format", "width", "height",
		"takenRaw", "make", "model", "lens", "fNumber", "exposureTime", "iso", "focalLength", "flash", "gps",
		"rating", "favorite", "lastViewed", "tags", "previewState", "exifError"} {
		assert.Contains(t, item, k)
	}
	assert.Nil(t, item["lastViewed"])
	assert.Equal(t, []any{}, item["tags"])
}

func TestPatchAndTags(t *testing.T) {
	e := newLibEnv(t)
	id := e.add(t, "R", "a.jpg")
	path := fmt.Sprintf("/api/images/%d", id)

	code, _ := e.do("PATCH", path, `{"rating":6}`)
	assert.Equal(t, 400, code)
	code, body := e.do("PATCH", path, `{"rating":3,"favorite":true}`)
	require.Equal(t, 200, code)
	var dto map[string]any
	require.NoError(t, json.Unmarshal(body, &dto))
	assert.EqualValues(t, 3, dto["rating"])
	assert.Equal(t, true, dto["favorite"])

	code, body = e.do("PUT", path+"/tags", `{"tags":[" Urlaub","urlaub","Strand"]}`)
	require.Equal(t, 200, code)
	require.NoError(t, json.Unmarshal(body, &dto))
	assert.Equal(t, []any{"Strand", "Urlaub"}, dto["tags"])

	// Suche folgt den Tags.
	_, body = e.do("GET", "/api/images?q=strand", "")
	assert.Contains(t, string(body), `"total":1`)
	_, body = e.do("GET", "/api/tags", "")
	assert.JSONEq(t, `[{"name":"Strand","count":1},{"name":"Urlaub","count":1}]`, string(body))

	code, _ = e.do("POST", path+"/viewed", "")
	require.Equal(t, 204, code)
	_, body = e.do("GET", path, "")
	require.NoError(t, json.Unmarshal(body, &dto))
	assert.NotNil(t, dto["lastViewed"])

	_, body = e.do("GET", "/api/images?recent=1&sort=viewed", "")
	assert.Contains(t, string(body), `"total":1`)
}

func TestUnknownImage404(t *testing.T) {
	e := newLibEnv(t)
	for _, c := range [][3]string{
		{"GET", "/api/images/999", ""},
		{"GET", "/api/images/abc", ""},
		{"PATCH", "/api/images/999", `{"rating":2}`},
		{"PUT", "/api/images/999/tags", `{"tags":["a"]}`},
	} {
		code, _ := e.do(c[0], c[1], c[2])
		assert.Equal(t, 404, code, c[0]+" "+c[1])
	}
}

func TestLibraryNeedsSession(t *testing.T) {
	e := newLibEnv(t)
	for _, p := range []string{"/api/images", "/api/images/ids", "/api/images/1", "/api/images/1/thumb",
		"/api/images/1/file", "/api/folders", "/api/tags", "/api/status"} {
		assert.Equal(t, 401, do(e.h, "GET", p, "", nil).Code, p)
	}
	for _, c := range [][2]string{{"POST", "/api/scan"}, {"POST", "/api/images/1/viewed"},
		{"PATCH", "/api/images/1"}, {"PUT", "/api/images/1/tags"}} {
		assert.Equal(t, 401, do(e.h, c[0], c[1], "{}", nil).Code, c[0]+" "+c[1])
	}
	// Die alten Videohub-Routen gibt es nicht mehr.
	for _, p := range []string{"/api/videos", "/api/videos/1", "/api/play/1"} {
		assert.Equal(t, 401, do(e.h, "GET", p, "", nil).Code, p)
		code, _ := e.do("GET", p, "")
		assert.Equal(t, 404, code, p)
	}
}

func TestStatusAndScanTrigger(t *testing.T) {
	e := newLibEnv(t)
	code, body := e.do("GET", "/api/status", "")
	require.Equal(t, 200, code)
	assert.JSONEq(t, `{"scan":{"running":false,"lastRun":null,"result":null},
		"previews":{"pending":0,"done":0,"failed":0}}`, string(body))

	code, _ = e.do("POST", "/api/scan", "")
	assert.Equal(t, 202, code)
	select {
	case <-e.trigger:
	default:
		t.Fatal("Scan-Auslöser nicht gesendet")
	}
	// Zweimal hintereinander blockiert nicht.
	e.do("POST", "/api/scan", "")
	code, _ = e.do("POST", "/api/scan", "")
	assert.Equal(t, 202, code)
}

func TestRecentDefaultsToLastViewedDesc(t *testing.T) {
	e := newLibEnv(t)
	a := e.add(t, "R", "a.jpg")
	b := e.add(t, "R", "b.jpg")
	c := e.add(t, "R", "c.jpg")
	e.add(t, "R", "d.jpg") // nie angesehen
	require.NoError(t, e.db.MarkViewed(b, time.Unix(1900000000, 0)))
	require.NoError(t, e.db.MarkViewed(a, time.Unix(1900000100, 0)))
	require.NoError(t, e.db.MarkViewed(c, time.Unix(1900000200, 0)))
	ids := func(q string) []int64 {
		code, body := e.do("GET", "/api/images"+q, "")
		require.Equal(t, 200, code)
		var p struct{ Items []struct{ ID int64 } }
		require.NoError(t, json.Unmarshal(body, &p))
		var out []int64
		for _, it := range p.Items {
			out = append(out, it.ID)
		}
		return out
	}
	assert.Equal(t, []int64{c, a, b}, ids("?recent=1"), "ohne Sortierung: zuletzt angesehen zuerst")
	assert.Equal(t, []int64{a, b, c}, ids("?recent=1&sort=name"), "ausdrückliche Sortierung gilt")
	assert.Equal(t, []int64{b, a, c}, ids("?recent=1&sort=viewed&order=asc"))
}

// addTaken legt ein Bild mit Aufnahmezeit und Namen an.
func (e *libEnv) addTaken(t *testing.T, rel string, taken time.Time) int64 {
	t.Helper()
	v := &db.Image{Root: "R", RelPath: rel, Fingerprint: "R" + rel, MTime: time.Unix(1700000000, 0),
		Info: media.Info{Format: "jpeg", Width: 10, Height: 10, Taken: taken}}
	require.NoError(t, e.db.InsertImage(v))
	return v.ID
}

func (e *libEnv) listIDs(t *testing.T, q string) []int64 {
	t.Helper()
	code, body := e.do("GET", "/api/images"+q, "")
	require.Equal(t, 200, code)
	var p struct{ Items []struct{ ID int64 } }
	require.NoError(t, json.Unmarshal(body, &p))
	out := []int64{}
	for _, it := range p.Items {
		out = append(out, it.ID)
	}
	return out
}

func TestListImagesSortTaken(t *testing.T) {
	e := newLibEnv(t)
	a := e.addTaken(t, "a.jpg", time.Date(2024, 8, 3, 0, 0, 0, 0, time.UTC))
	b := e.addTaken(t, "b.jpg", time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC))
	c := e.addTaken(t, "c.jpg", time.Date(2025, 5, 5, 0, 0, 0, 0, time.UTC))
	assert.Equal(t, []int64{b, a, c}, e.listIDs(t, "?sort=taken"))
	assert.Equal(t, []int64{c, a, b}, e.listIDs(t, "?sort=taken&order=desc"))
}

func TestIDsEndpointMatchesList(t *testing.T) {
	e := newLibEnv(t)
	for i := 0; i < 5; i++ {
		e.addTaken(t, fmt.Sprintf("i%d.jpg", i), time.Date(2020+i, 1, 1, 0, 0, 0, 0, time.UTC))
	}
	for _, q := range []string{"?sort=taken&order=desc", "?sort=name", "?q=i3", "?minRating=3"} {
		code, body := e.do("GET", "/api/images/ids"+q, "")
		require.Equal(t, 200, code)
		var got struct{ IDs []int64 }
		require.NoError(t, json.Unmarshal(body, &got))
		assert.Equal(t, e.listIDs(t, q), got.IDs, q)
	}
	_, body := e.do("GET", "/api/images/ids?q=gibtsnicht", "")
	assert.JSONEq(t, `{"ids":[],"rotations":{}}`, string(body))
	code, _ := e.do("GET", "/api/images/ids?minRating=x", "")
	assert.Equal(t, 400, code)
	// offset/limit werden ignoriert
	_, body = e.do("GET", "/api/images/ids?limit=1", "")
	var got struct{ IDs []int64 }
	require.NoError(t, json.Unmarshal(body, &got))
	assert.Len(t, got.IDs, 5)
}

func TestPatchRatingFavorite(t *testing.T) {
	e := newLibEnv(t)
	id := e.add(t, "R", "a.jpg")
	path := fmt.Sprintf("/api/images/%d", id)
	code, body := e.do("PATCH", path, `{"rating":4}`)
	require.Equal(t, 200, code)
	assert.Contains(t, string(body), `"rating":4`)
	assert.Contains(t, string(body), `"favorite":false`)
	code, body = e.do("PATCH", path, `{"favorite":true}`)
	require.Equal(t, 200, code)
	assert.Contains(t, string(body), `"rating":4`, "nicht gesendete Felder bleiben")
	assert.Contains(t, string(body), `"favorite":true`)
	code, _ = e.do("PATCH", path, `{"rating":-1}`)
	assert.Equal(t, 400, code)
}

func TestPutTags(t *testing.T) {
	e := newLibEnv(t)
	id := e.add(t, "R", "a.jpg")
	code, body := e.do("PUT", fmt.Sprintf("/api/images/%d/tags", id), `{"tags":["Zebra","apfel"]}`)
	require.Equal(t, 200, code)
	var dto map[string]any
	require.NoError(t, json.Unmarshal(body, &dto))
	assert.Equal(t, []any{"apfel", "Zebra"}, dto["tags"])
}

func TestViewedSetsRecent(t *testing.T) {
	e := newLibEnv(t)
	a := e.add(t, "R", "a.jpg")
	b := e.add(t, "R", "b.jpg")
	assert.Empty(t, e.listIDs(t, "?recent=1"))
	code, _ := e.do("POST", fmt.Sprintf("/api/images/%d/viewed", a), "")
	assert.Equal(t, 204, code)
	assert.Equal(t, []int64{a}, e.listIDs(t, "?recent=1"))
	time.Sleep(1100 * time.Millisecond) // last_viewed hat Sekundenauflösung
	e.do("POST", fmt.Sprintf("/api/images/%d/viewed", b), "")
	assert.Equal(t, []int64{b, a}, e.listIDs(t, "?recent=1"))
	code, _ = e.do("POST", "/api/images/999/viewed", "")
	assert.Equal(t, 404, code)
}

func TestDTOGPSNullWhenAbsent(t *testing.T) {
	e := newLibEnv(t)
	id := e.add(t, "R", "a.jpg")
	_, body := e.do("GET", fmt.Sprintf("/api/images/%d", id), "")
	assert.Contains(t, string(body), `"gps":null`)

	v := &db.Image{Root: "R", RelPath: "g.jpg", Fingerprint: "g", MTime: time.Unix(1, 0),
		Info: media.Info{Format: "jpeg", HasGPS: true, Lat: 48.1, Lon: 11.5}}
	require.NoError(t, e.db.InsertImage(v))
	_, body = e.do("GET", fmt.Sprintf("/api/images/%d", v.ID), "")
	assert.Contains(t, string(body), `"gps":{"lat":48.1,"lon":11.5,"alt":null}`)
	v2 := &db.Image{Root: "R", RelPath: "h.jpg", Fingerprint: "h", MTime: time.Unix(1, 0),
		Info: media.Info{Format: "jpeg", HasGPS: true, Lat: 1, Lon: 2, Alt: 530.5, HasAlt: true}}
	require.NoError(t, e.db.InsertImage(v2))
	_, body = e.do("GET", fmt.Sprintf("/api/images/%d", v2.ID), "")
	assert.Contains(t, string(body), `"alt":530.5`)
}

func TestDTOFlashNull(t *testing.T) {
	e := newLibEnv(t)
	id := e.add(t, "R", "a.jpg")
	_, body := e.do("GET", fmt.Sprintf("/api/images/%d", id), "")
	assert.Contains(t, string(body), `"flash":null`)
	f := true
	v := &db.Image{Root: "R", RelPath: "f.jpg", Fingerprint: "f", MTime: time.Unix(1, 0),
		Info: media.Info{Format: "jpeg", Flash: &f}}
	require.NoError(t, e.db.InsertImage(v))
	_, body = e.do("GET", fmt.Sprintf("/api/images/%d", v.ID), "")
	assert.Contains(t, string(body), `"flash":true`)
}

func TestPatchRotation(t *testing.T) {
	e := newLibEnv(t)
	id := e.add(t, "R", "a.jpg")
	other := e.add(t, "R", "b.jpg")
	path := fmt.Sprintf("/api/images/%d", id)
	_, body := e.do("GET", path, "")
	assert.Contains(t, string(body), `"rotation":0`)
	code, body := e.do("PATCH", path, `{"rotation":90}`)
	require.Equal(t, 200, code)
	assert.Contains(t, string(body), `"rotation":90`)
	assert.Contains(t, string(body), `"width":3840,"height":2160`, "Maße bleiben die der Datei")
	for _, bad := range []string{"45", "-90", "360"} {
		code, _ = e.do("PATCH", path, `{"rating":5,"rotation":`+bad+`}`)
		assert.Equal(t, 400, code, bad)
	}
	_, body = e.do("GET", path, "")
	assert.Contains(t, string(body), `"rotation":90`)
	assert.Contains(t, string(body), `"rating":0`, "eine abgelehnte Anfrage ändert nichts")

	_, body = e.do("GET", "/api/images/ids", "")
	assert.JSONEq(t, fmt.Sprintf(`{"ids":[%d,%d],"rotations":{"%d":90}}`, id, other, id), string(body))
}

func TestMapEndpoint(t *testing.T) {
	e := newLibEnv(t)
	e.add(t, "R", "ohne.jpg")
	code, body := e.do("GET", "/api/images/map", "")
	require.Equal(t, 200, code)
	assert.JSONEq(t, `{"points":[],"total":1}`, string(body))

	v := &db.Image{Root: "R", RelPath: "g.jpg", Fingerprint: "g", MTime: time.Unix(1, 0),
		Info: media.Info{Format: "jpeg", Width: 40, Height: 30, HasGPS: true, Lat: -33.8568, Lon: 151.2153}}
	require.NoError(t, e.db.InsertImage(v))
	require.NoError(t, e.db.SetRotation(v.ID, 90))
	_, body = e.do("GET", "/api/images/map", "")
	assert.JSONEq(t, fmt.Sprintf(`{"points":[{"id":%d,"lat":-33.8568,"lon":151.2153,"name":"g.jpg","width":40,"height":30,"rotation":90}],"total":2}`, v.ID), string(body))
	_, body = e.do("GET", "/api/images/map?favorite=1", "")
	assert.JSONEq(t, `{"points":[],"total":0}`, string(body))
	code, _ = e.do("GET", "/api/images/map?minRating=x", "")
	assert.Equal(t, 400, code)
	_, body = e.do("GET", "/api/images/ids?located=1", "")
	assert.JSONEq(t, fmt.Sprintf(`{"ids":[%d],"rotations":{"%d":90}}`, v.ID, v.ID), string(body))
	assert.Equal(t, 401, do(e.h, "GET", "/api/images/map", "", nil).Code)
}
