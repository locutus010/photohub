# Photohub

Selbst gehostete Bildbibliothek für den Browser: Ordner einlesen, Galerie mit Vorschaubildern,
Bildansicht mit EXIF-Details, Zoom und Karte, Diashow. Ein Nutzer, ein Passwort. Die Bildordner
werden nie verändert. Eine Grafikkarte ist nicht nötig; alles läuft auf dem Prozessor.

Unterstützt werden JPEG, PNG, WebP, GIF und HEIC/HEIF. **RAW-Formate werden nicht unterstützt.**

## Voraussetzungen

- Docker mit Compose.

## Bildordner einbinden

Jedes direkte Unterverzeichnis von `/media` im Container ist ein Wurzelordner; sein Name ist der
Anzeigename. In `compose.yaml` bzw. `compose.release.yaml` steht je Wurzelordner eine Zeile:

```yaml
volumes:
  - /srv/photohub/data:/data
  - ${PH_MEDIA_FOTOS:-/srv/fotos}:/media/Fotos:ro
  - /srv/urlaub:/media/Urlaub:ro
```

Der Host-Pfad links ist frei wählbar (oder per `PH_MEDIA_FOTOS` in einer `.env`). `:ro` bleibt
stehen: Photohub schreibt dort ohnehin nie, der Schreibschutz macht es zusätzlich sicher.

Der Container läuft als Nutzer mit **UID 10001**. Die Bilder müssen für ihn lesbar sein (Dateien
mindestens `o+r`, Verzeichnisse `o+rx`, oder Gruppe/ACL für UID 10001), sonst erscheinen sie mit
Lesefehler bzw. gar nicht.

Der Datenordner (`/data`, Datenbank, Vorschaubilder, HEIC-Cache) muss ihm **gehören**, einmalig
am Host:

```bash
mkdir -p /srv/photohub/data
chown -R 10001:10001 /srv/photohub/data
```

Fehlt das, bricht der Start mit „Datenordner /data ist nicht beschreibbar“ und genau diesem
Hinweis ab.

Der Port im Container ist immer 8080. Ist 8080 am Host belegt, nur die linke Seite ändern:
`"8888:8080"` → erreichbar unter `http://<Host>:8888`.

## Starten

Aus dem Quellbaum (baut das Image, führt dabei alle Tests aus):

```bash
docker compose up -d --build
```

Aus dem veröffentlichten Image `ghcr.io/locutus010/photohub`: `compose.release.yaml` verwenden
(`docker compose -f compose.release.yaml up -d`).

### Portainer

Stacks, Web editor: Inhalt von `compose.release.yaml` einfügen, Host-Pfade der Bildordner
anpassen, Umgebungsvariablen (siehe unten) im Stack setzen, Deploy. Das Image `:latest` wird bei
jedem Push auf `main` automatisch neu gebaut; zum Aktualisieren im Stack „Re-pull image“ und neu
ausrollen. Wer nur bewusst aktualisieren will, trägt eine feste Release-Marke ein, z. B. `:0.1.0`.

## Erster Start

Die Oberfläche ist unter `http://<Host>:8080` erreichbar. Ist `PH_PASSWORD` nicht gesetzt, fragt
eine Einrichtungsseite beim ersten Aufruf nach dem Passwort; alternativ `PH_PASSWORD` setzen.

Danach liest Photohub die Ordner ein und erzeugt Vorschaubilder. Bei großen Sammlungen dauert
dieser erste Durchlauf eine Weile (mit `PH_PREVIEW_WORKERS` Bildern gleichzeitig). Die Bibliothek
ist währenddessen schon benutzbar: der Scan trägt die Bilder in Stapeln zu 200 ein, die Galerie
füllt sich also nach und nach (neu laden zeigt den aktuellen Stand), und fehlende Vorschauen
erscheinen, sobald sie erzeugt sind. Wird der Server mittendrin neu gestartet, bleiben die schon
eingetragenen Bilder erhalten. Spätere Scans erzeugen nur Neues.

## Drehen

In der Übersicht erscheint beim Darüberfahren neben dem Favoritensymbol ein Drehknopf; jeder Klick
dreht um 90° nach rechts. Photohub merkt sich die Drehung in seiner Datenbank und zeigt das Bild
überall so an. Die Bilddatei bleibt unverändert, andere Programme sehen die Drehung also nicht.

## Zeitleiste

`Zeitleiste` gliedert jede Ansicht nach Aufnahmemonat, neueste zuerst. Die Leiste am rechten Rand
springt per Klick, Ziehen oder Pfeiltasten zu einem Monat. Bilder ohne Aufnahmedatum stehen am Ende.

## Mehrere Bilder ändern

Der Kreis oben rechts in der Kachel wählt ein Bild aus, Umschalt-Klick den Bereich bis dorthin. Die
Leiste unten bewertet, setzt Favoriten, dreht und vergibt oder entfernt Tags für alle ausgewählten
Bilder. „Alle auswählen“ meint alle Treffer der Ansicht. Rückgängig machen lässt sich das nicht; ab
100 Bildern fragt Photohub deshalb nach.

## Alben

Ein Album sammelt Bilder quer über alle Ordner, etwa „Japan 2024“. „+“ in der Seitenleiste legt es an;
gefüllt wird es über die Mehrfachauswahl mit „Zu Album …“. Im Album entfernt „Aus Album entfernen“ die
ausgewählten Bilder wieder. Alben stehen nur in der Datenbank: Weder das Entfernen noch das Löschen
eines Albums löscht Fotos. Ein Bild kann in mehreren Alben sein.

## Orte

Aus den GPS-Daten ermittelt Photohub Stadt, Region und Land, ohne Internet und ohne die Koordinaten
weiterzugeben. Die Suche findet deutsche und englische Namen („München“, „Munich“, „Japan“), der
Filter „Alle Orte“ listet Länder und Städte. Maßgeblich ist der nächste Ort; nahe einer Grenze kann
das Nachbarland herauskommen. Die Ortsliste stammt von [GeoNames](https://www.geonames.org)
([CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)), gekürzt und umgeformt.

## Karte

„Alle“, „Favoriten“, „Zuletzt angesehen“ und Alben lassen sich mit `Karte` auf eine Weltkarte umschalten. Nahe Bilder stehen dort als Gruppe mit Anzahl; beim Hineinzoomen teilt sie sich in
einzelne Pins. Darüberfahren zeigt eine Vorschau, ein Klick öffnet das Bild. Bilder ohne GPS-Daten fehlen auf der Karte.

Die Karte in der Bildansicht zeigt den Aufnahmeort des einzelnen Bildes. Beide Karten brauchen
**Internet im Browser**: Den Kartenhintergrund lädt der Browser direkt von openfreemap.org
(OpenStreetMap-Daten, kein Schlüssel nötig) und zeichnet ihn mit WebGL. Orte sind weltweit englisch
beschriftet; was es nur in anderer Schrift gibt, bleibt ohne Namen. Ohne Internetzugang im Browser
bleibt der Hintergrund leer; alles andere funktioniert.

## Umgebungsvariablen

Alle optional.

| Variable | Standard |
|---|---|
| `PH_MEDIA_ROOT` | `/media` (jedes direkte Unterverzeichnis ist ein Wurzelordner) |
| `PH_DATA_DIR` | `/data` |
| `PH_PORT` | `8080` (Port im Container; am Host stattdessen das Port-Mapping ändern) |
| `PH_PASSWORD` | leer (dann Einrichtungsseite) |
| `PH_SCAN_INTERVAL` | `1h` |
| `PH_PREVIEW_WORKERS` | `4` |
| `PH_HEIC_CACHE` | `10GB` (Obergrenze für den Cache der aus HEIC erzeugten JPEG-Ansichtsbilder) |
| `PH_VIPS` / `PH_VIPSTHUMBNAIL` / `PH_EXIFTOOL` | `vips`, `vipsthumbnail`, `exiftool` aus `PATH` |

## Entwicklung

Siehe `CLAUDE.md`. Kurz: `go test ./...`, `npm --prefix web test`, `npm --prefix web run build`.
Die Go-Tests brauchen `vips`, `exiftool` und `ffmpeg` (mit libx265) im `PATH` sowie das
libheif-Plugin für HEVC (Debian: `libvips-tools libimage-exiftool-perl ffmpeg
libheif-plugin-libde265`). Gegen das Image: `docker build --target test -t photohub-test .`.
