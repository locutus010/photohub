package media

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestImageOpts beschreibt ein Testbild für MakeTestImage.
type TestImageOpts struct {
	Format        string // "jpeg" | "png" | "webp" | "heic"
	Width, Height int    // gespeicherte Größe (vor Ausrichtung)
	Orientation   int    // EXIF-Orientation 1–8, 0 = nicht setzen
	Rotation      int    // nur HEIC: irot-Drehung 0/90/180/270 (gegen den Uhrzeigersinn)
	Taken, Offset string // exiftool-Form "2024:08:14 18:32:05", "+02:00"
	Make, Model   string
	Lat, Lon      float64
	GPS           bool
}

// MakeTestImage erzeugt ein Testbild (links rot, rechts blau) mit vips,
// bei HEIC mit ffmpeg (siehe makeTestHEIC), und schreibt die EXIF-Werte mit exiftool. Fehlende
// Werkzeuge lassen den Test fehlschlagen. exiftool schreibt nur in die hier
// frisch erzeugte Datei.
func MakeTestImage(t testing.TB, path string, o TestImageOpts) {
	t.Helper()
	if o.Width < 2 || o.Height < 1 {
		t.Fatalf("Testbild: ungültige Größe %dx%d", o.Width, o.Height)
	}
	dir := filepath.Dir(path)
	work, err := os.MkdirTemp(dir, ".mk-")
	if err != nil {
		t.Fatalf("Testbild: Arbeitsordner: %v", err)
	}
	defer os.RemoveAll(work)

	run := func(name string, args ...string) {
		t.Helper()
		if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
			t.Fatalf("Testbild: %s %s: %v\n%s", name, strings.Join(args, " "), err, out)
		}
	}

	w := func(n string) string { return filepath.Join(work, n) }
	lw := o.Width / 2
	run("vips", "black", w("l0.v"), fmt.Sprint(lw), fmt.Sprint(o.Height), "--bands", "3")
	run("vips", "black", w("r0.v"), fmt.Sprint(o.Width-lw), fmt.Sprint(o.Height), "--bands", "3")
	// Ausdrücklich 8 Bit sRGB statt Gleitkomma-„multiband“ (Ausgabe von linear ohne --uchar):
	// Im Image (Debian trixie) war das Testbild damit schwarz, mit vips 8.15 nicht.
	run("vips", "linear", w("l0.v"), w("l.v"), "1 1 1", "255 0 0", "--uchar")
	run("vips", "linear", w("r0.v"), w("r.v"), "1 1 1", "0 0 255", "--uchar")
	run("vips", "join", w("l.v"), w("r.v"), w("lr.v"), "horizontal")
	run("vips", "copy", w("lr.v"), w("img.png"), "--interpretation", "srgb")

	var out string
	switch o.Format {
	case "png":
		out = w("img.png")
	case "jpeg":
		out = w("img.jpg")
		run("vips", "copy", w("img.png"), out+"[Q=90]")
	case "webp":
		out = w("img.webp")
		run("vips", "copy", w("img.png"), out+"[Q=90]")
	case "heic":
		out = w("img.heic")
		makeTestHEIC(t, w("img.png"), out, o.Width, o.Height, o.Rotation)
	default:
		t.Fatalf("Testbild: Format %q nicht unterstützt", o.Format)
	}

	var args []string
	add := func(a string) { args = append(args, a) }
	if o.Orientation > 0 {
		add(fmt.Sprintf("-Orientation#=%d", o.Orientation))
	}
	if o.Taken != "" {
		add("-DateTimeOriginal=" + o.Taken)
		add("-CreateDate=" + o.Taken)
	}
	if o.Offset != "" {
		add("-OffsetTimeOriginal=" + o.Offset)
	}
	if o.Make != "" {
		add("-Make=" + o.Make)
	}
	if o.Model != "" {
		add("-Model=" + o.Model)
	}
	if o.GPS {
		latRef, lonRef := "N", "E"
		lat, lon := o.Lat, o.Lon
		if lat < 0 {
			latRef, lat = "S", -lat
		}
		if lon < 0 {
			lonRef, lon = "W", -lon
		}
		add(fmt.Sprintf("-GPSLatitude=%v", lat))
		add("-GPSLatitudeRef=" + latRef)
		add(fmt.Sprintf("-GPSLongitude=%v", lon))
		add("-GPSLongitudeRef=" + lonRef)
	}
	if len(args) > 0 {
		run("exiftool", append([]string{"-overwrite_original", "-q"}, append(args, "--", out)...)...)
	}
	if err := os.Rename(out, path); err != nil {
		t.Fatalf("Testbild: %s anlegen: %v", path, err)
	}
}
