-- Dono: audiencia (spec 033-A). Toda query filtra tenant_id. O % de preparo e o semáforo saem no Go das contagens
-- daqui (cenários 8 e 9): o barema é contado por audiência num LATERAL, sem baixar os itens.
-- testemunhas_pendentes: nem confirmada nem "não poderá comparecer" (cenário 9, 033-B).

-- name: CriarAudiencia :one
-- Repetir o Idempotency-Key devolve a audiência já criada (cenários 5 e 32): o DO UPDATE sem mudança existe só para o
-- RETURNING trazer a linha; criada (xmax = 0) separa a nova da repetição, e só a nova ganha barema.
INSERT INTO audiencias (tenant_id, cliente_id, processo_id, numero_processo_manual, tipo, data_hora, local, link,
                        advogado_id, colaborador_id, chave_idempotencia, criado_por, titulo,
                        data_hora_fim)
VALUES (@tenant_id, @cliente_id, sqlc.narg(processo_id), sqlc.narg(numero_processo_manual), @tipo, @data_hora,
        sqlc.narg(local), sqlc.narg(link), sqlc.narg(advogado_id), sqlc.narg(colaborador_id),
        sqlc.narg(chave_idempotencia), @criado_por, sqlc.narg(titulo),
        sqlc.narg(data_hora_fim))
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL
    DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING *, (xmax = 0)::boolean AS criada;

-- name: CriarItensBarema :execrows
-- O barema do cenário 4, na mesma transação da CriarAudiencia (cenário 5).
INSERT INTO itens_barema_audiencia (tenant_id, audiencia_id, categoria, rotulo, ordem)
SELECT @tenant_id, @audiencia_id, (@categorias::text[])[n], (@rotulos::text[])[n], (@ordens::integer[])[n]
FROM generate_subscripts(@categorias::text[], 1) AS n;

-- name: ProcessoParaAudiencia :one
-- O processo escolhido: dá a posição do cliente para o barema (cenário 6).
SELECT id, numero_cnj, posicao_cliente FROM processos
WHERE tenant_id = @tenant_id AND id = @id;

-- name: ProcessoPorCNJ :one
-- Número digitado liga ao processo só com CNJ exato (A DEFINIR 7).
SELECT id, posicao_cliente FROM processos
WHERE tenant_id = @tenant_id AND numero_cnj = @numero_cnj;

-- name: ListarAudiencias :many
-- Lista e mês com filtros (cenário 11), em ordem de data. de/ate recortam o período; total é a contagem com os mesmos
-- filtros, para a paginação. O número mostrado é processo_numero_cnj ou, sem processo, numero_processo_manual.
-- Busca sem diferença de maiúscula no cliente e no número do processo.
SELECT a.*, c.nome AS cliente_nome,
       p.numero_cnj AS processo_numero_cnj,
       adv.nome AS advogado_nome, col.nome AS colaborador_nome,
       b.total_itens, b.itens_feitos, b.cliente_ciente_pendente,
       (SELECT count(*) FROM testemunhas_audiencia t
        WHERE t.tenant_id = a.tenant_id AND t.audiencia_id = a.id
          AND t.status NOT IN ('confirmada', 'nao_podera_comparecer')) AS testemunhas_pendentes,
       count(*) OVER () AS total
FROM audiencias a
JOIN clientes c ON c.tenant_id = a.tenant_id AND c.id = a.cliente_id
LEFT JOIN processos p ON p.tenant_id = a.tenant_id AND p.id = a.processo_id
LEFT JOIN usuarios adv ON adv.tenant_id = a.tenant_id AND adv.id = a.advogado_id
LEFT JOIN usuarios col ON col.tenant_id = a.tenant_id AND col.id = a.colaborador_id
CROSS JOIN LATERAL (
    SELECT count(*) AS total_itens,
           count(*) FILTER (WHERE i.status = 'concluido') AS itens_feitos,
           COALESCE(bool_or(i.rotulo = 'Cliente ciente da audiência' AND i.status = 'pendente'), false)::boolean
               AS cliente_ciente_pendente
    FROM itens_barema_audiencia i
    WHERE i.tenant_id = a.tenant_id AND i.audiencia_id = a.id
) b
WHERE a.tenant_id = @tenant_id
  AND (sqlc.narg(tipo)::text IS NULL OR a.tipo = sqlc.narg(tipo))
  AND (sqlc.narg(status)::text IS NULL OR a.status = sqlc.narg(status))
  AND (sqlc.narg(advogado_id)::uuid IS NULL OR a.advogado_id = sqlc.narg(advogado_id))
  AND (sqlc.narg(cliente_id)::uuid IS NULL OR a.cliente_id = sqlc.narg(cliente_id))
  AND (NOT @proximas::boolean OR (a.status = 'agendada' AND a.data_hora >= now()))
  AND (NOT @pendencias::boolean OR b.itens_feitos < b.total_itens OR b.total_itens = 0)
  AND (sqlc.narg(de)::timestamptz IS NULL OR a.data_hora >= sqlc.narg(de))
  AND (sqlc.narg(ate)::timestamptz IS NULL OR a.data_hora < sqlc.narg(ate))
  AND (sqlc.narg(busca)::text IS NULL
       OR strpos(lower(concat_ws(' ', c.nome, p.numero_cnj, a.numero_processo_manual)), lower(sqlc.narg(busca))) > 0)
ORDER BY a.data_hora, a.id
LIMIT @limite OFFSET @deslocamento;

-- name: LinhasDoResumo :many
-- Números do topo (cenário 10): as agendadas de @desde em diante, uma linha por audiência só com as contagens.
SELECT a.data_hora, b.total_itens, b.itens_feitos, b.cliente_ciente_pendente, (SELECT count(*) FROM testemunhas_audiencia t
        WHERE t.tenant_id = a.tenant_id AND t.audiencia_id = a.id
          AND t.status NOT IN ('confirmada', 'nao_podera_comparecer')) AS testemunhas_pendentes
FROM audiencias a
CROSS JOIN LATERAL (
    SELECT count(*) AS total_itens,
           count(*) FILTER (WHERE i.status = 'concluido') AS itens_feitos,
           COALESCE(bool_or(i.rotulo = 'Cliente ciente da audiência' AND i.status = 'pendente'), false)::boolean
               AS cliente_ciente_pendente
    FROM itens_barema_audiencia i
    WHERE i.tenant_id = a.tenant_id AND i.audiencia_id = a.id
) b
WHERE a.tenant_id = @tenant_id AND a.status = 'agendada' AND a.data_hora >= @desde
ORDER BY a.data_hora, a.id;

-- name: LinhasDoMes :many
-- Painel do mês (spec 080): toda audiência de [de, ate), canceladas inclusive, só com o que o Go conta. O cliente ciente
-- e o preparo pelo mesmo critério da lista.
SELECT a.status, a.tipo, a.data_hora, a.local, a.link, b.total_itens, b.itens_feitos, b.cliente_ciente_pendente,
       (SELECT count(*) FROM testemunhas_audiencia t
        WHERE t.tenant_id = a.tenant_id AND t.audiencia_id = a.id
          AND t.status NOT IN ('confirmada', 'nao_podera_comparecer')) AS testemunhas_pendentes
FROM audiencias a
CROSS JOIN LATERAL (
    SELECT count(*) AS total_itens,
           count(*) FILTER (WHERE i.status = 'concluido') AS itens_feitos,
           COALESCE(bool_or(i.rotulo = 'Cliente ciente da audiência' AND i.status = 'pendente'), false)::boolean
               AS cliente_ciente_pendente
    FROM itens_barema_audiencia i
    WHERE i.tenant_id = a.tenant_id AND i.audiencia_id = a.id
) b
WHERE a.tenant_id = @tenant_id AND a.data_hora >= @de::timestamptz AND a.data_hora < @ate::timestamptz
ORDER BY a.data_hora, a.id;

-- name: VerAudiencia :one
-- Detalhe (cenário 12) com os dados do processo. Outro escritório = não encontrada (cenário 13).
SELECT a.*, c.nome AS cliente_nome,
       p.numero_cnj AS processo_numero_cnj,
       p.tribunal, p.vara, p.sistema, p.posicao_cliente,
       adv.nome AS advogado_nome, col.nome AS colaborador_nome,
       b.total_itens, b.itens_feitos, b.cliente_ciente_pendente,
       (SELECT count(*) FROM testemunhas_audiencia t
        WHERE t.tenant_id = a.tenant_id AND t.audiencia_id = a.id
          AND t.status NOT IN ('confirmada', 'nao_podera_comparecer')) AS testemunhas_pendentes
FROM audiencias a
JOIN clientes c ON c.tenant_id = a.tenant_id AND c.id = a.cliente_id
LEFT JOIN processos p ON p.tenant_id = a.tenant_id AND p.id = a.processo_id
LEFT JOIN usuarios adv ON adv.tenant_id = a.tenant_id AND adv.id = a.advogado_id
LEFT JOIN usuarios col ON col.tenant_id = a.tenant_id AND col.id = a.colaborador_id
CROSS JOIN LATERAL (
    SELECT count(*) AS total_itens,
           count(*) FILTER (WHERE i.status = 'concluido') AS itens_feitos,
           COALESCE(bool_or(i.rotulo = 'Cliente ciente da audiência' AND i.status = 'pendente'), false)::boolean
               AS cliente_ciente_pendente
    FROM itens_barema_audiencia i
    WHERE i.tenant_id = a.tenant_id AND i.audiencia_id = a.id
) b
WHERE a.tenant_id = @tenant_id AND a.id = @id;

-- name: EditarAudiencia :one
-- Cabeçalho do detalhe (cenário 12): só muda o campo com a flag ligada; vale a última gravação (cenário 35).
-- Fim inválido contra o início novo ou o gravado cai no CHECK audiencias_data_hora_fim_check (spec 081).
UPDATE audiencias SET
    data_hora      = CASE WHEN @mudar_data_hora::boolean THEN @data_hora::timestamptz ELSE data_hora END,
    local          = CASE WHEN @mudar_local::boolean THEN sqlc.narg(local)::text ELSE local END,
    link           = CASE WHEN @mudar_link::boolean THEN sqlc.narg(link)::text ELSE link END,
    status         = CASE WHEN @mudar_status::boolean THEN @status::text ELSE status END,
    advogado_id    = CASE WHEN @mudar_advogado::boolean THEN sqlc.narg(advogado_id)::uuid ELSE advogado_id END,
    colaborador_id = CASE WHEN @mudar_colaborador::boolean THEN sqlc.narg(colaborador_id)::uuid ELSE colaborador_id END,
    titulo         = CASE WHEN @mudar_titulo::boolean THEN sqlc.narg(titulo)::text ELSE titulo END,
    data_hora_fim  = CASE WHEN @mudar_data_hora_fim::boolean THEN sqlc.narg(data_hora_fim)::timestamptz
                          ELSE data_hora_fim END,
    atualizado_em  = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING id;

-- name: ListarBarema :many
-- Aba Preparação: grupos Geral, Conciliação, Testemunhas, nessa ordem (cenário 7), com o nome de quem concluiu.
SELECT i.*, u.nome AS responsavel_nome
FROM itens_barema_audiencia i
LEFT JOIN usuarios u ON u.tenant_id = i.tenant_id AND u.id = i.responsavel_id
WHERE i.tenant_id = @tenant_id AND i.audiencia_id = @audiencia_id
ORDER BY array_position(ARRAY['geral', 'conciliacao', 'testemunhas'], i.categoria), i.ordem, i.id;

-- name: VerItemBarema :one
SELECT i.*, u.nome AS responsavel_nome
FROM itens_barema_audiencia i
LEFT JOIN usuarios u ON u.tenant_id = i.tenant_id AND u.id = i.responsavel_id
WHERE i.tenant_id = @tenant_id AND i.id = @id;

-- name: AdicionarItemBarema :one
-- Item novo vai para o fim do grupo Geral (cenário 7), com a ordem calculada na mesma instrução. Audiência de outro
-- escritório falha na FK composta (23503).
INSERT INTO itens_barema_audiencia (tenant_id, audiencia_id, categoria, rotulo, ordem)
VALUES (@tenant_id, @audiencia_id, 'geral', @rotulo,
        (SELECT COALESCE(max(ordem), 0) + 1 FROM itens_barema_audiencia
         WHERE tenant_id = @tenant_id AND audiencia_id = @audiencia_id AND categoria = 'geral'))
RETURNING *;

-- name: MarcarItemBarema :one
-- Concluir grava quem e quando; desmarcar limpa os dois (cenário 7). Update condicional (cenário 32): marcar de novo
-- não troca quem marcou e não devolve linha.
UPDATE itens_barema_audiencia SET
    status         = @status::text,
    responsavel_id = CASE WHEN @status::text = 'concluido' THEN sqlc.narg(responsavel_id)::uuid END,
    concluido_em   = CASE WHEN @status::text = 'concluido' THEN now() END
WHERE tenant_id = @tenant_id AND id = @id AND status <> @status::text
RETURNING audiencia_id, categoria, rotulo;

-- name: ObservarItemBarema :one
UPDATE itens_barema_audiencia SET observacao = sqlc.narg(observacao)
WHERE tenant_id = @tenant_id AND id = @id
RETURNING id;

-- name: RemoverItemBarema :one
DELETE FROM itens_barema_audiencia
WHERE tenant_id = @tenant_id AND id = @id
RETURNING id;

-- name: ProximaDaConversa :one
-- Ferramentas do agente (spec 033, decisão 10): a conversa chega ao cliente por clientes_contatos; a próxima é a
-- agendada de agora em diante. Sem cliente ligado, cliente_id vem nulo; sem audiência futura, id vem nulo.
SELECT cc.cliente_id, a.id, COALESCE(a.tipo, '')::text AS tipo, a.data_hora, a.local, a.link
FROM conversas cv
LEFT JOIN clientes_contatos cc ON cc.tenant_id = cv.tenant_id AND cc.contato_id = cv.contato_id
LEFT JOIN LATERAL (
    SELECT p.id, p.tipo, p.data_hora, p.local, p.link FROM audiencias p
    WHERE p.tenant_id = cc.tenant_id AND p.cliente_id = cc.cliente_id AND p.status = 'agendada' AND p.data_hora >= now()
    ORDER BY p.data_hora, p.id
    LIMIT 1
) a ON true
WHERE cv.tenant_id = @tenant_id AND cv.id = @conversa_id;

-- name: ConcluirItemPeloRotulo :one
-- O agente marca pelo rótulo (sem responsável: foi o cliente quem confirmou). Já concluído não muda (idempotente);
-- achados separa o item removido do barema do já marcado.
WITH alvo AS (
    SELECT i.id, i.status FROM itens_barema_audiencia i
    WHERE i.tenant_id = @tenant_id AND i.audiencia_id = @audiencia_id AND i.rotulo = @rotulo
), mudou AS (
    UPDATE itens_barema_audiencia i SET status = 'concluido', concluido_em = now(), responsavel_id = NULL
    FROM alvo
    WHERE i.tenant_id = @tenant_id AND i.id = alvo.id AND alvo.status <> 'concluido'
    RETURNING i.categoria
)
SELECT (SELECT count(*) FROM alvo)::bigint AS achados, COALESCE((SELECT min(categoria) FROM mudou), '')::text AS categoria;

-- name: AgendadasSemItem :many
-- Orquestrador (spec 044, R1): audiências futuras do cliente com o item do rótulo em aberto; a janela fica na regra.
SELECT a.id, a.data_hora
FROM audiencias a
JOIN itens_barema_audiencia i ON i.tenant_id = a.tenant_id AND i.audiencia_id = a.id
WHERE a.tenant_id = @tenant_id AND a.cliente_id = @cliente_id AND a.status = 'agendada' AND a.data_hora >= now()
  AND i.rotulo = @rotulo AND i.status <> 'concluido'
ORDER BY a.data_hora, a.id;

-- name: CriarTestemunha :one
-- 033-B, cenários 15 e 32: repetir o Idempotency-Key devolve a mesma testemunha (o DO UPDATE só faz o RETURNING trazer a linha).
INSERT INTO testemunhas_audiencia (tenant_id, audiencia_id, nome, cpf, telefone, endereco, email, relacao_com_cliente,
                                   o_que_conhece, disponibilidade, forma_participacao, status, observacoes,
                                   chave_idempotencia, criado_por)
VALUES (@tenant_id, @audiencia_id, @nome, sqlc.narg(cpf), sqlc.narg(telefone), sqlc.narg(endereco), sqlc.narg(email),
        sqlc.narg(relacao_com_cliente), sqlc.narg(o_que_conhece), sqlc.narg(disponibilidade),
        sqlc.narg(forma_participacao), @status, sqlc.narg(observacoes), sqlc.narg(chave_idempotencia), @criado_por)
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL
    DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING *;

-- name: ListarTestemunhas :many
-- Aba Testemunhas, em ordem de cadastro; audiência de outro escritório lista vazio (o handler confere antes).
SELECT * FROM testemunhas_audiencia
WHERE tenant_id = @tenant_id AND audiencia_id = @audiencia_id
ORDER BY criado_em, id;

-- name: AudienciaExiste :one
SELECT EXISTS (SELECT 1 FROM audiencias WHERE tenant_id = @tenant_id AND id = @id);

-- name: TravarTestemunha :one
-- PATCH: lê e trava a linha; vale a última gravação (cenário 35).
SELECT * FROM testemunhas_audiencia WHERE tenant_id = @tenant_id AND id = @id FOR UPDATE;

-- name: SalvarTestemunha :one
UPDATE testemunhas_audiencia
SET nome = @nome, cpf = sqlc.narg(cpf), telefone = sqlc.narg(telefone), endereco = sqlc.narg(endereco),
    email = sqlc.narg(email), relacao_com_cliente = sqlc.narg(relacao_com_cliente),
    o_que_conhece = sqlc.narg(o_que_conhece), disponibilidade = sqlc.narg(disponibilidade),
    forma_participacao = sqlc.narg(forma_participacao), status = @status, observacoes = sqlc.narg(observacoes),
    atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING *;

-- name: RemoverTestemunha :one
-- Cenário 18: o histórico de contatos sai junto (ON DELETE CASCADE).
DELETE FROM testemunhas_audiencia WHERE tenant_id = @tenant_id AND id = @id RETURNING id;

-- name: CriarContatoTestemunha :one
-- Cenários 17 e 32: só INSERT; repetir o Idempotency-Key devolve o mesmo contato.
WITH novo AS (
    INSERT INTO contatos_testemunha (tenant_id, testemunha_id, tipo, resumo, chave_idempotencia, criado_por)
    VALUES (@tenant_id, @testemunha_id, @tipo, @resumo, sqlc.narg(chave_idempotencia), @criado_por)
    ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL
        DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
    RETURNING *
)
SELECT n.id, n.tipo, n.resumo, n.criado_em, n.criado_por, u.nome AS autor_nome
FROM novo n
JOIN usuarios u ON u.tenant_id = n.tenant_id AND u.id = n.criado_por;

-- name: TestemunhaExiste :one
SELECT EXISTS (SELECT 1 FROM testemunhas_audiencia WHERE tenant_id = @tenant_id AND id = @id);

-- name: ListarContatosTestemunha :many
-- Histórico do mais novo para o mais antigo, com o nome do autor num join.
SELECT c.id, c.tipo, c.resumo, c.criado_em, c.criado_por, u.nome AS autor_nome
FROM contatos_testemunha c
JOIN usuarios u ON u.tenant_id = c.tenant_id AND u.id = c.criado_por
WHERE c.tenant_id = @tenant_id AND c.testemunha_id = @testemunha_id
ORDER BY c.criado_em DESC, c.id DESC;

-- Spec 049-B, item 9 (painel Jurídico): a próxima agendada depois de agora e as agendadas de [de, ate) (hoje em SP).

-- name: ProximaAgendada :many
SELECT id, tipo, data_hora FROM audiencias
WHERE tenant_id = sqlc.arg(tenant_id) AND status = 'agendada' AND data_hora > sqlc.arg(agora)::timestamptz
ORDER BY data_hora, id
LIMIT 1;

-- name: AgendadasNoIntervalo :many
SELECT id, tipo, data_hora FROM audiencias
WHERE tenant_id = sqlc.arg(tenant_id) AND status = 'agendada'
  AND data_hora >= sqlc.arg(de)::timestamptz AND data_hora < sqlc.arg(ate)::timestamptz
ORDER BY data_hora, id;

-- Spec 049-B, item 12: realizadas no intervalo [de, ate).

-- name: ContarRealizadas :one
SELECT count(*) FROM audiencias
WHERE tenant_id = sqlc.arg(tenant_id) AND status = 'realizada'
  AND data_hora >= sqlc.arg(de)::timestamptz AND data_hora < sqlc.arg(ate)::timestamptz;

-- name: SalvarAcordo :one
-- Aba Acordo (033-C, itens 21 e 22): grava tudo o que veio; null é "não informado". O CHECK da 0114 segura mín ≤ máx.
UPDATE audiencias SET
    possui_proposta_acordo      = sqlc.narg(possui_proposta)::boolean,
    cliente_autoriza_negociacao = sqlc.narg(cliente_autoriza)::boolean,
    valor_minimo_acordo         = sqlc.narg(valor_minimo)::numeric,
    valor_maximo_acordo         = sqlc.narg(valor_maximo)::numeric,
    observacoes_acordo          = sqlc.narg(observacoes)::text,
    atualizado_em               = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING possui_proposta_acordo, cliente_autoriza_negociacao, valor_minimo_acordo, valor_maximo_acordo, observacoes_acordo;

-- name: SalvarPosAudiencia :one
-- Aba Pós-Audiência (033-C, item 23): não toca no status (A DEFINIR 2).
UPDATE audiencias SET
    resultado                 = sqlc.narg(resultado)::text,
    houve_acordo              = sqlc.narg(houve_acordo)::boolean,
    proxima_providencia       = sqlc.narg(proxima_providencia)::text,
    prazo_proxima_providencia = sqlc.narg(prazo)::date,
    observacoes_pos           = sqlc.narg(observacoes)::text,
    atualizado_em             = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING resultado, houve_acordo, proxima_providencia, prazo_proxima_providencia, observacoes_pos;

-- name: CriarPauta :one
-- Pauta importada (033-D, item 25). Repetir a chave devolve a já criada; arquivo_id diferente do enviado é repetição.
INSERT INTO pautas_audiencia (tenant_id, sistema, mes_referencia, arquivo_id, nome_arquivo, tamanho,
                              chave_idempotencia, enviada_por)
VALUES (@tenant_id, @sistema, @mes_referencia, @arquivo_id, @nome_arquivo, @tamanho,
        sqlc.narg(chave_idempotencia), @enviada_por)
ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL
    DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING id, arquivo_id;

-- name: ListarPautas :many
-- As 10 mais recentes do escritório, com quem enviou num join.
SELECT p.id, p.sistema, p.mes_referencia, p.nome_arquivo, p.tamanho, p.status, p.enviada_por, p.criada_em,
       u.nome AS enviada_por_nome
FROM pautas_audiencia p
JOIN usuarios u ON u.tenant_id = p.tenant_id AND u.id = p.enviada_por
WHERE p.tenant_id = @tenant_id
ORDER BY p.criada_em DESC, p.id DESC
LIMIT 10;

-- name: VerPauta :one
SELECT p.id, p.sistema, p.mes_referencia, p.nome_arquivo, p.tamanho, p.status, p.enviada_por, p.criada_em,
       u.nome AS enviada_por_nome
FROM pautas_audiencia p
JOIN usuarios u ON u.tenant_id = p.tenant_id AND u.id = p.enviada_por
WHERE p.tenant_id = @tenant_id AND p.id = @id;
