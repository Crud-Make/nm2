-- Dono: módulo conversa. O mesmo envio repetido grava uma vez só (spec 005, cenário 12).
-- CONCURRENTLY não roda em transação; o lock_timeout vem do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS idx_mensagens_tenant_id_chave_idempotencia
    ON mensagens (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL;
