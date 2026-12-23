# CLAUDE.md

Photohub: selbst gehostete Bildbibliothek. Go-Server mit eingebetteter Svelte-Oberfläche
(`web/dist` per `//go:embed`), SQLite, libvips (`vips`, `vipsthumbnail`) und `exiftool` als
Fremdprozesse. Aussehen und Bedienung wie Videohub. Entwurf und Plan: `docs/superpowers/`.

## Repo-Struktur

Eigenständiges Git-Repo mit der Wurzel `/home/locutus010/claude/photohub/`, Arbeitszweig `main`.
(Bis 2026-12-11 lag Photohub als Unterverzeichnis im Repo `/home/locutus010/claude/`; die
Historie wurde per Subtree-Split übernommen, dort ist `photohub/` nur noch ausgeschlossen.)
Videohub liegt als Vorbild nebenan unter `/home/locutus010/claude/videohub/`.

## Befehle

```bash
~/.local/go/bin/go test ./...                       # Go-Tests (brauchen vips, vipsthumbnail, exiftool, ffmpeg mit libx265)
npm --prefix web ci && npm --prefix web test        # Vitest
npm --prefix web run build                          # baut web/dist (für den Server)
npm --prefix web run check                          # svelte-check
~/.local/go/bin/go run ./cmd/photohub               # Server starten (PH_*-Variablen, siehe unten)
docker compose build                                # Image photohub:dev, führt Tests mit aus
```

Tests mit Fremdwerkzeug schlagen ohne das Werkzeug fehl und überspringen sich nicht.
Installation lokal: `sudo apt-get install -y libvips-tools libimage-exiftool-perl ffmpeg libheif-plugin-libde265`
(`ffmpeg` mit libx265 erzeugt die HEIC-Testbilder, das libde265-Plugin lässt libvips sie lesen).

Umgebungsvariablen (alle optional): `PH_MEDIA_ROOT` (`/media`), `PH_DATA_DIR` (`/data`),
`PH_PORT` (`8080`), `PH_PASSWORD` (leer = Einrichtungsseite), `PH_SCAN_INTERVAL` (`1h`),
`PH_PREVIEW_WORKERS` (`4`), `PH_HEIC_CACHE` (`10GB`), `PH_VIPS`/`PH_VIPSTHUMBNAIL`/`PH_EXIFTOOL`
(Werkzeugpfade, sonst aus `PATH`).

## Paket-Schichtung

Untere Pakete kennen die oberen nicht:

```
cmd/photohub        Start, Verdrahtung, Unterbefehl `healthcheck`
internal/api        HTTP-Routen, SPA-Auslieferung
internal/auth       Ein-Passwort-Anmeldung, Sitzungen
internal/preview    Vorschaubild (vipsthumbnail), Warteschlange, HEIC→JPEG-Cache
internal/scan       Ordner einlesen, mit DB abgleichen
internal/places     Koordinaten → Stadt, Region, Land (eingebaute GeoNames-Liste)
internal/media      exiftool (EXIF), Fingerabdruck, Testbilder
internal/db         SQLite, Migrationen
internal/config     PH_*-Umgebungsvariablen
web/                Svelte-Oberfläche (Vite, Vitest, Leaflet, MapLibre für den Kartenhintergrund)
```

## Invarianten

- **Bildordner werden nie beschrieben**: unter `PH_MEDIA_ROOT` wird nichts geöffnet zum Schreiben,
  umbenannt oder gelöscht, auch kein `os.Chtimes` (im Container `:ro`).
- `vips`, `vipsthumbnail` und `exiftool` immer per `exec.Command` mit Argumentliste, nie über eine
  Shell; URLs tragen IDs, keine Pfade.
- **Löschbremse**: ist ein Wurzelordner leer oder nicht eingehängt, werden seine Bilder nicht
  alle als fehlend markiert.
- Formate: `.jpg .jpeg .png .webp .gif .heic .heif`; alles andere (RAW, Videos, Punkt-Dateien,
  `@eaDir`, `#recycle`, `.thumbnails`) wird übergangen.
- Vorschau: WebP, lange Kante 480 px, Ausrichtung angewandt. HEIC-Ansichtsbild: JPEG, erst bei
  Bedarf erzeugt, Cache begrenzt durch `PH_HEIC_CACHE`.
- **Drehung durch den Nutzer** steht nur in der Datenbank (`images.rotation`, Grad im Uhrzeigersinn,
  zusätzlich zur EXIF-Ausrichtung); der Browser dreht per CSS. Vorschau, HEIC-JPEG und
  `width`/`height` bleiben ungedreht. Jede Ansicht, die ein Bild zeigt, muss sie anwenden.
- **Karten sind englisch beschriftet**: Hintergrund nur über `addBaseMap` (`web/src/lib/basemap.ts`);
  `mapstyle.ts` schreibt den OpenFreeMap-Stil auf englische Namen um. Nie `name_en` verwenden.
- **Ortsnamen** berechnet `internal/places` ohne Internet; Koordinaten gehen dafür an keinen Dienst.
  Wer Ortsliste oder Zuordnung ändert, erhöht `places.Version`, dann ordnet der nächste Scan alle
  Bilder neu zu. Liste neu erzeugen: siehe Kopf von `internal/places/gen/main.go`. Der Suchindex
  `image_fts` enthält Name, Pfad, Tags und Ort; Änderungen daran immer mit `reindex`.
- **Sammeländerungen** nur über `POST /api/images/batch` (`db.ChangeImages`, eine Transaktion).
- Oberflächentexte, Logs und Fehlermeldungen deutsch, Code-Bezeichner englisch.

## Commits

Conventional Commits mit deutschem Betreff (`feat:`, `fix:`, `test:`, `chore:`, `docs:`).
**Kein `Co-Authored-By`-Trailer, kein Hinweis auf Claude.**

## Veröffentlichung

Das GitHub-Repo `locutus010/photohub` ist **öffentlich**. Nie `main` direkt pushen: Die Commits
tragen in `main` die private Mailadresse; sie wird nur im Exportzweig `export-github` auf die
GitHub-noreply-Adresse umgeschrieben, **nie in `main`**.

```bash
cd /home/locutus010/claude/photohub
# 1. Frischer Exportzweig
git branch -D export-github 2>/dev/null
git branch export-github main

# 2. Autor- und Committer-Adresse aller Commits auf export-github umschreiben (nur dieser Zweig)
git filter-branch -f --env-filter '
  export GIT_AUTHOR_EMAIL=locutus010@users.noreply.github.com
  export GIT_COMMITTER_EMAIL=locutus010@users.noreply.github.com
' export-github
git update-ref -d refs/original/refs/heads/export-github   # Sicherungs-Ref von filter-branch
git log --format='%ae %ce' export-github | sort -u          # darf nur die noreply-Adresse zeigen

# 3. Datenschutz-Prüfung über Baum und Commit-Texte; jeden Treffer ansehen
git grep -nIE '[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}|/home/|/mnt/|/volume[0-9]|192\.168\.|10\.[0-9]+\.[0-9]+\.|\.(lan|fritz\.box|home\.arpa)\b' export-github
git log --format=%B export-github | grep -nE '@|/home/|192\.168\.'
git ls-tree -r --name-only export-github | grep -iE '\.(jpe?g|png|webp|gif|heic|heif)$'   # nur erzeugte Testbilder, keine eigenen Fotos

# 4. Push (das Umschreiben ist deterministisch: bereits veröffentlichte Commits behalten ihre IDs,
#    ein normaler Push genügt; wird er abgewiesen, erst nachsehen statt zu erzwingen)
git push git@github.com:locutus010/photohub.git export-github:main
```

Erlaubt sind in Schritt 3 nur Platzhalter und die noreply-Adresse; alles andere (eigene
Mailadressen, Hostnamen, Zugangsdaten, private Pfade, echte Fotos) vorher in `main` entfernen und
den Exportzweig neu erzeugen.
