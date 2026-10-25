-- name: ListarRegras :many
SELECT r.id, r.nome, r.gatilho, r.config_gatilho, r.condicoes, r.acoes, r.ativa, u.nome AS alterada_por_nome,
       r.alterada_em
FROM regras_automacao r
LEFT JOIN usuarios u ON u.tenant_id = r.tenant_id AND u.id = r.alterada_por
WHERE r.tenant_id = sqlc.arg(tenant_id)
ORDER BY r.criada_em, r.id;

-- name: Regra :one
SELECT r.id, r.nome, r.gatilho, r.config_gatilho, r.condicoes, r.acoes, r.ativa, u.nome AS alterada_por_nome,
       r.alterada_em
FROM regras_automacao r
LEFT JOIN usuarios u ON u.tenant_id = r.tenant_id AND u.id = r.alterada_por
WHERE r.tenant_id = sqlc.arg(tenant_id) AND r.id = sqlc.arg(id);

-- name: CriarRegra :one
-- Nasce pausada (item 1).
INSERT INTO regras_automacao (tenant_id, nome, gatilho, config_gatilho, condicoes, acoes, alterada_por)
VALUES (sqlc.arg(tenant_id), sqlc.arg(nome), sqlc.arg(gatilho), sqlc.arg(config_gatilho), sqlc.arg(condicoes),
        sqlc.arg(acoes), sqlc.arg(alterada_por))
RETURNING id;

-- name: AlterarRegra :execrows
UPDATE regras_automacao
SET nome = sqlc.arg(nome), gatilho = sqlc.arg(gatilho), config_gatilho = sqlc.arg(config_gatilho),
    condicoes = sqlc.arg(condicoes), acoes = sqlc.arg(acoes), alterada_por = sqlc.arg(alterada_por), alterada_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: MudarAtivaRegra :execrows
-- Ligar e pausar; repetir o mesmo estado não mexe em quem alterou.
UPDATE regras_automacao
SET ativa = sqlc.arg(ativa), alterada_por = sqlc.arg(alterada_por), alterada_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND ativa <> sqlc.arg(ativa);

-- name: ApagarRegra :execrows
DELETE FROM regras_automacao WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: DuplicarRegra :one
-- A cópia nasce pausada, com o nome que o caso de uso der.
INSERT INTO regras_automacao (tenant_id, nome, gatilho, config_gatilho, condicoes, acoes, alterada_por)
SELECT o.tenant_id, sqlc.arg(nome), o.gatilho, o.config_gatilho, o.condicoes, o.acoes, sqlc.arg(alterada_por)
FROM regras_automacao o
WHERE o.tenant_id = sqlc.arg(tenant_id) AND o.id = sqlc.arg(id)
RETURNING id;

-- name: RegrasAtivasPorGatilho :many
SELECT id, nome, config_gatilho, condicoes, acoes
FROM regras_automacao
WHERE tenant_id = sqlc.arg(tenant_id) AND gatilho = sqlc.arg(gatilho) AND ativa
ORDER BY criada_em, id;

-- name: RegrasSemRespostaAtivas :many
-- Exceção ao filtro de tenant: lista do job da varredura, de todos os escritórios, por cursor (sem teto, item 5).
SELECT id, tenant_id, config_gatilho
FROM regras_automacao
WHERE gatilho = 'sem_resposta' AND ativa AND id > sqlc.arg(depois_de)::uuid
ORDER BY id
LIMIT 100;

-- name: ConversasSemResposta :many
-- Candidatas da regra: última mensagem real de quem a direção pede, há mais de N horas, com âncora ainda não
-- disparada. ultima_mensagem_em é o pré-filtro pelo índice; a âncora é a última mensagem real (mesmo predicado da 0048).
SELECT c.id, c.contato_id, c.ultima_mensagem_em, ur.enviada_em AS ancora
FROM conversas c
JOIN LATERAL (
    SELECT m.enviada_em, m.direcao FROM mensagens m
    WHERE m.tenant_id = c.tenant_id AND m.conversa_id = c.id
      AND m.direcao IN ('entrada', 'saida')
      AND m.tipo IN ('text', 'image', 'audio', 'video', 'document', 'sticker', 'location', 'contacts', 'interactive',
                     'button', 'story_mention', 'midia_temporaria', 'nao_suportada', 'apagada')
      AND m.status IN ('recebida', 'na_fila', 'enviando', 'enviada', 'entregue', 'lida', 'tocada')
    ORDER BY m.enviada_em DESC
    LIMIT 1) ur ON true
WHERE c.tenant_id = sqlc.arg(tenant_id)
  AND c.ultima_mensagem_em <= sqlc.arg(limite)::timestamptz
  AND (c.ultima_mensagem_em, c.id) > (sqlc.arg(cursor_em)::timestamptz, sqlc.arg(cursor_id)::uuid)
  AND ur.enviada_em <= sqlc.arg(limite)::timestamptz
  AND (sqlc.arg(direcao)::text = 'qualquer'
       OR (sqlc.arg(direcao)::text = 'do_cliente' AND ur.direcao = 'saida')
       OR (sqlc.arg(direcao)::text = 'da_equipe' AND ur.direcao = 'entrada'))
  AND NOT EXISTS (SELECT 1 FROM disparos_tempo d
                  WHERE d.regra_id = sqlc.arg(regra_id) AND d.conversa_id = c.id AND d.ancora = ur.enviada_em)
ORDER BY c.ultima_mensagem_em, c.id
LIMIT 100;

-- name: RegistrarDisparoTempo :one
-- Sem linha (pgx.ErrNoRows): a âncora já disparou.
INSERT INTO disparos_tempo (tenant_id, regra_id, conversa_id, ancora)
VALUES (sqlc.arg(tenant_id), sqlc.arg(regra_id), sqlc.arg(conversa_id), sqlc.arg(ancora))
ON CONFLICT (regra_id, conversa_id, ancora) DO NOTHING
RETURNING id;

-- name: InserirExecucao :one
-- Sem linha (pgx.ErrNoRows): o evento já foi executado por esta regra (item 12).
INSERT INTO execucoes_automacao (tenant_id, regra_id, chave_evento, conversa_id)
VALUES (sqlc.arg(tenant_id), sqlc.arg(regra_id), sqlc.arg(chave_evento), sqlc.narg(conversa_id))
ON CONFLICT (regra_id, chave_evento) DO NOTHING
RETURNING id;

-- name: Execucao :one
SELECT id, regra_id, chave_evento, conversa_id, resultado, acoes, aguardar_ate, tentativas
FROM execucoes_automacao WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: AtualizarExecucao :execrows
-- Execução concluída (sucesso, parcial, falhou, pulada) não volta atrás.
UPDATE execucoes_automacao
SET resultado = sqlc.arg(resultado), acoes = sqlc.arg(acoes), aguardar_ate = sqlc.narg(aguardar_ate),
    tentativas = tentativas + 1, atualizada_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND resultado IN ('em_andamento', 'aguardando_horario');

-- name: ListarExecucoes :many
-- Em andamento não aparece: a Atividade mostra só o que tem resultado. Página de 50; a 51ª diz que há mais.
SELECT e.id, e.regra_id, r.nome AS regra_nome, e.conversa_id, e.resultado, e.acoes, e.aguardar_ate, e.criada_em
FROM execucoes_automacao e
JOIN regras_automacao r ON r.tenant_id = e.tenant_id AND r.id = e.regra_id
WHERE e.tenant_id = sqlc.arg(tenant_id)
  AND e.resultado <> 'em_andamento'
  AND (sqlc.narg(regra_id)::uuid IS NULL OR e.regra_id = sqlc.narg(regra_id)::uuid)
  AND (sqlc.narg(resultado)::text IS NULL OR e.resultado = sqlc.narg(resultado)::text)
  AND (sqlc.narg(cursor_em)::timestamptz IS NULL
       OR (e.criada_em, e.id) < (sqlc.narg(cursor_em)::timestamptz, sqlc.narg(cursor_id)::uuid))
ORDER BY e.criada_em DESC, e.id DESC
LIMIT 51;

-- name: ExecucoesAguardandoVencidas :many
-- Exceção ao filtro de tenant: lista do job que retoma o que esperava o horário de envio (item 10).
SELECT id, tenant_id, regra_id
FROM execucoes_automacao
WHERE resultado = 'aguardando_horario' AND aguardar_ate <= now()
ORDER BY aguardar_ate
LIMIT 100;

-- name: ReservarEnvioContato :one
-- Item 11: passa só se o último envio de automação ao contato foi há mais de 24 h. Sem linha (pgx.ErrNoRows): pular.
-- Concorrentes esperam a linha travada e reavaliam o WHERE com o valor já gravado.
INSERT INTO ultimo_envio_automacao AS u (tenant_id, contato_id, enviado_em)
VALUES (sqlc.arg(tenant_id), sqlc.arg(contato_id), now())
ON CONFLICT (tenant_id, contato_id) DO UPDATE SET enviado_em = excluded.enviado_em
WHERE u.enviado_em <= now() - interval '24 hours'
RETURNING enviado_em;

-- name: DesfazerReservaEnvio :execrows
-- A mensagem não saiu: devolve a vez ao contato, só se a reserva ainda é a desta execução.
DELETE FROM ultimo_envio_automacao
WHERE tenant_id = sqlc.arg(tenant_id) AND contato_id = sqlc.arg(contato_id) AND enviado_em = sqlc.arg(enviado_em);

-- name: LimparExecucoesAntigas :execrows
-- Exceção ao filtro de tenant: limpeza de 90 dias, em lotes pelo id (uuidv7 cresce com o tempo); repetir até 0.
DELETE FROM execucoes_automacao
WHERE id IN (SELECT x.id FROM execucoes_automacao x WHERE x.id < uuidv7(- interval '90 days') ORDER BY x.id LIMIT 1000);

-- name: ExisteRegraAtiva :one
-- Quem emite o evento só enfileira o job se alguma regra ligada assina o gatilho.
SELECT EXISTS (SELECT 1 FROM regras_automacao
               WHERE tenant_id = sqlc.arg(tenant_id) AND gatilho = sqlc.arg(gatilho) AND ativa);

-- name: AvisarAutomacaoAlterada :exec
SELECT pg_notify('conversas', json_build_object(
           'tenantId', sqlc.arg(tenant_id)::uuid, 'automacaoId', sqlc.arg(automacao_id)::uuid,
           'tipo', 'automacao.alterada.v1')::text);
