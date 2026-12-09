-- Assistente do escritório no celular: a pessoa tem várias conversas com o agente da equipe (lista e "Nova conversa").
-- A primeira de cada pessoa vira a principal, a que POST /v1/chat/agente devolve; a UNIQUE passa a valer só para ela.

-- +goose Up
ALTER TABLE chat_conversas ADD COLUMN principal boolean NOT NULL DEFAULT false;
UPDATE chat_conversas SET principal = true WHERE tipo = 'agente';
DROP INDEX uq_chat_conversas_agente;
CREATE UNIQUE INDEX uq_chat_conversas_agente ON chat_conversas (tenant_id, criado_por) WHERE tipo = 'agente' AND principal;

-- +goose Down
DELETE FROM chat_conversas WHERE tipo = 'agente' AND NOT principal;
DROP INDEX uq_chat_conversas_agente;
CREATE UNIQUE INDEX uq_chat_conversas_agente ON chat_conversas (tenant_id, criado_por) WHERE tipo = 'agente';
ALTER TABLE chat_conversas DROP COLUMN principal;
