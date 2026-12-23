package db

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAlbums(t *testing.T) {
	d := openTest(t)
	a, b, c := addImage(t, d, "Fotos", "a.jpg").ID, addImage(t, d, "Handy", "b.jpg").ID, addImage(t, d, "Handy", "c.jpg").ID
	japan, err := d.CreateAlbum("Japan 2024", []int64{a, b, a, 9999})
	require.NoError(t, err)
	assert.Equal(t, 2, japan.Count)
	leer, err := d.CreateAlbum("Berge", nil)
	require.NoError(t, err)
	idsOf := func(id int64) []int64 {
		ids, _, err := d.ListIDs(Query{Album: id})
		require.NoError(t, err)
		return ids
	}
	assert.Equal(t, []int64{a, b}, idsOf(japan.ID))
	assert.Empty(t, idsOf(leer.ID))
	assert.Empty(t, idsOf(777), "ein unbekanntes Album ist leer, nicht alles")

	_, err = d.CreateAlbum("JAPAN 2024", []int64{c})
	assert.ErrorIs(t, err, ErrNameTaken)
	assert.ErrorIs(t, d.RenameAlbum(leer.ID, "japan 2024"), ErrNameTaken)
	require.NoError(t, d.RenameAlbum(japan.ID, "japan 2024"), "eigene Schreibweise darf sich ändern")
	assert.ErrorIs(t, d.RenameAlbum(777, "x"), ErrNotFound)

	// Sammeländerung: in ein Album hinein, aus dem anderen heraus.
	n, err := d.ChangeImages([]int64{b, c}, Change{AddAlbum: leer.ID, DropAlbum: japan.ID})
	require.NoError(t, err)
	assert.Equal(t, 2, n)
	_, err = d.ChangeImages([]int64{b}, Change{AddAlbum: leer.ID}) // schon darin
	require.NoError(t, err)
	assert.Equal(t, []int64{a}, idsOf(japan.ID))
	assert.Equal(t, []int64{b, c}, idsOf(leer.ID))
	_, err = d.ChangeImages([]int64{a}, Change{AddAlbum: 777, Favorite: ptr(true)})
	assert.ErrorIs(t, err, ErrNotFound)
	v, _ := d.GetImage(a)
	assert.False(t, v.Favorite, "ohne Album ändert sich gar nichts")

	// Fehlende Bilder zählen nicht, kommen aber mit der Datei zurück, auch am neuen Ort.
	_, err = d.MarkMissingExcept("Handy", map[int64]bool{b: true})
	require.NoError(t, err)
	list, err := d.ListAlbums()
	require.NoError(t, err)
	assert.Equal(t, []Album{{leer.ID, "Berge", 1}, {japan.ID, "japan 2024", 1}}, list)
	require.NoError(t, d.MoveImage(c, "Fotos", "neu/c.jpg"))
	assert.Equal(t, []int64{b, c}, idsOf(leer.ID))

	require.NoError(t, d.DeleteAlbum(leer.ID))
	assert.ErrorIs(t, d.DeleteAlbum(leer.ID), ErrNotFound)
	_, err = d.GetImage(b)
	require.NoError(t, err, "die Bilder bleiben")
	neu, err := d.CreateAlbum("Neu", nil)
	require.NoError(t, err)
	assert.Greater(t, neu.ID, leer.ID, "Nummern werden nicht wiederverwendet")
	assert.Zero(t, neu.Count)
}
