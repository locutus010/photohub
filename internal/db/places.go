package db

import (
	"github.com/locutus010/photohub/internal/places"
)

// PlaceCount ist ein Ort mit der Zahl der (nicht fehlenden) Bilder. Region und City sind leer,
// wenn nur das Land bekannt ist.
type PlaceCount struct {
	Key                                string // für Query.Place
	Country, CountryName, Region, City string
	Count                              int
}

// ListPlaces liefert alle vorkommenden Orte in fester Reihenfolge; alphabetisch sortiert die Oberfläche.
func (d *DB) ListPlaces() ([]PlaceCount, error) {
	rows, err := d.sql.Query("SELECT " + placeKey + `, country, country_name, region, city, COUNT(*)
		FROM images WHERE missing = 0 AND country <> ''
		GROUP BY country, region, city
		ORDER BY country, region, city`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PlaceCount{}
	for rows.Next() {
		var p PlaceCount
		if err := rows.Scan(&p.Key, &p.Country, &p.CountryName, &p.Region, &p.City, &p.Count); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// UpdatePlaces ordnet bis zu limit wartenden Bildern ihren Ort zu und liefert deren Zahl
// (0 = nichts mehr zu tun). Bilder ohne GPS verlieren einen früheren Ort.
func (d *DB) UpdatePlaces(version, limit int, find func(lat, lon float64) places.Place) (int, error) {
	tx, err := d.sql.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT id, has_gps, lat, lon, place_names FROM images
		WHERE place_version <> ? ORDER BY id LIMIT ?`, version, limit)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	type entry struct {
		id       int64
		gps      bool
		lat, lon float64
		names    string
	}
	var todo []entry
	for rows.Next() {
		var e entry
		if err := rows.Scan(&e.id, &e.gps, &e.lat, &e.lon, &e.names); err != nil {
			return 0, err
		}
		todo = append(todo, e)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	rows.Close()
	for _, e := range todo {
		var p places.Place
		if e.gps {
			p = find(e.lat, e.lon)
		}
		if _, err := tx.Exec(`UPDATE images SET country = ?, country_name = ?, region = ?, city = ?,
			place_names = ?, place_version = ? WHERE id = ?`,
			p.Country, p.CountryName, p.Region, p.City, p.Names, version, e.id); err != nil {
			return 0, err
		}
		if p.Names != e.names {
			if err := reindex(tx, e.id); err != nil {
				return 0, err
			}
		}
	}
	return len(todo), tx.Commit()
}
