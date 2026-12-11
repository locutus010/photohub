CREATE TABLE images (
    id            INTEGER PRIMARY KEY,
    root          TEXT    NOT NULL,
    rel_path      TEXT    NOT NULL,
    dir           TEXT    NOT NULL,
    name          TEXT    NOT NULL,
    size          INTEGER NOT NULL DEFAULT 0,
    mtime         INTEGER NOT NULL DEFAULT 0,
    fingerprint   TEXT    NOT NULL DEFAULT '',
    format        TEXT    NOT NULL DEFAULT '',
    width         INTEGER NOT NULL DEFAULT 0,
    height        INTEGER NOT NULL DEFAULT 0,
    orientation   INTEGER NOT NULL DEFAULT 0,
    taken_raw     TEXT    NOT NULL DEFAULT '',
    taken         INTEGER,
    taken_sort    INTEGER NOT NULL DEFAULT 0,
    make          TEXT    NOT NULL DEFAULT '',
    model         TEXT    NOT NULL DEFAULT '',
    lens          TEXT    NOT NULL DEFAULT '',
    f_number      REAL    NOT NULL DEFAULT 0,
    exposure_time REAL    NOT NULL DEFAULT 0,
    iso           INTEGER NOT NULL DEFAULT 0,
    focal_length  REAL    NOT NULL DEFAULT 0,
    flash         INTEGER,
    has_gps       INTEGER NOT NULL DEFAULT 0,
    lat           REAL    NOT NULL DEFAULT 0,
    lon           REAL    NOT NULL DEFAULT 0,
    alt           REAL,
    exif_error    TEXT    NOT NULL DEFAULT '',
    missing       INTEGER NOT NULL DEFAULT 0,
    preview_state TEXT    NOT NULL DEFAULT 'pending',
    preview_error TEXT    NOT NULL DEFAULT '',
    rating        INTEGER NOT NULL DEFAULT 0,
    favorite      INTEGER NOT NULL DEFAULT 0,
    last_viewed   INTEGER,
    UNIQUE (root, rel_path)
);
CREATE INDEX images_root_dir ON images (root, dir);
CREATE INDEX images_fingerprint ON images (fingerprint);
CREATE INDEX images_taken_sort ON images (taken_sort);

CREATE TABLE tags (
    id   INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE COLLATE NOCASE
);

CREATE TABLE image_tags (
    image_id INTEGER NOT NULL REFERENCES images (id) ON DELETE CASCADE,
    tag_id   INTEGER NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
    PRIMARY KEY (image_id, tag_id)
);

CREATE TABLE settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE TABLE sessions (
    token      TEXT PRIMARY KEY,
    expires_at INTEGER NOT NULL
);

CREATE VIRTUAL TABLE image_fts USING fts5(name, path, tags, tokenize='trigram');
