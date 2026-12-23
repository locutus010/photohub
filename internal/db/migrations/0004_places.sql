-- Ort aus den GPS-Daten (Paket places). place_version ist die Fassung der Ortszuordnung, mit der
-- das Bild zuletzt bearbeitet wurde; 0 = noch nicht. place_names enthält alle Namen für die Suche.
ALTER TABLE images ADD COLUMN country       TEXT    NOT NULL DEFAULT '';
ALTER TABLE images ADD COLUMN country_name  TEXT    NOT NULL DEFAULT '';
ALTER TABLE images ADD COLUMN region        TEXT    NOT NULL DEFAULT '';
ALTER TABLE images ADD COLUMN city          TEXT    NOT NULL DEFAULT '';
ALTER TABLE images ADD COLUMN place_names   TEXT    NOT NULL DEFAULT '';
ALTER TABLE images ADD COLUMN place_version INTEGER NOT NULL DEFAULT 0;

-- FTS5-Tabellen lassen sich nicht erweitern: mit der Spalte place neu anlegen und füllen.
DROP TABLE image_fts;
CREATE VIRTUAL TABLE image_fts USING fts5(name, path, tags, place, tokenize='trigram');
INSERT INTO image_fts (rowid, name, path, tags, place)
SELECT v.id, v.name, v.root || '/' || v.rel_path,
       COALESCE((SELECT group_concat(t.name, ' ')
                 FROM image_tags vt JOIN tags t ON t.id = vt.tag_id
                 WHERE vt.image_id = v.id), ''), ''
FROM images v;
