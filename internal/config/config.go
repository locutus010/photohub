// Package config liest die Konfiguration aus Umgebungsvariablen.
package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Config enthält alle Einstellungen von Photohub.
type Config struct {
	MediaRoot      string
	DataDir        string
	Port           int
	Password       string
	ScanInterval   time.Duration
	PreviewWorkers int
	// HEICCacheBytes begrenzt den Zwischenspeicher für HEIC→JPEG-Ansichtsbilder.
	HEICCacheBytes int64
	// Pfade der externen Werkzeuge (bloßer Name = Suche im PATH).
	Vips, VipsThumbnail, ExifTool string
}

// Load liest die Konfiguration. getenv liefert Umgebungsvariablen. exists
// bleibt für künftige Pfadprüfungen in der Signatur erhalten.
func Load(getenv func(string) string, exists func(string) bool) (Config, error) {
	_ = exists
	str := func(key, def string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return def
	}
	cfg := Config{
		MediaRoot:      str("PH_MEDIA_ROOT", "/media"),
		DataDir:        str("PH_DATA_DIR", "/data"),
		Password:       getenv("PH_PASSWORD"),
		Port:           8080,
		ScanInterval:   time.Hour,
		PreviewWorkers: 4,
		HEICCacheBytes: 10 << 30,
		Vips:           str("PH_VIPS", "vips"),
		VipsThumbnail:  str("PH_VIPSTHUMBNAIL", "vipsthumbnail"),
		ExifTool:       str("PH_EXIFTOOL", "exiftool"),
	}

	if v := getenv("PH_PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 || p > 65535 {
			return Config{}, fmt.Errorf("PH_PORT: ungültiger Port %q", v)
		}
		cfg.Port = p
	}
	if v := getenv("PH_SCAN_INTERVAL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			return Config{}, fmt.Errorf("PH_SCAN_INTERVAL: ungültige Dauer %q", v)
		}
		cfg.ScanInterval = d
	}
	if v := getenv("PH_PREVIEW_WORKERS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return Config{}, fmt.Errorf("PH_PREVIEW_WORKERS: ungültige Anzahl %q (mindestens 1)", v)
		}
		cfg.PreviewWorkers = n
	}
	if v := getenv("PH_HEIC_CACHE"); v != "" {
		n, err := ParseBytes(v)
		if err != nil {
			return Config{}, fmt.Errorf("PH_HEIC_CACHE: %w", err)
		}
		cfg.HEICCacheBytes = n
	}
	return cfg, nil
}

// ParseBytes wandelt Größenangaben wie "10GB", "500MB", "1234" in Bytes um
// (1 KB = 1024 Bytes, Groß-/Kleinschreibung egal). Der Wert muss positiv sein.
func ParseBytes(s string) (int64, error) {
	t := strings.ToUpper(strings.TrimSpace(s))
	mult := int64(1)
	for _, u := range []struct {
		suffix string
		mult   int64
	}{{"GB", 1 << 30}, {"MB", 1 << 20}, {"KB", 1 << 10}, {"B", 1}} {
		if strings.HasSuffix(t, u.suffix) {
			t = strings.TrimSpace(strings.TrimSuffix(t, u.suffix))
			mult = u.mult
			break
		}
	}
	n, err := strconv.ParseInt(t, 10, 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("ungültige Größe %q (z. B. 10GB, 500MB)", s)
	}
	return n * mult, nil
}
