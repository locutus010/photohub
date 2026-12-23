-- Drehung durch den Nutzer in Grad im Uhrzeigersinn (0, 90, 180, 270), zusätzlich zur EXIF-Ausrichtung.
ALTER TABLE images ADD COLUMN rotation INTEGER NOT NULL DEFAULT 0;
