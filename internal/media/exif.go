package media

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Info sind die aus einem Bild gelesenen Metadaten.
type Info struct {
	Format        string    // "jpeg" | "png" | "webp" | "gif" | "heic"
	Width, Height int       // nach Ausrichtung
	Orientation   int       // 1–8, 0 = unbekannt
	TakenRaw      string    // "2024-08-14T18:32:05" bzw. mit Offset; "" = unbekannt
	Taken         time.Time // Ortszeit als UTC ohne Umrechnung; Zero = unbekannt
	Make, Model   string
	Lens          string
	FNumber       float64
	ExposureTime  float64 // Sekunden
	FocalLength   float64
	ISO           int
	Flash         *bool // nil = unbekannt
	HasGPS        bool
	Lat, Lon, Alt float64
	HasAlt        bool
}

// ExifResult ist das Ergebnis für eine Datei; Err ist gesetzt, wenn exiftool
// die Datei nicht lesen konnte.
type ExifResult struct {
	Path string
	Info Info
	Err  string
}

const exifBatch = 200

var exifArgs = []string{
	"-json", "-n", "-charset", "filename=utf8", "-api", "largefilesupport=1",
	"-DateTimeOriginal", "-CreateDate", "-OffsetTimeOriginal",
	"-Make", "-Model", "-LensModel", "-LensID", "-Lens",
	"-FNumber", "-ExposureTime", "-ISO", "-FocalLength", "-Flash",
	"-Orientation", "-Rotation", "-ImageWidth", "-ImageHeight",
	"-Composite:GPSLatitude", "-Composite:GPSLongitude", "-Composite:GPSAltitude",
}

// FormatOf liefert das Bildformat zur Dateiendung; false = nicht unterstützt.
func FormatOf(name string) (string, bool) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg":
		return "jpeg", true
	case ".png":
		return "png", true
	case ".webp":
		return "webp", true
	case ".gif":
		return "gif", true
	case ".heic", ".heif":
		return "heic", true
	}
	return "", false
}

// ReadExif liest die Metadaten der Dateien mit exiftool (nur lesend), in
// Stapeln zu höchstens 200 Pfaden. Das Ergebnis hat die Reihenfolge von paths.
func ReadExif(ctx context.Context, exiftool string, paths []string) ([]ExifResult, error) {
	var all []ExifResult
	for start := 0; start < len(paths); start += exifBatch {
		end := min(start+exifBatch, len(paths))
		chunk := paths[start:end]
		args := append(append([]string{}, exifArgs...), "--")
		args = append(args, chunk...)
		var stdout, stderr bytes.Buffer
		cmd := exec.CommandContext(ctx, exiftool, args...)
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		runErr := cmd.Run()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var parsed []ExifResult
		if stdout.Len() > 0 {
			var perr error
			parsed, perr = ParseExif(stdout.Bytes())
			if perr != nil {
				return nil, fmt.Errorf("exiftool-Ausgabe: %w", perr)
			}
		} else if runErr != nil {
			var ee *exec.ExitError
			if errors.As(runErr, &ee) && ee.ExitCode() == 1 {
				// Exit 1 ohne Ausgabe: keine Datei lesbar, Einzelfehler unten.
			} else {
				return nil, fmt.Errorf("exiftool starten: %w: %s", runErr, strings.TrimSpace(stderr.String()))
			}
		}
		bySrc := make(map[string]ExifResult, len(parsed))
		for _, r := range parsed {
			bySrc[r.Path] = r
		}
		for _, p := range chunk {
			r, ok := bySrc[p]
			if !ok {
				r = ExifResult{Path: p, Err: "keine EXIF-Antwort"}
			}
			if f, ok := FormatOf(p); ok && r.Err == "" {
				r.Info.Format = f
			}
			all = append(all, r)
		}
	}
	return all, nil
}

// ParseExif wertet die JSON-Ausgabe von exiftool (-json -n) aus; ein Eintrag
// je SourceFile, in Ausgabereihenfolge.
func ParseExif(out []byte) ([]ExifResult, error) {
	var entries []map[string]json.RawMessage
	if err := json.Unmarshal(out, &entries); err != nil {
		return nil, fmt.Errorf("JSON lesen: %w", err)
	}
	res := make([]ExifResult, 0, len(entries))
	for _, e := range entries {
		r := ExifResult{Path: str(e, "SourceFile")}
		if msg := str(e, "Error"); msg != "" {
			r.Err = msg
			res = append(res, r)
			continue
		}
		r.Info = parseEntry(e, r.Path)
		res = append(res, r)
	}
	return res, nil
}

func parseEntry(e map[string]json.RawMessage, path string) Info {
	var i Info
	i.Format, _ = FormatOf(path)
	i.Width = int(num(e, "ImageWidth"))
	i.Height = int(num(e, "ImageHeight"))
	if o := int(num(e, "Orientation")); o >= 1 && o <= 8 {
		i.Orientation = o
	}
	swap := i.Orientation >= 5
	if i.Format == "heic" {
		// libheif wendet irot/imir selbst an, EXIF-Orientation zählt nicht.
		rot := int(num(e, "Rotation"))
		swap = rot == 90 || rot == 270
	}
	if swap {
		i.Width, i.Height = i.Height, i.Width
	}

	raw := str(e, "DateTimeOriginal")
	if raw == "" {
		raw = str(e, "CreateDate")
	}
	i.TakenRaw, i.Taken = parseTaken(raw, str(e, "OffsetTimeOriginal"))

	i.Make = str(e, "Make")
	i.Model = str(e, "Model")
	i.Lens = str(e, "LensModel")
	if i.Lens == "" {
		i.Lens = str(e, "LensID")
	}
	if i.Lens == "" {
		i.Lens = str(e, "Lens")
	}
	i.FNumber = num(e, "FNumber")
	i.ExposureTime = num(e, "ExposureTime")
	i.FocalLength = num(e, "FocalLength")
	i.ISO = int(num(e, "ISO"))
	if _, ok := e["Flash"]; ok {
		fired := int(num(e, "Flash"))&1 == 1
		i.Flash = &fired
	}

	lat, lon := num(e, "GPSLatitude"), num(e, "GPSLongitude")
	if (lat != 0 || lon != 0) && math.Abs(lat) <= 90 && math.Abs(lon) <= 180 {
		i.HasGPS, i.Lat, i.Lon = true, lat, lon
		if _, ok := e["GPSAltitude"]; ok {
			i.HasAlt, i.Alt = true, num(e, "GPSAltitude")
		}
	}
	return i
}

// offsetRe prüft einen Zeitzonen-Offset wie "+02:00" oder "Z".
var offsetRe = regexp.MustCompile(`^(Z|[+-]\d\d:\d\d)$`)

var takenRe = regexp.MustCompile(`^(\d{4})[:-](\d\d)[:-](\d\d)[ T](\d\d):(\d\d):(\d\d)(?:\.\d+)?\s*(Z|[+-]\d\d:\d\d)?`)

// parseTaken wandelt exiftool-Zeit und optionalen Offset in TakenRaw und Taken.
func parseTaken(raw, offset string) (string, time.Time) {
	m := takenRe.FindStringSubmatch(strings.TrimSpace(raw))
	if m == nil {
		return "", time.Time{}
	}
	y, _ := strconv.Atoi(m[1])
	mo, _ := strconv.Atoi(m[2])
	d, _ := strconv.Atoi(m[3])
	h, _ := strconv.Atoi(m[4])
	mi, _ := strconv.Atoi(m[5])
	s, _ := strconv.Atoi(m[6])
	if mo < 1 || mo > 12 || d < 1 || d > 31 || h > 23 || mi > 59 || s > 60 || y == 0 {
		return "", time.Time{}
	}
	out := fmt.Sprintf("%s-%s-%sT%s:%s:%s", m[1], m[2], m[3], m[4], m[5], m[6])
	off := strings.TrimSpace(offset)
	if !offsetRe.MatchString(off) {
		off = m[7]
	}
	out += off
	return out, time.Date(y, time.Month(mo), d, h, mi, s, 0, time.UTC)
}

// str liefert einen Wert als Text (Zahlen werden formatiert).
func str(e map[string]json.RawMessage, key string) string {
	v, ok := e[key]
	if !ok {
		return ""
	}
	var s string
	if json.Unmarshal(v, &s) == nil {
		return strings.TrimSpace(s)
	}
	var f float64
	if json.Unmarshal(v, &f) == nil {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return ""
}

// num liefert einen Wert als Zahl; Zahl oder Zahl-String, sonst 0.
func num(e map[string]json.RawMessage, key string) float64 {
	v, ok := e[key]
	if !ok {
		return 0
	}
	var f float64
	if json.Unmarshal(v, &f) == nil {
		return f
	}
	var s string
	if json.Unmarshal(v, &s) == nil {
		f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
			return f
		}
	}
	return 0
}
