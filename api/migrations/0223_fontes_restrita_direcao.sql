-- +goose Up
-- Fonte só da direção (admin): o trecho só volta ao Caco de quem é admin; toda outra busca e a listagem de quem não é admin a excluem.
ALTER TABLE fontes_conhecimento ADD COLUMN restrita_direcao boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE fontes_conhecimento DROP COLUMN restrita_direcao;
