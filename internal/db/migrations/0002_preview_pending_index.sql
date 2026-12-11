-- Teilindex für die Vorschau-Warteschlange: NextPendingPreviews liest nur ausstehende
-- Vorschauen, statt alle Bilder zu durchsuchen. Die Bedingung muss wörtlich in der Abfrage stehen.
CREATE INDEX images_preview_pending ON images (id) WHERE preview_state = 'pending';
