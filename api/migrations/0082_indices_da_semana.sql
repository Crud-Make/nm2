-- Dono: módulo conversa (mensagens) e contato (contatos). Spec 039-A: os números da semana contam por tenant e período
-- (mensagens.enviada_em, contatos.criado_em) sem varrer todas as conversas. CONCURRENTLY não roda em transação; o
-- lock_timeout vem do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_mensagens_tenant_id_enviada_em ON mensagens (tenant_id, enviada_em);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contatos_tenant_id_criado_em ON contatos (tenant_id, criado_em);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_contatos_tenant_id_criado_em;
DROP INDEX CONCURRENTLY IF EXISTS idx_mensagens_tenant_id_enviada_em;
