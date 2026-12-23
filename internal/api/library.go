package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/locutus010/photohub/internal/db"
)

const (
	defaultLimit = 60
	maxLimit     = 200
	maxIDsBody   = 16 << 20 // Anfragen mit ID-Listen: Platz für über eine Million Bilder
)

// PreviewStats sind die Zähler der Vorschau-Warteschlange (ab Task 8 befüllt).
type PreviewStats struct {
	Pending int `json:"pending"`
	Done    int `json:"done"`
	Failed  int `json:"failed"`
}

// GPSDTO sind die Aufnahmeposition; Alt ist null, wenn keine Höhe bekannt ist.
type GPSDTO struct {
	Lat float64  `json:"lat"`
	Lon float64  `json:"lon"`
	Alt *float64 `json:"alt"`
}

// PlaceDTO ist der Ort eines Bildes; City und Region sind leer, wenn nur das Land bekannt ist.
type PlaceDTO struct {
	City    string `json:"city"`
	Region  string `json:"region"`
	Country string `json:"country"`
}

// ImageDTO ist die JSON-Darstellung eines Bildes.
type ImageDTO struct {
	ID           int64      `json:"id"`
	Root         string     `json:"root"`
	Dir          string     `json:"dir"`
	Name         string     `json:"name"`
	Size         int64      `json:"size"`
	MTime        time.Time  `json:"mtime"`
	Format       string     `json:"format"`
	Width        int        `json:"width"`
	Height       int        `json:"height"`
	TakenRaw     string     `json:"takenRaw"`
	Make         string     `json:"make"`
	Model        string     `json:"model"`
	Lens         string     `json:"lens"`
	FNumber      float64    `json:"fNumber"`
	ExposureTime float64    `json:"exposureTime"`
	ISO          int        `json:"iso"`
	FocalLength  float64    `json:"focalLength"`
	Flash        *bool      `json:"flash"`
	GPS          *GPSDTO    `json:"gps"`
	Rating       int        `json:"rating"`
	Favorite     bool       `json:"favorite"`
	Rotation     int        `json:"rotation"` // Drehung durch den Nutzer; Width/Height gelten ohne sie
	Place        *PlaceDTO  `json:"place"`    // null = unbekannt
	LastViewed   *time.Time `json:"lastViewed"`
	Tags         []string   `json:"tags"`
	PreviewState string     `json:"previewState"`
	ExifError    string     `json:"exifError"`
}

func toDTO(v db.Image) ImageDTO {
	tags := v.Tags
	if tags == nil {
		tags = []string{}
	}
	in := v.Info
	var gps *GPSDTO
	if in.HasGPS {
		gps = &GPSDTO{Lat: in.Lat, Lon: in.Lon}
		if in.HasAlt {
			alt := in.Alt
			gps.Alt = &alt
		}
	}
	var place *PlaceDTO
	if p := v.Place; p.Country != "" {
		place = &PlaceDTO{City: p.City, Region: p.Region, Country: p.CountryName}
	}
	return ImageDTO{
		ID: v.ID, Root: v.Root, Dir: v.Dir, Name: v.Name, Size: v.Size, MTime: v.MTime,
		Format: in.Format, Width: in.Width, Height: in.Height, TakenRaw: in.TakenRaw,
		Make: in.Make, Model: in.Model, Lens: in.Lens, FNumber: in.FNumber, ExposureTime: in.ExposureTime,
		ISO: in.ISO, FocalLength: in.FocalLength, Flash: in.Flash, GPS: gps,
		Rating: v.Rating, Favorite: v.Favorite, Rotation: v.Rotation, Place: place, LastViewed: v.LastViewed, Tags: tags,
		PreviewState: v.PreviewState, ExifError: v.ExifError,
	}
}

// FolderNode ist ein Knoten des Ordnerbaums.
type FolderNode struct {
	Name     string        `json:"name"`
	Root     string        `json:"root"`
	Dir      string        `json:"dir"`
	Count    int           `json:"count"`
	Children []*FolderNode `json:"children"`
}

// buildTree baut aus den Ordnerzahlen den Baum; Zwischenordner erscheinen mit count 0.
func buildTree(counts []db.FolderCount) []*FolderNode {
	roots := []*FolderNode{}
	byKey := map[string]*FolderNode{}
	ensure := func(root, dir, name string, parent *FolderNode) *FolderNode {
		key := root + "\x00" + dir
		if n, ok := byKey[key]; ok {
			return n
		}
		n := &FolderNode{Name: name, Root: root, Dir: dir, Children: []*FolderNode{}}
		byKey[key] = n
		if parent == nil {
			roots = append(roots, n)
		} else {
			parent.Children = append(parent.Children, n)
		}
		return n
	}
	for _, c := range counts {
		node := ensure(c.Root, "", c.Root, nil)
		if c.Dir != "" {
			cur := ""
			for _, part := range strings.Split(c.Dir, "/") {
				if cur != "" {
					cur += "/"
				}
				cur += part
				node = ensure(c.Root, cur, part, node)
			}
		}
		node.Count = c.Count
	}
	var sortNodes func(ns []*FolderNode)
	sortNodes = func(ns []*FolderNode) {
		sort.SliceStable(ns, func(i, j int) bool {
			return strings.ToLower(ns[i].Name) < strings.ToLower(ns[j].Name)
		})
		for _, n := range ns {
			sortNodes(n.Children)
		}
	}
	sortNodes(roots)
	return roots
}

type scanResultDTO struct {
	Added        int      `json:"added"`
	Updated      int      `json:"updated"`
	Moved        int      `json:"moved"`
	Missing      int      `json:"missing"`
	Errors       int      `json:"errors"`
	SkippedRoots []string `json:"skippedRoots"`
}

func registerLibraryRoutes(protected *http.ServeMux, deps Deps) {
	h := &libraryHandler{deps: deps}
	protected.HandleFunc("GET /api/folders", h.folders)
	protected.HandleFunc("GET /api/images", h.list)
	protected.HandleFunc("GET /api/images/ids", h.ids)
	protected.HandleFunc("GET /api/images/map", h.points)
	protected.HandleFunc("GET /api/images/timeline", h.timeline)
	protected.HandleFunc("POST /api/images/batch", h.batch)
	protected.HandleFunc("GET /api/images/{id}", h.get)
	protected.HandleFunc("PATCH /api/images/{id}", h.patch)
	protected.HandleFunc("PUT /api/images/{id}/tags", h.setTags)
	protected.HandleFunc("POST /api/images/{id}/viewed", h.viewed)
	protected.HandleFunc("GET /api/tags", h.tags)
	protected.HandleFunc("GET /api/places", h.places)
	protected.HandleFunc("GET /api/status", h.status)
	protected.HandleFunc("POST /api/scan", h.scan)
}

type libraryHandler struct{ deps Deps }

func (h *libraryHandler) fail(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Bild nicht gefunden")
		return
	}
	log.Printf("Bibliothek: %s %s: %v", r.Method, r.URL.Path, err)
	writeError(w, http.StatusInternalServerError, "Interner Fehler")
}

// imageID liest die ID aus dem Pfad; ungültige IDs gelten als unbekannt (404).
func imageID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "Bild nicht gefunden")
		return 0, false
	}
	return id, true
}

func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	return decodeBodyMax(w, r, v, 1<<20)
}

func decodeBodyMax(w http.ResponseWriter, r *http.Request, v any, maxBytes int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "Ungültige Anfrage")
		return false
	}
	return true
}

func (h *libraryHandler) folders(w http.ResponseWriter, r *http.Request) {
	counts, err := h.deps.DB.FolderCounts()
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, buildTree(counts))
}

// parseQuery liest die Filter- und Sortierparameter; mitPaging ergänzt offset und limit.
func parseQuery(w http.ResponseWriter, r *http.Request, paging bool) (db.Query, bool) {
	p := r.URL.Query()
	q := db.Query{
		Root: p.Get("root"), Dir: p.Get("dir"), Text: p.Get("q"), Tag: p.Get("tag"), Place: p.Get("place"),
		Favorite: p.Get("favorite") == "1", Recent: p.Get("recent") == "1",
		Located: p.Get("located") == "1",
		Sort:    p.Get("sort"),
	}
	if s := p.Get("album"); s != "" {
		id, err := strconv.ParseInt(s, 10, 64)
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "Ungültiger Parameter album")
			return q, false
		}
		q.Album = id
	}
	type intParam struct {
		key string
		dst *int
	}
	ints := []intParam{{"minRating", &q.MinRating}}
	if paging {
		q.Limit = defaultLimit
		ints = append(ints, intParam{"offset", &q.Offset}, intParam{"limit", &q.Limit})
	}
	for _, f := range ints {
		if s := p.Get(f.key); s != "" {
			n, err := strconv.Atoi(s)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Ungültiger Parameter "+f.key)
				return q, false
			}
			*f.dst = n
		}
	}
	if q.Offset < 0 {
		q.Offset = 0
	}
	if paging {
		if q.Limit <= 0 {
			q.Limit = defaultLimit
		}
		if q.Limit > maxLimit {
			q.Limit = maxLimit
		}
	}
	if q.Recent && q.Sort == "" {
		q.Sort = "viewed" // „Zuletzt angesehen“: neueste zuerst
		q.Desc = true
	}
	switch p.Get("order") {
	case "desc":
		q.Desc = true
	case "asc":
		q.Desc = false
	default:
		if q.Sort == "viewed" {
			q.Desc = true // zuletzt gesehen zuerst
		}
	}
	return q, true
}

func (h *libraryHandler) list(w http.ResponseWriter, r *http.Request) {
	q, ok := parseQuery(w, r, true)
	if !ok {
		return
	}
	vs, total, err := h.deps.DB.ListImages(q)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	items := make([]ImageDTO, len(vs))
	for i, v := range vs {
		items[i] = toDTO(v)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

func (h *libraryHandler) ids(w http.ResponseWriter, r *http.Request) {
	q, ok := parseQuery(w, r, false)
	if !ok {
		return
	}
	ids, rotations, err := h.deps.DB.ListIDs(q)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if ids == nil {
		ids = []int64{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ids": ids, "rotations": rotations})
}

// pointDTO ist ein Pin der Weltkarte.
type pointDTO struct {
	ID   int64   `json:"id"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
	Name string  `json:"name"`
	sizeDTO
}

// sizeDTO sind Maße (ohne die Drehung) und Drehung eines Bildes.
type sizeDTO struct {
	Width    int `json:"width"`
	Height   int `json:"height"`
	Rotation int `json:"rotation"`
}

func (h *libraryHandler) points(w http.ResponseWriter, r *http.Request) {
	q, ok := parseQuery(w, r, false)
	if !ok {
		return
	}
	ps, total, err := h.deps.DB.ListPoints(q)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := make([]pointDTO, len(ps))
	for i, p := range ps {
		out[i] = pointDTO{p.ID, p.Lat, p.Lon, p.Name, sizeDTO(p.Size)}
	}
	writeJSON(w, http.StatusOK, map[string]any{"points": out, "total": total})
}

type monthDTO struct {
	Month string `json:"month"` // "2019-08"; leer = ohne Aufnahmedatum
	Count int    `json:"count"`
}

// timeline liefert die Monate und alle Bilder als [ID, Breite, Höhe, Drehung] (kompakt, da ungeteilt).
func (h *libraryHandler) timeline(w http.ResponseWriter, r *http.Request) {
	q, ok := parseQuery(w, r, false)
	if !ok {
		return
	}
	entries, err := h.deps.DB.ListTimeline(q)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	months := []monthDTO{}
	images := make([][4]int64, len(entries))
	for i, e := range entries {
		if n := len(months); n == 0 || months[n-1].Month != e.Month {
			months = append(months, monthDTO{Month: e.Month})
		}
		months[len(months)-1].Count++
		images[i] = [4]int64{e.ID, int64(e.Width), int64(e.Height), int64(e.Rotation)}
	}
	writeJSON(w, http.StatusOK, map[string]any{"months": months, "images": images})
}

// batch ändert viele Bilder auf einmal.
func (h *libraryHandler) batch(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs         []int64  `json:"ids"`
		Rating      *int     `json:"rating"`
		Favorite    *bool    `json:"favorite"`
		Turn        int      `json:"turn"`
		AddTags     []string `json:"addTags"`
		RemoveTags  []string `json:"removeTags"`
		AddAlbum    int64    `json:"addAlbum"`
		RemoveAlbum int64    `json:"removeAlbum"`
	}
	if !decodeBodyMax(w, r, &body, maxIDsBody) {
		return
	}
	if body.Rating != nil && (*body.Rating < 0 || *body.Rating > 5) {
		writeError(w, http.StatusBadRequest, "Bewertung muss zwischen 0 und 5 liegen")
		return
	}
	if !db.ValidRotation(body.Turn) {
		writeError(w, http.StatusBadRequest, "Drehung muss 0, 90, 180 oder 270 Grad sein")
		return
	}
	n, err := h.deps.DB.ChangeImages(body.IDs, db.Change{
		Rating: body.Rating, Favorite: body.Favorite, Turn: body.Turn, AddTags: body.AddTags, DropTags: body.RemoveTags,
		AddAlbum: body.AddAlbum, DropAlbum: body.RemoveAlbum,
	})
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Album nicht gefunden")
		return
	}
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"changed": n})
}

func (h *libraryHandler) viewed(w http.ResponseWriter, r *http.Request) {
	id, ok := imageID(w, r)
	if !ok {
		return
	}
	if _, err := h.deps.DB.GetImage(id); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := h.deps.DB.MarkViewed(id, time.Now()); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *libraryHandler) respondImage(w http.ResponseWriter, r *http.Request, id int64) {
	v, err := h.deps.DB.GetImage(id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toDTO(v))
}

func (h *libraryHandler) get(w http.ResponseWriter, r *http.Request) {
	if id, ok := imageID(w, r); ok {
		h.respondImage(w, r, id)
	}
}

func (h *libraryHandler) patch(w http.ResponseWriter, r *http.Request) {
	id, ok := imageID(w, r)
	if !ok {
		return
	}
	var body struct {
		Rating   *int  `json:"rating"`
		Favorite *bool `json:"favorite"`
		Rotation *int  `json:"rotation"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if body.Rating != nil && (*body.Rating < 0 || *body.Rating > 5) {
		writeError(w, http.StatusBadRequest, "Bewertung muss zwischen 0 und 5 liegen")
		return
	}
	if body.Rotation != nil && !db.ValidRotation(*body.Rotation) {
		writeError(w, http.StatusBadRequest, "Drehung muss 0, 90, 180 oder 270 Grad sein")
		return
	}
	if _, err := h.deps.DB.GetImage(id); err != nil {
		h.fail(w, r, err)
		return
	}
	if body.Rating != nil {
		if err := h.deps.DB.SetRating(id, *body.Rating); err != nil {
			h.fail(w, r, err)
			return
		}
	}
	if body.Favorite != nil {
		if err := h.deps.DB.SetFavorite(id, *body.Favorite); err != nil {
			h.fail(w, r, err)
			return
		}
	}
	if body.Rotation != nil {
		if err := h.deps.DB.SetRotation(id, *body.Rotation); err != nil {
			h.fail(w, r, err)
			return
		}
	}
	h.respondImage(w, r, id)
}

func (h *libraryHandler) setTags(w http.ResponseWriter, r *http.Request) {
	id, ok := imageID(w, r)
	if !ok {
		return
	}
	var body struct {
		Tags []string `json:"tags"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if err := h.deps.DB.SetTags(id, body.Tags); err != nil {
		h.fail(w, r, err)
		return
	}
	h.respondImage(w, r, id)
}

func (h *libraryHandler) tags(w http.ResponseWriter, r *http.Request) {
	tags, err := h.deps.DB.ListTags()
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := make([]map[string]any, len(tags))
	for i, t := range tags {
		out[i] = map[string]any{"name": t.Name, "count": t.Count}
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *libraryHandler) places(w http.ResponseWriter, r *http.Request) {
	ps, err := h.deps.DB.ListPlaces()
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := make([]map[string]any, len(ps))
	for i, p := range ps {
		out[i] = map[string]any{"key": p.Key, "code": p.Country, "country": p.CountryName,
			"region": p.Region, "city": p.City, "count": p.Count}
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *libraryHandler) status(w http.ResponseWriter, r *http.Request) {
	scanInfo := map[string]any{"running": false, "lastRun": nil, "result": nil}
	if s := h.deps.Scanner; s != nil {
		scanInfo["running"] = s.Running()
		if at, res := s.LastRun(); !at.IsZero() {
			scanInfo["lastRun"] = at
			skipped := res.SkippedRoots
			if skipped == nil {
				skipped = []string{}
			}
			scanInfo["result"] = scanResultDTO{res.Added, res.Updated, res.Moved, res.Missing, res.Errors, skipped}
		}
	}
	var previews PreviewStats
	if h.deps.PreviewStats != nil {
		previews = h.deps.PreviewStats()
	}
	writeJSON(w, http.StatusOK, map[string]any{"scan": scanInfo, "previews": previews})
}

func (h *libraryHandler) scan(w http.ResponseWriter, r *http.Request) {
	if h.deps.ScanTrigger != nil {
		select {
		case h.deps.ScanTrigger <- struct{}{}:
		default: // ein Auslöser wartet bereits
		}
	}
	w.WriteHeader(http.StatusAccepted)
}
