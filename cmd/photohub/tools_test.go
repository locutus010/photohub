package main

import (
	"errors"
	"testing"

	"github.com/locutus010/photohub/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckToolsAllPresent(t *testing.T) {
	cfg := config.Config{Vips: "vips", VipsThumbnail: "vipsthumbnail", ExifTool: "exiftool"}
	var asked []string
	err := checkTools(cfg, func(name string) (string, error) {
		asked = append(asked, name)
		return "/usr/bin/" + name, nil
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"vips", "vipsthumbnail", "exiftool"}, asked)
}

func TestCheckToolsNamesMissingCommand(t *testing.T) {
	for _, missing := range []string{"vips", "vipsthumbnail", "exiftool"} {
		cfg := config.Config{Vips: "vips", VipsThumbnail: "vipsthumbnail", ExifTool: "exiftool"}
		err := checkTools(cfg, func(name string) (string, error) {
			if name == missing {
				return "", errors.New("nicht gefunden")
			}
			return name, nil
		})
		require.Error(t, err, missing)
		assert.Contains(t, err.Error(), missing)
		assert.Contains(t, err.Error(), "nicht gefunden")
	}
}

func TestCheckToolsUsesConfiguredNames(t *testing.T) {
	cfg := config.Config{Vips: "/opt/v/vips", VipsThumbnail: "vt", ExifTool: "/x/et"}
	err := checkTools(cfg, func(name string) (string, error) { return "", errors.New("weg") })
	require.Error(t, err)
	assert.Contains(t, err.Error(), "/opt/v/vips")
}
