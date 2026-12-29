-- Spec 038-A. Todas filtram tenant_id. Nomes de contato e usuário vêm num join (spec 038, "Dados").

-- name: CriarHonorario :one
-- Cenário 40: a mesma Idempotency-Key devolve o honorário existente. O DO UPDATE sem mudança existe só para o
-- RETURNING trazer a linha; criado (xmax = 0) separa o novo da repetição (só o novo grava parcelas e publica).
INSERT INTO honorarios (tenant_id, contato_id, descricao, valor_total_centavos, forma, observacao, chave_idempotencia,
                        criado_por)
VALUES (@tenant_id, @contato_id, @descricao, @valor_total_centavos, @forma, sqlc.narg(observacao),
        sqlc.narg(chave_idempotencia), @criado_por)
ON CONFLICT (tenant_id, chave_idempotencia) DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING id, (xmax = 0)::boolean AS criado;

-- name: CriarParcelas :exec
-- Item 1: todas as parcelas num comando só, na transação do honorário.
INSERT INTO parcelas_honorario (tenant_id, honorario_id, numero, valor_centavos, vencimento)
SELECT @tenant_id, @honorario_id, unnest(@numeros::int[]), unnest(@valores::bigint[]), unnest(@vencimentos::date[]);

-- name: ListarHonorarios :many
-- Item 5: mais novos primeiro; cliente pela pasta (clientes_contatos). palavras: as da busca; cada uma começa alguma
-- palavra do nome do cliente (o do contato ou o da pasta), sem acento. so_atrasados: com parcela aberta vencida.
SELECT h.id, h.contato_id, h.descricao, h.valor_total_centavos, h.forma, h.situacao, h.observacao, h.criado_em,
       c.nome AS contato_nome, c.canal AS contato_canal, c.id_externo AS contato_id_externo,
       cc.cliente_id AS cliente_id, cl.nome AS cliente_nome, u.id AS criado_por_id, u.nome AS criado_por_nome
FROM honorarios h
JOIN contatos c ON c.tenant_id = h.tenant_id AND c.id = h.contato_id
LEFT JOIN clientes_contatos cc ON cc.tenant_id = h.tenant_id AND cc.contato_id = h.contato_id
LEFT JOIN clientes cl ON cl.tenant_id = cc.tenant_id AND cl.id = cc.cliente_id
LEFT JOIN usuarios u ON u.tenant_id = h.tenant_id AND u.id = h.criado_por
WHERE h.tenant_id = @tenant_id
  AND (sqlc.narg(id)::uuid IS NULL OR h.id = sqlc.narg(id))
  AND (sqlc.narg(contato_id)::uuid IS NULL OR h.contato_id = sqlc.narg(contato_id))
  AND (sqlc.narg(cliente_id)::uuid IS NULL OR cc.cliente_id = sqlc.narg(cliente_id))
  AND (sqlc.narg(busca)::text IS NULL OR h.descricao ILIKE '%' || sqlc.narg(busca) || '%'
       OR (cardinality(sqlc.narg(palavras)::text[]) > 0
           AND ' ' || nome_normalizado(concat_ws(' ', c.nome, cl.nome)) LIKE ALL (
               SELECT '% ' || nome_normalizado(w) || '%' FROM unnest(sqlc.narg(palavras)::text[]) w)))
  AND (NOT @so_atrasados::bool OR (h.situacao <> 'cancelado' AND EXISTS (
       SELECT 1 FROM parcelas_honorario p
       WHERE p.tenant_id = h.tenant_id AND p.honorario_id = h.id AND p.situacao = 'aberta' AND p.vencimento < @hoje::date)))
ORDER BY h.criado_em DESC, h.id DESC
LIMIT @limite OFFSET @deslocamento;

-- name: ContarHonorarios :one
-- Os mesmos filtros da ListarHonorarios: página além do fim não zera o total.
SELECT count(*)
FROM honorarios h
JOIN contatos c ON c.tenant_id = h.tenant_id AND c.id = h.contato_id
LEFT JOIN clientes_contatos cc ON cc.tenant_id = h.tenant_id AND cc.contato_id = h.contato_id
LEFT JOIN clientes cl ON cl.tenant_id = cc.tenant_id AND cl.id = cc.cliente_id
WHERE h.tenant_id = @tenant_id
  AND (sqlc.narg(contato_id)::uuid IS NULL OR h.contato_id = sqlc.narg(contato_id))
  AND (sqlc.narg(cliente_id)::uuid IS NULL OR cc.cliente_id = sqlc.narg(cliente_id))
  AND (sqlc.narg(busca)::text IS NULL OR h.descricao ILIKE '%' || sqlc.narg(busca) || '%'
       OR (cardinality(sqlc.narg(palavras)::text[]) > 0
           AND ' ' || nome_normalizado(concat_ws(' ', c.nome, cl.nome)) LIKE ALL (
               SELECT '% ' || nome_normalizado(w) || '%' FROM unnest(sqlc.narg(palavras)::text[]) w)))
  AND (NOT @so_atrasados::bool OR (h.situacao <> 'cancelado' AND EXISTS (
       SELECT 1 FROM parcelas_honorario p
       WHERE p.tenant_id = h.tenant_id AND p.honorario_id = h.id AND p.situacao = 'aberta' AND p.vencimento < @hoje::date)));

-- name: ListarParcelas :many
-- As parcelas dos honorários da página, numa consulta só (sem query dentro de for).
SELECT p.id, p.honorario_id, p.numero, p.valor_centavos, p.vencimento, p.situacao, p.pago_em, p.cobrado_em,
       u.id AS baixado_por_id, u.nome AS baixado_por_nome
FROM parcelas_honorario p
LEFT JOIN usuarios u ON u.tenant_id = p.tenant_id AND u.id = p.baixado_por
WHERE p.tenant_id = @tenant_id AND p.honorario_id = ANY (@honorario_ids::uuid[])
ORDER BY p.honorario_id, p.numero;

-- name: TravarHonorarioDaParcela :one
-- Trava o honorário antes de mexer na parcela: duas baixas ao mesmo tempo nas duas últimas parcelas não deixam o
-- honorário ativo (cada uma esperaria a outra para ver se ainda sobra parcela aberta).
SELECT h.id, h.situacao
FROM honorarios h
JOIN parcelas_honorario p ON p.tenant_id = h.tenant_id AND p.honorario_id = h.id
WHERE h.tenant_id = @tenant_id AND p.id = @parcela_id
FOR UPDATE OF h;

-- name: BaixarParcela :one
-- Item 7: só a parcela aberta; quem baixou vem da sessão.
UPDATE parcelas_honorario SET situacao = 'paga', pago_em = now(), baixado_por = @baixado_por
WHERE tenant_id = @tenant_id AND id = @id AND situacao = 'aberta'
RETURNING pago_em;

-- name: ReabrirParcela :execrows
-- Item 7: desfazer a baixa volta a parcela a aberta e apaga quem baixou.
UPDATE parcelas_honorario SET situacao = 'aberta', pago_em = NULL, baixado_por = NULL
WHERE tenant_id = @tenant_id AND id = @id AND situacao = 'paga';

-- name: CancelarParcela :execrows
-- Item 8: parcela paga não se cancela; nada é apagado.
UPDATE parcelas_honorario SET situacao = 'cancelada'
WHERE tenant_id = @tenant_id AND id = @id AND situacao = 'aberta';

-- name: SituacaoDaParcela :one
SELECT situacao FROM parcelas_honorario WHERE tenant_id = @tenant_id AND id = @id;

-- name: RecalcularSituacao :exec
-- Item 7: quitado quando há parcela paga e nenhuma aberta (a regra da RPC do NM ONE); todas canceladas sem paga fica
-- ativo, para o admin poder cancelar o honorário. Cancelado não muda.
UPDATE honorarios h
SET situacao = CASE WHEN EXISTS (SELECT 1 FROM parcelas_honorario p
                                 WHERE p.tenant_id = h.tenant_id AND p.honorario_id = h.id AND p.situacao = 'paga')
                     AND NOT EXISTS (SELECT 1 FROM parcelas_honorario p
                                     WHERE p.tenant_id = h.tenant_id AND p.honorario_id = h.id AND p.situacao = 'aberta')
                    THEN 'quitado' ELSE 'ativo' END
WHERE h.tenant_id = @tenant_id AND h.id = @id AND h.situacao <> 'cancelado';

-- name: TravarHonorario :one
SELECT situacao FROM honorarios WHERE tenant_id = @tenant_id AND id = @id FOR UPDATE;

-- name: CancelarHonorario :exec
-- Item 8: o honorário vira cancelado e as parcelas abertas, canceladas; as pagas ficam como história.
WITH h AS (
    UPDATE honorarios hc SET situacao = 'cancelado'
    WHERE hc.tenant_id = @tenant_id AND hc.id = @id
    RETURNING hc.tenant_id, hc.id
)
UPDATE parcelas_honorario p SET situacao = 'cancelada'
FROM h
WHERE p.tenant_id = h.tenant_id AND p.honorario_id = h.id AND p.situacao = 'aberta';

-- Spec 038-B (Painel). Parcela cancelada e parcela de honorário cancelado ficam fora das contas (item 11).

-- name: SerieDoPainel :many
-- Itens 10, 16 e 17: entrou (pela data do pagamento) e previsto (pelo vencimento, pago ou não) de cada período da
-- série numa consulta só; o cartão e o gráfico saem desta mesma conta e nunca divergem.
SELECT s.ordem::int AS ordem,
       coalesce(sum(p.valor_centavos) FILTER (WHERE p.situacao = 'paga' AND p.pago_em >= (@pagos_de::timestamptz[])[s.ordem]
                                                    AND p.pago_em < (@pagos_ate::timestamptz[])[s.ordem]), 0)::bigint AS entrou_centavos,
       coalesce(sum(p.valor_centavos) FILTER (WHERE p.vencimento BETWEEN (@inicios::date[])[s.ordem]
                                                    AND (@fins::date[])[s.ordem]), 0)::bigint AS previsto_centavos
FROM generate_subscripts(@inicios::date[], 1) AS s(ordem)
LEFT JOIN (parcelas_honorario p
           JOIN honorarios h ON h.tenant_id = p.tenant_id AND h.id = p.honorario_id AND h.situacao <> 'cancelado')
       ON p.tenant_id = @tenant_id AND p.situacao <> 'cancelada'
GROUP BY s.ordem
ORDER BY s.ordem;

-- name: EmAbertoDoPainel :one
-- Item 10: próximos 7 dias (de hoje a semana_fim = hoje+6) e atrasado (soma e clientes), contados de hoje em São Paulo.
SELECT coalesce(sum(p.valor_centavos) FILTER (WHERE p.vencimento >= @hoje::date AND p.vencimento <= @semana_fim::date), 0)::bigint AS proximos_sete_dias_centavos,
       coalesce(sum(p.valor_centavos) FILTER (WHERE p.vencimento < @hoje::date), 0)::bigint AS atrasado_centavos,
       count(DISTINCT h.contato_id) FILTER (WHERE p.vencimento < @hoje::date) AS atrasado_clientes
FROM parcelas_honorario p
JOIN honorarios h ON h.tenant_id = p.tenant_id AND h.id = p.honorario_id AND h.situacao <> 'cancelado'
WHERE p.tenant_id = @tenant_id AND p.situacao = 'aberta';

-- name: AgendaDoMes :many
-- Item 14: por dia de vencimento, o dinheiro em aberto e quantas parcelas abertas e pagas.
SELECT p.vencimento,
       coalesce(sum(p.valor_centavos) FILTER (WHERE p.situacao = 'aberta'), 0)::bigint AS aberto_centavos,
       count(*) FILTER (WHERE p.situacao = 'aberta') AS abertas,
       count(*) FILTER (WHERE p.situacao = 'paga') AS pagas
FROM parcelas_honorario p
JOIN honorarios h ON h.tenant_id = p.tenant_id AND h.id = p.honorario_id AND h.situacao <> 'cancelado'
WHERE p.tenant_id = @tenant_id AND p.situacao <> 'cancelada' AND p.vencimento BETWEEN @de::date AND @ate::date
GROUP BY p.vencimento
ORDER BY p.vencimento;

-- name: ParcelasPorVencimento :many
-- Itens 14 e 15: as parcelas que vencem no intervalo com o cliente e a descrição; sem situação, as abertas e pagas
-- de honorário não cancelado.
SELECT p.id, p.honorario_id, p.numero, p.valor_centavos, p.vencimento, p.situacao, p.pago_em,
       h.descricao, c.id AS contato_id, c.nome AS contato_nome, c.canal AS contato_canal, c.id_externo AS contato_id_externo
FROM parcelas_honorario p
JOIN honorarios h ON h.tenant_id = p.tenant_id AND h.id = p.honorario_id
JOIN contatos c ON c.tenant_id = h.tenant_id AND c.id = h.contato_id
WHERE p.tenant_id = @tenant_id AND p.vencimento BETWEEN @de::date AND @ate::date
  AND (p.situacao = sqlc.narg(situacao)::text
       OR (sqlc.narg(situacao)::text IS NULL AND p.situacao <> 'cancelada' AND h.situacao <> 'cancelado'))
ORDER BY p.vencimento, c.nome, p.id
LIMIT @limite OFFSET @deslocamento;

-- name: ContarParcelasPorVencimento :one
SELECT count(*)
FROM parcelas_honorario p
JOIN honorarios h ON h.tenant_id = p.tenant_id AND h.id = p.honorario_id
WHERE p.tenant_id = @tenant_id AND p.vencimento BETWEEN @de::date AND @ate::date
  AND (p.situacao = sqlc.narg(situacao)::text
       OR (sqlc.narg(situacao)::text IS NULL AND p.situacao <> 'cancelada' AND h.situacao <> 'cancelado'));

-- Spec 038-E. Recebimentos: benefício do INSS e RPV/precatório. Todas filtram tenant_id.

-- name: CriarRecebimento :one
-- A mesma Idempotency-Key devolve o recebimento existente (o DO UPDATE sem mudança só faz o RETURNING trazer a linha).
INSERT INTO recebimentos (tenant_id, tipo, tipo_pagamento, cliente_id, processo_id, numero_beneficio, tipo_beneficio,
                          data_deferimento, data_prevista_pagamento, valor_mensal_centavos, valor_atrasados_centavos,
                          numero_processo, tribunal, vara, data_expedicao, data_migracao_rpv, prazo_esperado_dias,
                          valor_centavos, banco_responsavel, situacao_atual, responsavel_id, observacoes,
                          chave_idempotencia, criado_por)
VALUES (@tenant_id, @tipo, sqlc.narg(tipo_pagamento), @cliente_id, sqlc.narg(processo_id), sqlc.narg(numero_beneficio),
        sqlc.narg(tipo_beneficio), sqlc.narg(data_deferimento), sqlc.narg(data_prevista_pagamento),
        sqlc.narg(valor_mensal_centavos), sqlc.narg(valor_atrasados_centavos), sqlc.narg(numero_processo),
        sqlc.narg(tribunal), sqlc.narg(vara), sqlc.narg(data_expedicao), sqlc.narg(data_migracao_rpv),
        @prazo_esperado_dias, sqlc.narg(valor_centavos), sqlc.narg(banco_responsavel), sqlc.narg(situacao_atual),
        sqlc.narg(responsavel_id), sqlc.narg(observacoes), sqlc.narg(chave_idempotencia), @criado_por)
ON CONFLICT (tenant_id, chave_idempotencia) DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING id;

-- name: ListarRecebimentos :many
-- Item 33: filtro por tipo e status; data prevista primeiro, sem data no fim. Nomes num join (spec 038, "Dados").
SELECT r.id, r.tipo, r.tipo_pagamento, r.cliente_id, r.processo_id, r.numero_beneficio, r.tipo_beneficio,
       r.data_deferimento, r.data_prevista_pagamento, r.valor_mensal_centavos, r.valor_atrasados_centavos,
       r.numero_processo, r.tribunal, r.vara, r.data_expedicao, r.data_migracao_rpv, r.prazo_esperado_dias,
       r.valor_centavos, r.banco_responsavel, r.situacao_atual, r.status, r.observacoes, r.criado_em, r.atualizado_em,
       r.pago_em, c.nome AS cliente_nome, u.id AS responsavel_id, u.nome AS responsavel_nome
FROM recebimentos r
JOIN clientes c ON c.tenant_id = r.tenant_id AND c.id = r.cliente_id
LEFT JOIN usuarios u ON u.tenant_id = r.tenant_id AND u.id = r.responsavel_id
WHERE r.tenant_id = @tenant_id
  AND (sqlc.narg(id)::uuid IS NULL OR r.id = sqlc.narg(id))
  AND (sqlc.narg(tipo)::text IS NULL OR r.tipo = sqlc.narg(tipo))
  AND (sqlc.narg(status)::text IS NULL OR r.status = sqlc.narg(status))
ORDER BY r.data_prevista_pagamento NULLS LAST, r.criado_em DESC, r.id DESC
LIMIT @limite;

-- name: ContarRecebimentos :one
SELECT count(*) FROM recebimentos
WHERE tenant_id = @tenant_id
  AND (sqlc.narg(tipo)::text IS NULL OR tipo = sqlc.narg(tipo))
  AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status));

-- name: MudarStatusRecebimento :execrows
-- Item 32: só sai de aguardando; pago e cancelado não voltam.
UPDATE recebimentos SET status = @status, atualizado_em = now(),
    pago_em = CASE WHEN @status = 'pago' THEN now() END
WHERE tenant_id = @tenant_id AND id = @id AND status = 'aguardando';

-- name: StatusDoRecebimento :one
SELECT status FROM recebimentos WHERE tenant_id = @tenant_id AND id = @id;

-- Spec 049-A (Meu Painel): a curva e o atraso do painel Empresarial, com a mesma regra de cancelamento do 038-B.

-- name: RecebidoPorDia :many
-- Recebido por dia de pagamento em São Paulo, no intervalo [de, ate).
SELECT (p.pago_em AT TIME ZONE 'America/Sao_Paulo')::date AS dia, sum(p.valor_centavos)::bigint AS centavos
FROM parcelas_honorario p
JOIN honorarios h ON h.tenant_id = p.tenant_id AND h.id = p.honorario_id AND h.situacao <> 'cancelado'
WHERE p.tenant_id = @tenant_id AND p.situacao = 'paga' AND p.pago_em >= @de AND p.pago_em < @ate
GROUP BY 1
ORDER BY 1;

-- name: ParcelasEmAtraso :one
-- Quantas parcelas abertas venceram antes de hoje em São Paulo (cartão "Em atraso").
SELECT count(*)
FROM parcelas_honorario p
JOIN honorarios h ON h.tenant_id = p.tenant_id AND h.id = p.honorario_id AND h.situacao <> 'cancelado'
WHERE p.tenant_id = @tenant_id AND p.situacao = 'aberta' AND p.vencimento < @hoje::date;

-- Spec 038-C: meta do período, tarefas da equipe, PIX e modelo da cobrança.

-- name: ListarMetas :many
SELECT m.id, m.periodo, m.inicio, m.valor_alvo_centavos, m.observacao, m.criado_em
FROM metas_financeiras m
WHERE m.tenant_id = @tenant_id AND (sqlc.narg(periodo)::text IS NULL OR m.periodo = sqlc.narg(periodo))
ORDER BY m.inicio DESC, m.id DESC
LIMIT 100;

-- name: TarefasDasMetas :many
SELECT t.id, t.meta_id, t.responsavel_id, u.nome AS responsavel_nome, t.descricao, t.valor_esperado_centavos,
       t.concluida, t.concluida_em, t.ordem
FROM tarefas_meta t
LEFT JOIN usuarios u ON u.tenant_id = t.tenant_id AND u.id = t.responsavel_id
WHERE t.tenant_id = @tenant_id AND t.meta_id = ANY(@metas::uuid[])
ORDER BY t.meta_id, t.ordem, t.id;

-- name: MetaDoPeriodo :one
SELECT id, valor_alvo_centavos FROM metas_financeiras
WHERE tenant_id = @tenant_id AND periodo = @periodo AND inicio = @inicio;

-- name: GravarMeta :one
-- Item 18: uma por período e início; redefinir substitui (ON CONFLICT), não duplica.
INSERT INTO metas_financeiras (tenant_id, periodo, inicio, valor_alvo_centavos, observacao, criado_por)
VALUES (@tenant_id, @periodo, @inicio, @valor_alvo_centavos, sqlc.narg(observacao), @criado_por)
ON CONFLICT (tenant_id, periodo, inicio)
DO UPDATE SET valor_alvo_centavos = EXCLUDED.valor_alvo_centavos, observacao = EXCLUDED.observacao
RETURNING id;

-- name: ApagarTarefasForaDaLista :exec
-- Item 19: a tarefa que saiu da lista é apagada.
DELETE FROM tarefas_meta
WHERE tenant_id = @tenant_id AND meta_id = @meta_id AND NOT (id = ANY(@manter::uuid[]));

-- name: AtualizarTarefa :execrows
-- Item 19: a que já existia é atualizada sem perder concluida.
UPDATE tarefas_meta SET responsavel_id = sqlc.narg(responsavel_id), descricao = @descricao,
       valor_esperado_centavos = sqlc.narg(valor_esperado_centavos), ordem = @ordem
WHERE tenant_id = @tenant_id AND meta_id = @meta_id AND id = @id;

-- name: CriarTarefa :exec
INSERT INTO tarefas_meta (tenant_id, meta_id, responsavel_id, descricao, valor_esperado_centavos, ordem)
VALUES (@tenant_id, @meta_id, sqlc.narg(responsavel_id), @descricao, sqlc.narg(valor_esperado_centavos), @ordem);

-- name: UsuariosDoTenant :one
-- Quantos dos ids são usuários do escritório (responsável de outro tenant vira 422).
SELECT count(*) FROM usuarios WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]);

-- name: ApagarMeta :execrows
DELETE FROM metas_financeiras WHERE tenant_id = @tenant_id AND id = @id;

-- name: TarefaExiste :one
-- Só depois de a marca não pegar nenhuma linha: separa 404 de 403.
SELECT EXISTS (SELECT 1 FROM tarefas_meta WHERE tenant_id = @tenant_id AND id = @id);

-- name: MarcarTarefa :one
-- Item 20: só concluida muda; concluida_em guarda a primeira vez e zera ao desmarcar.
-- A permissão vai no WHERE (decisão 003): troca de responsável no meio não deixa o antigo marcar.
UPDATE tarefas_meta SET concluida = @concluida,
       concluida_em = CASE WHEN NOT @concluida THEN NULL ELSE coalesce(concluida_em, now()) END
WHERE tenant_id = @tenant_id AND id = @id AND (@admin::boolean OR responsavel_id = @usuario_id)
RETURNING concluida, concluida_em;

-- name: VerConfigFinanceiro :one
SELECT escritorio_nome, pix_tipo, pix_chave, pix_favorecido, pix_banco, modelo_cobranca, atualizado_em
FROM config_financeiro WHERE tenant_id = @tenant_id;

-- name: GravarConfigFinanceiro :one
-- Item 22: um registro por escritório.
INSERT INTO config_financeiro (tenant_id, escritorio_nome, pix_tipo, pix_chave, pix_favorecido, pix_banco,
                               modelo_cobranca, atualizado_por, atualizado_em)
VALUES (@tenant_id, sqlc.narg(escritorio_nome), sqlc.narg(pix_tipo), sqlc.narg(pix_chave), sqlc.narg(pix_favorecido),
        sqlc.narg(pix_banco), sqlc.narg(modelo_cobranca), @atualizado_por, now())
ON CONFLICT (tenant_id) DO UPDATE SET escritorio_nome = EXCLUDED.escritorio_nome, pix_tipo = EXCLUDED.pix_tipo,
    pix_chave = EXCLUDED.pix_chave, pix_favorecido = EXCLUDED.pix_favorecido, pix_banco = EXCLUDED.pix_banco,
    modelo_cobranca = EXCLUDED.modelo_cobranca, atualizado_por = EXCLUDED.atualizado_por, atualizado_em = now()
RETURNING atualizado_em;

-- name: ParcelaParaCobrar :one
-- Item 28: a parcela com o que monta a cobrança e o que decide o envio (opt-out do contato, conversa do WhatsApp).
SELECT p.id, p.numero, p.valor_centavos, p.vencimento, p.situacao,
       (SELECT count(*) FROM parcelas_honorario t
        WHERE t.tenant_id = p.tenant_id AND t.honorario_id = p.honorario_id)::int AS total_parcelas,
       c.id AS contato_id, c.nome AS contato_nome, (c.bloqueado_em IS NOT NULL)::bool AS bloqueado,
       cv.id AS conversa_id
FROM parcelas_honorario p
JOIN honorarios h ON h.tenant_id = p.tenant_id AND h.id = p.honorario_id
JOIN contatos c ON c.tenant_id = h.tenant_id AND c.id = h.contato_id
-- Contato com dois números do escritório tem duas conversas (0046): vale a de mensagem mais recente, para a prévia
-- e o envio escolherem a mesma.
LEFT JOIN LATERAL (
    SELECT x.id FROM conversas x
    WHERE x.tenant_id = c.tenant_id AND x.contato_id = c.id AND x.canal = 'whatsapp'
    ORDER BY x.ultima_mensagem_em DESC, x.id DESC LIMIT 1
) cv ON true
WHERE p.tenant_id = @tenant_id AND p.id = @id;

-- name: MarcarCobrada :one
-- Item 28: o envio aceito grava quando a parcela foi cobrada.
UPDATE parcelas_honorario SET cobrado_em = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING cobrado_em;

-- name: ListarComprovantes :many
-- Item 25: a sugestão é recalculada na leitura (o comprovante costuma chegar antes do honorário): a parcela aberta do
-- mesmo contato com valor igual em centavos; senão a mais antiga em aberto. Até 100, do mais recente.
-- Item 26a: rep_* é o comprovante já confirmado que pode ser do mesmo pagamento: a mesma imagem, ou o mesmo contato ou
-- pagador com valor e data que não se contradizem (ilegível não contradiz; chegou antes do dia do pagamento, é outro).
-- O confirmar lê daqui pelo id: a tela e a baixa seguem a mesma conta.
-- shortcut: compara com todos os confirmados do escritório; passou de alguns milhares, índice por contato e por sha256.
SELECT c.id, c.contato_id, COALESCE(ct.nome, '')::text AS contato_nome, c.mensagem_id, c.valor_centavos, c.pago_em,
       c.banco, c.pagador, (c.midia_id IS NOT NULL)::boolean AS tem_imagem, c.parcela_id, c.motivo, c.confianca, c.situacao,
       c.decidido_em, c.recebido_em,
       s.id AS sugerida_id, s.honorario_id AS sugerida_honorario_id, COALESCE(s.descricao, '')::text AS sugerida_descricao,
       COALESCE(s.numero, 0)::integer AS sugerida_numero, COALESCE(s.valor_centavos, 0)::bigint AS sugerida_valor_centavos, s.vencimento AS sugerida_vencimento,
       COALESCE(s.valor_igual, false)::boolean AS sugerida_valor_igual,
       r.id AS rep_id, r.decidido_em AS rep_decidido_em, COALESCE(r.cliente, '')::text AS rep_cliente,
       COALESCE(r.mesma_imagem, false)::boolean AS rep_mesma_imagem, r.parcela_id AS rep_parcela_id,
       r.honorario_id AS rep_honorario_id, COALESCE(r.descricao, '')::text AS rep_descricao, COALESCE(r.numero, 0)::integer AS rep_numero,
       COALESCE(r.parcela_centavos, 0)::bigint AS rep_parcela_centavos, r.vencimento AS rep_vencimento
FROM comprovantes c
JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
LEFT JOIN midias md ON md.tenant_id = c.tenant_id AND md.id = c.midia_id
LEFT JOIN LATERAL (
    SELECT p.id, p.honorario_id, h.descricao, p.numero, p.valor_centavos, p.vencimento,
           p.valor_centavos = c.valor_centavos AS valor_igual
    FROM parcelas_honorario p
    JOIN honorarios h ON h.tenant_id = p.tenant_id AND h.id = p.honorario_id
    WHERE p.tenant_id = c.tenant_id AND h.contato_id = c.contato_id AND p.situacao = 'aberta' AND h.situacao <> 'cancelado'
    ORDER BY (p.valor_centavos = c.valor_centavos) IS TRUE DESC, p.vencimento, p.numero
    LIMIT 1
) s ON c.situacao = 'novo'
LEFT JOIN LATERAL (
    SELECT o.id, o.decidido_em, oct.nome AS cliente, (omd.sha256 = md.sha256) IS TRUE AS mesma_imagem,
           op.id AS parcela_id, op.honorario_id, oh.descricao, op.numero, op.valor_centavos AS parcela_centavos, op.vencimento
    FROM comprovantes o
    JOIN contatos oct ON oct.tenant_id = o.tenant_id AND oct.id = o.contato_id
    LEFT JOIN midias omd ON omd.tenant_id = o.tenant_id AND omd.id = o.midia_id
    LEFT JOIN parcelas_honorario op ON op.tenant_id = o.tenant_id AND op.id = o.parcela_id
    LEFT JOIN honorarios oh ON oh.tenant_id = op.tenant_id AND oh.id = op.honorario_id
    WHERE o.tenant_id = c.tenant_id AND o.situacao = 'confirmado'
      AND (omd.sha256 = md.sha256
           OR ((o.contato_id = c.contato_id OR lower(o.pagador) = lower(c.pagador))
               AND (o.valor_centavos = c.valor_centavos) IS NOT FALSE
               AND CASE WHEN o.pago_em IS NULL AND c.pago_em IS NOT NULL
                        THEN c.pago_em <= (o.recebido_em AT TIME ZONE 'America/Sao_Paulo')::date
                        ELSE (o.pago_em = c.pago_em) IS NOT FALSE END))
    ORDER BY mesma_imagem DESC, o.decidido_em DESC
    LIMIT 1
) r ON c.situacao = 'novo'
WHERE c.tenant_id = @tenant_id AND c.situacao = @situacao AND (sqlc.narg(id)::uuid IS NULL OR c.id = sqlc.narg(id))
ORDER BY c.recebido_em DESC, c.id DESC
LIMIT 100;

-- name: TravarComprovantes :exec
-- Item 26a: uma confirmação por vez no escritório; a segunda do mesmo pagamento já enxerga a primeira.
SELECT pg_advisory_xact_lock(hashtextextended('comprovantes:' || sqlc.arg(tenant_id)::uuid::text, 0));

-- name: BaixaAutomatica :one
-- Thiago (13/12/2026): o comprovante lido com confiança alta e valor igual ao de uma parcela aberta do cliente
-- dá baixa sozinho; sem essa certeza fica 'novo' para a pessoa confirmar.
SELECT c.id AS comprovante_id, p.id AS parcela_id
FROM comprovantes c
JOIN honorarios h ON h.tenant_id = c.tenant_id AND h.contato_id = c.contato_id AND h.situacao <> 'cancelado'
JOIN parcelas_honorario p ON p.tenant_id = h.tenant_id AND p.honorario_id = h.id AND p.situacao = 'aberta'
WHERE c.tenant_id = @tenant_id AND c.mensagem_id = @mensagem_id AND c.situacao = 'novo' AND c.confianca = 'alta'
  AND p.valor_centavos = c.valor_centavos
ORDER BY p.vencimento, p.numero
LIMIT 1;

-- name: ValorDaParcela :one
SELECT valor_centavos FROM parcelas_honorario WHERE tenant_id = @tenant_id AND id = @id;

-- name: DecidirComprovante :one
-- Itens 26 e 27: só o novo; sem linha é 409 (já decidido) ou 404 (não existe), quem chama separa.
UPDATE comprovantes
SET situacao = @situacao, parcela_id = sqlc.narg(parcela_id), decidido_por = @decidido_por, decidido_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND situacao = 'novo'
RETURNING pago_em;

-- name: ComprovanteExiste :one
SELECT EXISTS (SELECT 1 FROM comprovantes WHERE tenant_id = @tenant_id AND id = @id);

-- name: BaixarParcelaDoComprovante :one
-- Item 26: a baixa vale pelo dia do comprovante em São Paulo (ou agora, se ilegível); só a parcela aberta.
UPDATE parcelas_honorario
SET situacao = 'paga', baixado_por = @baixado_por,
    pago_em = COALESCE(sqlc.narg(pago_em)::date::timestamp AT TIME ZONE 'America/Sao_Paulo', now())
WHERE tenant_id = @tenant_id AND id = @id AND situacao = 'aberta'
RETURNING pago_em;

-- name: ImagemDoComprovante :one
-- A imagem só pela sessão do escritório: a mensagem de origem, se a mídia ainda existe.
SELECT mensagem_id, (midia_id IS NOT NULL)::boolean AS tem_imagem
FROM comprovantes WHERE tenant_id = @tenant_id AND id = @id;

-- name: ParcelasDoContato :many
-- 038-D, ferramenta consultar_parcelas: as parcelas em aberto do contato da conversa, sem observação nem quem baixou.
SELECT p.numero, p.valor_centavos, p.vencimento,
       (SELECT count(*) FROM parcelas_honorario t
        WHERE t.tenant_id = p.tenant_id AND t.honorario_id = p.honorario_id)::int AS total_parcelas
FROM parcelas_honorario p
JOIN honorarios h ON h.tenant_id = p.tenant_id AND h.id = p.honorario_id
WHERE p.tenant_id = @tenant_id AND h.contato_id = @contato_id AND p.situacao = 'aberta' AND h.situacao = 'ativo'
ORDER BY p.vencimento, p.numero
LIMIT 20;

-- name: ImagensParaLer :many
-- 038-D, item 23: imagens recebidas com arquivo e ainda não lidas, as mais novas primeiro, até @por_tenant por
-- escritório e @teto no total. Só lê mensagens e midias; a marca de lida fica em leituras_comprovante.
SELECT tenant_id, mensagem_id, contato_id, midia_id, mime, tamanho, enviada_em
FROM (
    SELECT m.tenant_id, m.id AS mensagem_id, cv.contato_id, md.id AS midia_id, md.mime, COALESCE(md.tamanho, 0)::bigint AS tamanho,
           m.enviada_em, row_number() OVER (PARTITION BY m.tenant_id ORDER BY m.enviada_em DESC) AS ordem
    FROM mensagens m
    JOIN conversas cv ON cv.tenant_id = m.tenant_id AND cv.id = m.conversa_id
    JOIN midias md ON md.tenant_id = m.tenant_id AND md.mensagem_id = m.id
    LEFT JOIN leituras_comprovante l ON l.tenant_id = m.tenant_id AND l.mensagem_id = m.id
    WHERE m.direcao = 'entrada' AND md.estado = 'disponivel' AND md.mime LIKE 'image/%' AND l.mensagem_id IS NULL
) x
WHERE ordem <= @por_tenant::bigint
ORDER BY enviada_em DESC
LIMIT @teto;

-- name: MarcarImagemLida :exec
-- Item 24: a imagem é lida uma vez só; repetir não muda nada.
INSERT INTO leituras_comprovante (tenant_id, mensagem_id, resultado)
VALUES (@tenant_id, @mensagem_id, @resultado)
ON CONFLICT DO NOTHING;

-- name: RegistrarComprovante :exec
-- Item 24: entra como 'novo', um por mensagem (com certeza, BaixaAutomatica confirma logo depois); a parcela é sugerida na leitura da lista.
INSERT INTO comprovantes (tenant_id, contato_id, mensagem_id, valor_centavos, pago_em, banco, pagador, midia_id, motivo,
                          confianca, recebido_em)
VALUES (@tenant_id, @contato_id, @mensagem_id, sqlc.narg(valor_centavos), sqlc.narg(pago_em), sqlc.narg(banco),
        sqlc.narg(pagador), @midia_id, sqlc.narg(motivo), @confianca, @recebido_em)
ON CONFLICT (tenant_id, mensagem_id) DO NOTHING;

-- name: NotasDoMes :many
-- Thiago (13/12/2026): todo cliente que pagou no mês precisa de nota fiscal. Parcela paga no mês e comprovante
-- confirmado sem parcela (avulso), somados por cliente; [inicio, fim) no fuso do escritório.
SELECT pg.contato_id, COALESCE(ct.nome, '')::text AS nome,
       SUM(pg.valor)::bigint AS total_centavos, COUNT(*)::integer AS pagamentos
FROM (
    SELECT h.contato_id, p.valor_centavos AS valor
    FROM parcelas_honorario p
    JOIN honorarios h ON h.tenant_id = p.tenant_id AND h.id = p.honorario_id
    WHERE p.tenant_id = @tenant_id AND p.situacao = 'paga' AND p.pago_em >= @inicio AND p.pago_em < @fim
    UNION ALL
    SELECT c.contato_id, COALESCE(c.valor_centavos, 0)
    FROM comprovantes c
    CROSS JOIN LATERAL (SELECT COALESCE(c.pago_em::timestamp AT TIME ZONE 'America/Sao_Paulo', c.decidido_em) AS quando) d
    WHERE c.tenant_id = @tenant_id AND c.situacao = 'confirmado' AND c.parcela_id IS NULL
      AND d.quando >= @inicio AND d.quando < @fim
) pg
JOIN contatos ct ON ct.tenant_id = @tenant_id AND ct.id = pg.contato_id
GROUP BY pg.contato_id, ct.nome
ORDER BY nome;

-- name: TemHonorarios :one
-- Bom dia (093): sem nenhum honorário, o financeiro é fonte sem dados.
SELECT EXISTS (SELECT 1 FROM honorarios WHERE tenant_id = @tenant_id) AS tem;
