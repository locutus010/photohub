package db

import (
	"database/sql"
	"errors"
	"path"
	"time"

	"github.com/locutus010/photohub/internal/media"
	"github.com/locutus010/photohub/internal/places"
)

// Image ist ein Eintrag der Bibliothek samt Nutzerdaten.
type Image struct {
	ID            int64
	Root, RelPath string // RelPath mit '/' getrennt, relativ zum Wurzelordner
	Dir, Name     string // Dir = Elternpfad von RelPath ("" im Wurzelordner)
	Size          int64
	MTime         time.Time
	Fingerprint   string
	Info          media.Info
	ExifError     string
	Missing       bool
	PreviewState  string // "pending" | "done" | "failed"
	PreviewError  string
	Rating        int
	Favorite      bool
	Rotation      int          // Drehung durch den Nutzer: 0, 90, 180 oder 270 Grad im Uhrzeigersinn
	Place         places.Place // ohne Names; leer = unbekannt
	LastViewed    *time.Time
	Tags          []string
}

const imageColumns = `id, root, rel_path, dir, name, size, mtime, fingerprint,
	format, width, height, orientation, taken_raw, taken,
	make, model, lens, f_number, exposure_time, iso, focal_length, flash,
	has_gps, lat, lon, alt,
	exif_error, missing, preview_state, preview_error,
	rating, favorite, rotation, country, country_name, region, city, last_viewed`

type rowScanner interface{ Scan(dest ...any) error }

func scanImage(r rowScanner) (Image, error) {
	var v Image
	var mtime int64
	var taken, lastViewed sql.NullInt64
	var flash sql.NullBool
	var alt sql.NullFloat64
	err := r.Scan(&v.ID, &v.Root, &v.RelPath, &v.Dir, &v.Name, &v.Size, &mtime, &v.Fingerprint,
		&v.Info.Format, &v.Info.Width, &v.Info.Height, &v.Info.Orientation, &v.Info.TakenRaw, &taken,
		&v.Info.Make, &v.Info.Model, &v.Info.Lens, &v.Info.FNumber, &v.Info.ExposureTime,
		&v.Info.ISO, &v.Info.FocalLength, &flash,
		&v.Info.HasGPS, &v.Info.Lat, &v.Info.Lon, &alt,
		&v.ExifError, &v.Missing, &v.PreviewState, &v.PreviewError,
		&v.Rating, &v.Favorite, &v.Rotation,
		&v.Place.Country, &v.Place.CountryName, &v.Place.Region, &v.Place.City, &lastViewed)
	if err != nil {
		return Image{}, err
	}
	v.MTime = time.Unix(0, mtime)
	if taken.Valid {
		v.Info.Taken = time.Unix(taken.Int64, 0).UTC()
	}
	if flash.Valid {
		b := flash.Bool
		v.Info.Flash = &b
	}
	if alt.Valid {
		v.Info.Alt, v.Info.HasAlt = alt.Float64, true
	}
	if lastViewed.Valid {
		t := time.Unix(lastViewed.Int64, 0)
		v.LastViewed = &t
	}
	return v, nil
}

// exifValues liefert die Werte der EXIF-Spalten in der Reihenfolge von insertExifCols:
// Aufnahmezeit (NULL = unbekannt), Sortierzeit (Aufnahmezeit, sonst mtime) und
// Blitz/Höhe als NULL bei "unbekannt".
func exifValues(info media.Info, mtime time.Time) (taken, takenSort any, flash, alt any) {
	takenSort = mtime.Unix()
	if !info.Taken.IsZero() {
		taken = info.Taken.Unix()
		takenSort = info.Taken.Unix()
	}
	if info.Flash != nil {
		flash = *info.Flash
	}
	if info.HasAlt {
		alt = info.Alt
	}
	return
}

// loadTags füllt v.Tags (alphabetisch, ohne Beachtung der Groß-/Kleinschreibung).
func (d *DB) loadTags(v *Image) error {
	rows, err := d.sql.Query(`SELECT t.name FROM image_tags vt JOIN tags t ON t.id = vt.tag_id
		WHERE vt.image_id = ? ORDER BY t.name`, v.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	v.Tags = nil
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		v.Tags = append(v.Tags, name)
	}
	return rows.Err()
}

func (d *DB) findOne(where string, args ...any) (Image, bool, error) {
	v, err := scanImage(d.sql.QueryRow("SELECT "+imageColumns+" FROM images WHERE "+where+" LIMIT 1", args...))
	if errors.Is(err, sql.ErrNoRows) {
		return Image{}, false, nil
	}
	if err != nil {
		return Image{}, false, err
	}
	if err := d.loadTags(&v); err != nil {
		return Image{}, false, err
	}
	return v, true, nil
}

// splitPath leitet Dir und Name aus einem '/'-getrennten Pfad ab.
func splitPath(rel string) (dir, name string) {
	dir = path.Dir(rel)
	if dir == "." {
		dir = ""
	}
	return dir, path.Base(rel)
}

// ImageByPath findet ein Bild über Wurzelordner und relativen Pfad.
func (d *DB) ImageByPath(root, rel string) (Image, bool, error) {
	return d.findOne("root = ? AND rel_path = ?", root, rel)
}

// MissingByFingerprint findet ein als fehlend markiertes Bild mit gleichem Fingerabdruck.
func (d *DB) MissingByFingerprint(fp string) (Image, bool, error) {
	if fp == "" {
		return Image{}, false, nil
	}
	return d.findOne("missing = 1 AND fingerprint = ? ORDER BY id", fp)
}

// InsertImage legt ein neues Bild an und setzt v.ID; die Vorschau beginnt als "pending",
// bei ExifError als "failed" (ohne lesbare Bilderpur gibt es nichts zu rendern).
func (d *DB) InsertImage(v *Image) error {
	v.Dir, v.Name = splitPath(v.RelPath)
	v.PreviewState = "pending"
	if v.ExifError != "" {
		v.PreviewState = "failed"
		v.PreviewError = v.ExifError
	}
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	taken, takenSort, flash, alt := exifValues(v.Info, v.MTime)
	res, err := tx.Exec(`INSERT INTO images (root, rel_path, dir, name, size, mtime, fingerprint,
		format, width, height, orientation, taken_raw, taken, taken_sort,
		make, model, lens, f_number, exposure_time, iso, focal_length, flash,
		has_gps, lat, lon, alt,
		exif_error, missing, preview_state, preview_error)
		VALUES (?,?,?,?,?,?,?, ?,?,?,?,?,?,?, ?,?,?,?,?,?,?,?, ?,?,?,?, ?,?,?,?)`,
		v.Root, v.RelPath, v.Dir, v.Name, v.Size, v.MTime.UnixNano(), v.Fingerprint,
		v.Info.Format, v.Info.Width, v.Info.Height, v.Info.Orientation, v.Info.TakenRaw, taken, takenSort,
		v.Info.Make, v.Info.Model, v.Info.Lens, v.Info.FNumber, v.Info.ExposureTime,
		v.Info.ISO, v.Info.FocalLength, flash,
		v.Info.HasGPS, v.Info.Lat, v.Info.Lon, alt,
		v.ExifError, v.Missing, v.PreviewState, v.PreviewError)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	if err := reindex(tx, id); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	v.ID = id
	return nil
}

// UpdateFile übernimmt geänderte Dateidaten und setzt die Vorschau auf "pending" zurück
// (bei exifErr auf "failed").
func (d *DB) UpdateFile(id int64, size int64, mtime time.Time, fp string, info media.Info, exifErr string) error {
	state := "pending"
	if exifErr != "" {
		state = "failed"
	}
	taken, takenSort, flash, alt := exifValues(info, mtime)
	res, err := d.sql.Exec(`UPDATE images SET size = ?, mtime = ?, fingerprint = ?,
		format = ?, width = ?, height = ?, orientation = ?, taken_raw = ?, taken = ?, taken_sort = ?,
		make = ?, model = ?, lens = ?, f_number = ?, exposure_time = ?, iso = ?, focal_length = ?, flash = ?,
		has_gps = ?, lat = ?, lon = ?, alt = ?,
		exif_error = ?, preview_state = ?, preview_error = ?, place_version = 0
		WHERE id = ?`,
		size, mtime.UnixNano(), fp,
		info.Format, info.Width, info.Height, info.Orientation, info.TakenRaw, taken, takenSort,
		info.Make, info.Model, info.Lens, info.FNumber, info.ExposureTime, info.ISO, info.FocalLength, flash,
		info.HasGPS, info.Lat, info.Lon, alt,
		exifErr, state, exifErr, id)
	return affected(res, err)
}

// MoveImage setzt einen neuen Pfad, hebt "fehlend" auf und behält alle Nutzerdaten.
func (d *DB) MoveImage(id int64, root, rel string) error {
	dir, name := splitPath(rel)
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE images SET root = ?, rel_path = ?, dir = ?, name = ?, missing = 0
		WHERE id = ?`, root, rel, dir, name, id)
	if err := affected(res, err); err != nil {
		return err
	}
	if err := reindex(tx, id); err != nil {
		return err
	}
	return tx.Commit()
}

// MarkMissingExcept markiert alle Bilder des Wurzelordners als fehlend, deren ID nicht
// in seen steht, und liefert die Zahl der neu markierten.
func (d *DB) MarkMissingExcept(root string, seen map[int64]bool) (int, error) {
	ids, err := d.MarkMissingExceptIDs(root, seen)
	return len(ids), err
}

// MarkMissingExceptIDs wie MarkMissingExcept, liefert aber die IDs der neu markierten Bilder.
func (d *DB) MarkMissingExceptIDs(root string, seen map[int64]bool) ([]int64, error) {
	tx, err := d.sql.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.Query("SELECT id FROM images WHERE root = ? AND missing = 0", root)
	if err != nil {
		return nil, err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		if !seen[id] {
			ids = append(ids, id)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, id := range ids {
		if _, err := tx.Exec("UPDATE images SET missing = 1 WHERE id = ?", id); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return ids, nil
}

// CountByRoot zählt die nicht fehlenden Bilder eines Wurzelordners.
func (d *DB) CountByRoot(root string) (int, error) {
	var n int
	err := d.sql.QueryRow("SELECT COUNT(*) FROM images WHERE root = ? AND missing = 0", root).Scan(&n)
	return n, err
}

// affected wandelt "keine Zeile betroffen" in ErrNotFound um.
func affected(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// pendingPreviewsQuery nutzt den Teilindex images_preview_pending (Migration 0002): seine
// Bedingung preview_state = 'pending' steht wörtlich in der WHERE-Klausel.
const pendingPreviewsQuery = "SELECT " + imageColumns + ` FROM images
	WHERE preview_state = 'pending' AND missing = 0 ORDER BY id LIMIT ?`

// NextPendingPreviews liefert bis zu limit nicht fehlende Bilder mit ausstehender Vorschau,
// aufsteigend nach ID, ohne die IDs in exclude (gerade in Arbeit).
func (d *DB) NextPendingPreviews(limit int, exclude map[int64]bool) ([]Image, error) {
	if limit <= 0 {
		return nil, nil
	}
	// Die Ausschlussliste ist klein (höchstens Zahl der Worker); Überschuss wird mitgeholt.
	rows, err := d.sql.Query(pendingPreviewsQuery, limit+len(exclude))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Image
	for rows.Next() {
		v, err := scanImage(rows)
		if err != nil {
			return nil, err
		}
		if !exclude[v.ID] && len(out) < limit {
			out = append(out, v)
		}
	}
	return out, rows.Err()
}

// SetPreviewState setzt Zustand ("pending" | "done" | "failed") und Fehlertext der Vorschau.
func (d *DB) SetPreviewState(id int64, state, errMsg string) error {
	res, err := d.sql.Exec("UPDATE images SET preview_state = ?, preview_error = ? WHERE id = ?", state, errMsg, id)
	return affected(res, err)
}

// PreviewCounts zählt die nicht fehlenden Bilder je Vorschau-Zustand.
func (d *DB) PreviewCounts() (pending, done, failed int, err error) {
	rows, err := d.sql.Query(`SELECT preview_state, COUNT(*) FROM images WHERE missing = 0 GROUP BY preview_state`)
	if err != nil {
		return 0, 0, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var state string
		var n int
		if err := rows.Scan(&state, &n); err != nil {
			return 0, 0, 0, err
		}
		switch state {
		case "pending":
			pending = n
		case "done":
			done = n
		case "failed":
			failed = n
		}
	}
	return pending, done, failed, rows.Err()
}

// FinishPreview setzt das Ergebnis einer Vorschau nur, wenn das Bild noch "pending" ist und
// Fingerabdruck und Änderungszeit denen des beanspruchten v entsprechen. false heißt: ein Scan
// hat die Datei inzwischen verändert (oder das Bild entfernt), das Ergebnis ist überholt.
func (d *DB) FinishPreview(v Image, state, errMsg string) (bool, error) {
	res, err := d.sql.Exec(`UPDATE images SET preview_state = ?, preview_error = ?
		WHERE id = ? AND preview_state = 'pending' AND fingerprint = ? AND mtime = ?`,
		state, errMsg, v.ID, v.Fingerprint, v.MTime.UnixNano())
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
