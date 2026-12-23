# Photohub – Alben

Ergänzt `2026-12-11-photohub-design.md`; Alben waren dort ein Nicht-Ziel. Vom Nutzer gewünscht am
2026-12-23: eigene Sammlungen quer über alle Ordner, etwa „Japan 2024“.

## Verhalten

- Die Seitenleiste führt zwischen den festen Ansichten und den Ordnern alle Alben alphabetisch mit
  Anzahl. „+“ legt ein leeres Album an und öffnet es.
- Ein Album ist eine Ansicht wie „Favoriten“, mit eigener Adresse (`/album/3`), Raster, Zeitleiste
  und Karte; Suche, Filter, Diashow und Mehrfachauswahl gelten darin. Vorgabe ist die Reihenfolge der
  Aufnahme, älteste zuerst.
- Gefüllt wird es über die Auswahlleiste: „Zu Album …“ nennt alle Alben und „Neues Album …“. In
  einem Album entfernt „Aus Album entfernen“ die ausgewählten Bilder daraus.
- Umbenennen und Löschen stehen neben dem Titel. Löschen fragt nach; die Fotos bleiben erhalten.
- Namen sind eindeutig, ohne Beachtung der Groß- und Kleinschreibung (bei Umlauten zählt sie).
- Ein Bild kann in mehreren Alben sein. Verschobene Dateien bleiben in ihren Alben, fehlende werden
  nicht gezählt und kehren mit der Datei zurück.

## Speicherung

Nur in der Datenbank (`albums`, `album_images`); Bilddateien bleiben unberührt. Nummern gelöschter
Alben werden nicht wiederverwendet, damit ein altes Lesezeichen kein fremdes Album zeigt.

## Betrachtete Wege

| Frage | Gewählt | Verworfen |
|---|---|---|
| Eigene Tabelle oder Tags | Eigene Tabelle | Tags mit Präfix: vermischt Eigenschaft und Sammlung, erscheint im Tag-Filter |
| Füllen | Auswahlleiste, auch für ein einzelnes Bild | Ziehen auf die Seitenleiste: auf dem Handy unbrauchbar |
| Reihenfolge | Sortierung wie überall | Von Hand sortieren: viel Aufwand, bei Reisen passt die Aufnahmezeit |
