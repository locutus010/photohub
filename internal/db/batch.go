package db

import (
	"encoding/json"
	"fmt"
)

// Change ist eine Änderung an vielen Bildern; nil bzw. leer = unverändert.
type Change struct {
	Rating   *int
	Favorite *bool
	Turn     int // Grad im Uhrzeigersinn, zusätzlich zur bisherigen Drehung jedes Bildes
	AddTags  []string
	DropTags []string
	// Alben (ID); 0 = keines.
	AddAlbum, DropAlbum int64
}

// ChangeImages wendet die Änderung auf alle genannten Bilder an, ganz oder gar nicht, und liefert
// die Zahl der gefundenen Bilder. Unbekannte Bilder werden übergangen; gibt es das Album AddAlbum
// nicht (mehr), ist das Ergebnis ErrNotFound.
func (d *DB) ChangeImages(ids []int64, c Change) (int, error) {
	if c.Rating != nil && (*c.Rating < 0 || *c.Rating > 5) {
		return 0, fmt.Errorf("Bewertung %d außerhalb von 0 bis 5", *c.Rating)
	}
	if !ValidRotation(c.Turn) {
		return 0, fmt.Errorf("Drehung %d ist nicht 0, 90, 180 oder 270", c.Turn)
	}
	raw, err := json.Marshal(ids)
	if err != nil {
		return 0, err
	}
	list := string(raw)
	const in = "IN (SELECT value FROM json_each(?))"
	tx, err := d.sql.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	exec := func(query string, args ...any) {
		if err == nil {
			_, err = tx.Exec(query, args...)
		}
	}
	var n int
	if err := tx.QueryRow("SELECT COUNT(*) FROM images WHERE id "+in, list).Scan(&n); err != nil {
		return 0, err
	}
	if c.AddAlbum != 0 {
		var known bool
		if err := tx.QueryRow("SELECT EXISTS (SELECT 1 FROM albums WHERE id = ?)", c.AddAlbum).Scan(&known); err != nil {
			return 0, err
		}
		if !known {
			return 0, ErrNotFound
		}
		exec(addToAlbum, c.AddAlbum, list)
	}
	if c.DropAlbum != 0 {
		exec("DELETE FROM album_images WHERE album_id = ? AND image_id "+in, c.DropAlbum, list)
	}
	if c.Rating != nil {
		exec("UPDATE images SET rating = ? WHERE id "+in, *c.Rating, list)
	}
	if c.Favorite != nil {
		exec("UPDATE images SET favorite = ? WHERE id "+in, *c.Favorite, list)
	}
	if c.Turn != 0 {
		exec("UPDATE images SET rotation = (rotation + ?) % 360 WHERE id "+in, c.Turn, list)
	}
	add, drop := normalizeTags(c.AddTags), normalizeTags(c.DropTags)
	for _, t := range add {
		exec("INSERT OR IGNORE INTO tags (name) VALUES (?)", t)
		exec(`INSERT OR IGNORE INTO image_tags (image_id, tag_id)
			SELECT i.id, t.id FROM images i JOIN tags t ON t.name = ? WHERE i.id `+in, t, list)
	}
	for _, t := range drop {
		exec("DELETE FROM image_tags WHERE tag_id = (SELECT id FROM tags WHERE name = ?) AND image_id "+in, t, list)
	}
	if err == nil && len(add)+len(drop) > 0 {
		exec("DELETE FROM tags WHERE id NOT IN (SELECT tag_id FROM image_tags)")
		if err == nil {
			err = reindexWhere(tx, in, list)
		}
	}
	if err != nil {
		return 0, err
	}
	return n, tx.Commit()
}
