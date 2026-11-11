-- Dono: módulo conversa. Aba "Precisa de você" (spec 003): quem espera há mais tempo primeiro.
-- CONCURRENTLY não roda em transação; o lock_timeout vem do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_conversas_tenant_id_aguardando_desde_id
    ON conversas (tenant_id, aguardando_desde, id) WHERE atendimento = 'aguardando_humano';
