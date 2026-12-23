-- Alben: eigene Sammlungen quer über alle Ordner. AUTOINCREMENT, damit die Nummer eines gelöschten
-- Albums (Teil der Adresse) nie ein anderes Album bezeichnet.
CREATE TABLE albums (
    id   INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE COLLATE NOCASE
);

CREATE TABLE album_images (
    album_id INTEGER NOT NULL REFERENCES albums (id) ON DELETE CASCADE,
    image_id INTEGER NOT NULL REFERENCES images (id) ON DELETE CASCADE,
    PRIMARY KEY (album_id, image_id)
) WITHOUT ROWID;
CREATE INDEX album_images_image ON album_images (image_id);
