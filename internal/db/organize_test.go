package db

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/locutus010/photohub/internal/places"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ptr[T any](v T) *T { return &v }

func addTaken(t *testing.T, d *DB, rel, taken string) int64 {
	t.Helper()
	v := newImage("R", rel, "fp-"+rel)
	v.Info.Taken = time.Time{}
	if taken != "" {
		at, err := time.Parse("2006-01-02 15:04:05", taken)
		require.NoError(t, err)
		v.Info.Taken = at
	}
	require.NoError(t, d.InsertImage(v))
	return v.ID
}

func TestTimelineGroupsByMonthAndKeepsUndatedLast(t *testing.T) {
	d := openTest(t)
	undated := addTaken(t, d, "ohne.jpg", "")
	july := addTaken(t, d, "juli.jpg", "2019-07-31 23:59:59")
	august := addTaken(t, d, "august.jpg", "2019-08-01 00:00:00")
	old := addTaken(t, d, "alt.jpg", "1965-03-02 10:00:00")
	require.NoError(t, d.SetRotation(july, 90))

	for _, c := range []struct {
		desc bool
		want []int64
	}{{true, []int64{august, july, old, undated}}, {false, []int64{old, july, august, undated}}} {
		q := Query{Sort: "timeline", Desc: c.desc}
		entries, err := d.ListTimeline(q)
		require.NoError(t, err)
		month := map[int64]string{}
		var got []int64
		for _, e := range entries {
			got = append(got, e.ID)
			month[e.ID] = e.Month
			if e.ID == july {
				assert.Equal(t, 90, e.Rotation)
			}
		}
		assert.Equal(t, c.want, got)
		assert.Equal(t, map[int64]string{august: "2019-08", july: "2019-07", old: "1965-03", undated: ""}, month)
		ids, _, err := d.ListIDs(q) // Blättern und Diashow laufen in derselben Reihenfolge
		require.NoError(t, err)
		assert.Equal(t, c.want, ids)
	}
}

func TestChangeImages(t *testing.T) {
	d := openTest(t)
	a, b, other := addImage(t, d, "R", "a.jpg").ID, addImage(t, d, "R", "b.jpg").ID, addImage(t, d, "R", "c.jpg").ID
	require.NoError(t, d.SetRotation(b, 270))
	require.NoError(t, d.SetTags(a, []string{"Alt", "Meer"}))

	n, err := d.ChangeImages([]int64{a, b, 9999}, Change{Rating: ptr(4), Favorite: ptr(true), Turn: 90,
		AddTags: []string{" Urlaub ", "meer"}, DropTags: []string{"alt"}})
	require.NoError(t, err)
	assert.Equal(t, 2, n)
	va, _ := d.GetImage(a)
	vb, _ := d.GetImage(b)
	assert.Equal(t, []any{4, true, 90, []string{"Meer", "Urlaub"}}, []any{va.Rating, va.Favorite, va.Rotation, va.Tags})
	assert.Equal(t, []any{4, true, 0, []string{"Meer", "Urlaub"}}, []any{vb.Rating, vb.Favorite, vb.Rotation, vb.Tags})
	vo, _ := d.GetImage(other)
	assert.Equal(t, []any{0, false, 0}, []any{vo.Rating, vo.Favorite, vo.Rotation})
	assert.Empty(t, vo.Tags)

	tags, err := d.ListTags()
	require.NoError(t, err)
	assert.Equal(t, []TagCount{{"Meer", 2}, {"Urlaub", 2}}, tags, "ungenutzte Tags verschwinden")
	_, total, _ := d.ListImages(Query{Text: "urlaub"})
	assert.Equal(t, 2, total, "der Suchindex kennt die neuen Tags")

	_, err = d.ChangeImages([]int64{a}, Change{Favorite: ptr(false), Rating: ptr(6)})
	require.Error(t, err)
	va, _ = d.GetImage(a)
	assert.True(t, va.Favorite, "bei einem Fehler ändert sich nichts")
	n, err = d.ChangeImages(nil, Change{Rating: ptr(1)})
	require.NoError(t, err)
	assert.Zero(t, n)
}

func TestPlaces(t *testing.T) {
	d := openTest(t)
	add := func(rel string, lat float64) int64 {
		v := newImage("R", rel, "fp-"+rel)
		v.Info.HasGPS, v.Info.Lat, v.Info.Lon = lat != 0, lat, 1
		require.NoError(t, d.InsertImage(v))
		return v.ID
	}
	kyoto, sea, none := add("kyoto.jpg", 35), add("see.jpg", 10), add("ohne.jpg", 0)
	country := add("land.jpg", 36)
	find := func(lat, _ float64) places.Place {
		switch lat {
		case 35:
			return places.Place{Country: "JP", CountryName: "Japan", Region: "Kyoto", City: "Kyoto", Names: "Kyoto · Kioto · Japan"}
		case 36:
			return places.Place{Country: "JP", CountryName: "Japan", Names: "Japan"}
		}
		return places.Place{}
	}
	total := 0
	for {
		n, err := d.UpdatePlaces(1, 3, find)
		require.NoError(t, err)
		if n == 0 {
			break
		}
		total += n
	}
	assert.Equal(t, 4, total)

	list, err := d.ListPlaces()
	require.NoError(t, err)
	assert.Equal(t, []PlaceCount{
		{Key: "JP//", Country: "JP", CountryName: "Japan", Count: 1},
		{Key: "JP/Kyoto/Kyoto", Country: "JP", CountryName: "Japan", Region: "Kyoto", City: "Kyoto", Count: 1},
	}, list)
	idsOf := func(q Query) []int64 { ids, _, err := d.ListIDs(q); require.NoError(t, err); return ids }
	assert.ElementsMatch(t, []int64{kyoto, country}, idsOf(Query{Place: "JP"}))
	assert.Equal(t, []int64{kyoto}, idsOf(Query{Place: "JP/Kyoto/Kyoto"}))
	assert.Equal(t, []int64{country}, idsOf(Query{Place: "JP//"}))
	assert.Empty(t, idsOf(Query{Place: "//"}), "Bilder ohne Ort sind kein Ort")
	assert.Equal(t, []int64{kyoto}, idsOf(Query{Text: "kioto"}))
	assert.NotContains(t, idsOf(Query{Text: "japan"}), sea)
	assert.NotContains(t, idsOf(Query{Text: "japan"}), none)

	// Tags ändern den Ort im Suchindex nicht; eine Datei ohne GPS verliert ihn beim nächsten Lauf.
	require.NoError(t, d.SetTags(kyoto, []string{"Tempel"}))
	assert.Equal(t, []int64{kyoto}, idsOf(Query{Text: "kioto tempel"}))
	v, _ := d.GetImage(kyoto)
	info := v.Info
	info.HasGPS = false
	require.NoError(t, d.UpdateFile(kyoto, 1, time.Now(), "neu", info, ""))
	_, err = d.UpdatePlaces(1, 10, find)
	require.NoError(t, err)
	v, _ = d.GetImage(kyoto)
	assert.Empty(t, v.Place.Country)
	assert.Empty(t, idsOf(Query{Text: "kioto"}))
}

// Der Stand von Release 0.2.0 (Schema 3) behält beim Umbau des Suchindex Namen und Tags.
func TestMigrationFromRotationKeepsSearch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alt.db")
	raw, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	for _, f := range []string{"0001_init.sql", "0002_preview_pending_index.sql", "0003_rotation.sql"} {
		body, err := migrationFS.ReadFile("migrations/" + f)
		require.NoError(t, err)
		_, err = raw.Exec(string(body))
		require.NoError(t, err)
	}
	_, err = raw.Exec(`PRAGMA user_version = 3;
		INSERT INTO images (id, root, rel_path, dir, name, rating, rotation) VALUES (7, 'Fotos', 'See/boot.jpg', 'See', 'boot.jpg', 5, 90);
		INSERT INTO tags (id, name) VALUES (1, 'Segeln'); INSERT INTO image_tags VALUES (7, 1);
		INSERT INTO image_fts (rowid, name, path, tags) VALUES (7, 'boot.jpg', 'Fotos/See/boot.jpg', 'Segeln');`)
	require.NoError(t, err)
	require.NoError(t, raw.Close())

	d, err := Open(path)
	require.NoError(t, err)
	defer d.Close()
	vs, total, err := d.ListImages(Query{Text: "boot segeln"})
	require.NoError(t, err)
	require.Equal(t, 1, total)
	assert.Equal(t, []any{int64(7), 5, 90}, []any{vs[0].ID, vs[0].Rating, vs[0].Rotation})
	n, err := d.UpdatePlaces(places.Version, 10, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n, "vorhandene Bilder warten auf ihren Ort")
}
