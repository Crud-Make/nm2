-- Dono: módulo conversa (spec 029). Valida a FK que a 0066 criou NOT VALID e cria o índice do filtro "Agente" e do
-- arquivar (SoltarConversasDoAgente). Cada comando na própria transação: VALIDATE varre a tabela só com
-- SHARE UPDATE EXCLUSIVE e o índice CONCURRENTLY não trava a escrita; o lock_timeout vem do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE conversas VALIDATE CONSTRAINT conversas_agente_fk;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_conversas_tenant_id_agente_id
    ON conversas (tenant_id, agente_id) WHERE agente_id IS NOT NULL;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_conversas_tenant_id_agente_id;
