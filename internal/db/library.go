package db

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// Query beschreibt eine Bibliotheksabfrage.
type Query struct {
	Root, Dir        string // beide leer = alle Ordner; Dir "" mit Root gesetzt = Wurzelebene. Nicht rekursiv.
	Text, Tag        string
	Place            string // Länderkürzel oder Schlüssel aus ListPlaces
	Album            int64  // 0 = keine Einschränkung
	MinRating        int
	Favorite, Recent bool
	Located          bool   // nur Bilder mit Aufnahmeort
	Sort             string // "name" | "taken" | "date" | "rating" | "viewed" | "timeline"
	Desc             bool
	Offset, Limit    int // Limit <= 0 = ohne Begrenzung
}

// placeKey ist der Schlüssel eines Ortes: "JP/Kyoto/Kyoto". Die Ortsliste enthält keine Schrägstriche.
const placeKey = "country || '/' || region || '/' || city"

var sortColumns = map[string]string{
	"name":   "name COLLATE NOCASE",
	"taken":  "taken_sort",
	"date":   "mtime",
	"rating": "rating",
	"viewed": "last_viewed",
}

// likeEscaper maskiert die LIKE-Sonderzeichen (Escape-Zeichen ist '\').
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// where baut die Filterbedingung der Abfrage. Fehlende Bilder fehlen immer.
func (q Query) where() (string, []any) {
	where := []string{"missing = 0"}
	var args []any
	if q.Root != "" || q.Dir != "" {
		where = append(where, "root = ? AND dir = ?")
		args = append(args, q.Root, q.Dir)
	}
	for _, w := range strings.Fields(q.Text) {
		if utf8.RuneCountInString(w) >= 3 {
			where = append(where, "id IN (SELECT rowid FROM image_fts WHERE image_fts MATCH ?)")
			args = append(args, `"`+strings.ReplaceAll(w, `"`, `""`)+`"`)
		} else {
			where = append(where, `name LIKE ? ESCAPE '\'`)
			args = append(args, "%"+likeEscaper.Replace(w)+"%")
		}
	}
	if q.Tag != "" {
		where = append(where, `EXISTS (SELECT 1 FROM image_tags it JOIN tags t ON t.id = it.tag_id
			WHERE it.image_id = images.id AND t.name = ?)`)
		args = append(args, q.Tag)
	}
	if q.Place != "" {
		where = append(where, "country <> '' AND (country = ? OR "+placeKey+" = ?)")
		args = append(args, q.Place, q.Place)
	}
	if q.Album != 0 {
		where = append(where, "id IN (SELECT image_id FROM album_images WHERE album_id = ?)")
		args = append(args, q.Album)
	}
	if q.MinRating > 0 {
		where = append(where, "rating >= ?")
		args = append(args, q.MinRating)
	}
	if q.Favorite {
		where = append(where, "favorite = 1")
	}
	if q.Recent {
		where = append(where, "last_viewed IS NOT NULL")
	}
	if q.Located {
		where = append(where, "has_gps = 1")
	}
	return strings.Join(where, " AND "), args
}

// orderBy liefert die Sortierung; Gleichstand löst Name, dann ID (stabile Reihenfolge).
// NULL (nie angesehen) ist der kleinste Wert, steht bei "viewed" absteigend also zuletzt.
func (q Query) orderBy() string {
	col, ok := sortColumns[q.Sort]
	if !ok {
		col = sortColumns["name"]
	}
	dir := "ASC"
	if q.Desc {
		dir = "DESC"
	}
	if q.Sort == "timeline" { // nach Aufnahmezeit; Bilder ohne sie stehen immer am Ende
		col = "taken IS NULL, taken_sort"
	}
	return col + " " + dir + ", name COLLATE NOCASE ASC, id ASC"
}

// ListImages liefert die Treffer der Seite und die Gesamtzahl. Fehlende Bilder fehlen immer.
func (d *DB) ListImages(q Query) ([]Image, int, error) {
	cond, args := q.where()

	var total int
	if err := d.sql.QueryRow("SELECT COUNT(*) FROM images WHERE "+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := "SELECT " + imageColumns + " FROM images WHERE " + cond + " ORDER BY " + q.orderBy()
	limit := q.Limit
	if limit <= 0 {
		limit = -1
	}
	offset := q.Offset
	if offset < 0 {
		offset = 0
	}
	query += " LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := d.sql.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	var out []Image
	for rows.Next() {
		v, err := scanImage(rows)
		if err != nil {
			rows.Close()
			return nil, 0, err
		}
		out = append(out, v)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	for i := range out {
		if err := d.loadTags(&out[i]); err != nil {
			return nil, 0, err
		}
	}
	return out, total, nil
}

// ListIDs liefert die IDs aller Treffer in derselben Reihenfolge wie ListImages,
// ohne Offset und Limit, dazu die Drehung der gedrehten Bilder (ungedrehte fehlen darin).
func (d *DB) ListIDs(q Query) ([]int64, map[int64]int, error) {
	cond, args := q.where()
	rows, err := d.sql.Query("SELECT id, rotation FROM images WHERE "+cond+" ORDER BY "+q.orderBy(), args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var ids []int64
	rotations := map[int64]int{}
	for rows.Next() {
		var id int64
		var rotation int
		if err := rows.Scan(&id, &rotation); err != nil {
			return nil, nil, err
		}
		ids = append(ids, id)
		if rotation != 0 {
			rotations[id] = rotation
		}
	}
	return ids, rotations, rows.Err()
}

// Size sind die Maße eines Bildes (ohne die Drehung) und die Drehung durch den Nutzer.
type Size struct{ Width, Height, Rotation int }

// TimelineEntry ist ein Bild der Zeitleiste. Month ist "2019-08" oder "" ohne Aufnahmedatum.
type TimelineEntry struct {
	ID    int64
	Month string
	Size
}

// ListTimeline liefert alle Treffer nach Aufnahmezeit, ohne Offset und Limit; die Reihenfolge
// entspricht ListImages mit Sort "timeline".
func (d *DB) ListTimeline(q Query) ([]TimelineEntry, error) {
	q.Sort = "timeline"
	cond, args := q.where()
	rows, err := d.sql.Query(`SELECT id, COALESCE(strftime('%Y-%m', taken, 'unixepoch'), ''), width, height, rotation
		FROM images WHERE `+cond+" ORDER BY "+q.orderBy(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TimelineEntry
	for rows.Next() {
		var e TimelineEntry
		if err := rows.Scan(&e.ID, &e.Month, &e.Width, &e.Height, &e.Rotation); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// Point ist der Aufnahmeort eines Bildes für die Weltkarte.
type Point struct {
	ID       int64
	Lat, Lon float64
	Name     string
	Size
}

// ListPoints liefert die Aufnahmeorte aller Treffer in der Reihenfolge von ListImages, ohne
// Offset und Limit, und die Zahl aller Treffer einschließlich der Bilder ohne Ort.
func (d *DB) ListPoints(q Query) ([]Point, int, error) {
	q.Located = false
	cond, args := q.where()
	var total int
	if err := d.sql.QueryRow("SELECT COUNT(*) FROM images WHERE "+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	q.Located = true
	cond, args = q.where()
	rows, err := d.sql.Query("SELECT id, lat, lon, name, width, height, rotation FROM images WHERE "+cond+" ORDER BY "+q.orderBy(), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []Point
	for rows.Next() {
		var p Point
		if err := rows.Scan(&p.ID, &p.Lat, &p.Lon, &p.Name, &p.Width, &p.Height, &p.Rotation); err != nil {
			return nil, 0, err
		}
		out = append(out, p)
	}
	return out, total, rows.Err()
}

// GetImage liefert ein Bild samt Tags oder ErrNotFound.
func (d *DB) GetImage(id int64) (Image, error) {
	v, ok, err := d.findOne("id = ?", id)
	if err != nil {
		return Image{}, err
	}
	if !ok {
		return Image{}, ErrNotFound
	}
	return v, nil
}

// SetRating setzt die Bewertung (0..5).
func (d *DB) SetRating(id int64, rating int) error {
	if rating < 0 || rating > 5 {
		return fmt.Errorf("Bewertung %d außerhalb von 0 bis 5", rating)
	}
	res, err := d.sql.Exec("UPDATE images SET rating = ? WHERE id = ?", rating, id)
	return affected(res, err)
}

// SetFavorite setzt oder löscht die Favoritenmarke.
func (d *DB) SetFavorite(id int64, fav bool) error {
	res, err := d.sql.Exec("UPDATE images SET favorite = ? WHERE id = ?", fav, id)
	return affected(res, err)
}

// ValidRotation meldet, ob deg eine erlaubte Drehung ist.
func ValidRotation(deg int) bool {
	return deg == 0 || deg == 90 || deg == 180 || deg == 270
}

// SetRotation merkt sich die Drehung in Grad im Uhrzeigersinn. Die Bilddatei bleibt unverändert.
func (d *DB) SetRotation(id int64, deg int) error {
	if !ValidRotation(deg) {
		return fmt.Errorf("Drehung %d ist nicht 0, 90, 180 oder 270", deg)
	}
	res, err := d.sql.Exec("UPDATE images SET rotation = ? WHERE id = ?", deg, id)
	return affected(res, err)
}

// normalizeTags trimmt, verwirft leere und fasst Duplikate ohne Rücksicht auf Groß-/Kleinschreibung zusammen.
func normalizeTags(tags []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range tags {
		t = strings.TrimSpace(t)
		key := strings.ToLower(t)
		if t == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, t)
	}
	return out
}

// SetTags ersetzt die Tags des Bilder, löscht ungenutzte Tags und aktualisiert den Suchindex.
func (d *DB) SetTags(id int64, tags []string) error {
	tags = normalizeTags(tags)
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRow("SELECT COUNT(*) FROM images WHERE id = ?", id).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	if _, err := tx.Exec("DELETE FROM image_tags WHERE image_id = ?", id); err != nil {
		return err
	}
	for _, t := range tags {
		if _, err := tx.Exec("INSERT OR IGNORE INTO tags (name) VALUES (?)", t); err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO image_tags (image_id, tag_id)
			SELECT ?, id FROM tags WHERE name = ?`, id, t); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("DELETE FROM tags WHERE id NOT IN (SELECT tag_id FROM image_tags)"); err != nil {
		return err
	}
	if err := reindex(tx, id); err != nil {
		return err
	}
	return tx.Commit()
}

// MarkViewed merkt sich den Zeitpunkt, zu dem das Bild zuletzt angesehen wurde.
func (d *DB) MarkViewed(id int64, at time.Time) error {
	res, err := d.sql.Exec("UPDATE images SET last_viewed = ? WHERE id = ?", at.Unix(), id)
	return affected(res, err)
}

// TagCount ist ein Tag mit der Zahl der (nicht fehlenden) Bilder.
type TagCount struct {
	Name  string
	Count int
}

// ListTags liefert alle genutzten Tags alphabetisch.
func (d *DB) ListTags() ([]TagCount, error) {
	rows, err := d.sql.Query(`SELECT t.name, COUNT(v.id) FROM tags t
		JOIN image_tags vt ON vt.tag_id = t.id
		JOIN images v ON v.id = vt.image_id AND v.missing = 0
		GROUP BY t.id ORDER BY t.name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TagCount{}
	for rows.Next() {
		var tc TagCount
		if err := rows.Scan(&tc.Name, &tc.Count); err != nil {
			return nil, err
		}
		out = append(out, tc)
	}
	return out, rows.Err()
}

// FolderCount ist die Zahl der Bilder direkt in einem Ordner.
type FolderCount struct {
	Root, Dir string
	Count     int
}

// FolderCounts zählt die nicht fehlenden Bilder je Ordner (nicht rekursiv).
func (d *DB) FolderCounts() ([]FolderCount, error) {
	rows, err := d.sql.Query(`SELECT root, dir, COUNT(*) FROM images WHERE missing = 0
		GROUP BY root, dir ORDER BY root, dir`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []FolderCount
	for rows.Next() {
		var fc FolderCount
		if err := rows.Scan(&fc.Root, &fc.Dir, &fc.Count); err != nil {
			return nil, err
		}
		out = append(out, fc)
	}
	return out, rows.Err()
}
