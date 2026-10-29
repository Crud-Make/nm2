-- Dono: módulo contato (spec 026, cenário 29a). O Leitor procura o cliente pelo CPF (HMAC) e pelo nome normalizado.
-- nome_normalizado (0060) é IMMUTABLE, por isso pode indexar. CONCURRENTLY não roda em transação; o lock_timeout vem
-- do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contatos_tenant_id_cpf_hash
    ON contatos (tenant_id, cpf_hash) WHERE cpf_hash IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contatos_tenant_id_nome_normalizado
    ON contatos (tenant_id, nome_normalizado(nome));

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_contatos_tenant_id_nome_normalizado;
DROP INDEX CONCURRENTLY IF EXISTS idx_contatos_tenant_id_cpf_hash;
