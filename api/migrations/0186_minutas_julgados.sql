-- Jurisprudência escolhida pelo advogado (spec 066-A): a lista {tribunal, numero, data, ementa, link} que entra no
-- contexto da minuta e aparece no "Veio de"; nulo = nenhum julgado escolhido.

-- +goose Up
ALTER TABLE minutas ADD COLUMN julgados jsonb;

-- +goose Down
ALTER TABLE minutas DROP COLUMN julgados;
