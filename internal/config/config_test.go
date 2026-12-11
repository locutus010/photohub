package config_test

import (
	"testing"
	"time"

	"github.com/locutus010/photohub/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := config.Load(func(string) string { return "" }, func(string) bool { return false })
	require.NoError(t, err)
	assert.Equal(t, "/media", cfg.MediaRoot)
	assert.Equal(t, "/data", cfg.DataDir)
	assert.Equal(t, 8080, cfg.Port)
	assert.Equal(t, time.Hour, cfg.ScanInterval)
	assert.Equal(t, 4, cfg.PreviewWorkers)
	assert.Equal(t, int64(10<<30), cfg.HEICCacheBytes)
	assert.Equal(t, "exiftool", cfg.ExifTool)
	assert.Equal(t, "vips", cfg.Vips)
	assert.Equal(t, "vipsthumbnail", cfg.VipsThumbnail)
}

func TestLoadOverrides(t *testing.T) {
	cfg, err := config.Load(env(map[string]string{
		"PH_PORT": "9000", "PH_SCAN_INTERVAL": "30m", "PH_PREVIEW_WORKERS": "8",
		"PH_HEIC_CACHE": "500MB", "PH_VIPS": "/x/vips", "PH_VIPSTHUMBNAIL": "/x/vt",
		"PH_EXIFTOOL": "/x/exiftool", "PH_PASSWORD": "geheim",
		"PH_MEDIA_ROOT": "/m", "PH_DATA_DIR": "/d",
	}), func(string) bool { return true })
	require.NoError(t, err)
	assert.Equal(t, 9000, cfg.Port)
	assert.Equal(t, 30*time.Minute, cfg.ScanInterval)
	assert.Equal(t, 8, cfg.PreviewWorkers)
	assert.Equal(t, int64(500<<20), cfg.HEICCacheBytes)
	assert.Equal(t, "/x/vips", cfg.Vips)
	assert.Equal(t, "/x/vt", cfg.VipsThumbnail)
	assert.Equal(t, "/x/exiftool", cfg.ExifTool)
	assert.Equal(t, "geheim", cfg.Password)
	assert.Equal(t, "/m", cfg.MediaRoot)
	assert.Equal(t, "/d", cfg.DataDir)
}

func TestLoadInvalid(t *testing.T) {
	for k, v := range map[string]string{
		"PH_HEIC_CACHE": "abc", "PH_PORT": "abc", "PH_SCAN_INTERVAL": "x", "PH_PREVIEW_WORKERS": "0",
	} {
		_, err := config.Load(env(map[string]string{k: v}), func(string) bool { return false })
		require.Error(t, err, k)
		assert.Contains(t, err.Error(), k)
	}
}

func TestParseBytes(t *testing.T) {
	for in, want := range map[string]int64{
		"10GB": 10 << 30, "500MB": 500 << 20, "1234": 1234, "10gb": 10 << 30,
	} {
		got, err := config.ParseBytes(in)
		require.NoError(t, err, in)
		assert.Equal(t, want, got, in)
	}
	for _, in := range []string{"", "-1GB", "abc", "0"} {
		_, err := config.ParseBytes(in)
		assert.Error(t, err, in)
	}
}
