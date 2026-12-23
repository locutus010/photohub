package db

import (
	"database/sql"
	"encoding/json"
	"errors"
)

// ErrNameTaken meldet, dass es ein Album dieses Namens schon gibt.
var ErrNameTaken = errors.New("Name schon vergeben")

// Album ist eine Sammlung von Bildern mit der Zahl der (nicht fehlenden) Bilder.
type Album struct {
	ID    int64
	Name  string
	Count int
}

const albumQuery = `SELECT a.id, a.name, COUNT(i.id) FROM albums a
	LEFT JOIN album_images ai ON ai.album_id = a.id
	LEFT JOIN images i ON i.id = ai.image_id AND i.missing = 0 `

// ListAlbums liefert alle Alben, auch leere.
func (d *DB) ListAlbums() ([]Album, error) {
	rows, err := d.sql.Query(albumQuery + "GROUP BY a.id ORDER BY a.name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Album{}
	for rows.Next() {
		var a Album
		if err := rows.Scan(&a.ID, &a.Name, &a.Count); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// GetAlbum liefert ein Album oder ErrNotFound.
func (d *DB) GetAlbum(id int64) (Album, error) {
	var a Album
	err := d.sql.QueryRow(albumQuery+"WHERE a.id = ? GROUP BY a.id", id).Scan(&a.ID, &a.Name, &a.Count)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrNotFound
	}
	return a, err
}

// CreateAlbum legt ein Album mit den genannten Bildern an; unbekannte IDs werden übergangen.
func (d *DB) CreateAlbum(name string, ids []int64) (Album, error) {
	raw, err := json.Marshal(ids)
	if err != nil {
		return Album{}, err
	}
	tx, err := d.sql.Begin()
	if err != nil {
		return Album{}, err
	}
	defer tx.Rollback()
	if err := albumNameFree(tx, name, 0); err != nil {
		return Album{}, err
	}
	res, err := tx.Exec("INSERT INTO albums (name) VALUES (?)", name)
	if err != nil {
		return Album{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Album{}, err
	}
	if _, err := tx.Exec(addToAlbum, id, string(raw)); err != nil {
		return Album{}, err
	}
	if err := tx.Commit(); err != nil {
		return Album{}, err
	}
	return d.GetAlbum(id)
}

// addToAlbum erwartet die Album-ID und die Bild-IDs als JSON-Liste.
const addToAlbum = `INSERT OR IGNORE INTO album_images (album_id, image_id)
	SELECT ?, id FROM images WHERE id IN (SELECT value FROM json_each(?))`

// albumNameFree prüft, ob außer dem Album self keines so heißt.
func albumNameFree(tx *sql.Tx, name string, self int64) error {
	var taken bool
	if err := tx.QueryRow("SELECT EXISTS (SELECT 1 FROM albums WHERE name = ? AND id <> ?)", name, self).Scan(&taken); err != nil {
		return err
	}
	if taken {
		return ErrNameTaken
	}
	return nil
}

// RenameAlbum ändert den Namen.
func (d *DB) RenameAlbum(id int64, name string) error {
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := albumNameFree(tx, name, id); err != nil {
		return err
	}
	res, err := tx.Exec("UPDATE albums SET name = ? WHERE id = ?", name, id)
	if err := affected(res, err); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteAlbum löscht das Album; die Bilder bleiben.
func (d *DB) DeleteAlbum(id int64) error {
	res, err := d.sql.Exec("DELETE FROM albums WHERE id = ?", id)
	return affected(res, err)
}
