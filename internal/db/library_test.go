package db

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func addImage(t *testing.T, d *DB, root, rel string) *Image {
	t.Helper()
	v := newImage(root, rel, "fp-"+root+"/"+rel)
	require.NoError(t, d.InsertImage(v))
	return v
}

func sizeOf(v *Image) Size { return Size{v.Info.Width, v.Info.Height, v.Rotation} }

func names(vs []Image) []string {
	var out []string
	for _, v := range vs {
		out = append(out, v.RelPath)
	}
	return out
}

func TestListByFolderNonRecursive(t *testing.T) {
	d := openTest(t)
	addImage(t, d, "Filme", "a.jpg")
	addImage(t, d, "Filme", "Urlaub/b.jpg")
	addImage(t, d, "Serien", "c.jpg")

	got, total, err := d.ListImages(Query{Root: "Filme", Dir: ""})
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Equal(t, []string{"a.jpg"}, names(got))

	got, _, err = d.ListImages(Query{Root: "Filme", Dir: "Urlaub"})
	require.NoError(t, err)
	require.Equal(t, []string{"Urlaub/b.jpg"}, names(got))

	got, total, err = d.ListImages(Query{})
	require.NoError(t, err)
	require.Equal(t, 3, total)
	require.Len(t, got, 3)
}

func TestSearchAcrossFolders(t *testing.T) {
	d := openTest(t)
	addImage(t, d, "Filme", "Urlaub/strand 2024.jpg")
	addImage(t, d, "Filme", "Urlaub/berg.jpg")
	tagged := addImage(t, d, "Serien", "x.jpg")
	require.NoError(t, d.SetTags(tagged.ID, []string{"Sommerferien"}))

	got, total, err := d.ListImages(Query{Text: "urlaub strand"})
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Equal(t, []string{"Urlaub/strand 2024.jpg"}, names(got))

	got, _, err = d.ListImages(Query{Text: "sommerferien"})
	require.NoError(t, err)
	require.Equal(t, []string{"x.jpg"}, names(got))

	// Änderung der Tags wirkt sofort auf die Suche.
	require.NoError(t, d.SetTags(tagged.ID, nil))
	_, total, err = d.ListImages(Query{Text: "sommerferien"})
	require.NoError(t, err)
	require.Equal(t, 0, total)
}

func TestSearchShortAndSpecial(t *testing.T) {
	d := openTest(t)
	addImage(t, d, "Filme", "ab.jpg")
	addImage(t, d, "Filme", "xyz.jpg")
	addImage(t, d, "Filme", "100% echt.jpg")
	addImage(t, d, "Filme", "a_b.jpg")
	addImage(t, d, "Filme", `a"b.jpg`)

	got, _, err := d.ListImages(Query{Text: "ab"})
	require.NoError(t, err)
	require.Equal(t, []string{"ab.jpg"}, names(got))

	got, _, err = d.ListImages(Query{Text: "100%"})
	require.NoError(t, err)
	require.Equal(t, []string{"100% echt.jpg"}, names(got))

	got, _, err = d.ListImages(Query{Text: `a"b`})
	require.NoError(t, err)
	require.Equal(t, []string{`a"b.jpg`}, names(got))

	// "_" ist kein Platzhalter: "a_" trifft nur a_b, nicht ab.
	got, _, err = d.ListImages(Query{Text: "a_"})
	require.NoError(t, err)
	require.Equal(t, []string{"a_b.jpg"}, names(got))

	got, _, err = d.ListImages(Query{Text: "%"})
	require.NoError(t, err)
	require.Equal(t, []string{"100% echt.jpg"}, names(got))
}

func TestFilters(t *testing.T) {
	d := openTest(t)
	a := addImage(t, d, "R", "a.jpg")
	b := addImage(t, d, "R", "b.jpg")
	c := addImage(t, d, "R", "c.jpg")
	require.NoError(t, d.SetRating(a.ID, 5))
	require.NoError(t, d.SetRating(b.ID, 4))
	require.NoError(t, d.SetRating(c.ID, 2))
	require.NoError(t, d.SetFavorite(b.ID, true))
	require.NoError(t, d.SetFavorite(c.ID, true))
	require.NoError(t, d.SetTags(a.ID, []string{"x"}))
	require.NoError(t, d.SetTags(b.ID, []string{"x"}))
	require.NoError(t, d.MarkViewed(b.ID, time.Unix(1900000000, 0)))

	list := func(q Query) []string {
		got, total, err := d.ListImages(q)
		require.NoError(t, err)
		require.Equal(t, len(got), total)
		return names(got)
	}
	require.Equal(t, []string{"a.jpg", "b.jpg"}, list(Query{MinRating: 4}))
	require.Equal(t, []string{"b.jpg", "c.jpg"}, list(Query{Favorite: true}))
	require.Equal(t, []string{"a.jpg", "b.jpg"}, list(Query{Tag: "X"}))
	require.Equal(t, []string{"b.jpg"}, list(Query{Recent: true}))
	require.Equal(t, []string{"b.jpg"}, list(Query{MinRating: 4, Favorite: true, Tag: "x", Recent: true}))
	require.Empty(t, list(Query{MinRating: 5, Favorite: true}))
}

func TestSortOrders(t *testing.T) {
	d := openTest(t)
	type spec struct {
		rel    string
		mtime  int64
		taken  int64
		rating int
		viewed int64
	}
	specs := []spec{
		{"b.jpg", 200, 20, 3, 0},
		{"a.jpg", 300, 10, 3, 5000},
		{"c.jpg", 100, 30, 1, 9000},
		{"D.jpg", 200, 20, 5, 7000},
	}
	for _, s := range specs {
		v := addImage(t, d, "R", s.rel)
		var lv any
		if s.viewed > 0 {
			lv = s.viewed
		}
		_, err := d.sql.Exec("UPDATE images SET mtime=?, taken_sort=?, rating=?, last_viewed=? WHERE id=?",
			s.mtime, s.taken, s.rating, lv, v.ID)
		require.NoError(t, err)
	}
	cases := []struct {
		sort      string
		asc, desc []string
	}{
		{"name", []string{"a.jpg", "b.jpg", "c.jpg", "D.jpg"}, []string{"D.jpg", "c.jpg", "b.jpg", "a.jpg"}},
		{"date", []string{"c.jpg", "b.jpg", "D.jpg", "a.jpg"}, []string{"a.jpg", "b.jpg", "D.jpg", "c.jpg"}},
		{"taken", []string{"a.jpg", "b.jpg", "D.jpg", "c.jpg"}, []string{"c.jpg", "b.jpg", "D.jpg", "a.jpg"}},
		{"rating", []string{"c.jpg", "a.jpg", "b.jpg", "D.jpg"}, []string{"D.jpg", "a.jpg", "b.jpg", "c.jpg"}},
		{"viewed", []string{"b.jpg", "a.jpg", "D.jpg", "c.jpg"}, []string{"c.jpg", "D.jpg", "a.jpg", "b.jpg"}},
		{"unbekannt", []string{"a.jpg", "b.jpg", "c.jpg", "D.jpg"}, []string{"D.jpg", "c.jpg", "b.jpg", "a.jpg"}},
	}
	// Gleichstand wird immer nach Name aufsteigend aufgelöst; NULL (nie angesehen) zählt als kleinster Wert.
	for _, c := range cases {
		for _, desc := range []bool{false, true} {
			got, _, err := d.ListImages(Query{Sort: c.sort, Desc: desc})
			require.NoError(t, err)
			want := c.asc
			if desc {
				want = c.desc
			}
			require.Equal(t, want, names(got), fmt.Sprintf("%s desc=%v", c.sort, desc))
		}
	}
}

func TestSortTakenFallsBackToMTime(t *testing.T) {
	d := openTest(t)
	mk := func(rel string, taken time.Time, mtime time.Time) {
		v := newImage("R", rel, "fp-"+rel)
		v.Info.Taken, v.Info.TakenRaw = taken, ""
		v.MTime = mtime
		require.NoError(t, d.InsertImage(v))
	}
	mk("A.jpg", time.Date(2020, 6, 1, 12, 0, 0, 0, time.UTC), time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
	mk("B.jpg", time.Time{}, time.Date(2022, 6, 1, 12, 0, 0, 0, time.UTC))
	mk("C.jpg", time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC), time.Date(2019, 1, 1, 0, 0, 0, 0, time.UTC))

	got, _, err := d.ListImages(Query{Sort: "taken"})
	require.NoError(t, err)
	require.Equal(t, []string{"A.jpg", "B.jpg", "C.jpg"}, names(got))
	got, _, err = d.ListImages(Query{Sort: "taken", Desc: true})
	require.NoError(t, err)
	require.Equal(t, []string{"C.jpg", "B.jpg", "A.jpg"}, names(got))
}

func TestMarkViewedAndRecent(t *testing.T) {
	d := openTest(t)
	a := addImage(t, d, "R", "a.jpg")
	b := addImage(t, d, "R", "b.jpg")
	c := addImage(t, d, "R", "c.jpg")
	addImage(t, d, "R", "nie.jpg")
	require.NoError(t, d.MarkViewed(b.ID, time.Unix(1900000000, 0)))
	require.NoError(t, d.MarkViewed(a.ID, time.Unix(1900000100, 0)))
	require.NoError(t, d.MarkViewed(c.ID, time.Unix(1900000200, 0)))

	got, err := d.GetImage(a.ID)
	require.NoError(t, err)
	require.NotNil(t, got.LastViewed)
	require.True(t, got.LastViewed.Equal(time.Unix(1900000100, 0)))

	list, total, err := d.ListImages(Query{Recent: true, Sort: "viewed", Desc: true})
	require.NoError(t, err)
	require.Equal(t, 3, total)
	require.Equal(t, []string{"c.jpg", "a.jpg", "b.jpg"}, names(list))

	// Absteigend nach "viewed" stehen nie angesehene Bilder zuletzt.
	list, _, err = d.ListImages(Query{Sort: "viewed", Desc: true})
	require.NoError(t, err)
	require.Equal(t, []string{"c.jpg", "a.jpg", "b.jpg", "nie.jpg"}, names(list))

	require.ErrorIs(t, d.MarkViewed(9999, time.Now()), ErrNotFound)
}

func TestListIDsMatchesListOrder(t *testing.T) {
	d := openTest(t)
	for i, rel := range []string{"b.jpg", "A.jpg", "c.jpg", "d.jpg", "e.jpg"} {
		v := addImage(t, d, "R", rel)
		require.NoError(t, d.SetRating(v.ID, i%3))
	}
	for _, q := range []Query{
		{}, {Sort: "rating", Desc: true}, {Sort: "taken"}, {Sort: "date", Desc: true},
		{MinRating: 1, Sort: "rating"}, {Text: ".jpg", Sort: "name", Desc: true},
	} {
		list, _, err := d.ListImages(q)
		require.NoError(t, err)
		want := make([]int64, 0, len(list))
		for _, v := range list {
			want = append(want, v.ID)
		}
		qp := q
		qp.Offset, qp.Limit = 1, 2 // ListIDs ignoriert Offset und Limit
		ids, _, err := d.ListIDs(qp)
		require.NoError(t, err)
		require.Equal(t, want, ids, fmt.Sprintf("%+v", q))
	}
}

func TestSetTagsNormalizes(t *testing.T) {
	d := openTest(t)
	v := addImage(t, d, "R", "a.jpg")
	require.NoError(t, d.SetTags(v.ID, []string{"alt"}))
	require.NoError(t, d.SetTags(v.ID, []string{" Urlaub", "urlaub", "", "Strand"}))
	got, err := d.GetImage(v.ID)
	require.NoError(t, err)
	require.Equal(t, []string{"Strand", "Urlaub"}, got.Tags)

	tags, err := d.ListTags()
	require.NoError(t, err)
	require.Equal(t, []TagCount{{"Strand", 1}, {"Urlaub", 1}}, tags, "ungenutzter Tag 'alt' ist gelöscht")

	require.ErrorIs(t, d.SetTags(9999, []string{"x"}), ErrNotFound)
}

func TestRatingAndFavorite(t *testing.T) {
	d := openTest(t)
	v := addImage(t, d, "R", "a.jpg")
	require.NoError(t, d.SetRating(v.ID, 3))
	require.NoError(t, d.SetFavorite(v.ID, true))
	got, _ := d.GetImage(v.ID)
	require.Equal(t, 3, got.Rating)
	require.True(t, got.Favorite)
	require.Error(t, d.SetRating(v.ID, 6))
	require.Error(t, d.SetRating(v.ID, -1))
	require.ErrorIs(t, d.SetRating(9999, 1), ErrNotFound)
	require.ErrorIs(t, d.SetFavorite(9999, true), ErrNotFound)
	_, err := d.GetImage(9999)
	require.ErrorIs(t, err, ErrNotFound)
}

func TestMissingHidden(t *testing.T) {
	d := openTest(t)
	a := addImage(t, d, "R", "a.jpg")
	addImage(t, d, "R", "b.jpg")
	_, err := d.MarkMissingExcept("R", map[int64]bool{a.ID: true})
	require.NoError(t, err)

	got, total, err := d.ListImages(Query{})
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Equal(t, []string{"a.jpg"}, names(got))
	got, _, _ = d.ListImages(Query{Text: "b.jpg"})
	require.Empty(t, got)

	fc, err := d.FolderCounts()
	require.NoError(t, err)
	require.Equal(t, []FolderCount{{"R", "", 1}}, fc)
}

func TestPaging(t *testing.T) {
	d := openTest(t)
	for i := 0; i < 5; i++ {
		addImage(t, d, "R", fmt.Sprintf("v%d.jpg", i))
	}
	got, total, err := d.ListImages(Query{Offset: 3, Limit: 10})
	require.NoError(t, err)
	require.Equal(t, 5, total)
	require.Equal(t, []string{"v3.jpg", "v4.jpg"}, names(got))
}

func TestSearchOperatorCharacters(t *testing.T) {
	d := openTest(t)
	addImage(t, d, "R", "a*b und -x- AND (ab).jpg")
	for _, q := range []string{"a*b", "-x-", "AND", "(ab)", "NEAR", "OR", "^abc", "a:b"} {
		_, _, err := d.ListImages(Query{Text: q})
		require.NoError(t, err, q)
	}
	got, _, err := d.ListImages(Query{Text: "a*b -x- AND"})
	require.NoError(t, err)
	require.Len(t, got, 1)
}

func TestRotation(t *testing.T) {
	d := openTest(t)
	a := addImage(t, d, "R", "a.jpg")
	b := addImage(t, d, "R", "b.jpg")
	got, err := d.GetImage(a.ID)
	require.NoError(t, err)
	require.Equal(t, 0, got.Rotation)

	for _, deg := range []int{90, 180, 270, 0, 90} {
		require.NoError(t, d.SetRotation(a.ID, deg))
		got, err = d.GetImage(a.ID)
		require.NoError(t, err)
		require.Equal(t, deg, got.Rotation)
	}
	for _, deg := range []int{45, -90, 360} {
		require.Error(t, d.SetRotation(a.ID, deg))
	}
	require.ErrorIs(t, d.SetRotation(9999, 90), ErrNotFound)

	ids, rotations, err := d.ListIDs(Query{})
	require.NoError(t, err)
	require.Equal(t, []int64{a.ID, b.ID}, ids)
	require.Equal(t, map[int64]int{a.ID: 90}, rotations, "nur gedrehte Bilder")
}

func TestRotationSurvivesMoveAndFileChange(t *testing.T) {
	d := openTest(t)
	v := addImage(t, d, "R", "a.jpg")
	require.NoError(t, d.SetRotation(v.ID, 270))
	require.NoError(t, d.MoveImage(v.ID, "R", "neu/b.jpg"))
	require.NoError(t, d.UpdateFile(v.ID, 5, time.Unix(9, 0), "fp-neu", v.Info, ""))
	got, err := d.GetImage(v.ID)
	require.NoError(t, err)
	require.Equal(t, 270, got.Rotation)
}

func addLocated(t *testing.T, d *DB, rel string, lat, lon float64) *Image {
	t.Helper()
	v := newImage("R", rel, "fp-"+rel)
	v.Info.HasGPS, v.Info.Lat, v.Info.Lon = true, lat, lon
	require.NoError(t, d.InsertImage(v))
	return v
}

func TestListPoints(t *testing.T) {
	d := openTest(t)
	without := newImage("R", "0-ohne.jpg", "fp-ohne")
	without.Info.HasGPS, without.Info.Lat, without.Info.Lon = false, 0, 0
	require.NoError(t, d.InsertImage(without))
	b := addLocated(t, d, "b.jpg", -33.85, 151.21)
	a := addLocated(t, d, "a.jpg", 48.1, 11.5)
	gone := addLocated(t, d, "weg.jpg", 1, 2)
	_, err := d.sql.Exec("UPDATE images SET missing = 1 WHERE id = ?", gone.ID)
	require.NoError(t, err)
	require.NoError(t, d.SetFavorite(b.ID, true))
	require.NoError(t, d.SetFavorite(without.ID, true))

	points, total, err := d.ListPoints(Query{})
	require.NoError(t, err)
	require.Equal(t, 3, total, "zählt auch Bilder ohne Ort")
	require.Equal(t, []Point{{a.ID, 48.1, 11.5, "a.jpg", sizeOf(a)}, {b.ID, -33.85, 151.21, "b.jpg", sizeOf(b)}}, points)

	points, total, err = d.ListPoints(Query{Favorite: true, Limit: 1, Offset: 1})
	require.NoError(t, err)
	require.Equal(t, 2, total)
	require.Equal(t, []Point{{b.ID, -33.85, 151.21, "b.jpg", sizeOf(b)}}, points)

	// Blättern und Diashow auf der Karte: dieselben Bilder in derselben Reihenfolge.
	ids, _, err := d.ListIDs(Query{Located: true})
	require.NoError(t, err)
	require.Equal(t, []int64{a.ID, b.ID}, ids)
}
