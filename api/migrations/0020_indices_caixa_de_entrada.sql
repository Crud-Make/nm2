-- Dono: módulo conversa. Índices do cursor da caixa (spec 003); os antigos só saem no deploy seguinte.
-- CONCURRENTLY não roda em transação; o lock_timeout vem do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_conversas_tenant_id_ultima_mensagem_em_id
    ON conversas (tenant_id, ultima_mensagem_em DESC, id DESC);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_conversas_tenant_id_nao_lidas
    ON conversas (tenant_id, ultima_mensagem_em DESC, id DESC) WHERE nao_lidas > 0;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_mensagens_tenant_id_conversa_id_enviada_em_id
    ON mensagens (tenant_id, conversa_id, enviada_em DESC, id DESC);
