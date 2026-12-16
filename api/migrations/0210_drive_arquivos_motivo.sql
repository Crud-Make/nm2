-- Dono: módulo drive (spec 076). Arquivo pulado guarda nome e motivo, para o escritório ver o que não entrou na base.

-- +goose Up
ALTER TABLE drive_arquivos ADD COLUMN nome text, ADD COLUMN motivo text;

-- +goose Down
ALTER TABLE drive_arquivos DROP COLUMN nome, DROP COLUMN motivo;
