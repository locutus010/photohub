# Photohub – Fotos drehen und Weltkarte

Ergänzt `2026-12-11-photohub-design.md`. „Weltkarte aller Bilder“ war dort ein Nicht-Ziel und ist
es mit diesem Entwurf nicht mehr. Vom Nutzer freigegeben am 2026-12-23.

## Ziel

1. Falsch liegende Fotos mit einem Klick aufrichten; Photohub merkt sich das.
2. Fotos über den Aufnahmeort wiederfinden.

## Drehen

- Knopf in der Kachel der Übersicht, sichtbar beim Darüberfahren, neben dem Favoritensymbol.
  Jeder Klick dreht um 90° im Uhrzeigersinn.
- Gespeichert wird in der Datenbank der Winkel im Uhrzeigersinn (0, 90, 180, 270), zusätzlich zur
  EXIF-Ausrichtung. Die Bilddatei, das Vorschaubild und das HEIC-Ansichtsbild bleiben unverändert.
- Die Drehung gilt in Übersicht, Bildansicht (auch beim Zoomen und Verschieben) und Diashow.
- Sie bleibt wie Bewertung und Favorit erhalten, wenn die Datei verschoben oder geändert wird.
- Die Kachel nimmt die neue Form an. Solange die Maus auf der Kachel steht, bleibt die Anordnung
  stehen, damit der Knopf bei mehreren Klicks nicht unter dem Zeiger wegspringt.
- Drehknopf auch in der Bildansicht: siehe `2026-12-23-zeitleiste-auswahl-orte-design.md`.

## Weltkarte

- „Alle“, „Favoriten“ und „Zuletzt angesehen“ haben einen Umschalter `Raster | Karte`. Ordner
  behalten nur das Raster. Die Karte hat eine eigene Adresse (`?map=1`).
- Suche, Tag- und Sternefilter gelten auch auf der Karte. Die Leiste nennt „312 von 1480 mit Ort“.
- Nahe Fotos stehen als Gruppen-Pin mit Anzahl. Ein Klick zoomt hinein, bis einzelne Pins
  erscheinen. Fotos vom exakt selben Ort fächern sich beim Klick auf.
- Ein Klick auf einen einzelnen Pin öffnet die gewohnte Bildansicht. Blättern und Diashow laufen
  durch die Fotos mit Ort. Nach dem Schließen steht derselbe Kartenausschnitt da.
- Die Karte beginnt so, dass alle Pins sichtbar sind, auch nach einer Filteränderung.
- Kartenhintergrund mit englischer Beschriftung (Nachtrag des Nutzers): Die Kacheln von
  openstreetmap.org zeigen nur die Landessprache, deshalb Vektorkarten von OpenFreeMap (MapLibre in
  Leaflet), geladen vom Browser. CARTO schied aus: Schlüssel nötig, Sprache nicht wählbar.

## Betrachtete Wege

| Frage | Gewählt | Verworfen |
|---|---|---|
| Wer dreht? | Der Browser dreht die Anzeige: sofort, kein Speicherplatz | Gedrehte Kopien auf dem Server: langsamer, mehr Cache |
| Viele Fotos an einem Ort | Gruppen-Pin mit Anzahl (Wahl des Nutzers) | Nur ausgewählte Pins: verschweigt weitere Fotos |
| Gruppieren | `leaflet.markercluster` im Browser | Eigenes Gruppieren auf dem Server: mehr Code, Anfrage je Zoomstufe |
