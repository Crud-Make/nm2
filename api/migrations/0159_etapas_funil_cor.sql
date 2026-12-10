-- Gerenciar etapas do funil (como PipelineSettings do NM ONE). Dono: funil. Cor opcional da coluna.
-- "fixa" não é coluna: lead_novo e fechamento são as chaves que o código usa (painel), não se apagam.

-- +goose Up
ALTER TABLE etapas_funil ADD COLUMN cor text CHECK (cor ~ '^#[0-9a-f]{6}$');

-- +goose Down
ALTER TABLE etapas_funil DROP COLUMN cor;
