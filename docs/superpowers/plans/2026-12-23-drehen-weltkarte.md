# Fotos drehen und Weltkarte – Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Fotos in der Übersicht dauerhaft drehen und in drei Ansichten auf einer Weltkarte zeigen.

**Architecture:** Der Drehwinkel ist eine Spalte in `images` und kommt mit jedem Eintrag und jeder
ID-Liste; der Browser dreht per CSS. Die Karte bekommt alle Punkte einer Abfrage auf einmal und
gruppiert sie im Browser.

**Tech Stack:** Go, SQLite, Svelte 5, Leaflet 1.9, `leaflet.markercluster` 2.0 (ESM, eigene Typen).

**Spec:** `docs/superpowers/specs/2026-12-23-drehen-weltkarte-design.md`

## Global Constraints

- Unter `PH_MEDIA_ROOT` wird nichts geschrieben.
- Winkel: nur `0`, `90`, `180`, `270`, im Uhrzeigersinn.
- `width`/`height` in Datenbank und API bleiben die Maße ohne Nutzerdrehung.
- Oberflächentexte deutsch, Bezeichner englisch.

## Review Focus

1. Mehrere schnelle Drehklicks: Gespeichert ist der zuletzt gezeigte Winkel (Task 2, `inOrder`).
2. Erst Favorit setzen, dann drehen: Der Favorit springt nicht zurück (Task 2, `gallery.update`).
3. Gedrehtes Bild ohne geladenen Galerie-Eintrag (Direktaufruf, tief in der Liste, Diashow): kein
   ungedrehtes Aufblitzen (Task 1 `rotations`, Task 2 `knownRotation`).
4. Gezoomtes, gedrehtes Hochformat: Verschieben endet am Bildrand (Task 2, `turned` in der Ansicht).
5. Karte ohne Treffer oder mit genau einem Punkt: Weltansicht mit Hinweis bzw. begrenzter Zoom (Task 4).

### Task 1: Drehung im Server

**Files:** Create `internal/db/migrations/0003_rotation.sql`; Modify `internal/db/images.go`,
`internal/db/library.go`, `internal/api/library.go`; Test `internal/db/library_test.go`,
`internal/db/images_test.go`, `internal/api/library_test.go`

**Produces:** `Image.Rotation int`; `(*DB).SetRotation(id int64, deg int) error`;
`(*DB).ListIDs(q Query) (ids []int64, rotations map[int64]int, err error)` (nur Winkel ≠ 0);
JSON `rotation` im Bild; `PATCH {"rotation":90}`; `GET /api/images/ids` → `{"ids":[…],"rotations":{"7":90}}`

- [x] Tests: `TestRotation` (setzen, lesen, 45 und -90 abgelehnt, unbekannte ID → `ErrNotFound`),
  Drehung bleibt bei `MoveImage` und `UpdateFile`, `ListIDs` liefert Winkel; API: PATCH 200/400, ids mit `rotations`
- [x] Fehlschlag sehen, umsetzen, `go test ./internal/db ./internal/api` grün

### Task 2: Drehen in der Oberfläche

**Files:** Create `web/src/lib/rotation.ts`, `web/src/lib/rotation.test.ts`,
`web/src/components/RotateButton.svelte`; Modify `lib/api.ts`, `lib/gallery.ts`,
`components/{ImageCard,Gallery,ViewerOverlay,Slideshow,Layout}.svelte`, `app.css`

**Produces:** `type Rotation = 0|90|180|270`; `nextRotation(r)`; `isQuarter(r)`; `turned(size, r)`;
`inOrder(save)`; `knownRotation({id, image, items, list, failed}): Rotation | null`;
`listIds(q): Promise<IdList>` mit `IdList = { ids: number[]; rotations: Record<number, Rotation> }`;
`gallery.update(id, patch: Partial<ImageDTO>)`

- [x] Tests zu allen genannten Funktionen, Fehlschlag sehen, umsetzen
- [x] Komponenten umstellen, `npm test` und `npm run check` grün

### Task 3: Kartendaten im Server

**Files:** Modify `internal/db/library.go`, `internal/api/library.go`; Test dieselben Testdateien

**Produces:** `Query.Located bool`; `(*DB).ListPoints(q Query) ([]Point, int, error)` mit
`Point{ID int64; Lat, Lon float64; Name string}` und der Gesamtzahl ohne Ortsfilter;
Parameter `located=1`; `GET /api/images/map` → `{"points":[{"id","lat","lon","name"}],"total":n}`

- [x] Tests: Filter gelten, Bilder ohne Ort und fehlende Bilder entfallen, `total` zählt alle Treffer,
  leere Liste ist `[]`, `ids?located=1` hat dieselbe Reihenfolge; ohne Sitzung 401
- [x] Fehlschlag sehen, umsetzen, grün

### Task 4: Weltkarte

**Files:** Create `web/src/components/WorldMap.svelte`; Modify `lib/{route,api,gallery}.ts` samt Tests,
`components/{Gallery,Toolbar}.svelte`, `README.md`, `CLAUDE.md`

**Produces:** `RouteState.map: boolean` (`?map=1`, in Ordnern immer `false`);
`listPoints(q): Promise<{ points: MapPoint[]; total: number }>`; `queryFromRoute` setzt `located: r.map`

- [x] Tests: Route hin und zurück, Ordner verwirft `map`, `located` in der Abfrage
- [x] Umsetzen; Karte liegt in eigenem Stapelkontext, damit sie nicht über der Bildansicht liegt
- [x] Alle Tests, `check`, `build`; im Browser mit erzeugten Testbildern prüfen
