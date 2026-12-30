-- name: SalvarContaEmail :exec
-- Reconectar a mesma caixa só troca o token; outra caixa recomeça a leitura a partir de agora.
INSERT INTO contas_email (tenant_id, provedor, endereco, token_cifrado)
VALUES ($1, $2, $3, $4)
ON CONFLICT (tenant_id, provedor) DO UPDATE SET
    endereco      = EXCLUDED.endereco,
    token_cifrado = EXCLUDED.token_cifrado,
    cursor_delta  = CASE WHEN contas_email.endereco = EXCLUDED.endereco THEN contas_email.cursor_delta END,
    ler_desde     = CASE WHEN contas_email.endereco = EXCLUDED.endereco THEN contas_email.ler_desde ELSE now() END;

-- name: LerContaEmail :one
SELECT endereco, token_cifrado, cursor_delta, ler_desde FROM contas_email WHERE tenant_id = $1 AND provedor = $2;

-- name: ListarContasEmail :many
-- Única leitura entre escritórios: o job periódico só descobre quem ler, sem token.
SELECT tenant_id, provedor FROM contas_email ORDER BY lido_em NULLS FIRST;

-- name: AvancarCursor :execrows
-- Só avança de onde esta leitura partiu: 0 linhas = outra leitura chegou antes.
UPDATE contas_email SET cursor_delta = sqlc.arg(novo)::text, lido_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND provedor = sqlc.arg(provedor)
  AND cursor_delta IS NOT DISTINCT FROM sqlc.narg(anterior);

-- name: RecomecarLeitura :execrows
-- Cursor vencido no Graph: recomeça da última leitura boa, sem reprocessar a caixa (a UNIQUE do e-mail evita duplicar).
UPDATE contas_email SET cursor_delta = NULL, ler_desde = COALESCE(lido_em - interval '5 minutes', ler_desde)
WHERE tenant_id = sqlc.arg(tenant_id) AND provedor = sqlc.arg(provedor)
  AND cursor_delta IS NOT DISTINCT FROM sqlc.narg(anterior);

-- name: RenovarToken :execrows
-- Só o token, e só da mesma caixa: reconectar outra caixa no meio da leitura não é desfeito; 0 linhas = reconectada.
UPDATE contas_email SET token_cifrado = sqlc.arg(token_cifrado)
WHERE tenant_id = sqlc.arg(tenant_id) AND provedor = sqlc.arg(provedor) AND endereco = sqlc.arg(endereco);

-- name: GarantirProcesso :one
-- DO UPDATE em vez de DO NOTHING: com leituras simultâneas, o id volta sempre (transaction-iso.md:58).
INSERT INTO processos (tenant_id, numero_cnj) VALUES ($1, $2)
ON CONFLICT (tenant_id, numero_cnj) DO UPDATE SET numero_cnj = EXCLUDED.numero_cnj
RETURNING id, contato_id;

-- name: GravarMovimentacaoEmail :one
-- data_movimento = o dia do recebimento em São Paulo. Sem linha de volta (pgx.ErrNoRows): o e-mail já tinha virado
-- movimentação; o job movimentacao.ler nasce na mesma transação só quando a linha entrou (spec 026, cenário 24).
INSERT INTO movimentacoes (tenant_id, processo_id, origem, email_id_externo, remetente, assunto, recebido_em,
                           data_movimento, texto, caixa_id)
VALUES (sqlc.arg(tenant_id), sqlc.arg(processo_id), 'email', sqlc.arg(email_id_externo)::text, sqlc.arg(remetente)::text,
        sqlc.arg(assunto)::text, sqlc.arg(recebido_em), (sqlc.arg(recebido_em)::timestamptz AT TIME ZONE 'America/Sao_Paulo')::date,
        sqlc.arg(texto), sqlc.narg(caixa_id))
ON CONFLICT (tenant_id, email_id_externo) DO NOTHING
RETURNING id;

-- name: ListarCaixaMovimentacoes :many
-- Sem cursor, a tela manda ('infinity', uuid máximo). O nome do cliente é do módulo contato: vem só o contato_id.
-- assunto e remetente vazios = movimentação manual (ausentes no contrato).
SELECT m.id, m.processo_id, p.numero_cnj, p.contato_id, COALESCE(m.assunto, '')::text AS assunto,
       COALESCE(m.remetente, '')::text AS remetente, m.recebido_em, m.origem, m.data_movimento,
       l.situacao AS leitura_situacao, l.tipo AS leitura_tipo, l.resumo_equipe, l.resumo_cliente,
       (l.editada_por IS NOT NULL)::bool AS leitura_editada, l.avisada_em,
       pz.id AS prazo_id, pz.dias AS prazo_dias, pz.corrido AS prazo_corrido, pz.data_limite AS prazo_data_limite,
       pz.cumprido_em AS prazo_cumprido_em,
       m.ciencia_em, m.ciencia_por, COALESCE(uc.nome, '')::text AS ciencia_por_nome,
       COALESCE(cx.responsavel_id, cl.advogado_id) AS advogado_id, COALESCE(ua.nome, '')::text AS advogado_nome,
       cx.id AS caixa_id, cx.nome AS caixa_nome,
       COALESCE(NULLIF(p.tribunal, ''), substr(p.numero_cnj, 14, 1) || '.' || substr(p.numero_cnj, 15, 2))::text AS tribunal
FROM movimentacoes m
JOIN processos p ON p.tenant_id = m.tenant_id AND p.id = m.processo_id
LEFT JOIN leituras_movimentacao l ON l.tenant_id = m.tenant_id AND l.movimentacao_id = m.id
LEFT JOIN prazos pz ON pz.tenant_id = m.tenant_id AND pz.movimentacao_id = m.id
LEFT JOIN usuarios uc ON uc.tenant_id = m.tenant_id AND uc.id = m.ciencia_por
LEFT JOIN clientes_contatos cc ON cc.tenant_id = p.tenant_id AND cc.contato_id = p.contato_id
LEFT JOIN clientes cl ON cl.tenant_id = cc.tenant_id AND cl.id = cc.cliente_id
LEFT JOIN caixas_movimentacao cx ON cx.tenant_id = m.tenant_id AND cx.id = m.caixa_id
LEFT JOIN usuarios ua ON ua.tenant_id = m.tenant_id AND ua.id = COALESCE(cx.responsavel_id, cl.advogado_id)
WHERE m.tenant_id = sqlc.arg(tenant_id)
  AND (NOT sqlc.arg(so_sem_cliente)::bool OR p.contato_id IS NULL)
  AND (NOT sqlc.arg(so_nao_lidas)::bool OR l.situacao IS DISTINCT FROM 'lida')
  AND (NOT sqlc.arg(so_com_prazo)::bool OR pz.id IS NOT NULL)
  AND (sqlc.arg(ciencia)::text = '' OR (sqlc.arg(ciencia)::text = 'dada') = (m.ciencia_em IS NOT NULL))
  AND (sqlc.narg(advogado_id)::uuid IS NULL OR COALESCE(cx.responsavel_id, cl.advogado_id) = sqlc.narg(advogado_id)::uuid)
  AND (sqlc.narg(caixa_filtro)::uuid IS NULL OR m.caixa_id = sqlc.narg(caixa_filtro)::uuid)
  AND (sqlc.arg(tribunal)::text = ''
       OR COALESCE(NULLIF(p.tribunal, ''), substr(p.numero_cnj, 14, 1) || '.' || substr(p.numero_cnj, 15, 2)) = sqlc.arg(tribunal)::text)
  AND (m.recebido_em, m.id) < (sqlc.arg(cursor_em)::timestamptz, sqlc.arg(cursor_id)::uuid)
ORDER BY m.recebido_em DESC, m.id DESC
LIMIT sqlc.arg(limite);

-- name: VerMovimentacao :one
-- Também serve ao prazo (data_movimento é o início da contagem) e à correção da leitura (confere o tenant).
-- Colunas da leitura e do prazo nulas = ainda sem leitura ou sem prazo.
SELECT m.id, m.processo_id, p.numero_cnj, p.contato_id, COALESCE(m.assunto, '')::text AS assunto,
       COALESCE(m.remetente, '')::text AS remetente, m.recebido_em, m.texto, m.origem, m.data_movimento,
       l.situacao AS leitura_situacao, l.tipo AS leitura_tipo, l.resumo_equipe, l.resumo_cliente,
       (l.editada_por IS NOT NULL)::bool AS leitura_editada, l.avisada_em,
       pz.id AS prazo_id, pz.dias AS prazo_dias, pz.corrido AS prazo_corrido, pz.data_limite AS prazo_data_limite,
       pz.cumprido_em AS prazo_cumprido_em,
       m.ciencia_em, m.ciencia_por, COALESCE(uc.nome, '')::text AS ciencia_por_nome,
       COALESCE(cx.responsavel_id, cl.advogado_id) AS advogado_id, COALESCE(ua.nome, '')::text AS advogado_nome,
       cx.id AS caixa_id, cx.nome AS caixa_nome,
       COALESCE(NULLIF(p.tribunal, ''), substr(p.numero_cnj, 14, 1) || '.' || substr(p.numero_cnj, 15, 2))::text AS tribunal
FROM movimentacoes m
JOIN processos p ON p.tenant_id = m.tenant_id AND p.id = m.processo_id
LEFT JOIN leituras_movimentacao l ON l.tenant_id = m.tenant_id AND l.movimentacao_id = m.id
LEFT JOIN prazos pz ON pz.tenant_id = m.tenant_id AND pz.movimentacao_id = m.id
LEFT JOIN usuarios uc ON uc.tenant_id = m.tenant_id AND uc.id = m.ciencia_por
LEFT JOIN clientes_contatos cc ON cc.tenant_id = p.tenant_id AND cc.contato_id = p.contato_id
LEFT JOIN clientes cl ON cl.tenant_id = cc.tenant_id AND cl.id = cc.cliente_id
LEFT JOIN caixas_movimentacao cx ON cx.tenant_id = m.tenant_id AND cx.id = m.caixa_id
LEFT JOIN usuarios ua ON ua.tenant_id = m.tenant_id AND ua.id = COALESCE(cx.responsavel_id, cl.advogado_id)
WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.id = sqlc.arg(id);

-- name: LigarProcesso :one
-- A equipe liga ou troca o cliente; a FK (tenant_id, contato_id) recusa contato de outro tenant. Ligar ao mesmo
-- cliente devolve a linha com mudou false e não regrava.
WITH alvo AS (
    SELECT a.id, a.numero_cnj, a.situacao, a.segredo_justica, a.contato_id FROM processos a
    WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.id = sqlc.arg(id) FOR UPDATE
), ligado AS (
    UPDATE processos p SET contato_id = sqlc.arg(contato_id), ligado_por = 'equipe'
    FROM alvo WHERE p.id = alvo.id AND alvo.contato_id IS DISTINCT FROM sqlc.arg(contato_id)
    RETURNING p.id
)
SELECT alvo.id, alvo.numero_cnj, alvo.situacao, alvo.segredo_justica, EXISTS (SELECT 1 FROM ligado)::boolean AS mudou FROM alvo;

-- name: AvisarProcessoLigado :exec
SELECT pg_notify('conversas', json_build_object(
           'tenantId', sqlc.arg(tenant_id)::uuid, 'processoId', sqlc.arg(processo_id)::uuid, 'tipo', 'processo.ligado.v1')::text);

-- name: AvisarMovimentacao :exec
-- O painel relê pelo SSE que já existe (spec 042, cenário 10). O aviso não leva número nem texto.
SELECT pg_notify('conversas', json_build_object(
           'tenantId', sqlc.arg(tenant_id)::uuid, 'tipo', 'movimentacao.recebida.v1')::text);

-- name: ProcessoExiste :one
SELECT EXISTS (SELECT 1 FROM processos WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id));

-- name: SituacaoEmail :one
-- A caixa ligada e quando chegou o último e-mail que virou movimentação (nulo se nenhum).
SELECT c.endereco, c.lido_em,
       (SELECT max(m.recebido_em) FROM movimentacoes m WHERE m.tenant_id = c.tenant_id)::timestamptz AS ultima_em
FROM contas_email c
WHERE c.tenant_id = $1 AND c.provedor = $2;

-- Spec 026, parte A (equipe). hoje é o dia de São Paulo, calculado no Go (um lugar só); dias_parado conta da última
-- movimentação real (a maior data_movimento) ou, sem nenhuma, do cadastro (cenário 4).

-- name: ListarProcessos :many
-- Sem cursor, a tela manda ('infinity', uuid máximo). digitos: a busca só com os dígitos, para o número.
-- cliente_id: os processos dos contatos ligados à pasta (spec 031, cenário 36), sempre no mesmo tenant.
-- palavras: as da busca; cada uma começa alguma palavra do nome do cliente (o do contato ou o da pasta), sem acento.
SELECT p.id, p.numero_cnj, p.contato_id, p.ligado_por, p.area, p.parte_contraria, p.situacao, p.segredo_justica,
       p.criado_em, u.ultima AS ultima_movimentacao, pr.proximo AS proximo_prazo,
       (sqlc.arg(hoje)::date - COALESCE(u.ultima, (p.criado_em AT TIME ZONE 'America/Sao_Paulo')::date))::int AS dias_parado
FROM processos p
LEFT JOIN LATERAL (
    SELECT max(m.data_movimento)::date AS ultima FROM movimentacoes m
    WHERE m.tenant_id = p.tenant_id AND m.processo_id = p.id) u ON true
LEFT JOIN LATERAL (
    SELECT min(pz.data_limite)::date AS proximo FROM prazos pz
    JOIN movimentacoes m ON m.tenant_id = pz.tenant_id AND m.id = pz.movimentacao_id
    WHERE pz.tenant_id = p.tenant_id AND m.processo_id = p.id AND pz.cumprido_em IS NULL) pr ON true
WHERE p.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(situacao)::text IS NULL OR p.situacao = sqlc.narg(situacao)::text)
  AND (NOT sqlc.arg(so_parados)::bool OR (p.situacao = 'ativo'
       AND COALESCE(u.ultima, (p.criado_em AT TIME ZONE 'America/Sao_Paulo')::date) < sqlc.arg(hoje)::date - 31))
  AND (sqlc.narg(contato_id)::uuid IS NULL OR p.contato_id = sqlc.narg(contato_id)::uuid)
  AND (NOT sqlc.arg(so_sem_cliente)::bool OR p.contato_id IS NULL)
  AND (sqlc.narg(cliente_id)::uuid IS NULL OR EXISTS (
       SELECT 1 FROM clientes_contatos cc
       WHERE cc.tenant_id = p.tenant_id AND cc.cliente_id = sqlc.narg(cliente_id)::uuid AND cc.contato_id = p.contato_id))
  AND (sqlc.narg(busca)::text IS NULL OR nome_normalizado(p.parte_contraria) LIKE '%' || nome_normalizado(sqlc.narg(busca)::text) || '%'
       OR (sqlc.narg(digitos)::text IS NOT NULL AND p.numero_cnj LIKE '%' || sqlc.narg(digitos)::text || '%')
       OR (cardinality(sqlc.narg(palavras)::text[]) > 0 AND EXISTS (
           SELECT 1 FROM contatos ct
           LEFT JOIN clientes_contatos cc ON cc.tenant_id = ct.tenant_id AND cc.contato_id = ct.id
           LEFT JOIN clientes cl ON cl.tenant_id = cc.tenant_id AND cl.id = cc.cliente_id
           WHERE ct.tenant_id = p.tenant_id AND ct.id = p.contato_id
             AND ' ' || nome_normalizado(concat_ws(' ', ct.nome, cl.nome)) LIKE ALL (
                 SELECT '% ' || nome_normalizado(w) || '%' FROM unnest(sqlc.narg(palavras)::text[]) w))))
  AND (p.criado_em, p.id) < (sqlc.arg(cursor_em)::timestamptz, sqlc.arg(cursor_id)::uuid)
ORDER BY p.criado_em DESC, p.id DESC
LIMIT sqlc.arg(limite);

-- name: VerProcesso :one
SELECT p.id, p.numero_cnj, p.contato_id, p.ligado_por, p.area, p.parte_contraria, p.situacao, p.segredo_justica,
       p.criado_em, u.ultima AS ultima_movimentacao, pr.proximo AS proximo_prazo,
       (sqlc.arg(hoje)::date - COALESCE(u.ultima, (p.criado_em AT TIME ZONE 'America/Sao_Paulo')::date))::int AS dias_parado
FROM processos p
LEFT JOIN LATERAL (
    SELECT max(m.data_movimento)::date AS ultima FROM movimentacoes m
    WHERE m.tenant_id = p.tenant_id AND m.processo_id = p.id) u ON true
LEFT JOIN LATERAL (
    SELECT min(pz.data_limite)::date AS proximo FROM prazos pz
    JOIN movimentacoes m ON m.tenant_id = pz.tenant_id AND m.id = pz.movimentacao_id
    WHERE pz.tenant_id = p.tenant_id AND m.processo_id = p.id AND pz.cumprido_em IS NULL) pr ON true
WHERE p.tenant_id = sqlc.arg(tenant_id) AND p.id = sqlc.arg(id);

-- name: LinhaDoTempo :many
-- E-mail e manual juntas, a mais recente primeiro (cenário 3); leitura e prazo nulos = ainda não há.
SELECT m.id, m.origem, m.data_movimento, m.recebido_em, m.assunto, m.remetente, m.texto,
       l.situacao AS leitura_situacao, l.tipo AS leitura_tipo, l.resumo_equipe, l.resumo_cliente,
       (l.editada_por IS NOT NULL)::bool AS leitura_editada, l.avisada_em,
       pz.id AS prazo_id, pz.dias AS prazo_dias, pz.corrido AS prazo_corrido, pz.data_limite AS prazo_data_limite,
       pz.cumprido_em AS prazo_cumprido_em
FROM movimentacoes m
LEFT JOIN leituras_movimentacao l ON l.tenant_id = m.tenant_id AND l.movimentacao_id = m.id
LEFT JOIN prazos pz ON pz.tenant_id = m.tenant_id AND pz.movimentacao_id = m.id
WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.processo_id = sqlc.arg(processo_id)
ORDER BY m.data_movimento DESC, m.recebido_em DESC, m.id DESC;

-- name: CadastrarProcesso :one
-- Sem linha de volta (pgx.ErrNoRows): o número já existe no escritório; ProcessoPorNumero abre o existente (cenário 1).
INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por, area, parte_contraria, situacao, segredo_justica,
                       criado_por)
VALUES (sqlc.arg(tenant_id), sqlc.arg(numero_cnj), sqlc.narg(contato_id),
        CASE WHEN sqlc.narg(contato_id)::uuid IS NULL THEN 'ninguem' ELSE 'equipe' END,
        sqlc.narg(area), sqlc.narg(parte_contraria), sqlc.arg(situacao), sqlc.arg(segredo_justica), sqlc.arg(criado_por))
ON CONFLICT (tenant_id, numero_cnj) DO NOTHING
RETURNING id;

-- name: ProcessoPorNumero :one
SELECT id FROM processos WHERE tenant_id = sqlc.arg(tenant_id) AND numero_cnj = sqlc.arg(numero_cnj);

-- name: EditarProcesso :one
-- muda_area e muda_parte_contraria: false = não mexe; true com nulo = apaga. Sem linha de volta: não é do tenant.
UPDATE processos SET
    area            = CASE WHEN sqlc.arg(muda_area)::bool THEN sqlc.narg(area)::text ELSE area END,
    parte_contraria = CASE WHEN sqlc.arg(muda_parte_contraria)::bool THEN sqlc.narg(parte_contraria)::text ELSE parte_contraria END,
    situacao        = COALESCE(sqlc.narg(situacao)::text, situacao),
    segredo_justica = COALESCE(sqlc.narg(segredo_justica)::bool, segredo_justica)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id)
RETURNING id;

-- name: LancarMovimentacao :one
-- Manual da equipe; sem linha de volta: o processo não é do tenant. O job movimentacao.ler nasce na mesma transação.
INSERT INTO movimentacoes (tenant_id, processo_id, origem, data_movimento, recebido_em, texto, criado_por)
SELECT p.tenant_id, p.id, 'manual', sqlc.arg(data_movimento), now(), sqlc.arg(texto), sqlc.arg(criado_por)
FROM processos p
WHERE p.tenant_id = sqlc.arg(tenant_id) AND p.id = sqlc.arg(processo_id)
RETURNING id, recebido_em;

-- name: CorrigirLeitura :one
-- A equipe vence o agente (cenário 29): grava como lida e marca editada_por. Sem linha: a movimentação não é do tenant.
INSERT INTO leituras_movimentacao (tenant_id, movimentacao_id, situacao, tipo, resumo_equipe, resumo_cliente, editada_por)
SELECT m.tenant_id, m.id, 'lida', sqlc.arg(tipo), sqlc.arg(resumo_equipe), sqlc.arg(resumo_cliente), sqlc.arg(editada_por)
FROM movimentacoes m
WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.id = sqlc.arg(movimentacao_id)
ON CONFLICT (tenant_id, movimentacao_id) DO UPDATE SET
    situacao       = 'lida',
    tipo           = EXCLUDED.tipo,
    resumo_equipe  = EXCLUDED.resumo_equipe,
    resumo_cliente = EXCLUDED.resumo_cliente,
    editada_por    = EXCLUDED.editada_por
RETURNING situacao, tipo, resumo_equipe, resumo_cliente, avisada_em;

-- name: RestaAConferir :one
-- O aviso "a conferir" é um por processo (RefID do Leitor): só fecha quando nenhuma leitura dele continua a conferir.
SELECT EXISTS (
    SELECT 1 FROM leituras_movimentacao l
    JOIN movimentacoes m ON m.tenant_id = l.tenant_id AND m.id = l.movimentacao_id
    WHERE l.tenant_id = sqlc.arg(tenant_id) AND m.processo_id = sqlc.arg(processo_id) AND l.situacao = 'a_conferir'
)::bool AS resta;

-- name: DefinirPrazo :one
-- A equipe lança ou corrige (cenário 7); data_limite vem calculada do Go. Data trocada reabre os avisos dela.
-- Sem linha: a movimentação não é do tenant.
INSERT INTO prazos (tenant_id, movimentacao_id, dias, corrido, data_limite, criado_por)
SELECT m.tenant_id, m.id, sqlc.arg(dias), sqlc.arg(corrido), sqlc.arg(data_limite), sqlc.arg(criado_por)
FROM movimentacoes m
WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.id = sqlc.arg(movimentacao_id)
ON CONFLICT (tenant_id, movimentacao_id) DO UPDATE SET
    dias           = EXCLUDED.dias,
    corrido        = EXCLUDED.corrido,
    data_limite    = EXCLUDED.data_limite,
    criado_por     = EXCLUDED.criado_por,
    avisado_antes  = prazos.avisado_antes AND prazos.data_limite = EXCLUDED.data_limite,
    avisado_no_dia = prazos.avisado_no_dia AND prazos.data_limite = EXCLUDED.data_limite
RETURNING id, dias, corrido, data_limite, cumprido_em;

-- name: CumprirPrazo :one
-- Repetir não muda a data (cenário 9). processo_id: para fechar o aviso do prazo. Sem linha: não é do tenant.
UPDATE prazos pz SET cumprido_em = COALESCE(pz.cumprido_em, now())
FROM movimentacoes m
WHERE pz.tenant_id = sqlc.arg(tenant_id) AND pz.id = sqlc.arg(id)
  AND m.tenant_id = pz.tenant_id AND m.id = pz.movimentacao_id
RETURNING pz.id, pz.dias, pz.corrido, pz.data_limite, pz.cumprido_em, m.processo_id;

-- name: AvisarPrazosAntes :many
-- Job diário, entre escritórios (exceção declarada: só ids, número e data, sem segredo). Marca e devolve, numa vez só,
-- os prazos em aberto que vencem até ate (3 dias úteis, do Go) e ainda não tiveram o aviso de antes (cenário 9).
-- Rodar na transação que cria os avisos: dois jobs juntos não avisam duas vezes.
UPDATE prazos pz SET avisado_antes = true
FROM movimentacoes m
JOIN processos p ON p.tenant_id = m.tenant_id AND p.id = m.processo_id
WHERE m.tenant_id = pz.tenant_id AND m.id = pz.movimentacao_id
  AND pz.cumprido_em IS NULL AND NOT pz.avisado_antes
  AND pz.data_limite > sqlc.arg(hoje)::date AND pz.data_limite <= sqlc.arg(ate)::date
RETURNING pz.tenant_id, pz.id, m.processo_id, p.numero_cnj, pz.data_limite;

-- name: AvisarPrazosNoDia :many
-- Como AvisarPrazosAntes, para o aviso do dia: prazos em aberto com data limite até hoje.
UPDATE prazos pz SET avisado_no_dia = true
FROM movimentacoes m
JOIN processos p ON p.tenant_id = m.tenant_id AND p.id = m.processo_id
WHERE m.tenant_id = pz.tenant_id AND m.id = pz.movimentacao_id
  AND pz.cumprido_em IS NULL AND NOT pz.avisado_no_dia
  AND pz.data_limite <= sqlc.arg(hoje)::date
RETURNING pz.tenant_id, pz.id, m.processo_id, p.numero_cnj, pz.data_limite;

-- name: AvisarParados :many
-- Job diário, entre escritórios (exceção declarada: só ids, número e dias). Ativos sem movimentação há mais de 31 dias
-- (cenário 10), um aviso por processo enquanto continuar parado: parado_avisado_em depois da última movimentação já
-- avisou. Marca e devolve numa vez só, na transação que cria os avisos.
UPDATE processos p SET parado_avisado_em = now()
FROM (SELECT p2.id,
             COALESCE(max(m.data_movimento), (p2.criado_em AT TIME ZONE 'America/Sao_Paulo')::date) AS ultima
      FROM processos p2
      LEFT JOIN movimentacoes m ON m.tenant_id = p2.tenant_id AND m.processo_id = p2.id
      WHERE p2.situacao = 'ativo'
      GROUP BY p2.id) u
WHERE p.id = u.id
  AND u.ultima < sqlc.arg(hoje)::date - 31
  AND (p.parado_avisado_em IS NULL OR (p.parado_avisado_em AT TIME ZONE 'America/Sao_Paulo')::date < u.ultima)
RETURNING p.tenant_id, p.id, p.numero_cnj, (sqlc.arg(hoje)::date - u.ultima)::int AS dias_parado;

-- Spec 026, partes E e F (agentes Leitor e Aviso ao cliente).

-- name: MovimentacaoParaLer :one
-- leitura_* nulas = ainda não lida (cenário 28: job repetido reaproveita a leitura gravada).
SELECT m.id, m.origem, m.texto, m.data_movimento, m.processo_id, p.numero_cnj, p.contato_id, p.situacao,
       p.segredo_justica, l.id AS leitura_id, l.situacao AS leitura_situacao,
       (l.editada_por IS NOT NULL)::bool AS leitura_editada
FROM movimentacoes m
JOIN processos p ON p.tenant_id = m.tenant_id AND p.id = m.processo_id
LEFT JOIN leituras_movimentacao l ON l.tenant_id = m.tenant_id AND l.movimentacao_id = m.id
WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.id = sqlc.arg(id);

-- name: GravarLeitura :one
-- Uma leitura por movimentação (cenário 28); nunca sobrescreve, nem a do agente nem a da equipe (cenário 29).
-- Sem linha de volta (pgx.ErrNoRows): já havia leitura. A FK composta recusa movimentação de outro tenant.
INSERT INTO leituras_movimentacao (tenant_id, movimentacao_id, situacao, tipo, resumo_equipe, resumo_cliente, modelo,
                                   tokens_entrada, tokens_saida, custo_centavos)
VALUES (sqlc.arg(tenant_id), sqlc.arg(movimentacao_id), sqlc.arg(situacao), sqlc.narg(tipo), sqlc.narg(resumo_equipe),
        sqlc.narg(resumo_cliente), sqlc.arg(modelo), sqlc.arg(tokens_entrada), sqlc.arg(tokens_saida),
        sqlc.arg(custo_centavos))
ON CONFLICT (tenant_id, movimentacao_id) DO NOTHING
RETURNING id;

-- name: GravarPrazoDoLeitor :many
-- Só o prazo escrito no texto (cenário 25), sem criado_por; prazo já lançado (da equipe ou de leitura anterior) fica.
-- Devolve o id só do prazo novo (nenhuma linha no conflito), para o prazo.criado.v1 (spec 045, item 9).
INSERT INTO prazos (tenant_id, movimentacao_id, dias, corrido, data_limite)
VALUES (sqlc.arg(tenant_id), sqlc.arg(movimentacao_id), sqlc.arg(dias), sqlc.arg(corrido), sqlc.arg(data_limite))
ON CONFLICT (tenant_id, movimentacao_id) DO NOTHING
RETURNING id;

-- name: LigarPeloAgente :execrows
-- Cenário 29a: o agente liga pelo CPF ou pelo nome só o processo ainda sem cliente; 0 linhas = já tinha cliente.
UPDATE processos SET contato_id = sqlc.arg(contato_id), ligado_por = sqlc.arg(ligado_por)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND contato_id IS NULL
  AND sqlc.arg(ligado_por)::text IN ('agente_cpf', 'agente_nome');

-- name: ProcessoParaAvisar :one
SELECT numero_cnj, contato_id, situacao, segredo_justica FROM processos
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: LeiturasParaAvisar :many
-- Lidas e ainda não avisadas do processo, da mais antiga para a mais nova (cenário 34 agrupa o dia).
SELECT l.id, l.tipo, l.resumo_cliente, m.id AS movimentacao_id, m.data_movimento
FROM leituras_movimentacao l
JOIN movimentacoes m ON m.tenant_id = l.tenant_id AND m.id = l.movimentacao_id
WHERE l.tenant_id = sqlc.arg(tenant_id) AND m.processo_id = sqlc.arg(processo_id)
  AND l.situacao = 'lida' AND l.avisada_em IS NULL
ORDER BY m.data_movimento, m.id;

-- name: MarcarAvisadas :many
-- Cada movimentação é avisada uma vez só (cenário 35): devolve só as que esta chamada marcou.
UPDATE leituras_movimentacao SET avisada_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = ANY(sqlc.arg(ids)::uuid[]) AND avisada_em IS NULL
RETURNING id;

-- name: DesmarcarAvisadas :exec
-- O envio não saiu: devolve a marca para a próxima janela tentar de novo.
UPDATE leituras_movimentacao SET avisada_em = NULL
WHERE tenant_id = sqlc.arg(tenant_id) AND id = ANY(sqlc.arg(ids)::uuid[]);

-- Spec 026, parte D (consulta do cliente).

-- name: ProcessosDoContato :many
-- Inclui os de segredo de justiça só com a marca: o agente passa ao advogado sem ler nada deles (cenário 18).
SELECT p.id, p.numero_cnj, p.situacao, p.parte_contraria, p.segredo_justica
FROM processos p
LEFT JOIN LATERAL (
    SELECT max(m.data_movimento)::date AS ultima FROM movimentacoes m
    WHERE m.tenant_id = p.tenant_id AND m.processo_id = p.id) u ON true
WHERE p.tenant_id = sqlc.arg(tenant_id) AND p.contato_id = sqlc.arg(contato_id)
ORDER BY u.ultima DESC NULLS LAST, p.id;

-- name: UltimasMovimentacoesDosProcessos :many
-- As 3 mais recentes de cada processo (cenário 15). Segredo de justiça nunca sai daqui. texto: o resumo ao cliente da
-- leitura "lida", senão até 2.000 caracteres do texto (cenário 20); tipo vazio = sem leitura. Sem prazo, nota nem
-- resumo da equipe.
SELECT p.id AS processo_id, mv.data_movimento, mv.tipo, mv.texto
FROM processos p
CROSS JOIN LATERAL (
    SELECT m.data_movimento, COALESCE(CASE WHEN l.situacao = 'lida' THEN l.tipo END, '')::text AS tipo,
           (CASE WHEN l.situacao = 'lida' THEN l.resumo_cliente ELSE left(m.texto, 2000) END)::text AS texto
    FROM movimentacoes m
    LEFT JOIN leituras_movimentacao l ON l.tenant_id = m.tenant_id AND l.movimentacao_id = m.id
    WHERE m.tenant_id = p.tenant_id AND m.processo_id = p.id
    ORDER BY m.data_movimento DESC, m.recebido_em DESC, m.id DESC
    LIMIT 3) mv
WHERE p.tenant_id = sqlc.arg(tenant_id) AND p.id = ANY(sqlc.arg(ids)::uuid[]) AND NOT p.segredo_justica
ORDER BY p.id, mv.data_movimento DESC;

-- Spec 042. dia = recebimento em São Paulo. de e ate nulos = período tudo. Os prazos não seguem o período,
-- como no NM ONE (painel_movimentacoes conta prazos sobre a base inteira): prazo vencido nunca some do cartão.

-- name: SomarMovimentacoesDoPainel :one
SELECT count(*) FILTER (WHERE base.dia = sqlc.arg(hoje)::date)::int AS chegaram_hoje,
       count(*) FILTER (WHERE base.dia > sqlc.arg(hoje)::date - 7)::int AS chegaram_sete_dias,
       count(*) FILTER (WHERE l.situacao IS DISTINCT FROM 'lida')::int AS nao_lidas,
       count(*) FILTER (WHERE l.situacao = 'a_conferir')::int AS a_conferir,
       count(*) FILTER (WHERE l.situacao = 'lida')::int AS analisadas
FROM (
    SELECT m.id, (m.recebido_em AT TIME ZONE 'America/Sao_Paulo')::date AS dia
    FROM movimentacoes m
    WHERE m.tenant_id = sqlc.arg(tenant_id)
      AND (sqlc.narg(de)::date IS NULL OR (m.recebido_em AT TIME ZONE 'America/Sao_Paulo')::date >= sqlc.narg(de))
      AND (sqlc.narg(ate)::date IS NULL OR (m.recebido_em AT TIME ZONE 'America/Sao_Paulo')::date <= sqlc.narg(ate))
) base
LEFT JOIN leituras_movimentacao l ON l.tenant_id = sqlc.arg(tenant_id) AND l.movimentacao_id = base.id;

-- name: SomarPrazosDoPainel :one
SELECT count(*) FILTER (WHERE pz.data_limite < sqlc.arg(hoje) AND pz.cumprido_em IS NULL)::int AS vencidos,
       count(*) FILTER (WHERE pz.data_limite = sqlc.arg(hoje) AND pz.cumprido_em IS NULL)::int AS vencem_hoje,
       count(*) FILTER (WHERE pz.data_limite IN (sqlc.arg(hoje)::date, sqlc.arg(hoje)::date + 1)
                          AND pz.cumprido_em IS NULL)::int AS vencem_hoje_ou_amanha,
       count(*) FILTER (WHERE pz.data_limite BETWEEN sqlc.arg(hoje)::date AND sqlc.arg(hoje)::date + 3
                          AND pz.cumprido_em IS NULL)::int AS vencem_em_3,
       count(*) FILTER (WHERE pz.data_limite BETWEEN sqlc.arg(hoje)::date AND sqlc.arg(hoje)::date + 7
                          AND pz.cumprido_em IS NULL)::int AS proximos_7,
       count(*) FILTER (WHERE pz.cumprido_em IS NULL)::int AS abertos
FROM prazos pz
WHERE pz.tenant_id = sqlc.arg(tenant_id);

-- name: SomarProcessosDoPainel :one
-- Parado é a regra da 026: ativo sem movimentação há mais de 31 dias. Não segue o período do painel.
SELECT count(*) FILTER (WHERE p.situacao = 'ativo')::int AS em_andamento,
       count(*) FILTER (WHERE p.situacao = 'ativo' AND COALESCE(u.ultima,
           (p.criado_em AT TIME ZONE 'America/Sao_Paulo')::date) < sqlc.arg(hoje)::date - 31)::int AS parados
FROM processos p
LEFT JOIN LATERAL (
    SELECT max(m.data_movimento)::date AS ultima FROM movimentacoes m
    WHERE m.tenant_id = p.tenant_id AND m.processo_id = p.id) u ON true
WHERE p.tenant_id = sqlc.arg(tenant_id);

-- name: PainelPorDia :many
SELECT base.dia, count(*)::int AS total
FROM (
    SELECT (m.recebido_em AT TIME ZONE 'America/Sao_Paulo')::date AS dia
    FROM movimentacoes m
    WHERE m.tenant_id = sqlc.arg(tenant_id)
      AND (sqlc.narg(de)::date IS NULL OR (m.recebido_em AT TIME ZONE 'America/Sao_Paulo')::date >= sqlc.narg(de))
      AND (sqlc.narg(ate)::date IS NULL OR (m.recebido_em AT TIME ZONE 'America/Sao_Paulo')::date <= sqlc.narg(ate))
) base
GROUP BY base.dia
ORDER BY base.dia;

-- name: PainelPorTribunal :many
-- segmento = J e TR (3 dígitos). A sigla fica no Go, em Tribunal.
SELECT substr(p.numero_cnj, 14, 3)::text AS segmento, count(*)::int AS total
FROM movimentacoes m
JOIN processos p ON p.tenant_id = m.tenant_id AND p.id = m.processo_id
WHERE m.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(de)::date IS NULL OR (m.recebido_em AT TIME ZONE 'America/Sao_Paulo')::date >= sqlc.narg(de))
  AND (sqlc.narg(ate)::date IS NULL OR (m.recebido_em AT TIME ZONE 'America/Sao_Paulo')::date <= sqlc.narg(ate))
GROUP BY segmento
ORDER BY total DESC, segmento;

-- name: PainelPorTipo :many
-- tipo vazio = sem leitura ou leitura sem tipo: a tela diz "A conferir".
SELECT COALESCE(l.tipo, '')::text AS tipo, count(*)::int AS total
FROM movimentacoes m
LEFT JOIN leituras_movimentacao l ON l.tenant_id = m.tenant_id AND l.movimentacao_id = m.id
WHERE m.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(de)::date IS NULL OR (m.recebido_em AT TIME ZONE 'America/Sao_Paulo')::date >= sqlc.narg(de))
  AND (sqlc.narg(ate)::date IS NULL OR (m.recebido_em AT TIME ZONE 'America/Sao_Paulo')::date <= sqlc.narg(ate))
GROUP BY 1
ORDER BY total DESC, tipo;

-- name: ListarPrazosEmAberto :many
-- As 12 mais apertadas; o total do cartão vem de SomarPrazosDoPainel (spec 042).
SELECT pz.id, pz.movimentacao_id, m.processo_id, p.numero_cnj,
       COALESCE(p.parte_contraria, '')::text AS parte_contraria, pz.data_limite, pz.dias, pz.corrido,
       COALESCE(l.tipo, '')::text AS tipo, COALESCE(l.resumo_equipe, '')::text AS resumo_equipe
FROM prazos pz
JOIN movimentacoes m ON m.tenant_id = pz.tenant_id AND m.id = pz.movimentacao_id
JOIN processos p ON p.tenant_id = m.tenant_id AND p.id = m.processo_id
LEFT JOIN leituras_movimentacao l ON l.tenant_id = m.tenant_id AND l.movimentacao_id = m.id
WHERE pz.tenant_id = sqlc.arg(tenant_id) AND pz.cumprido_em IS NULL
ORDER BY pz.data_limite, pz.id
LIMIT 12;

-- name: PrazosEmAbertoDoCliente :many
-- Orquestrador (spec 044, R2): prazos em aberto dos processos dos contatos da pasta; a janela fica na regra.
SELECT pz.id, m.processo_id, p.numero_cnj, pz.data_limite
FROM prazos pz
JOIN movimentacoes m ON m.tenant_id = pz.tenant_id AND m.id = pz.movimentacao_id
JOIN processos p ON p.tenant_id = m.tenant_id AND p.id = m.processo_id
JOIN clientes_contatos cc ON cc.tenant_id = p.tenant_id AND cc.contato_id = p.contato_id
WHERE pz.tenant_id = sqlc.arg(tenant_id) AND cc.cliente_id = sqlc.arg(cliente_id) AND pz.cumprido_em IS NULL
ORDER BY pz.data_limite, pz.id;

-- name: PrazoParaTarefa :one
-- Spec 045, itens 9, 10 e 14: o que a tarefa do prazo precisa. Responsável: quem lançou o prazo ou a movimentação
-- (nulo quando os dois vieram do e-mail e do Leitor). Sem linha: o prazo não é do tenant.
SELECT pz.id, pz.data_limite, pz.cumprido_em, m.id AS movimentacao_id, m.processo_id, p.numero_cnj,
       COALESCE(pz.criado_por, m.criado_por)::uuid AS responsavel_id
FROM prazos pz
JOIN movimentacoes m ON m.tenant_id = pz.tenant_id AND m.id = pz.movimentacao_id
JOIN processos p ON p.tenant_id = m.tenant_id AND p.id = m.processo_id
WHERE pz.tenant_id = sqlc.arg(tenant_id) AND pz.id = sqlc.arg(id);

-- Spec 049-B, item 11 (painel Jurídico, só admin): ativos sem movimentação há 30 dias ou mais, os mais parados primeiro,
-- até 20; total conta todos. Mesma conta de dias_parado da lista (spec 026, cenário 4).

-- name: ParadosDoPainel :many
SELECT p.id, p.numero_cnj, (sqlc.arg(hoje)::date - u.ultima)::int AS dias_parado, count(*) OVER () AS total
FROM processos p
CROSS JOIN LATERAL (
    SELECT COALESCE(max(m.data_movimento)::date, (p.criado_em AT TIME ZONE 'America/Sao_Paulo')::date) AS ultima
    FROM movimentacoes m WHERE m.tenant_id = p.tenant_id AND m.processo_id = p.id) u
WHERE p.tenant_id = sqlc.arg(tenant_id) AND p.situacao = 'ativo' AND u.ultima <= sqlc.arg(hoje)::date - 30
ORDER BY u.ultima, p.id
LIMIT 20;

-- name: DarCiencia :execrows
-- Idempotente: só a pendente muda; quem e quando da primeira ciência ficam.
UPDATE movimentacoes SET ciencia_em = now(), ciencia_por = sqlc.arg(por)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = ANY(sqlc.arg(ids)::uuid[]) AND ciencia_em IS NULL;

-- name: DesfazerCiencia :exec
UPDATE movimentacoes SET ciencia_em = NULL, ciencia_por = NULL
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: ExisteMovimentacao :one
SELECT EXISTS (SELECT 1 FROM movimentacoes WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id))::bool;

-- name: MovimentacoesPorAdvogado :many
-- O responsável da caixa por onde chegou vence o advogado do cliente (spec 073, cenário 5).
SELECT COALESCE(cx.responsavel_id, cl.advogado_id) AS advogado_id, COALESCE(u.nome, '')::text AS advogado_nome,
       count(*) FILTER (WHERE m.ciencia_em IS NULL)::int AS pendentes, count(*)::int AS total
FROM movimentacoes m
JOIN processos p ON p.tenant_id = m.tenant_id AND p.id = m.processo_id
LEFT JOIN clientes_contatos cc ON cc.tenant_id = p.tenant_id AND cc.contato_id = p.contato_id
LEFT JOIN clientes cl ON cl.tenant_id = cc.tenant_id AND cl.id = cc.cliente_id
LEFT JOIN caixas_movimentacao cx ON cx.tenant_id = m.tenant_id AND cx.id = m.caixa_id
LEFT JOIN usuarios u ON u.tenant_id = m.tenant_id AND u.id = COALESCE(cx.responsavel_id, cl.advogado_id)
WHERE m.tenant_id = sqlc.arg(tenant_id)
GROUP BY COALESCE(cx.responsavel_id, cl.advogado_id), u.nome
ORDER BY pendentes DESC, advogado_nome;

-- Caixas de movimentação (NM ONE, EmailsDeMovimentacao.tsx).

-- name: ListarCaixasMovimentacao :many
SELECT c.id, c.nome, c.email_origem, c.responsavel_id, c.ativa, COALESCE(u.nome, '')::text AS responsavel_nome,
       count(m.id) AS total_recebidas, max(m.recebido_em)::timestamptz AS ultima_recebida_em
FROM caixas_movimentacao c
LEFT JOIN usuarios u ON u.tenant_id = c.tenant_id AND u.id = c.responsavel_id
LEFT JOIN movimentacoes m ON m.tenant_id = c.tenant_id AND m.caixa_id = c.id
WHERE c.tenant_id = $1
GROUP BY c.id, u.nome
ORDER BY c.nome;

-- name: CriarCaixaMovimentacao :one
-- Sem linha de volta (pgx.ErrNoRows): o e-mail já estava cadastrado no escritório.
INSERT INTO caixas_movimentacao (tenant_id, nome, email_origem, responsavel_id)
SELECT sqlc.arg(tenant_id), sqlc.arg(nome), sqlc.arg(email_origem), sqlc.narg(responsavel_id)
ON CONFLICT (tenant_id, email_origem) DO NOTHING
RETURNING id;

-- name: AtualizarCaixaMovimentacao :execrows
UPDATE caixas_movimentacao
SET nome = coalesce(sqlc.narg(nome), nome),
    responsavel_id = CASE WHEN sqlc.arg(mudar_responsavel)::boolean THEN sqlc.narg(responsavel_id) ELSE responsavel_id END,
    ativa = coalesce(sqlc.narg(ativa), ativa)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: RemoverCaixaMovimentacao :execrows
DELETE FROM caixas_movimentacao WHERE tenant_id = $1 AND id = $2;

-- name: CaixasDoEscritorio :many
-- Para a leitura: o e-mail de cada caixa e se está ativa.
SELECT id, email_origem, ativa FROM caixas_movimentacao WHERE tenant_id = $1;

-- name: ResponsavelDoEscritorio :one
SELECT EXISTS (SELECT 1 FROM usuarios WHERE tenant_id = $1 AND id = $2);

-- name: ListarProcessosJurimetria :many
-- Jurimetria (spec 066-F): um processo por linha; o Go agrupa e filtra. Início = a primeira movimentação; sentença =
-- a primeira movimentação lida como sentença.
SELECT p.contato_id, p.vara, substr(p.numero_cnj, 14, 3)::text AS segmento, p.area, p.situacao, p.posicao_cliente,
       (SELECT min(m.data_movimento) FROM movimentacoes m
        WHERE m.tenant_id = p.tenant_id AND m.processo_id = p.id)::date AS inicio,
       (SELECT min(m.data_movimento) FROM movimentacoes m
        JOIN leituras_movimentacao l ON l.tenant_id = m.tenant_id AND l.movimentacao_id = m.id
        WHERE m.tenant_id = p.tenant_id AND m.processo_id = p.id AND l.tipo = 'sentenca')::date AS sentenca
FROM processos p
WHERE p.tenant_id = @tenant_id;

-- name: SalvarContaGmail :exec
-- Reconectar a mesma conta troca o token e limpa o erro, mas segue do ponto onde a leitura parou: os e-mails da queda
-- ainda entram. Outra conta começa do ponto atual dela e relê os 90 dias.
INSERT INTO gmail_contas (tenant_id, endereco, token_cifrado, history_id)
VALUES (sqlc.arg(tenant_id), sqlc.arg(endereco), sqlc.arg(token_cifrado), sqlc.arg(history_id))
ON CONFLICT (tenant_id) DO UPDATE SET endereco = EXCLUDED.endereco, token_cifrado = EXCLUDED.token_cifrado,
    history_id = CASE WHEN gmail_contas.endereco = EXCLUDED.endereco THEN gmail_contas.history_id ELSE EXCLUDED.history_id END,
    historico_em = CASE WHEN gmail_contas.endereco = EXCLUDED.endereco THEN gmail_contas.historico_em END,
    conectada_em = now(), erro = NULL;

-- name: LerContaGmail :one
SELECT tenant_id, endereco, token_cifrado, history_id, conectada_em, erro FROM gmail_contas WHERE tenant_id = sqlc.arg(tenant_id);

-- name: ListarContasGmail :many
-- Única leitura entre escritórios: o job periódico só descobre quem ler; conta com erro espera o "Reconectar".
SELECT tenant_id FROM gmail_contas WHERE erro IS NULL;

-- name: AvancarHistoricoGmail :execrows
-- Só avança de onde esta leitura partiu: 0 linhas = outra leitura ou reconexão chegou antes.
UPDATE gmail_contas SET history_id = sqlc.arg(novo) WHERE tenant_id = sqlc.arg(tenant_id) AND history_id = sqlc.arg(anterior);

-- name: MarcarErroGmail :exec
UPDATE gmail_contas SET erro = sqlc.arg(erro) WHERE tenant_id = sqlc.arg(tenant_id);

-- name: ApagarContaGmail :exec
DELETE FROM gmail_contas WHERE tenant_id = sqlc.arg(tenant_id);

-- name: MovimentacaoEmailRepetida :one
-- O mesmo e-mail lido pelo Outlook e pelo Gmail (encaminhado) tem ids diferentes: mesmo processo, remetente e assunto
-- recebidos com até 10 min de diferença contam como repetidos.
SELECT EXISTS (
    SELECT 1 FROM movimentacoes
    WHERE tenant_id = sqlc.arg(tenant_id) AND processo_id = sqlc.arg(processo_id) AND origem = 'email'
      AND remetente = sqlc.arg(remetente)::text AND assunto = sqlc.arg(assunto)::text
      AND recebido_em BETWEEN sqlc.arg(recebido_em)::timestamptz - interval '10 minutes'
                          AND sqlc.arg(recebido_em)::timestamptz + interval '10 minutes'
);

-- name: ProcessosParaRevisao :many
-- Bom dia, situação 4 (spec 093): processos distintos com o sinal de maior prioridade: 1 prazo aberto até hoje+3
-- (inclui vencidos), 2 movimentação sem ciência ou leitura a conferir, 3 ativo parado há 30 dias (ParadosDoPainel).
WITH sinais AS (
    SELECT m.processo_id, 1 AS prioridade
    FROM prazos pz JOIN movimentacoes m ON m.tenant_id = pz.tenant_id AND m.id = pz.movimentacao_id
    WHERE pz.tenant_id = sqlc.arg(tenant_id) AND pz.cumprido_em IS NULL AND pz.data_limite <= sqlc.arg(hoje)::date + 3
    UNION ALL
    SELECT m.processo_id, 2 FROM movimentacoes m
    WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.ciencia_em IS NULL
    UNION ALL
    SELECT m.processo_id, 2
    FROM leituras_movimentacao l JOIN movimentacoes m ON m.tenant_id = l.tenant_id AND m.id = l.movimentacao_id
    WHERE l.tenant_id = sqlc.arg(tenant_id) AND l.situacao = 'a_conferir'
    UNION ALL
    SELECT p.id, 3 FROM processos p
    CROSS JOIN LATERAL (
        SELECT COALESCE(max(m.data_movimento)::date, (p.criado_em AT TIME ZONE 'America/Sao_Paulo')::date) AS ultima
        FROM movimentacoes m WHERE m.tenant_id = p.tenant_id AND m.processo_id = p.id) u
    WHERE p.tenant_id = sqlc.arg(tenant_id) AND p.situacao = 'ativo' AND u.ultima <= sqlc.arg(hoje)::date - 30
), melhor AS (
    SELECT processo_id, min(prioridade) AS prioridade FROM sinais GROUP BY processo_id
)
SELECT p.id, p.numero_cnj, b.prioridade::int AS prioridade, count(*) OVER () AS total
FROM melhor b JOIN processos p ON p.tenant_id = sqlc.arg(tenant_id) AND p.id = b.processo_id
ORDER BY b.prioridade, p.id
LIMIT 100;

-- name: TemProcessos :one
-- Bom dia (093): sem nenhum processo, a revisão prioritária é fonte sem dados.
SELECT EXISTS (SELECT 1 FROM processos WHERE tenant_id = @tenant_id) AS tem;

-- name: PrazosEmAbertoAte :many
-- Spec 110: todos os prazos não cumpridos com data limite até o dia dado, vencidos incluídos (a regra do
-- SomarPrazosDoPainel), sem o corte de 12 da ListarPrazosEmAberto. O nome do cliente é do módulo contato.
SELECT pz.id, m.processo_id, p.numero_cnj, p.contato_id, COALESCE(p.parte_contraria, '')::text AS parte_contraria, pz.data_limite, pz.dias, pz.corrido,
       COALESCE(l.tipo, '')::text AS tipo, COALESCE(l.resumo_equipe, '')::text AS resumo_equipe
FROM prazos pz
JOIN movimentacoes m ON m.tenant_id = pz.tenant_id AND m.id = pz.movimentacao_id
JOIN processos p ON p.tenant_id = m.tenant_id AND p.id = m.processo_id
LEFT JOIN leituras_movimentacao l ON l.tenant_id = m.tenant_id AND l.movimentacao_id = m.id
WHERE pz.tenant_id = sqlc.arg(tenant_id) AND pz.cumprido_em IS NULL AND pz.data_limite <= sqlc.arg(ate)::date
ORDER BY pz.data_limite, pz.id;

-- name: ResponsaveisDosProcessos :many
-- Spec 110: quem responde por cada processo, só gente ativa: o responsável da caixa da movimentação mais nova que tem um
-- (spec 073) e o advogado e o estagiário das pastas não arquivadas do cliente. Processo sem ninguém não volta.
SELECT x.processo_id, array_agg(DISTINCT x.usuario_id)::uuid[] AS responsaveis
FROM (
    SELECT p.id AS processo_id, unnest(ARRAY[cl.advogado_id, cl.estagiario_id]) AS usuario_id
    FROM processos p
    JOIN clientes_contatos cc ON cc.tenant_id = p.tenant_id AND cc.contato_id = p.contato_id
    JOIN clientes cl ON cl.tenant_id = cc.tenant_id AND cl.id = cc.cliente_id AND cl.arquivado_em IS NULL
    WHERE p.tenant_id = sqlc.arg(tenant_id)
    UNION ALL
    (SELECT DISTINCT ON (m.processo_id) m.processo_id, cx.responsavel_id
     FROM movimentacoes m
     JOIN caixas_movimentacao cx ON cx.tenant_id = m.tenant_id AND cx.id = m.caixa_id AND cx.responsavel_id IS NOT NULL
     WHERE m.tenant_id = sqlc.arg(tenant_id)
     ORDER BY m.processo_id, m.data_movimento DESC, m.id DESC)
) x
JOIN usuarios u ON u.tenant_id = sqlc.arg(tenant_id) AND u.id = x.usuario_id AND u.ativo
GROUP BY x.processo_id;

-- name: PartesComPalavra :many
-- Spec 107, item 2: as partes contrárias que dividem alguma palavra com o tema da pesquisa.
SELECT DISTINCT parte_contraria::text FROM processos
WHERE tenant_id = @tenant_id AND regexp_split_to_array(nome_normalizado(parte_contraria), '[^[:alnum:]]+') && @palavras::text[];

-- name: AdvogadoAtivoDoCliente :one
-- Quem recebe o aviso da movimentação que veio do e-mail; sem advogado ativo, sem linha.
SELECT u.id FROM clientes c JOIN usuarios u ON u.tenant_id = c.tenant_id AND u.id = c.advogado_id
    AND u.ativo WHERE c.tenant_id = @tenant_id AND c.id = @cliente_id;

-- name: AndamentosDoCliente :many
-- Spec 115, item 14b: os andamentos dos processos ligados à pasta (o elo de ListarProcessos). Só o manual tem autor; o do
-- e-mail chega sozinho. Até @teto de cada origem, para o último lançado por alguém não sumir; total conta todos.
SELECT x.processo_id, x.numero_cnj, x.origem, x.data_movimento, x.recebido_em, x.resumo, x.quem, x.total
FROM (SELECT m.id, m.processo_id, p.numero_cnj, m.origem, m.data_movimento, m.recebido_em,
             coalesce(nullif(l.resumo_equipe, ''), nullif(m.texto, ''), m.assunto, '')::text AS resumo,
             coalesce(u.nome, '')::text AS quem, count(*) OVER ()::integer AS total,
             row_number() OVER (PARTITION BY m.origem ORDER BY m.data_movimento DESC, m.recebido_em DESC, m.id DESC) AS ordem
      FROM movimentacoes m
      JOIN processos p ON p.tenant_id = m.tenant_id AND p.id = m.processo_id
      LEFT JOIN leituras_movimentacao l ON l.tenant_id = m.tenant_id AND l.movimentacao_id = m.id
      LEFT JOIN usuarios u ON u.tenant_id = m.tenant_id AND u.id = m.criado_por
      WHERE m.tenant_id = @tenant_id
        AND EXISTS (SELECT 1 FROM clientes_contatos cc
                    WHERE cc.tenant_id = p.tenant_id AND cc.cliente_id = @cliente_id AND cc.contato_id = p.contato_id)) x
WHERE x.ordem <= @teto::integer
ORDER BY x.data_movimento DESC, x.recebido_em DESC, x.id DESC;

-- name: PastasDosProcessos :many
-- Spec 115, seção C: a pasta do contato de cada processo, também a arquivada, porque a tela acha o processo pelo nome do
-- contato ou pelo da pasta (ListarProcessos). É uma só: um contato fica em no máximo uma pasta (0069). Processo sem pasta não volta.
SELECT p.id AS processo_id, cl.id AS cliente_id, cl.nome
FROM processos p
JOIN clientes_contatos cc ON cc.tenant_id = p.tenant_id AND cc.contato_id = p.contato_id
JOIN clientes cl ON cl.tenant_id = cc.tenant_id AND cl.id = cc.cliente_id
WHERE p.tenant_id = sqlc.arg(tenant_id);
