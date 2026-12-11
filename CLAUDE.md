# CLAUDE.md

Photohub: selbst gehostete Bildbibliothek. Go-Server mit eingebetteter Svelte-Oberfläche
(`web/dist` per `//go:embed`), SQLite, libvips (`vips`, `vipsthumbnail`) und `exiftool` als
Fremdprozesse. Aussehen und Bedienung wie Videohub. Entwurf und Plan: `docs/superpowers/`.

## Repo-Struktur

Die Git-Repo-Wurzel ist `/home/locutus010/claude/`, nicht dieses Verzeichnis. Befehle laufen in
`/home/locutus010/claude/photohub/`; Git-Pfade sind relativ zur Wurzel (`photohub/internal/…`).
Branch: `photohub`.

## Befehle

```bash
~/.local/go/bin/go test ./...                       # Go-Tests (brauchen vips, vipsthumbnail, exiftool, heif-enc)
npm --prefix web ci && npm --prefix web test        # Vitest
npm --prefix web run build                          # baut web/dist (für den Server)
npm --prefix web run check                          # svelte-check
~/.local/go/bin/go run ./cmd/photohub               # Server starten (PH_*-Variablen, siehe unten)
docker compose build                                # Image photohub:dev, führt Tests mit aus
```

Tests mit Fremdwerkzeug schlagen ohne das Werkzeug fehl und überspringen sich nicht.
Installation lokal: `sudo apt-get install -y libvips-tools libimage-exiftool-perl libheif-examples`.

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
internal/media      exiftool (EXIF), Fingerabdruck, Testbilder
internal/db         SQLite, Migrationen
internal/config     PH_*-Umgebungsvariablen
web/                Svelte-Oberfläche (Vite, Vitest, Leaflet)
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
- Oberflächentexte, Logs und Fehlermeldungen deutsch, Code-Bezeichner englisch.

## Commits

Conventional Commits mit deutschem Betreff (`feat:`, `fix:`, `test:`, `chore:`, `docs:`).
**Kein `Co-Authored-By`-Trailer, kein Hinweis auf Claude.**

## Veröffentlichung

Das GitHub-Repo `locutus010/photohub` enthält **nur dieses Unterverzeichnis** (Dateien auf
oberster Ebene). Nachschieben über einen frischen Subtree-Split, nicht per gewöhnlichem
`git push`. Vor jedem Push prüfen, dass nichts Privates enthalten ist (Mailadressen,
Zugangsdaten, Server-Adressen, eigene Bilder).

```bash
cd /home/locutus010/claude
git branch -D export-github 2>/dev/null
git subtree split --prefix=photohub -b export-github
git push git@github.com:locutus010/photohub.git export-github:main
```
