package media

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func parseFixture(t *testing.T, name string) []ExifResult {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)
	res, err := ParseExif(b)
	require.NoError(t, err)
	return res
}

func parseOne(t *testing.T, js string) Info {
	t.Helper()
	res, err := ParseExif([]byte("[" + js + "]"))
	require.NoError(t, err)
	require.Len(t, res, 1)
	require.Empty(t, res[0].Err)
	return res[0].Info
}

func TestParseExifFull(t *testing.T) {
	res := parseFixture(t, "exiftool_iphone.json")
	require.Len(t, res, 1)
	require.Equal(t, "/lib/IMG_0001.HEIC", res[0].Path)
	i := res[0].Info
	require.Equal(t, "2024-08-14T18:32:05+02:00", i.TakenRaw)
	require.Equal(t, time.Date(2024, 8, 14, 18, 32, 5, 0, time.UTC), i.Taken)
	require.Equal(t, "Apple", i.Make)
	require.Equal(t, "iPhone 14 Pro", i.Model)
	require.Equal(t, "iPhone 14 Pro back camera 6.86mm f/1.78", i.Lens)
	require.Equal(t, 1.8, i.FNumber)
	require.Equal(t, 0.004, i.ExposureTime)
	require.Equal(t, 80, i.ISO)
	require.Equal(t, 6.86, i.FocalLength)
	require.NotNil(t, i.Flash)
	require.False(t, *i.Flash)
	require.True(t, i.HasGPS)
	require.Equal(t, 44.4123, i.Lat)
	require.Equal(t, 8.9321, i.Lon)
	require.True(t, i.HasAlt)
	require.Equal(t, 12.5, i.Alt)
	require.Equal(t, 4032, i.Width)
	require.Equal(t, 3024, i.Height)
	require.Equal(t, 1, i.Orientation)
}

func TestParseExifFlashFired(t *testing.T) {
	i := parseOne(t, `{"SourceFile":"x.jpg","Flash":25}`)
	require.NotNil(t, i.Flash)
	require.True(t, *i.Flash)
	i = parseOne(t, `{"SourceFile":"x.jpg"}`)
	require.Nil(t, i.Flash)
}

func TestParseExifOrientationSwap(t *testing.T) {
	for o := 1; o <= 8; o++ {
		i := parseOne(t, fmt.Sprintf(`{"SourceFile":"x.jpg","ImageWidth":4032,"ImageHeight":3024,"Orientation":%d}`, o))
		require.Equal(t, o, i.Orientation)
		if o >= 5 {
			require.Equal(t, 3024, i.Width, "o=%d", o)
			require.Equal(t, 4032, i.Height, "o=%d", o)
		} else {
			require.Equal(t, 4032, i.Width, "o=%d", o)
			require.Equal(t, 3024, i.Height, "o=%d", o)
		}
	}
}

func TestParseExifHeicRotation(t *testing.T) {
	// HEIC: die Ausrichtung steckt in irot/imir (Tag Rotation), nicht in EXIF.
	i := parseOne(t, `{"SourceFile":"x.HEIC","ImageWidth":4032,"ImageHeight":3024,"Rotation":90}`)
	require.Equal(t, 3024, i.Width)
	require.Equal(t, 4032, i.Height)
	i = parseOne(t, `{"SourceFile":"x.HEIC","ImageWidth":4032,"ImageHeight":3024,"Rotation":270}`)
	require.Equal(t, 3024, i.Width)
	i = parseOne(t, `{"SourceFile":"x.HEIC","ImageWidth":4032,"ImageHeight":3024,"Rotation":180}`)
	require.Equal(t, 4032, i.Width)
	// EXIF-Orientation ohne Rotation: nicht tauschen
	i = parseOne(t, `{"SourceFile":"x.HEIC","ImageWidth":4032,"ImageHeight":3024,"Orientation":6}`)
	require.Equal(t, 4032, i.Width)
	require.Equal(t, 3024, i.Height)
	require.Equal(t, 6, i.Orientation)
}

func TestParseExifNegativeGPS(t *testing.T) {
	i := parseOne(t, `{"SourceFile":"x.jpg","GPSLatitude":-33.8568,"GPSLongitude":-151.2153}`)
	require.True(t, i.HasGPS)
	require.Equal(t, -33.8568, i.Lat)
	require.Equal(t, -151.2153, i.Lon)
	require.False(t, i.HasAlt)
}

func TestParseExifZeroGPS(t *testing.T) {
	i := parseOne(t, `{"SourceFile":"x.jpg","GPSLatitude":0,"GPSLongitude":0,"GPSAltitude":0}`)
	require.False(t, i.HasGPS)
	require.False(t, i.HasAlt)
}

func TestParseExifFallbacks(t *testing.T) {
	res := parseFixture(t, "exiftool_fallbacks.json")
	require.Len(t, res, 4)

	a := res[0].Info
	require.Equal(t, "2023-01-02T03:04:05", a.TakenRaw)
	require.Equal(t, time.Date(2023, 1, 2, 3, 4, 5, 0, time.UTC), a.Taken)
	require.Equal(t, "Canon EF 50mm f/1.8", a.Lens)

	b := res[1].Info
	require.Equal(t, "", b.TakenRaw)
	require.True(t, b.Taken.IsZero())
	require.Equal(t, "50.0 mm", b.Lens)
	require.Equal(t, 100, b.Width)
	require.Equal(t, 200, b.ISO)
	require.Equal(t, 2.8, b.FNumber)
}

func TestParseExifFileError(t *testing.T) {
	res := parseFixture(t, "exiftool_fallbacks.json")
	require.Equal(t, "/lib/c.jpg", res[2].Path)
	require.Equal(t, "File format error", res[2].Err)
	require.Empty(t, res[0].Err)
	require.Empty(t, res[3].Err)
	require.Equal(t, 10, res[3].Info.Width)
}

func TestParseExifInvalid(t *testing.T) {
	_, err := ParseExif([]byte("kein json"))
	require.Error(t, err)
}

func TestFormatOf(t *testing.T) {
	for in, want := range map[string]string{
		"IMG.JPG": "jpeg", "a.jpeg": "jpeg", "a.HEIF": "heic", "a.heic": "heic",
		"a.png": "png", "a.WebP": "webp", "a.gif": "gif",
	} {
		f, ok := FormatOf(in)
		require.True(t, ok, in)
		require.Equal(t, want, f, in)
	}
	for _, in := range []string{"b.cr2", "c.mp4", "d", ""} {
		_, ok := FormatOf(in)
		require.False(t, ok, in)
	}
}

func TestReadExifReal(t *testing.T) {
	exe, err := exec.LookPath("exiftool")
	require.NoError(t, err, "exiftool muss installiert sein")

	dir := t.TempDir()
	jpg := filepath.Join(dir, "ä ö #%'&.jpg")
	heic := filepath.Join(dir, "IMG_1.HEIC")
	MakeTestImage(t, jpg, TestImageOpts{Format: "jpeg", Width: 64, Height: 48, Orientation: 6,
		Taken: "2024:08:14 18:32:05", Offset: "+02:00", Make: "Acme", Model: "Cam 1",
		GPS: true, Lat: -33.85, Lon: -151.21})
	MakeTestImage(t, heic, TestImageOpts{Format: "heic", Width: 48, Height: 64,
		Taken: "2024:08:14 18:32:05", Offset: "+02:00", Make: "Acme", Model: "Cam 1",
		GPS: true, Lat: -33.85, Lon: -151.21})

	res, err := ReadExif(context.Background(), exe, []string{jpg, heic})
	require.NoError(t, err)
	require.Len(t, res, 2)
	for k, r := range res {
		require.Empty(t, r.Err)
		require.Equal(t, []string{jpg, heic}[k], r.Path)
		i := r.Info
		require.Equal(t, "2024-08-14T18:32:05+02:00", i.TakenRaw)
		require.Equal(t, time.Date(2024, 8, 14, 18, 32, 5, 0, time.UTC), i.Taken)
		require.Equal(t, "Acme", i.Make)
		require.Equal(t, "Cam 1", i.Model)
		require.True(t, i.HasGPS)
		require.InDelta(t, -33.85, i.Lat, 0.001)
		require.InDelta(t, -151.21, i.Lon, 0.001)
		require.Less(t, i.Width, i.Height, "hochkant nach Ausrichtung")
	}
	require.Equal(t, "jpeg", res[0].Info.Format)
	require.Equal(t, 6, res[0].Info.Orientation)
	require.Equal(t, "heic", res[1].Info.Format)
}

func TestReadExifMissingFile(t *testing.T) {
	exe, err := exec.LookPath("exiftool")
	require.NoError(t, err)
	res, err := ReadExif(context.Background(), exe, []string{filepath.Join(t.TempDir(), "gibts-nicht.jpg")})
	require.NoError(t, err)
	require.Len(t, res, 1)
	require.NotEmpty(t, res[0].Err)
}

func TestReadExifBatches(t *testing.T) {
	exe, err := exec.LookPath("exiftool")
	require.NoError(t, err)
	dir := t.TempDir()
	var paths []string
	for i := 0; i < 205; i++ {
		paths = append(paths, filepath.Join(dir, fmt.Sprintf("n%03d.jpg", i)))
	}
	MakeTestImage(t, paths[0], TestImageOpts{Format: "jpeg", Width: 8, Height: 8})
	res, err := ReadExif(context.Background(), exe, paths)
	require.NoError(t, err)
	require.Len(t, res, 205)
	require.Empty(t, res[0].Err)
	require.Equal(t, paths[204], res[204].Path)
	require.NotEmpty(t, res[204].Err)
}

func TestParseExifNegativeAltitude(t *testing.T) {
	// Composite:GPSAltitude mit -n ist vorzeichenbehaftet (unter dem Meeresspiegel negativ).
	res := parseFixture(t, "exiftool_below_sea.json")
	require.Len(t, res, 1)
	i := res[0].Info
	require.True(t, i.HasGPS)
	require.True(t, i.HasAlt)
	require.Equal(t, -430.5, i.Alt)
}

func TestReadExifAltitudeBelowSeaLevel(t *testing.T) {
	p := filepath.Join(t.TempDir(), "tief.jpg")
	MakeTestImage(t, p, TestImageOpts{Format: "jpeg", Width: 32, Height: 24, GPS: true, Lat: 31.5, Lon: 35.5})
	out, err := exec.Command("exiftool", "-overwrite_original", "-q",
		"-GPSAltitude=430", "-GPSAltitudeRef#=1", "--", p).CombinedOutput()
	require.NoError(t, err, string(out))
	res, err := ReadExif(context.Background(), "exiftool", []string{p})
	require.NoError(t, err)
	require.Len(t, res, 1)
	require.True(t, res[0].Info.HasAlt)
	require.Equal(t, -430.0, res[0].Info.Alt)
}
