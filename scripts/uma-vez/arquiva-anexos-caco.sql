-- Rodar uma vez (16/12/2026): anexos da conversa do Caco nas últimas 2 h que não estão na pasta 01a28046-...
-- O anexo da pasta aponta para a mesma mídia do chat (mesmo arquivo), dedup pelo sha256 contra hash_arquivo.
BEGIN;
WITH alvo AS (SELECT tenant_id, id FROM clientes WHERE id = '01a28046-13c1-7a3b-b521-ec837176f9c0'),
novos AS (
    SELECT DISTINCT ON (a.sha256) a.tenant_id, a.caminho::uuid AS midia_id, a.nome_arquivo, a.sha256
    FROM chat_anexos a
    JOIN chat_mensagens m ON m.tenant_id = a.tenant_id AND m.id = a.mensagem_id
    JOIN chat_conversas c ON c.tenant_id = m.tenant_id AND c.id = m.conversa_id AND c.tipo = 'agente'
    JOIN alvo ON alvo.tenant_id = a.tenant_id
    WHERE a.criado_em > now() - interval '2 hours' AND a.duracao_segundos IS NULL
      AND NOT EXISTS (SELECT 1 FROM anexos_cliente x WHERE x.tenant_id = a.tenant_id AND x.cliente_id = alvo.id AND x.hash_arquivo = a.sha256)
      AND NOT EXISTS (SELECT 1 FROM anexos_cliente x WHERE x.tenant_id = a.tenant_id AND x.midia_id = a.caminho::uuid)
    ORDER BY a.sha256, a.criado_em
),
ins AS (
    INSERT INTO anexos_cliente (tenant_id, cliente_id, nome, midia_id, origem, hash_arquivo)
    SELECT n.tenant_id, alvo.id, n.nome_arquivo, n.midia_id, 'agente', n.sha256 FROM novos n JOIN alvo USING (tenant_id)
    ON CONFLICT DO NOTHING
    RETURNING tenant_id, cliente_id, nome
)
INSERT INTO clientes_historico (tenant_id, cliente_id, autor_nome, acao, depois)
SELECT tenant_id, cliente_id, 'Caco', 'documento_guardado', jsonb_build_object('nome', nome, 'origem', 'agente') FROM ins
RETURNING depois->>'nome';
COMMIT;
