package api

import (
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/locutus010/photohub/internal/db"
	"github.com/locutus010/photohub/internal/preview"
)

// contentTypes ordnet dem Format den Content-Type des Originals zu (HEIC wird als JPEG geliefert).
var contentTypes = map[string]string{
	"jpeg": "image/jpeg",
	"png":  "image/png",
	"webp": "image/webp",
	"gif":  "image/gif",
	"heic": "image/jpeg",
}

// registerImageRoutes liefert Vorschaubild und Original aus.
func registerImageRoutes(mux *http.ServeMux, deps Deps) {
	mux.HandleFunc("GET /api/images/{id}/thumb", func(w http.ResponseWriter, r *http.Request) {
		serveThumb(w, r, deps)
	})
	mux.HandleFunc("GET /api/images/{id}/file", func(w http.ResponseWriter, r *http.Request) {
		serveFile(w, r, deps)
	})
}

func serveThumb(w http.ResponseWriter, r *http.Request, deps Deps) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "Vorschau nicht gefunden")
		return
	}
	path := filepath.Join(preview.Dir(deps.CacheDir, id), "thumb.webp")
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() {
		writeError(w, http.StatusNotFound, "Vorschau nicht gefunden")
		return
	}
	w.Header().Set("Content-Type", "image/webp")
	// Neu erzeugte Vorschauen behalten ihre Adresse: der Browser fragt jedes Mal nach und
	// bekommt über Last-Modified/If-Modified-Since ein 304, solange sich nichts geändert hat.
	w.Header().Set("Cache-Control", "private, no-cache")
	http.ServeFile(w, r, path)
}

// etagMatches prüft If-None-Match gegen das ETag (schwache Vergleichsregel).
func etagMatches(header, etag string) bool {
	for _, c := range strings.Split(header, ",") {
		c = strings.TrimPrefix(strings.TrimSpace(c), "W/")
		if c == "*" || c == etag {
			return true
		}
	}
	return false
}

func serveFile(w http.ResponseWriter, r *http.Request, deps Deps) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "Bild nicht gefunden")
		return
	}
	img, err := deps.DB.GetImage(id)
	if errors.Is(err, db.ErrNotFound) || (err == nil && img.Missing) {
		writeError(w, http.StatusNotFound, "Bild nicht gefunden")
		return
	}
	if err != nil {
		log.Printf("Bild: %s: %v", r.URL.Path, err)
		writeError(w, http.StatusInternalServerError, "Interner Fehler")
		return
	}
	src := filepath.Join(deps.MediaRoot, img.Root, filepath.FromSlash(img.RelPath))
	if st, err := os.Stat(src); err != nil || !st.Mode().IsRegular() {
		writeError(w, http.StatusNotFound, "Bild nicht gefunden: Datei fehlt")
		return
	}
	ct, ok := contentTypes[img.Info.Format]
	if !ok {
		ct = "application/octet-stream"
	}
	etag := `"` + img.Fingerprint + "-" + strconv.FormatInt(img.MTime.UnixNano(), 10) + `"`
	h := w.Header()
	h.Set("ETag", etag)
	h.Set("Cache-Control", "private, max-age=86400")
	if inm := r.Header.Get("If-None-Match"); inm != "" && etagMatches(inm, etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	path := src
	if img.Info.Format == "heic" {
		path, err = heicView(r, deps, img, src)
		if err != nil {
			log.Printf("HEIC-Ansichtsbild %d: %v", id, err)
			writeError(w, http.StatusInternalServerError, "Das Bild konnte nicht umgewandelt werden")
			return
		}
	}
	f, err := os.Open(path)
	if err != nil && img.Info.Format == "heic" && os.IsNotExist(err) {
		// Die Cache-Datei wurde zwischen Get und Öffnen verdrängt: einmal neu holen.
		if path, err = heicView(r, deps, img, src); err == nil {
			f, err = os.Open(path)
		}
	}
	if err != nil {
		log.Printf("Bild %d öffnen: %v", id, err)
		if os.IsNotExist(err) {
			writeError(w, http.StatusNotFound, "Bild nicht gefunden: Datei fehlt")
		} else {
			writeError(w, http.StatusInternalServerError, "Das Bild konnte nicht gelesen werden")
		}
		return
	}
	defer f.Close()
	h.Set("Content-Type", ct)
	http.ServeContent(w, r, "", time.Time{}, f)
}

func heicView(r *http.Request, deps Deps, img db.Image, src string) (string, error) {
	if deps.HEIC == nil {
		return "", errors.New("HEIC-Cache nicht eingerichtet")
	}
	return deps.HEIC.Get(r.Context(), img.ID, src, img.MTime)
}
