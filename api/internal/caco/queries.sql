-- name: DocumentosPendentes :many
-- Anexos do último dia ainda sem a marca doc:<hash>; responsável é o advogado ativo do cliente, senão o admin ativo mais
-- antigo. Exceção ao filtro de tenant: lista para o job, que leva o tenant em cada linha e não devolve segredo.
SELECT a.tenant_id, a.cliente_id, a.processo_id, a.midia_id, a.hash_arquivo, a.nome,
    coalesce((SELECT u.id FROM clientes c JOIN usuarios u ON u.tenant_id = c.tenant_id AND u.id = c.advogado_id AND u.ativo
              WHERE c.tenant_id = a.tenant_id AND c.id = a.cliente_id),
             (SELECT u.id FROM usuarios u WHERE u.tenant_id = a.tenant_id AND u.papel = 'admin' AND u.ativo ORDER BY u.criado_em LIMIT 1))::uuid AS responsavel_id
FROM anexos_cliente a
JOIN clientes cl ON cl.tenant_id = a.tenant_id AND cl.id = a.cliente_id AND cl.processamento_autorizado
JOIN midias m ON m.tenant_id = a.tenant_id AND m.id = a.midia_id
WHERE greatest(a.criado_em, cl.processamento_alterado_em) > now() - interval '1 day' AND a.hash_arquivo IS NOT NULL
  AND (a.origem = 'agente' OR a.origem = 'importacao' AND (m.mensagem_id IS NOT NULL OR EXISTS (
    SELECT 1 FROM fontes_conhecimento f WHERE f.tenant_id = a.tenant_id AND f.cliente_id = a.cliente_id AND f.hash_conteudo = a.hash_arquivo)))
  AND NOT EXISTS (SELECT 1 FROM caco_config s WHERE s.tenant_id = a.tenant_id AND s.suspenso_em IS NOT NULL)
  AND NOT EXISTS (SELECT 1 FROM caco_acoes k WHERE k.tenant_id = a.tenant_id AND k.chave = 'doc:' || a.hash_arquivo)
ORDER BY a.criado_em LIMIT 20;
