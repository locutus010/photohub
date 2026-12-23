# Photohub – Design

Stand: 2026-12-11 · Status: Entwurf zur Freigabe (nach Prüfung überarbeitet)

## 1. Absicht und Warum

Photohub ist eine selbst gehostete Bildbibliothek für den eigenen Heimserver. Sie läuft als
Docker-Container, bedient wird sie im Browser am PC.

**Warum:** Der Nutzer hat mit Videohub (`/home/locutus010/claude/videohub`) bereits eine
Videobibliothek, die genau so aussieht und sich so bedient, wie er es will. Photohub soll
**dasselbe für Bilder** sein. Gleiches Aussehen, gleiche Bedienung, gleicher Betrieb. Anders sind
nur die Bildansicht anstelle des Players, die EXIF-Angaben mit Karte und die Diashow.

**Erfolg heißt:** Wer Videohub kennt, findet sich in Photohub sofort zurecht. Der Nutzer stöbert
flüssig durch seine Bildordner, öffnet Bilder groß, sieht Aufnahmedaten und Aufnahmeort,
bewertet, taggt und favorisiert Bilder und lässt Ordner oder Suchergebnisse als Diashow laufen.
Das gilt auch für HEIC-Bilder vom iPhone.

## 2. Ziele

1. **Aussehen und Bedienung wie Videohub:** gleiche Seitenleiste (Favoriten, Zuletzt angesehen,
   Ordnerbaum), gleiche Werkzeugleiste (Suche, Filter, Tags, Sortierung, Fortschrittsanzeige),
   gleiche Galerie-Kacheln, gleiches dunkles Design, gleiche Anmeldung und Einrichtungsseite.
2. **Galerie:** endlos scrollend, **jedes Bild in seiner eigenen Form ohne Beschnitt** (Zeilen
   gleicher Höhe, Breite je nach Seitenverhältnis, wie bei Google Fotos; Entscheidung des
   Nutzers, siehe §8.5), Vorschaubild je Bild, Name, Sterne, Favoriten-Herz,
   Kennzeichen (z. B. Auflösung, „HEIC“, GPS-Symbol, wenn Koordinaten vorhanden).
3. **Bildansicht** als Ebene über der Galerie (wie der Player): Bild groß und eingepasst,
   ←/→ blättert durch die aktuelle Liste, Esc schließt, F schaltet Vollbild. Nach dem Schließen ist
   man an derselben Stelle der Galerie.
4. **Seitenleiste in der Bildansicht** (wie die Player-Seitenleiste in Videohub): Sterne, Favorit,
   Tags bearbeiten (mit Vorschlägen), darunter **Details mit EXIF** und, wenn das Bild
   GPS-Koordinaten hat, eine **Karte (OpenStreetMap) mit Markierung**.
5. **EXIF auslesen** beim Einlesen: mindestens Aufnahmedatum, Kamerahersteller und -modell,
   Objektiv, Blende, Belichtungszeit, ISO, Brennweite, Blitz, Ausrichtung, Breite/Höhe,
   GPS-Breite/-Länge (und Höhe, falls vorhanden).
6. **Favoriten, Sterne (1–5), Tags** pro Bild, wie bei Videohub.
7. **Suche über alle Ordner** nach Dateiname, Ordnerpfad und Tags, kombinierbar mit Filtern
   (Sterne, Favorit, Tag, Ordner).
8. **Sortierung:** Name, Aufnahmedatum, Dateidatum, Bewertung, zuletzt angesehen.
9. **Zuletzt angesehen:** eigene Liste (ein Bild gilt als angesehen, wenn es in der Bildansicht
   geöffnet wurde).
10. **Diashow** (siehe §8.6).
11. **Formate:** JPEG, PNG, WebP, GIF, **HEIC/HEIF**.
12. **App-Gefühl** wie Videohub: kein Neuladen bei Ordnerwechsel, Suche oder Filter; Zustand in
    der URL (Zurück/Vor und Lesezeichen funktionieren); Sterne, Favorit und Tags ändern sich
    sofort (optimistisch).
13. **Ein Passwort** als Zugangsschutz.

## 3. Nicht-Ziele

- **RAW-Formate** (CR2, NEF, ARW, DNG usw.) werden nicht unterstützt (Vorgabe des Nutzers);
  solche Dateien werden beim Einlesen übergangen.
- Videos in den Bildordnern (z. B. Handy-Clips, Live-Photo-Videoteil) werden übergangen; dafür
  gibt es Videohub.
- Mehrere Benutzer, Zugriff von außerhalb des Heimnetzes, TLS.
- Gesichtserkennung, Objekterkennung, Alben, Zeitleiste, Teilen,
  Hochladen, Bildbearbeitung, Schreiben von Metadaten in die Dateien.
  (Drehen und Weltkarte kamen später dazu: `2026-12-23-drehen-weltkarte-design.md`.)
- Verwalten der Dateien selbst: Photohub benennt nicht um, verschiebt nicht, löscht nicht.
- Offline-Karten. Die Karte braucht Internet im Browser.
- Mobile Apps.

## 4. Anti-Ziele (wäre ein Fehlschlag, auch wenn es technisch läuft)

- **Photohub verändert Bilddateien.** Bildordner werden nur lesend eingebunden (`:ro`).
- **Es sieht anders aus oder bedient sich anders als Videohub**, ohne dass das für Bilder nötig ist.
- **Es wird überladen.** Jede Funktion über §2 hinaus braucht einen ausdrücklichen Wunsch.
- **Es fühlt sich träge an**, auch bei großen Sammlungen (Annahme: bis ca. 100 000 Bilder).
- **Bilder erscheinen gedreht** (EXIF-Ausrichtung wird überall beachtet: Vorschau, Ansicht,
  Diashow).
- **Die Galerie ist unbenutzbar, bis alle Vorschauen erzeugt sind.**

## 5. Rahmenbedingungen

| Punkt | Wert |
|---|---|
| Server | derselbe wie für Videohub (Intel i5-10600KF, keine iGPU); Photohub braucht keine GPU |
| Sammlung | Größe nicht genannt; ausgelegt auf bis ca. 100 000 Bilder (Annahme, siehe §9) |
| Formate | JPEG, PNG, WebP, GIF, HEIC/HEIF; kein RAW |
| Nutzer | einer, nur im Heimnetz |
| Client | Chrome, Edge oder Firefox am PC; der Browser hat Internet (für die Kartenkacheln) |
| Betrieb | Docker, Compose für Portainer, Image `ghcr.io/locutus010/photohub` wie bei Videohub |
| Repo | Unterverzeichnis `photohub/` im Repo `/home/locutus010/claude/`, Branch `photohub`; später öffentliches GitHub-Repo `locutus010/photohub` per Subtree-Split (wie Videohub) |

## 6. Lösungswege (Approaches)

Gemeinsam: Kopie des Videohub-Codes als Ausgangspunkt (Go-Server mit eingebetteter
Svelte-Oberfläche, SQLite, Auth, Scanner mit Fingerabdruck und Löschbremse, Galerie, Layout),
die dann für Bilder umgebaut wird. Keine gemeinsame Bibliothek zwischen beiden Projekten: Beide
Repos sollen eigenständig und öffentlich sein, eine Kopie ist einfacher.

| Weg | Bildverarbeitung und EXIF | Abwägung |
|---|---|---|
| **1** | **libvips (`vips`/`vipsthumbnail`) und `exiftool` als Fremdprozesse** | **Gewählt.** Deckt HEIC und EXIF (auch in HEIC) zuverlässig ab; gleiches Muster wie ffmpeg in Videohub. Image etwas größer (exiftool braucht Perl). |
| 2 | Alles in Go (Go-EXIF-Bibliothek, Go-Bilddekodierung) | Kleineres Image, aber HEIC geht nicht ohne C-Bibliothek und die Go-EXIF-Bibliotheken lesen HEIC schlecht. Fällt praktisch aus. |
| 3 | ffmpeg für Vorschauen + Go-EXIF-Bibliothek | ffmpeg setzt gekachelte iPhone-HEICs nur unzuverlässig zusammen; dazu das EXIF-Problem von Weg 2. |

**Entscheidung des Nutzers:** Weg 1.

## 7. Vom Nutzer entschieden

- Aussehen und Bedienung genau wie Videohub; Abweichungen nur, wo Bilder es erfordern.
- EXIF in den Details der Seitenleiste der Bildansicht (dort, wo auch Tags gesetzt werden).
- Karte mit den GPS-Koordinaten in dieser Seitenleiste, mit OpenStreetMap.
- Kein RAW; HEIC wird unterstützt.
- Diashow wie in §8.6 beschrieben.
- Weg 1 (libvips + exiftool).
- Galerie-Kacheln in der Form des jeweiligen Bildes, ohne Beschnitt (statt der 16:9-Kacheln von
  Videohub, die Hochkantbilder stark beschneiden würden).

## 8. Entwurf

### 8.1 Gesamtbild

```
Browser (Svelte-App, Leaflet für die Karte)
   │  JSON-REST  +  Bilder (Original bzw. umgewandelt)  +  Vorschaubilder
   ▼
Go-Server (ein Programm)
   ├─ HTTP: API, ausgelieferte Svelte-App, Bildauslieferung
   ├─ Scanner: liest Bildordner ein, erkennt neu/geändert/fehlend, liest EXIF (exiftool)
   ├─ Job-Warteschlange: Vorschaubilder und HEIC-Umwandlung (libvips, CPU)
   └─ SQLite
Dateisystem
   ├─ /media/...   Bildordner, nur lesend; jedes direkte Unterverzeichnis = Wurzelordner
   └─ /data        Datenbank, Vorschau-Cache, umgewandelte HEIC-Bilder
```

Paket-Schichtung wie Videohub, mit diesen Änderungen:

- `internal/playback` entfällt.
- `internal/media` enthält statt ffprobe den Aufruf von exiftool und dessen Auswertung,
  Fingerabdruck wie gehabt, Testbilder statt Testvideos.
- `internal/preview` erzeugt Vorschaubilder und HEIC-Ansichtsbilder mit libvips.
- `internal/config` mit Präfix `PH_` statt `VH_`.

### 8.2 Einlesen (Scanner)

- Wie Videohub: Wurzelordner = direkte Unterverzeichnisse von `PH_MEDIA_ROOT`, Identität über
  Pfad plus Fingerabdruck (Größe + Hash über Anfang und Ende), fehlende Dateien werden markiert
  statt gelöscht, Löschbremse bei leerem/nicht eingehängtem Wurzelordner, Scan beim Start, auf
  Knopfdruck und periodisch.
- Erkannte Endungen (Groß-/Kleinschreibung egal): `.jpg .jpeg .png .webp .gif .heic .heif`.
  Alles andere wird übergangen, auch RAW und Videos.
- Versteckte Dateien und Ordner (Name beginnt mit `.`) sowie typische Systemordner
  (`@eaDir`, `#recycle`, `.thumbnails`) werden übergangen.
- EXIF per `exiftool -json -n` (numerische Werte), stapelweise für viele Dateien je Aufruf, damit
  Perl nicht für jedes Bild neu startet. Aufruf per `exec.Command` mit Argumentliste.
- **Aufnahmedatum:** `DateTimeOriginal`, sonst `CreateDate`, sonst leer. Ist es leer, wird beim
  Sortieren nach Aufnahmedatum das Dateidatum ersatzweise verwendet. Zeitzone: wie in der Datei
  angegeben (`OffsetTimeOriginal`), sonst als Ortszeit ohne Umrechnung gespeichert und angezeigt.
- **Breite/Höhe** werden nach Anwendung der EXIF-Ausrichtung gespeichert (hochkant bleibt
  hochkant).
- Fehler beim Lesen (kaputte Datei, exiftool-Fehler) werden je Bild gespeichert und in den
  Details angezeigt, wie `probe_error` bei Videohub. Das Bild bleibt in der Galerie.

### 8.3 Vorschaubilder und Ansichtsbilder

- **Vorschaubild** für die Galerie: mit `vipsthumbnail`, Ausrichtung angewandt, als WebP, so
  groß, dass Kacheln auf einem hochauflösenden Bildschirm scharf sind (Größe Sache des
  Umsetzers, Richtwert lange Kante ca. 480 px). Erzeugt in der Hintergrund-Warteschlange wie bei
  Videohub; fehlende Vorschauen zeigen einen Platzhalter und erscheinen, sobald sie fertig sind.
  Fortschritt in der Oberfläche sichtbar (wie „⏳ 312 offen“).
- **Ansichtsbild:**
  - JPEG, PNG, WebP, GIF: Der Browser bekommt das **Original** (mit HTTP-Range, Caching-Header).
    Browser wenden die EXIF-Ausrichtung bei `<img>` selbst an.
  - HEIC/HEIF: Der Server erzeugt ein JPEG in voller Auflösung (Ausrichtung angewandt, hohe
    Qualität) **erst bei Bedarf**: wenn das Bild geöffnet wird, dazu die Nachbarbilder in der
    Ansicht und das nächste Bild der Diashow (Vorab-Anforderung durch die Oberfläche). Die
    Anfrage wartet, bis das JPEG fertig ist (Richtwert unter 1 s). Gleichzeitige Anfragen für
    dasselbe Bild lösen nur eine Umwandlung aus.
  - Der Zwischenspeicher für diese JPEGs hat eine **Obergrenze** (`PH_HEIC_CACHE`, Vorgabe
    10 GB); wird sie überschritten, werden die am längsten nicht abgerufenen zuerst gelöscht.
    *(Entscheidung des Umsetzers nach der Prüfung: Vorab-Umwandlung aller HEICs würde bei großen
    Sammlungen mehrere hundert GB belegen.)* Die Fortschrittsanzeige zählt nur Vorschaubilder.
- Animierte GIFs laufen in der Ansicht; das Vorschaubild ist das erste Bild.
- Bei HEIC-Dateien mit mehreren Bildern (Serien, Tiefenkarte) wird nur das Hauptbild gezeigt.
- Cache-Pfade enthalten die Bild-ID, keine Originalpfade. Wird ein Bild verändert (Größe/Datum
  anders), werden Vorschau und Ansichtsbild neu erzeugt.

### 8.4 Datenmodell (SQLite)

- `images`: ID, Wurzelordner, relativer Pfad, Ordner, Name, Größe, Änderungszeit, Fingerabdruck,
  Format, Breite, Höhe, Ausrichtung, Aufnahmedatum (Text wie in der Datei + sortierbarer Wert),
  Kamerahersteller, Kameramodell, Objektiv, Blende, Belichtungszeit, ISO, Brennweite, Blitz,
  GPS-Breite, GPS-Länge, GPS-Höhe, EXIF-Fehler, fehlt, Vorschau-Status, Vorschau-Fehler,
  Sterne, Favorit, zuletzt angesehen am.
- `tags`, `image_tags`, `settings`, `sessions` wie bei Videohub.
- Volltextsuche wie bei Videohub (FTS5, Trigram) über Name, Pfad und Tags.
- Kein Feld für Abspielposition oder „gesehen“.

### 8.5 Oberfläche

Grundlage ist die Videohub-Oberfläche. Komponenten werden übernommen und umbenannt
(`VideoCard` → `ImageCard`, `PlayerOverlay` → `ViewerOverlay`); Aussehen, Farben, Abstände und
Verhalten bleiben gleich.

```
┌──────────────────────────────────────────────────────────────────┐
│ Photohub   [ Suche … ]    ★ Filter ▾   Tags ▾   ▶ Diashow  ⏳ 312 │
├───────────────┬──────────────────────────────────────────────────┤
│ ▸ Favoriten   │ Urlaub / Italien 2024                  Sort: ▾   │
│ ▸ Zuletzt     │ ┌──────┐ ┌──────┐ ┌──────┐ ┌──────┐ ┌──────┐     │
│               │ │      │ │      │ │      │ │      │ │      │     │
│ ▾ Urlaub      │ └──────┘ └──────┘ └──────┘ └──────┘ └──────┘     │
│   ▸ Italien   │ IMG_0412.heic …                                  │
│ ▸ Familie     │ ★★★★☆ ♥  HEIC  📍                                 │
└───────────────┴──────────────────────────────────────────────────┘
```

**Galerie-Anordnung:** Zeilen gleicher Höhe (Richtwert ca. 220 px), in denen jedes Bild in
seinem Seitenverhältnis erscheint; die Zeile wird auf die volle Breite gestreckt (letzte Zeile
nicht). Breite und Höhe (nach Ausrichtung) kommen deshalb mit jedem Listeneintrag; Bilder ohne
bekannte Maße werden als 4:3 angenommen. Das Gittermodell aus `gallery.ts`/`Gallery.svelte` wird
dafür umgebaut; endloses Scrollen, Nachladen und das Erhalten der Scrollposition bleiben wie bei
Videohub. Die Anordnung wird bei Größenänderung des Fensters neu berechnet. Das Vorschaubild
muss deshalb unbeschnitten sein (lange Kante ca. 480 px reicht für 220 px Zeilenhöhe auf
hochauflösenden Bildschirmen).

**Bildansicht** (Ebene über der Galerie, Seitenleiste ein-/ausklappbar wie im Videohub-Player,
Zustand bleibt über Bilder hinweg erhalten):

```
┌───────────────────────────────────────────────┬──────────────────┐
│ ✕   IMG_0412.heic           3 / 128   ▶ Diashow│ ★★★★☆  ♥         │
│                                               │ Tags: [Strand ×] │
│  ‹                                         ›  │       [+ Tag …]  │
│               (Bild eingepasst)               │ ── Details ──    │
│                                               │ 14.08.2024 18:32 │
│                                               │ Apple iPhone 15  │
│                                               │ f/1.8 · 1/250 s  │
│                                               │ ISO 80 · 6,9 mm  │
│                                               │ 4032 × 3024      │
│                                               │ 2,1 MB · HEIC    │
│                                               │ ┌──────────────┐ │
│                                               │ │  Karte (OSM) │ │
│                                               │ └──────────────┘ │
│                                               │ 44,4123, 8,9321  │
└───────────────────────────────────────────────┴──────────────────┘
```

- Blättern mit ←/→ und Pfeilknöpfen durch die **aktuelle Galerie-Liste** (Ordner, Suche,
  Filter, Favoriten, Zuletzt angesehen), in deren Sortierung. Ist die Liste noch nicht ganz
  geladen, wird beim Blättern nachgeladen. Nachbarbilder werden vorab geladen.
- Tastenkürzel: ←/→ blättern, Esc schließen, F Vollbild, Leertaste startet die Diashow ab diesem
  Bild. Tastenkürzel greifen nicht, während ein Eingabefeld (Tag) den Fokus hat.
- Zoom: Klick bzw. Mausrad zoomt in Originalgröße, Ziehen verschiebt. (Einfache Umsetzung
  genügt.)
- Details zeigen nur Felder, die vorhanden sind. Fehlt GPS, entfällt die Karte samt Überschrift.
- **Karte:** Leaflet mit OpenStreetMap-Kacheln
  (`https://tile.openstreetmap.org/{z}/{x}/{y}.png`), Markierung am Aufnahmeort, Zoomstufe ca. 13,
  Pflicht-Namensnennung „© OpenStreetMap-Mitwirkende“. Klick auf die Koordinaten öffnet den Ort
  auf openstreetmap.org in einem neuen Tab. Die Kacheln lädt der Browser direkt bei OSM (nicht
  über den Server); ohne Internet bleibt die Kartenfläche leer, die Koordinaten stehen trotzdem
  da. Leaflet wird mitgebündelt, nicht von einem CDN geladen.

### 8.6 Diashow

- Start über den Knopf in der Werkzeugleiste (ab dem ersten Bild der aktuellen Liste) oder in der
  Bildansicht (ab dem geöffneten Bild).
- Zeigt die **aktuelle Galerie-Liste** in deren Sortierung, optional in **zufälliger
  Reihenfolge** (Schalter).
- Vollbild, schwarzer Hintergrund, Bild eingepasst, Seitenleiste ausgeblendet, Bedienelemente
  blenden sich nach kurzer Zeit ohne Mausbewegung aus.
- Anzeigedauer **5 s** als Vorgabe, wählbar 3 / 5 / 10 / 20 s; Wahl und Zufallsschalter werden im
  Browser gemerkt.
- Sanfte Überblendung zwischen Bildern. Das nächste Bild wird vorab geladen; ist es zum
  Wechselzeitpunkt noch nicht da, wartet die Diashow darauf, statt ein halbes Bild zu zeigen.
- Leertaste pausiert/fortsetzen, ←/→ blättert (der Zeitgeber beginnt neu), Esc beendet. Nach dem
  Ende steht die Bildansicht auf dem zuletzt gezeigten Bild.
- Am Ende der Liste beginnt sie von vorn (Endlosschleife).
- Bilder, die in der Diashow gezeigt werden, zählen **nicht** als „zuletzt angesehen“ (sonst
  füllt eine Diashow die Liste mit allem).
- Der Bildschirm soll während der Diashow nicht in den Ruhezustand gehen (Wake Lock, wo der
  Browser es kann).

### 8.7 Zugang

Wie Videohub: ein Passwort (Umgebungsvariable oder Einrichtungsseite), Hash, Sitzungs-Cookie,
Bremse gegen Durchprobieren, alle API- und Bildanfragen brauchen eine Sitzung.

### 8.8 Betrieb

- Image `ghcr.io/locutus010/photohub`, gebaut wie bei Videohub per GitHub Actions bei jedem Push
  auf `main` (`:latest`) und bei Releases (`X.Y.Z`, `X.Y`); nur `linux/amd64`.
- Mehrstufiges Dockerfile wie bei Videohub: Svelte bauen und testen, Go bauen, Go-Tests in einer
  Stufe mit denselben `vips`- und `exiftool`-Versionen wie zur Laufzeit; rote Tests = kein Image.
  Laufzeit: Debian slim mit `libvips-tools`, `libheif` (mit HEVC-Dekoder) und
  `libimage-exiftool-perl`. **Keine GPU, kein `deploy:`-Block.**
- `compose.yaml` (baut aus dem Quellbaum) und `compose.release.yaml` (Image für Portainer), je
  Wurzelordner eine `:ro`-Zeile, Datenordner mit UID 10001 wie bei Videohub, Port 8080.
- Healthcheck-Unterbefehl, klare Meldung bei nicht beschreibbarem Datenordner, sauberes Beenden,
  wie bei Videohub.
- Umgebungsvariablen: `PH_MEDIA_ROOT` (`/media`), `PH_DATA_DIR` (`/data`), `PH_PORT` (`8080`),
  `PH_PASSWORD`, `PH_SCAN_INTERVAL` (`1h`), `PH_PREVIEW_WORKERS` (Vorgabe Sache des Umsetzers),
  `PH_HEIC_CACHE` (`10GB`), `PH_VIPS`, `PH_VIPSTHUMBNAIL`, `PH_EXIFTOOL` (Pfade, sonst aus `PATH`).
- README und CLAUDE.md nach dem Muster von Videohub (deutsch), ohne GPU-Abschnitte.
- Oberflächentexte, Logs und Fehlermeldungen deutsch, Code-Bezeichner englisch.
- Commits: Conventional Commits mit deutschem Betreff, **ohne `Co-Authored-By`-Trailer und ohne
  Hinweis auf Claude**.

## 9. Dem Umsetzer überlassen

- Genaue Vorschaugröße, WebP-/JPEG-Qualität, Anzahl paralleler Jobs.
- Seitengröße der Galerie-Abfragen und Index-Auswahl für große Sammlungen.
- Ob Debian bookworm oder trixie als Laufzeitbasis; Voraussetzung ist, dass libvips dort
  HEIC (HEVC) dekodiert, auch als Raster aus Kacheln (`grid`), wie iPhones es schreiben.
- **Test-HEICs werden selbst erzeugt** (Entscheidung des Nutzers; es gibt kein echtes
  iPhone-HEIC zum Testen). Mindestens ein einfaches HEIC und, falls die verfügbare
  `heif-enc`-Version es kann, ein gekacheltes HEIC; dazu EXIF mit Ausrichtung ≠ 1 und
  erfundenen GPS-Koordinaten (per exiftool). Erzeugung im Test oder als kleine Datei im Repo,
  ohne private Metadaten. Restrisiko: echte iPhone-HEICs werden erst im Einsatz geprüft.
- Umsetzung von Zoom und Überblendung im Detail.
- Teststrategie im Einzelnen. Erwartet: Tests für Scanner (Endungen, Übergehen, Löschbremse),
  EXIF-Auswertung (Datum, GPS mit Vorzeichen, fehlende Felder), Ausrichtung, Datenmodell, API,
  Diashow-Logik (Reihenfolge, Zufall, Warten auf Laden) und Blättern über Seitengrenzen.
- Annahme zur Sammlungsgröße (bis ca. 100 000 Bilder) ist vom Nutzer nicht bestätigt; die Galerie
  muss bei dieser Größe flüssig bleiben.
