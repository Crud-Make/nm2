-- Dono: funil (spec 036-A). Toda query filtra por tenant_id.

-- name: SemearEtapas :exec
-- Escritório sem etapa recebe as 5 de fábrica (item 1); com etapas, não faz nada.
SELECT semear_etapas_funil(sqlc.arg(tenant_id)::uuid)
WHERE NOT EXISTS (SELECT 1 FROM etapas_funil WHERE tenant_id = sqlc.arg(tenant_id)::uuid);

-- name: ListarEtapas :many
SELECT id, chave, rotulo, descricao, ordem, ativa, propria, cor, chave IN ('lead_novo', 'fechamento') AS fixa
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
-- A busca filtra nome (sem acento) ou telefone; os totais vêm de ContarPorEtapa, sem a busca (item 8).
SELECT c.etapa_id, c.etapa_desde, ct.id AS contato_id, ct.nome, ct.id_externo,
       cv.id AS conversa_id, cv.assumida_por, u.nome AS responsavel_nome
FROM (
    SELECT f.*, row_number() OVER (PARTITION BY f.etapa_id ORDER BY f.etapa_desde DESC, f.id) AS n
    FROM contatos_funil f
    JOIN contatos ct0 ON ct0.tenant_id = f.tenant_id AND ct0.id = f.contato_id
    WHERE f.tenant_id = sqlc.arg(tenant_id) AND f.triagem = 'lead' AND f.perdido_em IS NULL
      AND NOT EXISTS (SELECT 1 FROM clientes_contatos cc WHERE cc.tenant_id = f.tenant_id AND cc.contato_id = f.contato_id)
      AND NOT EXISTS (SELECT 1 FROM processos p WHERE p.tenant_id = f.tenant_id AND p.contato_id = f.contato_id)
      AND (sqlc.arg(busca)::text = ''
           OR strpos(nome_normalizado(ct0.nome), nome_normalizado(sqlc.arg(busca)::text)) > 0
           OR strpos(ct0.id_externo, sqlc.arg(busca)::text) > 0)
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
WHERE f.tenant_id = $1 AND f.triagem = 'lead' AND f.perdido_em IS NULL
  AND NOT EXISTS (SELECT 1 FROM clientes_contatos cc WHERE cc.tenant_id = f.tenant_id AND cc.contato_id = f.contato_id)
  AND NOT EXISTS (SELECT 1 FROM processos p WHERE p.tenant_id = f.tenant_id AND p.contato_id = f.contato_id)
GROUP BY f.etapa_id;

-- name: EtapaAtiva :one
SELECT ativa FROM etapas_funil WHERE tenant_id = $1 AND id = $2;

-- name: MoverEtapa :one
-- Update condicional (item 11): a etapa de origem que já mudou ou o lead perdido (spec 061) não grava (0 linhas → 409).
UPDATE contatos_funil
SET etapa_id = sqlc.arg(para), etapa_desde = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND contato_id = sqlc.arg(contato_id) AND triagem = 'lead'
  AND perdido_em IS NULL AND etapa_id = sqlc.arg(de)
RETURNING etapa_id, etapa_desde;

-- name: SituacaoNoFunil :one
SELECT ct.id AS contato_id, f.triagem, f.etapa_id, f.etapa_desde, f.perdido_em, f.motivo_perda
FROM contatos ct
LEFT JOIN contatos_funil f ON f.tenant_id = ct.tenant_id AND f.contato_id = ct.id
WHERE ct.tenant_id = $1 AND ct.id = $2;

-- name: SituacaoDosContatos :many
-- Consulta exportada ao Marketing (037): só os contatos que já têm linha no funil.
SELECT contato_id, triagem, etapa_id, etapa_desde
FROM contatos_funil
WHERE tenant_id = $1 AND contato_id = ANY(sqlc.arg(contato_ids)::uuid[]);

-- Spec 061: lead perdido.

-- name: MarcarPerdido :one
-- Item 5 e 14: update condicional; 0 linhas = já perdido, não é lead ou de outro escritório (o caso de uso lê para distinguir).
UPDATE contatos_funil
SET perdido_em = now(), perdido_por = sqlc.arg(perdido_por), motivo_perda = sqlc.arg(motivo)::text,
    motivo_perda_texto = sqlc.narg(motivo_texto)
WHERE tenant_id = sqlc.arg(tenant_id) AND contato_id = sqlc.arg(contato_id) AND triagem = 'lead' AND perdido_em IS NULL
RETURNING etapa_id, perdido_em;

-- name: ReabrirLead :one
-- Itens 9 a 11: limpa a perda e põe na etapa que o caso de uso escolheu; 0 linhas = não está perdido (409).
UPDATE contatos_funil
SET perdido_em = NULL, perdido_por = NULL, motivo_perda = NULL, motivo_perda_texto = NULL,
    etapa_id = sqlc.arg(para), etapa_desde = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND contato_id = sqlc.arg(contato_id) AND perdido_em IS NOT NULL
RETURNING etapa_id, etapa_desde;

-- name: ListarPerdidos :many
-- Item 12: coluna "Perdido", últimos 30 dias, mais recente primeiro, até 200; mesmos filtros e busca de ListarCartoes.
SELECT f.etapa_id, f.etapa_desde, f.perdido_em, f.motivo_perda, f.motivo_perda_texto, ct.id AS contato_id, ct.nome,
       ct.id_externo, cv.id AS conversa_id, cv.assumida_por, u.nome AS responsavel_nome
FROM contatos_funil f
JOIN contatos ct ON ct.tenant_id = f.tenant_id AND ct.id = f.contato_id
LEFT JOIN LATERAL (
    SELECT cv.id, cv.assumida_por FROM conversas cv
    WHERE cv.tenant_id = f.tenant_id AND cv.contato_id = f.contato_id
    ORDER BY cv.ultima_mensagem_em DESC LIMIT 1
) cv ON true
LEFT JOIN usuarios u ON u.tenant_id = f.tenant_id AND u.id = cv.assumida_por
WHERE f.tenant_id = sqlc.arg(tenant_id) AND f.perdido_em >= now() - interval '30 days'
  AND NOT EXISTS (SELECT 1 FROM clientes_contatos cc WHERE cc.tenant_id = f.tenant_id AND cc.contato_id = f.contato_id)
  AND NOT EXISTS (SELECT 1 FROM processos p WHERE p.tenant_id = f.tenant_id AND p.contato_id = f.contato_id)
  AND (sqlc.arg(busca)::text = ''
       OR strpos(nome_normalizado(ct.nome), nome_normalizado(sqlc.arg(busca)::text)) > 0
       OR strpos(ct.id_externo, sqlc.arg(busca)::text) > 0)
ORDER BY f.perdido_em DESC, f.id
LIMIT 200;

-- Spec 036-B: triagem.

-- name: FilaTriagem :many
-- Item 14: pendentes (sem linha ou 'pendente'), sem cliente, com conversa aberta, pela última mensagem; 50 por página.
-- Os dois LATERAL usam idx_mensagens_tenant_id_conversa_id_enviada_em: nada de baixar todas as mensagens.
SELECT ct.id AS contato_id, ct.nome, ct.id_externo, cv.id AS conversa_id, f.palpite,
       um.enviada_em AS ultima_em, n.total AS mensagens,
       left(CASE WHEN um.tipo <> 'text' THEN ''
                 WHEN jsonb_typeof(um.conteudo -> 'text') = 'string' THEN um.conteudo ->> 'text'
                 ELSE coalesce(um.conteudo -> 'text' ->> 'body', '') END, 180)::text AS texto
FROM contatos ct
JOIN LATERAL (
    SELECT cv.id FROM conversas cv
    WHERE cv.tenant_id = ct.tenant_id AND cv.contato_id = ct.id AND cv.status = 'aberta'
    ORDER BY cv.ultima_mensagem_em DESC LIMIT 1
) cv ON true
JOIN LATERAL (
    SELECT m.enviada_em, m.tipo, m.conteudo FROM mensagens m
    WHERE m.tenant_id = ct.tenant_id AND m.conversa_id = cv.id
    ORDER BY m.enviada_em DESC LIMIT 1
) um ON true
CROSS JOIN LATERAL (
    SELECT count(*) AS total FROM mensagens m WHERE m.tenant_id = ct.tenant_id AND m.conversa_id = cv.id
) n
LEFT JOIN contatos_funil f ON f.tenant_id = ct.tenant_id AND f.contato_id = ct.id
WHERE ct.tenant_id = sqlc.arg(tenant_id) AND (f.triagem IS NULL OR f.triagem = 'pendente')
  AND NOT EXISTS (SELECT 1 FROM clientes_contatos cc WHERE cc.tenant_id = ct.tenant_id AND cc.contato_id = ct.id)
  AND NOT EXISTS (SELECT 1 FROM processos p WHERE p.tenant_id = ct.tenant_id AND p.contato_id = ct.id)
ORDER BY um.enviada_em DESC, ct.id
LIMIT 50 OFFSET (sqlc.arg(pagina)::bigint - 1) * 50;

-- name: ContarFilaTriagem :one
-- O total da fila, com os mesmos filtros de FilaTriagem.
SELECT count(*)
FROM contatos ct
LEFT JOIN contatos_funil f ON f.tenant_id = ct.tenant_id AND f.contato_id = ct.id
WHERE ct.tenant_id = $1 AND (f.triagem IS NULL OR f.triagem = 'pendente')
  AND EXISTS (SELECT 1 FROM conversas cv JOIN mensagens m ON m.tenant_id = cv.tenant_id AND m.conversa_id = cv.id
              WHERE cv.tenant_id = ct.tenant_id AND cv.contato_id = ct.id AND cv.status = 'aberta')
  AND NOT EXISTS (SELECT 1 FROM clientes_contatos cc WHERE cc.tenant_id = ct.tenant_id AND cc.contato_id = ct.id)
  AND NOT EXISTS (SELECT 1 FROM processos p WHERE p.tenant_id = ct.tenant_id AND p.contato_id = ct.id);

-- name: Classificar :one
-- Itens 16 e 20: a linha nasce na decisão; a que já foi decidida não muda (0 linhas → lê o estado atual).
-- Item 17: a exceção é o "Não é lead" do cartão, que tira do funil quem já é lead.
-- "lead" entra na etapa lead_novo (ou na primeira ligada, se o escritório a desligou).
-- Spec 061, item 13: "Não é lead" num perdido limpa a perda.
-- Histórico (0184): a troca de etapa (entrada no funil ou saída pelo "Não é lead") vai junto, no mesmo comando.
WITH antes AS (
    SELECT a.etapa_id FROM contatos_funil a WHERE a.tenant_id = sqlc.arg(tenant_id)::uuid AND a.contato_id = sqlc.arg(contato_id)::uuid
), c AS (
INSERT INTO contatos_funil (tenant_id, contato_id, triagem, triado_por, triado_pelo_sistema, triado_em, motivo,
                            etapa_id, etapa_desde)
SELECT ct.tenant_id, ct.id, sqlc.arg(triagem)::text, sqlc.narg(triado_por)::uuid, sqlc.arg(pelo_sistema)::bool, now(),
       sqlc.narg(motivo)::text, e.id, CASE WHEN e.id IS NULL THEN NULL ELSE now() END
FROM contatos ct
LEFT JOIN LATERAL (
    SELECT id FROM etapas_funil
    WHERE tenant_id = ct.tenant_id AND ativa AND sqlc.arg(triagem)::text = 'lead'
    ORDER BY chave <> 'lead_novo', ordem LIMIT 1
) e ON true
WHERE ct.tenant_id = sqlc.arg(tenant_id) AND ct.id = sqlc.arg(contato_id)
ON CONFLICT (tenant_id, contato_id) DO UPDATE
SET triagem = excluded.triagem, triado_por = excluded.triado_por, triado_pelo_sistema = excluded.triado_pelo_sistema,
    triado_em = excluded.triado_em, motivo = excluded.motivo, etapa_id = excluded.etapa_id,
    etapa_desde = excluded.etapa_desde, perdido_em = NULL, perdido_por = NULL, motivo_perda = NULL,
    motivo_perda_texto = NULL
WHERE contatos_funil.triagem = 'pendente'
   OR (contatos_funil.triagem = 'lead' AND excluded.triagem = 'nao_lead')
RETURNING contatos_funil.tenant_id, contatos_funil.contato_id, contatos_funil.triagem, contatos_funil.etapa_id
), h AS (
INSERT INTO contatos_funil_historico (tenant_id, contato_id, etapa_de, etapa_para, movido_por, motivo)
SELECT c.tenant_id, c.contato_id, (SELECT etapa_id FROM antes), c.etapa_id, sqlc.narg(triado_por)::uuid,
       CASE WHEN c.etapa_id IS NULL THEN 'nao_lead' ELSE 'entrada' END
FROM c WHERE c.etapa_id IS DISTINCT FROM (SELECT etapa_id FROM antes)
)
SELECT triagem, etapa_id FROM c;

-- name: Palpitar :execrows
-- Item 18: o palpite do agente só vale enquanto a triagem está pendente.
INSERT INTO contatos_funil (tenant_id, contato_id, palpite)
SELECT ct.tenant_id, ct.id, sqlc.arg(palpite)::text
FROM contatos ct
WHERE ct.tenant_id = sqlc.arg(tenant_id) AND ct.id = sqlc.arg(contato_id)
ON CONFLICT (tenant_id, contato_id) DO UPDATE SET palpite = excluded.palpite
WHERE contatos_funil.triagem = 'pendente';

-- Spec 036-C: parecer do contato.

-- name: AlvoDoParecer :one
-- Item 21: o contato do escritório, a conversa mais recente (para o envio) e a última mensagem (a chave do cache).
SELECT ct.id, cv.id AS conversa_id, um.id AS ultima_mensagem_id
FROM contatos ct
LEFT JOIN LATERAL (
    SELECT cv.id FROM conversas cv
    WHERE cv.tenant_id = ct.tenant_id AND cv.contato_id = ct.id
    ORDER BY cv.ultima_mensagem_em DESC LIMIT 1
) cv ON true
LEFT JOIN LATERAL (
    SELECT m.id FROM mensagens m
    JOIN conversas c ON c.tenant_id = m.tenant_id AND c.id = m.conversa_id
    WHERE m.tenant_id = ct.tenant_id AND c.contato_id = ct.id
    ORDER BY m.enviada_em DESC, m.id DESC LIMIT 1
) um ON true
WHERE ct.tenant_id = $1 AND ct.id = $2;

-- name: UltimasMensagens :many
-- Item 23: as últimas 40 do contato, da mais antiga para a mais nova; arquivo e áudio entram pelo tipo.
SELECT u.direcao, u.enviada_em, u.texto::text AS texto FROM (
    SELECT m.id, m.direcao, m.enviada_em,
           CASE WHEN m.tipo <> 'text' THEN '[' || m.tipo || ']'
                WHEN jsonb_typeof(m.conteudo -> 'text') = 'string' THEN m.conteudo ->> 'text'
                ELSE coalesce(m.conteudo -> 'text' ->> 'body', '') END AS texto
    FROM mensagens m
    JOIN conversas c ON c.tenant_id = m.tenant_id AND c.id = m.conversa_id
    WHERE m.tenant_id = $1 AND c.contato_id = $2
    ORDER BY m.enviada_em DESC, m.id DESC LIMIT 40
) u
ORDER BY u.enviada_em, u.id;

-- name: FatosDoContato :many
-- Item 23: os fatos já marcados (spec 039-B) entram como apoio; o descartado fica fora.
SELECT tipo, resumo FROM fatos_conversa
WHERE tenant_id = $1 AND contato_id = $2 AND situacao <> 'descartado'
ORDER BY ocorreu_em DESC LIMIT 20;

-- name: ParecerGuardado :one
SELECT conteudo FROM pareceres_contato
WHERE tenant_id = $1 AND contato_id = $2 AND ate_mensagem_id = $3;

-- name: GuardarParecer :exec
INSERT INTO pareceres_contato (tenant_id, contato_id, ate_mensagem_id, conteudo, modelo, tokens_entrada, tokens_saida)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (tenant_id, contato_id, ate_mensagem_id) DO NOTHING;

-- name: ResumoDaSemana :one
-- Spec 039, item 5 (NM ONE relatorio_semanal.sql:67-80): fecharam = entraram em `fechamento` no período, pela
-- etapa_desde (não há histórico de trocas); em andamento e parados em `lead_novo` são o retrato de agora.
SELECT
    count(*) FILTER (WHERE e.chave = 'fechamento' AND f.etapa_desde >= sqlc.arg(inicio)::timestamptz
                     AND f.etapa_desde < sqlc.arg(fim)::timestamptz)::bigint AS fecharam,
    count(*) FILTER (WHERE e.chave = 'fechamento' AND f.etapa_desde >= sqlc.arg(inicio_antes)::timestamptz
                     AND f.etapa_desde < sqlc.arg(inicio)::timestamptz)::bigint AS fecharam_antes,
    count(*) FILTER (WHERE e.chave <> 'fechamento')::bigint AS em_andamento,
    count(*) FILTER (WHERE e.chave = 'lead_novo')::bigint AS parados_no_topo
FROM contatos_funil f
JOIN etapas_funil e ON e.tenant_id = f.tenant_id AND e.id = f.etapa_id
WHERE f.tenant_id = sqlc.arg(tenant_id) AND f.triagem = 'lead' AND f.perdido_em IS NULL;

-- name: LimparPareceresAntigos :execrows
-- Exceção ao filtro de tenant: limpeza de 30 dias (spec 036, Dados), em lotes pelo id (uuidv7 cresce com o tempo); repetir até 0.
DELETE FROM pareceres_contato
WHERE id IN (SELECT p.id FROM pareceres_contato p WHERE p.id < uuidv7(- interval '30 days') ORDER BY p.id LIMIT 1000);

-- name: PosicaoNovaEtapa :one
-- A etapa nova entra no fim, antes de fechamento (fixa final).
SELECT coalesce(min(ordem) FILTER (WHERE chave = 'fechamento'), max(ordem) + 1, 0)::int AS posicao
FROM etapas_funil WHERE tenant_id = $1;

-- name: EmpurrarEtapas :exec
UPDATE etapas_funil SET ordem = ordem + 1 WHERE tenant_id = sqlc.arg(tenant_id) AND ordem >= sqlc.arg(desde)::int;

-- name: CriarEtapa :one
INSERT INTO etapas_funil (tenant_id, chave, rotulo, ordem, cor, propria)
VALUES (sqlc.arg(tenant_id), 'p_' || substr(md5(gen_random_uuid()::text), 1, 16), sqlc.arg(rotulo), sqlc.arg(ordem),
        sqlc.narg(cor), true)
RETURNING id, chave, rotulo, descricao, ordem, ativa, propria, cor, chave IN ('lead_novo', 'fechamento') AS fixa;

-- name: EditarEtapa :one
UPDATE etapas_funil SET rotulo = coalesce(sqlc.narg(rotulo), rotulo), cor = coalesce(sqlc.narg(cor), cor)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id)
RETURNING id, chave, rotulo, descricao, ordem, ativa, propria, cor, chave IN ('lead_novo', 'fechamento') AS fixa;

-- name: OrdenarEtapas :execrows
-- A ordem é a posição do id na lista; o caso de uso confere que a lista tem todas.
UPDATE etapas_funil e SET ordem = l.n - 1
FROM unnest(sqlc.arg(ids)::uuid[]) WITH ORDINALITY AS l (id, n)
WHERE e.tenant_id = sqlc.arg(tenant_id) AND e.id = l.id;

-- name: EtapaParaApagar :one
SELECT chave IN ('lead_novo', 'fechamento') AS fixa,
       (SELECT count(*) FROM contatos_funil c WHERE c.tenant_id = e.tenant_id AND c.etapa_id = e.id) AS contatos
FROM etapas_funil e WHERE e.tenant_id = $1 AND e.id = $2;

-- name: MoverContatosDeEtapa :exec
WITH m AS (
    UPDATE contatos_funil f SET etapa_id = sqlc.arg(para)::uuid, etapa_desde = now()
    WHERE f.tenant_id = sqlc.arg(tenant_id)::uuid AND f.etapa_id = sqlc.arg(de)::uuid
    RETURNING f.tenant_id, f.contato_id
)
INSERT INTO contatos_funil_historico (tenant_id, contato_id, etapa_de, etapa_para, movido_por, motivo)
SELECT m.tenant_id, m.contato_id, sqlc.arg(de)::uuid, sqlc.arg(para)::uuid, NULL, 'etapa_apagada' FROM m;

-- name: ApagarEtapa :exec
DELETE FROM etapas_funil WHERE tenant_id = $1 AND id = $2;

-- name: ListarPlaybooks :many
SELECT e.id AS etapa_id, e.rotulo, coalesce(p.objetivo, '')::text AS objetivo, coalesce(p.dicas, '')::text AS dicas,
       coalesce(p.topicos_proibidos, '{}')::text[] AS topicos_proibidos, p.atualizado_em
FROM etapas_funil e
LEFT JOIN playbooks_etapa p ON p.tenant_id = e.tenant_id AND p.etapa_id = e.id
WHERE e.tenant_id = $1 AND e.ativa
ORDER BY e.ordem;

-- name: SalvarPlaybook :one
INSERT INTO playbooks_etapa (tenant_id, etapa_id, objetivo, dicas, topicos_proibidos)
SELECT e.tenant_id, e.id, sqlc.arg(objetivo), sqlc.arg(dicas), sqlc.arg(topicos_proibidos)::text[]
FROM etapas_funil e WHERE e.tenant_id = sqlc.arg(tenant_id) AND e.id = sqlc.arg(etapa_id)
ON CONFLICT (tenant_id, etapa_id) DO UPDATE
SET objetivo = excluded.objetivo, dicas = excluded.dicas, topicos_proibidos = excluded.topicos_proibidos, atualizado_em = now()
RETURNING atualizado_em, (SELECT rotulo FROM etapas_funil WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(etapa_id))::text AS rotulo;

-- name: ApagarPlaybook :exec
DELETE FROM playbooks_etapa WHERE tenant_id = $1 AND etapa_id = $2;

-- name: PlaybookDoContato :one
SELECT e.id AS etapa_id, e.rotulo, p.objetivo, p.dicas, p.topicos_proibidos, p.atualizado_em
FROM contatos_funil c
JOIN etapas_funil e ON e.tenant_id = c.tenant_id AND e.id = c.etapa_id
JOIN playbooks_etapa p ON p.tenant_id = c.tenant_id AND p.etapa_id = c.etapa_id
WHERE c.tenant_id = $1 AND c.contato_id = $2;

-- Histórico de etapas (0184).

-- name: RegistrarEtapa :exec
INSERT INTO contatos_funil_historico (tenant_id, contato_id, etapa_de, etapa_para, movido_por, motivo)
VALUES (sqlc.arg(tenant_id), sqlc.arg(contato_id), sqlc.narg(de), sqlc.narg(para), sqlc.narg(movido_por),
        sqlc.narg(motivo));

-- name: HistoricoEtapas :many
SELECT h.id, h.etapa_de, de.rotulo AS etapa_de_rotulo, h.etapa_para, pa.rotulo AS etapa_para_rotulo, h.movido_por,
       u.nome AS movido_por_nome, h.motivo, h.criado_em
FROM contatos_funil_historico h
LEFT JOIN etapas_funil de ON de.tenant_id = h.tenant_id AND de.id = h.etapa_de
LEFT JOIN etapas_funil pa ON pa.tenant_id = h.tenant_id AND pa.id = h.etapa_para
LEFT JOIN usuarios u ON u.tenant_id = h.tenant_id AND u.id = h.movido_por
WHERE h.tenant_id = $1 AND h.contato_id = $2
ORDER BY h.criado_em DESC, h.id DESC
LIMIT 200;

-- name: OportunidadesSemAcompanhamento :many
-- Bom dia, situação 1 (spec 093): lead aberto fora de lead_novo e fechamento cuja última mensagem (ou, sem conversa,
-- a entrada na etapa) é anterior ao limite (agora - 48 h). Total pela janela, lista até 100.
SELECT cf.contato_id AS id, c.nome, e.rotulo AS etapa, COALESCE(u.ultima, cf.etapa_desde)::timestamptz AS ultima, count(*) OVER () AS total
FROM contatos_funil cf
JOIN etapas_funil e ON e.tenant_id = cf.tenant_id AND e.id = cf.etapa_id AND e.chave NOT IN ('lead_novo', 'fechamento')
JOIN contatos c ON c.tenant_id = cf.tenant_id AND c.id = cf.contato_id
CROSS JOIN LATERAL (
    SELECT max(cv.ultima_mensagem_em) AS ultima
    FROM conversas cv WHERE cv.tenant_id = cf.tenant_id AND cv.contato_id = cf.contato_id) u
WHERE cf.tenant_id = sqlc.arg(tenant_id) AND cf.triagem = 'lead' AND cf.perdido_em IS NULL
  AND COALESCE(u.ultima, cf.etapa_desde) < sqlc.arg(limite)::timestamptz
ORDER BY COALESCE(u.ultima, cf.etapa_desde), cf.contato_id
LIMIT 100;

-- name: FechadosSemResponsavel :many
-- Bom dia, situação 2 (spec 093): lead aberto em fechamento sem cliente ligado ou com cliente sem advogado.
SELECT cf.contato_id AS id, c.nome, (cc.cliente_id IS NULL)::bool AS sem_cliente, count(*) OVER () AS total
FROM contatos_funil cf
JOIN etapas_funil e ON e.tenant_id = cf.tenant_id AND e.id = cf.etapa_id AND e.chave = 'fechamento'
JOIN contatos c ON c.tenant_id = cf.tenant_id AND c.id = cf.contato_id
LEFT JOIN clientes_contatos cc ON cc.tenant_id = cf.tenant_id AND cc.contato_id = cf.contato_id
LEFT JOIN clientes cl ON cl.tenant_id = cc.tenant_id AND cl.id = cc.cliente_id
WHERE cf.tenant_id = sqlc.arg(tenant_id) AND cf.triagem = 'lead' AND cf.perdido_em IS NULL
  AND (cc.cliente_id IS NULL OR cl.advogado_id IS NULL)
ORDER BY cf.etapa_desde, cf.contato_id
LIMIT 100;

-- name: FunilTemDados :one
-- Bom dia (093): o funil tem as etapas ativas lead_novo e fechamento e ao menos um contato; senão, fonte sem dados.
SELECT (SELECT count(*) FROM etapas_funil e WHERE e.tenant_id = @tenant_id AND e.ativa AND e.chave IN ('lead_novo', 'fechamento')) = 2
   AND EXISTS (SELECT 1 FROM contatos_funil c WHERE c.tenant_id = @tenant_id) AS tem;
