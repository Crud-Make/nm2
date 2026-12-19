-- Dono: módulo conhecimento. Busca por palavra sem acento (nome de cliente digitado "joao" acha "João"): índice de
-- expressão com translate (imutável; unaccent() não pode ir em índice). A expressão é a mesma de BuscarTrechosPorPalavra.
-- CONCURRENTLY não roda em transação; o lock_timeout vem do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS ix_trechos_conhecimento_busca_sem_acento ON trechos_conhecimento USING gin (
    to_tsvector('portuguese', translate(lower(conteudo), 'áàâãäéèêëíìîïóòôõöúùûüç', 'aaaaaeeeeiiiiooooouuuuc')));

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS ix_trechos_conhecimento_busca_sem_acento;
