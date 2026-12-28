-- Spec 094 ("Dados", "Auditoria"). Dono: orquestrador. O registro das consultas ganha o rastreio da consulta
-- estruturada: de onde veio (caco ou http), a fotografia, os filtros normalizados, a base, o total e a assinatura.
-- Todas nulas: as linhas antigas e as ferramentas de outros domínios não têm esses dados. ADD COLUMN sem DEFAULT não
-- reescreve a tabela (sql-altertable.md:308).

-- +goose Up
ALTER TABLE consultas_agente_interno
    ADD COLUMN IF NOT EXISTS origem        text,
    ADD COLUMN IF NOT EXISTS fotografia_id uuid,
    ADD COLUMN IF NOT EXISTS parametros    jsonb,
    ADD COLUMN IF NOT EXISTS base          text,
    ADD COLUMN IF NOT EXISTS total         integer,
    ADD COLUMN IF NOT EXISTS assinatura    text;

-- +goose Down
-- Nada a desfazer: a auditoria fica (decisão 034; rules/banco.md, só para frente). Desfazer a feature é desligar a
-- chave consulta_estruturada; as colunas nulas não atrapalham o código anterior.
SELECT 1;
