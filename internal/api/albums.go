package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/locutus010/photohub/internal/db"
)

const maxAlbumName = 100

type albumDTO struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

func registerAlbumRoutes(protected *http.ServeMux, deps Deps) {
	h := &albumHandler{db: deps.DB}
	protected.HandleFunc("GET /api/albums", h.list)
	protected.HandleFunc("POST /api/albums", h.create)
	protected.HandleFunc("PATCH /api/albums/{id}", h.rename)
	protected.HandleFunc("DELETE /api/albums/{id}", h.delete)
}

type albumHandler struct{ db *db.DB }

func (h *albumHandler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, db.ErrNotFound):
		writeError(w, http.StatusNotFound, "Album nicht gefunden")
	case errors.Is(err, db.ErrNameTaken):
		writeError(w, http.StatusConflict, "Ein Album mit diesem Namen gibt es schon")
	default:
		log.Printf("Alben: %s %s: %v", r.Method, r.URL.Path, err)
		writeError(w, http.StatusInternalServerError, "Interner Fehler")
	}
}

// albumName prüft einen Namen und liefert ihn ohne Leerzeichen am Rand.
func albumName(w http.ResponseWriter, name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "Das Album braucht einen Namen")
		return "", false
	}
	if utf8.RuneCountInString(name) > maxAlbumName {
		writeError(w, http.StatusBadRequest, "Der Name darf höchstens 100 Zeichen haben")
		return "", false
	}
	return name, true
}

// albumID liest die ID aus dem Pfad; ungültige IDs gelten als unbekannt (404).
func (h *albumHandler) albumID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		h.fail(w, r, db.ErrNotFound)
		return 0, false
	}
	return id, true
}

func (h *albumHandler) list(w http.ResponseWriter, r *http.Request) {
	albums, err := h.db.ListAlbums()
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := make([]albumDTO, len(albums))
	for i, a := range albums {
		out[i] = albumDTO(a)
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *albumHandler) create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string  `json:"name"`
		IDs  []int64 `json:"ids"`
	}
	if !decodeBodyMax(w, r, &body, maxIDsBody) {
		return
	}
	name, ok := albumName(w, body.Name)
	if !ok {
		return
	}
	a, err := h.db.CreateAlbum(name, body.IDs)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, albumDTO(a))
}

func (h *albumHandler) rename(w http.ResponseWriter, r *http.Request) {
	id, ok := h.albumID(w, r)
	if !ok {
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	name, ok := albumName(w, body.Name)
	if !ok {
		return
	}
	if err := h.db.RenameAlbum(id, name); err != nil {
		h.fail(w, r, err)
		return
	}
	a, err := h.db.GetAlbum(id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, albumDTO(a))
}

func (h *albumHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := h.albumID(w, r)
	if !ok {
		return
	}
	if err := h.db.DeleteAlbum(id); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
