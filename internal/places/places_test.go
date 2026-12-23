package places

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFind(t *testing.T) {
	x, err := Load()
	require.NoError(t, err)
	for _, c := range []struct {
		what                  string
		lat, lon              float64
		city, region, country string
	}{
		{"Bahnhof Tokio, näher an kleineren Orten", 35.6812, 139.7671, "Tokyo", "Tokyo", "Japan"},
		{"Kyoto", 35.0116, 135.7681, "Kyoto", "Kyoto", "Japan"},
		{"München", 48.1372, 11.5756, "München", "Bayern", "Deutschland"},
		{"Vorort bleibt eigener Ort", 48.1920, 11.6450, "Unterföhring", "Bayern", "Deutschland"},
		{"Köln", 50.9413, 6.9583, "Köln", "Nordrhein-Westfalen", "Deutschland"},
		{"Wien", 48.2082, 16.3738, "Wien", "Wien", "Österreich"},
		{"Moskau", 55.7558, 37.6173, "Moscow", "Moscow", "Russland"},
		{"Westlich der Datumsgrenze", -16.8, 179.99, "", "", "Fidschi"},
		{"Mitten im Pazifik", 0, -140, "", "", ""},
		{"Südpol", -90, 0, "", "", ""},
		{"Ungültig", 200, 500, "", "", ""},
	} {
		t.Run(c.what, func(t *testing.T) {
			p := x.Find(c.lat, c.lon)
			assert.Equal(t, c.country, p.CountryName)
			if c.what != "Westlich der Datumsgrenze" {
				assert.Equal(t, c.city, p.City)
				assert.Equal(t, c.region, p.Region)
			}
		})
	}
	munich := x.Find(48.1372, 11.5756)
	assert.Equal(t, "DE", munich.Country)
	for _, name := range []string{"München", "Munich", "Bayern", "Bavaria", "Deutschland", "Germany"} {
		assert.Contains(t, munich.Names, name)
	}
	assert.Contains(t, x.Find(30.0444, 31.2357).Names, "Kairo")
	assert.NotContains(t, x.Find(35.0116, 135.7681).Region+x.Find(35.0116, 135.7681).City, "/")
}

func BenchmarkFind(b *testing.B) {
	x, err := Load()
	require.NoError(b, err)
	for b.Loop() {
		x.Find(48.1372, 11.5756)
	}
}
