-- Dono: módulo conversa. Última mensagem real da conversa (spec 015, item 6): o predicado é o mesmo das consultas da
-- caixa, para o planejador usar o índice. CONCURRENTLY não roda em transação; o lock_timeout vem do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_mensagens_tenant_id_conversa_id_enviada_em_real
    ON mensagens (tenant_id, conversa_id, enviada_em DESC)
    WHERE direcao IN ('entrada', 'saida')
      AND tipo IN ('text', 'image', 'audio', 'video', 'document', 'sticker', 'location', 'contacts', 'interactive',
                   'button', 'story_mention', 'midia_temporaria', 'nao_suportada', 'apagada')
      AND status IN ('recebida', 'na_fila', 'enviando', 'enviada', 'entregue', 'lida', 'tocada');

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_mensagens_tenant_id_conversa_id_enviada_em_real;
