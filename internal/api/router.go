// Package api stellt die HTTP-Schnittstelle bereit.
package api

import (
	"encoding/json"
	"io/fs"
	"net/http"

	"github.com/locutus010/photohub/internal/auth"
	"github.com/locutus010/photohub/internal/db"
	"github.com/locutus010/photohub/internal/preview"
	"github.com/locutus010/photohub/internal/scan"
	"github.com/locutus010/photohub/web"
)

// Deps bündelt die Abhängigkeiten der Handler; spätere Aufgaben ergänzen Felder.
type Deps struct {
	Auth        *auth.Service
	DB          *db.DB
	Scanner     *scan.Scanner
	ScanTrigger chan<- struct{}
	CacheDir    string // Wurzel der Vorschaudateien (PH_DATA_DIR)
	MediaRoot   string // Wurzel der Bildordner (PH_MEDIA_ROOT)
	HEIC        *preview.HEICCache

	// Optional; nil = 0.
	PreviewStats func() PreviewStats
}

// NewRouter baut den HTTP-Handler der Anwendung.
func NewRouter(deps Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})
	// Oberfläche: alles außerhalb von /api/. Das spezifischere "/api/" unten hat Vorrang.
	if dist, err := fs.Sub(web.Dist, "dist"); err == nil {
		mux.Handle("/", newSPAHandler(dist))
	}
	if deps.Auth == nil {
		return mux
	}
	registerAuthRoutes(mux, deps.Auth)

	// Geschützter Bereich: alles unter /api/, das nicht oben öffentlich ist,
	// verlangt eine Sitzung (auch unbekannte Pfade). Spätere Aufgaben
	// registrieren ihre Routen hier an `protected`.
	protected := http.NewServeMux()
	if deps.DB != nil {
		registerLibraryRoutes(protected, deps)
		registerImageRoutes(protected, deps)
		registerAlbumRoutes(protected, deps)
	}
	mux.Handle("/api/", deps.Auth.Middleware(protected))
	mux.Handle("/api", deps.Auth.Middleware(protected)) // sonst leitet ServeMux mit HTML-Text auf /api/ um
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
