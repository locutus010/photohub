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

Das GitHub-Repo `locutus010/photohub` ist **öffentlich** und enthält **nur dieses
Unterverzeichnis** (Dateien auf oberster Ebene). Nachschieben über einen frischen Subtree-Split,
nie per gewöhnlichem `git push`. Die Commits tragen im Arbeitszweig die private Mailadresse; sie
wird nur im Exportzweig `export-github` auf die GitHub-noreply-Adresse umgeschrieben, **nie im
Arbeitszweig `photohub`**.

```bash
cd /home/locutus010/claude
# 1. Frischer Split
git branch -D export-github 2>/dev/null
git subtree split --prefix=photohub -b export-github

# 2. Autor- und Committer-Adresse aller Commits auf export-github umschreiben (nur dieser Zweig)
git filter-branch -f --env-filter '
  export GIT_AUTHOR_EMAIL=locutus010@users.noreply.github.com
  export GIT_COMMITTER_EMAIL=locutus010@users.noreply.github.com
' export-github
git update-ref -d refs/original/refs/heads/export-github   # Sicherungs-Ref von filter-branch
git log --format='%ae %ce' export-github | sort -u          # darf nur die noreply-Adresse zeigen

# 3. Datenschutz-Prüfung über Baum und Commit-Texte des Splits; jeden Treffer ansehen
git grep -nIE '[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}|/home/|/mnt/|/volume[0-9]|192\.168\.|10\.[0-9]+\.[0-9]+\.|\.(lan|fritz\.box|home\.arpa)\b' export-github
git log --format=%B export-github | grep -nE '@|/home/|192\.168\.'
git ls-tree -r --name-only export-github | grep -iE '\.(jpe?g|png|webp|gif|heic|heif)$'   # nur erzeugte Testbilder, keine eigenen Fotos

# 4. Push
git push git@github.com:locutus010/photohub.git export-github:main
```

Erlaubt sind in Schritt 3 nur Platzhalter und die noreply-Adresse; alles andere (eigene
Mailadressen, Hostnamen, Zugangsdaten, private Pfade, echte Fotos) vorher im Arbeitszweig
entfernen und neu splitten.
