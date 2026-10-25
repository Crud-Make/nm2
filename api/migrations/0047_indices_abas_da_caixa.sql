-- Dono: módulo conversa (spec 012). Aba Minhas na ordem da lista e filtro de etiquetas (@> no modo E, && no OU).
-- CONCURRENTLY não roda em transação; o lock_timeout vem do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_conversas_tenant_id_assumida_por_ultima_mensagem_em_id
    ON conversas (tenant_id, assumida_por, ultima_mensagem_em DESC, id DESC);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_conversas_etiquetas ON conversas USING gin (etiquetas);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_conversas_etiquetas;
DROP INDEX CONCURRENTLY IF EXISTS idx_conversas_tenant_id_assumida_por_ultima_mensagem_em_id;
