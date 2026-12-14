-- +goose Up
-- Configurações gerais: foto da pessoa e logo do escritório ficam na mídia (decisão 008); aqui só o vínculo.
ALTER TABLE usuarios ADD COLUMN foto_midia uuid;
ALTER TABLE tenants ADD COLUMN logo_midia uuid;

-- +goose Down
ALTER TABLE tenants DROP COLUMN logo_midia;
ALTER TABLE usuarios DROP COLUMN foto_midia;
