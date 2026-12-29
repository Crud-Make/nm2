-- +goose Up
-- Spec 063 (aceite de ação): o começo da ação fica gravado antes de ela rodar. Preenchido num cartão ainda aberto = a
-- ação está rodando ou o servidor caiu no meio; confirmar de novo não repete.
ALTER TABLE propostas_agente_interno ADD COLUMN executando_em timestamptz;

-- +goose Down
ALTER TABLE propostas_agente_interno DROP COLUMN executando_em;
