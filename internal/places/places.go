// Package places ordnet Koordinaten Stadt, Region und Land zu. Die Ortsliste ist eingebaut
// (GeoNames, CC BY 4.0); Koordinaten verlassen Photohub dafür nicht.
package places

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"
)

//go:embed places.tsv.gz
var data []byte

// Version steigt, wenn Ortsliste oder Zuordnung sich ändern; vorhandene Bilder werden dann neu zugeordnet.
const Version = 1

const (
	cityMaxKm    = 50.0  // weiter entfernt gilt nur noch das Land
	countryMaxKm = 100.0 // weiter entfernt gilt gar nichts
	kmPerDegree  = 111.2
)

// Place ist der Ort eines Bildes; der Nullwert heißt "unbekannt".
type Place struct {
	Country     string // ISO-Kürzel, z. B. "JP"
	CountryName string // deutsch
	Region      string
	City        string
	Names       string // alle Namen deutsch und englisch, für die Suche
}

type named struct{ name, aliases string }

type city struct {
	named
	country, region string // Kürzel
	lat, lon        float64
	reach           float64 // km, um die der Ort näher gilt, als er ist
}

type cell struct{ lat, lon int }

// Index ist die geladene Ortsliste (rund 150.000 Orte). Nur laden, solange sie gebraucht wird.
type Index struct {
	countries, regions map[string]named
	cells              map[cell][]city
}

// Load entpackt die eingebaute Ortsliste.
func Load() (*Index, error) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("Ortsliste: %w", err)
	}
	x := &Index{countries: map[string]named{}, regions: map[string]named{}, cells: map[cell][]city{}}
	sc := bufio.NewScanner(zr)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		f := strings.Split(sc.Text(), "\t")
		switch {
		case f[0] == "C" && len(f) == 4:
			x.countries[f[1]] = named{f[2], f[3]}
		case f[0] == "R" && len(f) == 4:
			x.regions[f[1]] = named{f[2], f[3]}
		case f[0] == "P" && len(f) == 8:
			lat, err1 := strconv.ParseFloat(f[5], 64)
			lon, err2 := strconv.ParseFloat(f[6], 64)
			pop, err3 := strconv.ParseFloat(f[7], 64)
			if err1 != nil || err2 != nil || err3 != nil {
				return nil, fmt.Errorf("Ortsliste: Zeile %q", sc.Text())
			}
			c := cellOf(lat, lon)
			x.cells[c] = append(x.cells[c], city{named: named{f[3], f[4]}, country: f[1], region: f[1] + "." + f[2],
				lat: lat, lon: lon, reach: 0.005 * math.Sqrt(pop)})
		}
	}
	return x, sc.Err()
}

func cellOf(lat, lon float64) cell { return cell{int(math.Floor(lat)), int(math.Floor(lon))} }

// Find liefert den Ort zu einer Position. Maßgeblich ist die Entfernung abzüglich der Reichweite
// des Ortes: Der Tokioter Hauptbahnhof gehört so zu Tokio, ein Dorf am Stadtrand bleibt es selbst.
func (x *Index) Find(lat, lon float64) Place {
	if !(math.Abs(lat) <= 90 && math.Abs(lon) <= 180) {
		return Place{}
	}
	scale := kmPerDegree * math.Max(0.01, math.Cos(lat*math.Pi/180))
	const maxReach = 30.0
	dLat := int(math.Ceil((countryMaxKm + maxReach) / kmPerDegree))
	dLon := min(180, int(math.Ceil((countryMaxKm+maxReach)/scale)))
	here := cellOf(lat, lon)
	var best *city
	bestKm := countryMaxKm
	for i := here.lat - dLat; i <= here.lat+dLat; i++ {
		for j := here.lon - dLon; j <= here.lon+dLon; j++ {
			cs := x.cells[cell{i, (j+540)%360 - 180}]
			for k := range cs {
				dy := (cs[k].lat - lat) * kmPerDegree
				dx := math.Abs(cs[k].lon - lon)
				if dx > 180 {
					dx = 360 - dx
				}
				if km := math.Hypot(dx*scale, dy) - cs[k].reach; km <= bestKm {
					best, bestKm = &cs[k], km
				}
			}
		}
	}
	if best == nil {
		return Place{}
	}
	country := x.countries[best.country]
	p := Place{Country: best.country, CountryName: country.name}
	parts := []named{country}
	if bestKm <= cityMaxKm {
		region := x.regions[best.region]
		p.Region, p.City = region.name, best.name
		parts = []named{best.named, region, country}
	}
	var all []string
	for _, n := range parts {
		if n.name != "" {
			all = append(all, n.name)
		}
		if n.aliases != "" {
			all = append(all, strings.Split(n.aliases, "|")...)
		}
	}
	p.Names = strings.Join(all, " · ")
	return p
}
