// Command gen erzeugt places.tsv.gz aus den Tagesdateien von GeoNames (CC BY 4.0).
//
// Aufruf: go run ./internal/places/gen <Ordner mit den Dateien> internal/places/places.tsv.gz
//
// Dateien von https://download.geonames.org/export/dump/: cities1000.zip, countryInfo.txt,
// admin1CodesASCII.txt, alternateNamesV2.zip (rund 200 MB, nur zum Erzeugen nötig).
package main

import (
	"archive/zip"
	"bufio"
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Ortsteile und aufgegebene, zerstörte oder historische Orte: Fotos sollen den Ort selbst nennen.
var skipFeatures = map[string]bool{"PPLX": true, "PPLQ": true, "PPLW": true, "PPLH": true, "PPLCH": true}

// Länder, deren Orte deutsch angezeigt werden. Anderswo sind viele deutsche Namen historisch.
var germanShown = map[string]bool{"DE": true, "AT": true, "CH": true, "LI": true, "LU": true}

// Kurznamen, die in den Daten missverständlich oder abgekürzt sind.
var countryNames = map[string]string{
	"GB": "Großbritannien", "CD": "DR Kongo", "CG": "Republik Kongo", "DO": "Dominikanische Republik",
}

// Amtliche Zusätze der Bundesländer und Kantone.
var officialPrefix = regexp.MustCompile(`^(Bundesland|Land|Kanton|Freie und Hansestadt|Freie Hansestadt) `)

type names struct {
	german string // bevorzugter deutscher Name
	short  string // deutscher Kurzname ("Deutschland" statt "Bundesrepublik Deutschland")
	rank   int
	all    []string // deutsche und englische Namen für die Suche
}

func main() {
	if len(os.Args) != 3 {
		log.Fatal("Aufruf: gen <Quellordner> <Zieldatei>")
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		log.Fatal(err)
	}
}

func run(src, dst string) error {
	var cities, countries, regions [][]string
	wanted := map[string]*names{}
	if err := eachRow(filepath.Join(src, "cities1000.zip"), func(f []string) {
		if !skipFeatures[f[7]] {
			cities = append(cities, append([]string(nil), f...))
			wanted[f[0]] = &names{}
		}
	}); err != nil {
		return err
	}
	if err := eachRow(filepath.Join(src, "countryInfo.txt"), func(f []string) {
		if !strings.HasPrefix(f[0], "#") {
			countries = append(countries, append([]string(nil), f...))
			wanted[f[16]] = &names{}
		}
	}); err != nil {
		return err
	}
	if err := eachRow(filepath.Join(src, "admin1CodesASCII.txt"), func(f []string) {
		regions = append(regions, append([]string(nil), f...))
		wanted[f[3]] = &names{}
	}); err != nil {
		return err
	}
	// Felder: ID, geonameid, Sprache, Name, bevorzugt, kurz, umgangssprachlich, historisch, von, bis
	if err := eachRow(filepath.Join(src, "alternateNamesV2.zip"), func(f []string) {
		if f[2] != "de" && f[2] != "en" || len(f) > 7 && (f[6] == "1" || f[7] == "1") {
			return
		}
		n := wanted[f[1]]
		if n == nil {
			return
		}
		n.all = append(n.all, strings.Clone(f[3]))
		if f[2] == "de" {
			if len(f) > 5 && f[5] == "1" && n.short == "" {
				n.short = strings.Clone(f[3])
			}
			rank := 2
			if len(f) > 4 && f[4] == "1" {
				rank = 3
			} else if len(f) > 5 && f[5] == "1" {
				rank = 1
			}
			if rank > n.rank {
				n.german, n.rank = strings.Clone(f[3]), rank
			}
		}
	}); err != nil {
		return err
	}

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	zw, _ := gzip.NewWriterLevel(out, gzip.BestCompression)
	w := bufio.NewWriter(zw)
	fmt.Fprintln(w, "# Ortsdaten von GeoNames (https://www.geonames.org), CC BY 4.0, gekürzt und umgeformt")
	for _, f := range countries {
		n := wanted[f[16]]
		shown := f[4]
		if o := countryNames[f[0]]; o != "" {
			shown = o
		} else if n.short != "" {
			shown = n.short
		} else if n.german != "" {
			shown = n.german
		}
		fmt.Fprintf(w, "C\t%s\t%s\t%s\n", f[0], clean(shown), aliases(shown, append(n.all, f[4])))
	}
	for _, f := range regions {
		n := wanted[f[3]]
		shown := f[1]
		if germanShown[f[0][:2]] && n.german != "" {
			shown = officialPrefix.ReplaceAllString(n.german, "")
		}
		fmt.Fprintf(w, "R\t%s\t%s\t%s\n", f[0], clean(shown), aliases(shown, append(n.all, f[1], f[2])))
	}
	for _, f := range cities {
		n := wanted[f[0]]
		shown := f[1]
		if germanShown[f[8]] && n.german != "" {
			shown = n.german
		}
		fmt.Fprintf(w, "P\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", f[8], f[10], clean(shown),
			aliases(shown, append(n.all, f[1], f[2])), f[4], f[5], f[14])
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	log.Printf("%d Länder, %d Regionen, %d Orte", len(countries), len(regions), len(cities))
	return out.Close()
}

// clean hält Tabulator, Trennzeichen der Aliasliste und den Schrägstrich der Ortsschlüssel heraus.
func clean(s string) string {
	return strings.TrimSpace(strings.NewReplacer("\t", " ", "|", " ", "/", "-").Replace(s))
}

// aliases liefert die weiteren Namen ohne Doppelte, durch | getrennt.
func aliases(shown string, all []string) string {
	seen := map[string]bool{strings.ToLower(clean(shown)): true}
	var out []string
	for _, a := range all {
		a = clean(a)
		if k := strings.ToLower(a); a != "" && !seen[k] {
			seen[k] = true
			out = append(out, a)
		}
	}
	return strings.Join(out, "|")
}

// eachRow liest eine tabulatorgetrennte Datei, bei .zip die gleichnamige .txt darin.
func eachRow(path string, fn func([]string)) error {
	var r io.Reader
	if strings.HasSuffix(path, ".zip") {
		z, err := zip.OpenReader(path)
		if err != nil {
			return err
		}
		defer z.Close()
		f, err := z.Open(strings.TrimSuffix(filepath.Base(path), ".zip") + ".txt")
		if err != nil {
			return err
		}
		defer f.Close()
		r = f
	} else {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		r = f
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		if sc.Text() != "" {
			fn(strings.Split(sc.Text(), "\t"))
		}
	}
	return sc.Err()
}
