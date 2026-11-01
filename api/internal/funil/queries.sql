-- Dono: funil (spec 036-A). Toda query filtra por tenant_id.

-- name: SemearEtapas :exec
-- Escritório sem etapa recebe as 5 de fábrica (item 1); com etapas, não faz nada.
SELECT semear_etapas_funil(sqlc.arg(tenant_id)::uuid)
WHERE NOT EXISTS (SELECT 1 FROM etapas_funil WHERE tenant_id = sqlc.arg(tenant_id)::uuid);

-- name: ListarEtapas :many
SELECT id, chave, rotulo, descricao, ordem, ativa, propria
FROM etapas_funil
WHERE tenant_id = $1
ORDER BY ordem, criada_em;

-- name: GravarEtapas :exec
-- PUT das etapas numa ida: a chave nova é etapa própria; a existente muda rótulo, descrição, ordem e ligada.
INSERT INTO etapas_funil (tenant_id, chave, rotulo, descricao, ordem, ativa, propria)
-- Os unnest lado a lado andam juntos (listas do mesmo tamanho, montadas pelo caso de uso).
SELECT sqlc.arg(tenant_id)::uuid, unnest(sqlc.arg(chaves)::text[]), unnest(sqlc.arg(rotulos)::text[]),
       unnest(sqlc.arg(descricoes)::text[]), unnest(sqlc.arg(ordens)::int[]), unnest(sqlc.arg(ativas)::bool[]), true
ON CONFLICT (tenant_id, chave) DO UPDATE
SET rotulo = excluded.rotulo, descricao = excluded.descricao, ordem = excluded.ordem, ativa = excluded.ativa;

-- name: ContarEtapas :one
SELECT count(*) FROM etapas_funil WHERE tenant_id = $1;

-- name: ListarCartoes :many
-- Até 200 por etapa, entrada na etapa mais recente primeiro (itens 4 e 5). Cliente (pasta ou processo) não entra.
-- A busca filtra nome ou telefone; os totais vêm de ContarPorEtapa, sem a busca (item 8).
SELECT c.etapa_id, c.etapa_desde, ct.id AS contato_id, ct.nome, ct.id_externo,
       cv.id AS conversa_id, cv.assumida_por, u.nome AS responsavel_nome
FROM (
    SELECT f.*, row_number() OVER (PARTITION BY f.etapa_id ORDER BY f.etapa_desde DESC, f.id) AS n
    FROM contatos_funil f
    JOIN contatos ct0 ON ct0.tenant_id = f.tenant_id AND ct0.id = f.contato_id
    WHERE f.tenant_id = sqlc.arg(tenant_id) AND f.triagem = 'lead'
      AND NOT EXISTS (SELECT 1 FROM clientes_contatos cc WHERE cc.tenant_id = f.tenant_id AND cc.contato_id = f.contato_id)
      AND NOT EXISTS (SELECT 1 FROM processos p WHERE p.tenant_id = f.tenant_id AND p.contato_id = f.contato_id)
      AND (sqlc.arg(busca)::text = ''
           OR ct0.nome ILIKE '%' || sqlc.arg(busca)::text || '%'
           OR ct0.id_externo LIKE '%' || sqlc.arg(busca)::text || '%')
) c
JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
LEFT JOIN LATERAL (
    SELECT cv.id, cv.assumida_por FROM conversas cv
    WHERE cv.tenant_id = c.tenant_id AND cv.contato_id = c.contato_id
    ORDER BY cv.ultima_mensagem_em DESC LIMIT 1
) cv ON true
LEFT JOIN usuarios u ON u.tenant_id = c.tenant_id AND u.id = cv.assumida_por
WHERE c.n <= 200
ORDER BY c.etapa_id, c.etapa_desde DESC;

-- name: ContarPorEtapa :many
SELECT f.etapa_id, count(*) AS total
FROM contatos_funil f
WHERE f.tenant_id = $1 AND f.triagem = 'lead'
  AND NOT EXISTS (SELECT 1 FROM clientes_contatos cc WHERE cc.tenant_id = f.tenant_id AND cc.contato_id = f.contato_id)
  AND NOT EXISTS (SELECT 1 FROM processos p WHERE p.tenant_id = f.tenant_id AND p.contato_id = f.contato_id)
GROUP BY f.etapa_id;

-- name: EtapaAtiva :one
SELECT ativa FROM etapas_funil WHERE tenant_id = $1 AND id = $2;

-- name: MoverEtapa :one
-- Update condicional (item 11): a etapa de origem que já mudou não grava (0 linhas → 409).
UPDATE contatos_funil
SET etapa_id = sqlc.arg(para), etapa_desde = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND contato_id = sqlc.arg(contato_id) AND triagem = 'lead'
  AND etapa_id = sqlc.arg(de)
RETURNING etapa_id, etapa_desde;

-- name: SituacaoNoFunil :one
SELECT ct.id AS contato_id, f.triagem, f.etapa_id, f.etapa_desde
FROM contatos ct
LEFT JOIN contatos_funil f ON f.tenant_id = ct.tenant_id AND f.contato_id = ct.id
WHERE ct.tenant_id = $1 AND ct.id = $2;

-- name: SituacaoDosContatos :many
-- Consulta exportada ao Marketing (037): só os contatos que já têm linha no funil.
SELECT contato_id, triagem, etapa_id, etapa_desde
FROM contatos_funil
WHERE tenant_id = $1 AND contato_id = ANY(sqlc.arg(contato_ids)::uuid[]);
