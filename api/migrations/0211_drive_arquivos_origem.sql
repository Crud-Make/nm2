-- Dono: módulo drive. Referência de origem do original guardado: mimetype e caminho das pastas no Drive.

-- +goose Up
ALTER TABLE drive_arquivos ADD COLUMN mime text, ADD COLUMN caminho text;

-- +goose Down
ALTER TABLE drive_arquivos DROP COLUMN mime, DROP COLUMN caminho;
