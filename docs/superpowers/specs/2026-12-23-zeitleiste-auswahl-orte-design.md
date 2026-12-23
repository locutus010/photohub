# Photohub – Zeitleiste, Mehrfachauswahl, Ortsnamen

Ergänzt `2026-12-11-photohub-design.md` und `2026-12-23-drehen-weltkarte-design.md`. Umfang vom
Nutzer gewählt am 2026-12-23, dazu die Vorschau am Karten-Pin und der Drehknopf in der Bildansicht.

## Ziel

Fotos über Zeit und Ort wiederfinden und viele auf einmal ordnen.

## Drehknopf in der Bildansicht

- Runder Knopf oben links neben den Details, Taste `R`. 90° im Uhrzeigersinn, gemerkt wie in der
  Übersicht. Der Zoom springt auf „eingepasst“.

## Vorschau am Pin

- Beim Darüberfahren (oder per Tastatur-Fokus) erscheint über dem Pin das Vorschaubild mit Namen,
  richtig gedreht. Gruppen-Pins haben keine Vorschau.

## Mehrfachauswahl

- Kreis oben rechts in jeder Kachel, sichtbar beim Darüberfahren. Ist etwas ausgewählt, wählt ein
  Klick auf die Kachel aus statt zu öffnen; Umschalt-Klick wählt den Bereich. `Esc` hebt auf.
- Leiste am unteren Rand: Anzahl, alle auswählen, Sterne, Favorit setzen/entfernen, drehen, Tag
  hinzufügen/entfernen. „Alle“ meint alle Treffer der Ansicht, auch noch nicht geladene.
- Eine Sammeländerung gilt ganz oder gar nicht (eine Transaktion). Ab 100 Bildern wird gefragt,
  weil es kein Rückgängig gibt.
- Wechsel von Ansicht oder Filter hebt die Auswahl auf. Die Karte hat keine Auswahl.

## Zeitleiste

- Dritte Darstellung `Raster | Zeitleiste | Karte` (`?timeline=1`), auch in Ordnern. Suche und
  Filter gelten. Neueste zuerst, umkehrbar; die Sortierauswahl entfällt dort.
- Überschrift je Monat mit Anzahl. Bilder ohne Aufnahmedatum stehen am Ende in einer eigenen
  Gruppe, statt unter dem Dateidatum falsch einsortiert zu werden.
- Leiste am rechten Rand mit Jahren: Darüberfahren nennt den Monat, Klicken oder Ziehen springt
  hin, ebenso die Pfeiltasten.
- Der Server liefert vorab ID, Maße und Drehung aller Treffer; die Anordnung steht damit sofort
  fest. Die übrigen Daten lädt der Browser nur für den sichtbaren Bereich.

## Ortsnamen

- Aus den GPS-Daten werden Stadt, Region und Land, berechnet auf dem Server aus einer
  eingebauten Ortsliste. Koordinaten verlassen Photohub dafür nicht.
- Suche findet Orte deutsch und englisch („München“, „Munich“, „Bayern“, „Germany“). Filter
  „Alle Orte“ mit Ländern und Städten samt Anzahl. Die Bildansicht nennt den Ort über der Karte.
- Angezeigt werden Länder deutsch, Städte in DE/AT/CH/LI/LU deutsch, sonst wie auf der Karte.
- Zugeordnet wird der nächste Ort, wobei große Städte weiter reichen (Radius 5 km bei 1 Mio.
  Einwohnern, mit der Wurzel der Einwohnerzahl). Über 50 km entfernt gilt nur das Land, über
  100 km gar nichts. Nahe einer Grenze kann das Nachbarland herauskommen.
- Vorhandene Bilder werden beim ersten Start ergänzt, ohne neu einzulesen.
- Quelle: GeoNames (CC BY 4.0), Namensnennung in README und Bildansicht.

## Betrachtete Wege

| Frage | Gewählt | Verworfen |
|---|---|---|
| Sprung in der Zeitleiste | Maße aller Bilder vorab, Rest bei Bedarf | Seiten bis zum Ziel nachladen: bei 20.000 Bildern unbrauchbar |
| Zeitleiste oder Sortierung | Eigene Darstellung | Überschriften bei Sortierung nach Datum: schwer zu entdecken |
| Ortsnamen | Eingebaute Liste | Online-Dienst: schickt Koordinaten nach außen, braucht Internet |
| Deutsche Namen überall | Nur im deutschen Sprachraum angezeigt, überall suchbar | GeoNames führt für viele Orte historische deutsche Namen |
