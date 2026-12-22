-- Spec 088 (informe da equipe). Todas filtram tenant_id.

-- name: ListarInformesAtivos :many
-- Spec 095: os ativos por prioridade (extremamente urgente primeiro) e depois o mais recente, até 12; autor apagado
-- vem com nome vazio.
SELECT i.id, i.texto, i.prioridade, COALESCE(u.nome, '')::text AS autor_nome, i.criado_em
FROM informes i
LEFT JOIN usuarios u ON u.tenant_id = i.tenant_id AND u.id = i.autor_id
WHERE i.tenant_id = @tenant_id AND i.encerrado_em IS NULL
ORDER BY array_position(ARRAY['extremamente_urgente', 'urgente', 'normal', 'pode_esperar']::text[], i.prioridade),
         i.criado_em DESC, i.id DESC
LIMIT 12;

-- name: CriarInforme :one
-- Critério 2: repetir a Idempotency-Key devolve o existente; o DO UPDATE sem mudança existe só para o RETURNING
-- trazer a linha.
WITH novo AS (
    INSERT INTO informes (tenant_id, texto, prioridade, autor_id, chave_idempotencia)
    VALUES (@tenant_id, @texto, @prioridade, @autor_id, sqlc.narg(chave_idempotencia))
    ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL
        DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
    RETURNING id, texto, prioridade, autor_id, criado_em
)
SELECT n.id, n.texto, n.prioridade, COALESCE(u.nome, '')::text AS autor_nome, n.criado_em
FROM novo n
LEFT JOIN usuarios u ON u.tenant_id = @tenant_id AND u.id = n.autor_id;

-- name: EncerrarInforme :execrows
-- Critério 3: update condicional; já encerrado, inexistente ou de outro tenant devolve 0 (404).
UPDATE informes SET encerrado_em = now(), encerrado_por = @encerrado_por
WHERE tenant_id = @tenant_id AND id = @id AND encerrado_em IS NULL;

-- name: AlterarInforme :one
-- Spec 095: update condicional do texto e/ou da prioridade (nulo mantém); encerrado, inexistente ou de outro tenant
-- não traz linha (404).
WITH alterado AS (
    UPDATE informes i
    SET texto = COALESCE(sqlc.narg(texto)::text, i.texto), prioridade = COALESCE(sqlc.narg(prioridade)::text, i.prioridade)
    WHERE i.tenant_id = @tenant_id AND i.id = @id AND i.encerrado_em IS NULL
    RETURNING i.id, i.texto, i.prioridade, i.autor_id, i.criado_em
)
SELECT a.id, a.texto, a.prioridade, COALESCE(u.nome, '')::text AS autor_nome, a.criado_em
FROM alterado a
LEFT JOIN usuarios u ON u.tenant_id = @tenant_id AND u.id = a.autor_id;

-- name: UsuariosAtivosPorID :many
-- Spec 095 (ranking da semana): nome de quem ainda entra no sistema, entre os ids que pontuaram.
SELECT id, nome FROM usuarios WHERE tenant_id = @tenant_id AND ativo AND id = ANY(@ids::uuid[]);

-- name: UsuariosAtivos :many
-- Spec 096 (pendências por pessoa): toda a equipe que ainda entra no sistema, para o admin ver cada linha.
SELECT id, nome FROM usuarios WHERE tenant_id = @tenant_id AND ativo ORDER BY nome, id LIMIT 200;

-- Spec 049-C. Todas filtram tenant_id.

-- name: ListarLembretesPara :many
-- Cenário 14: pendentes primeiro, depois os mais novos; até 100. status nulo traz todos.
SELECT l.id, l.para_usuario_id, l.criado_por, u.nome AS criado_por_nome, l.mensagem, l.status, l.criado_em,
       l.concluido_em
FROM lembretes l
JOIN usuarios u ON u.tenant_id = l.tenant_id AND u.id = l.criado_por
WHERE l.tenant_id = @tenant_id AND l.para_usuario_id = @para_usuario_id
  AND (sqlc.narg(status)::text IS NULL OR l.status = sqlc.narg(status)::text)
ORDER BY (l.status = 'pendente') DESC, l.criado_em DESC
LIMIT 100;

-- name: CriarLembrete :one
-- Cenários 15 e 16: só insere para usuário ativo do mesmo tenant (sem linha = destinatário inválido). A mesma
-- (criado_por, chave_idempotencia) devolve o existente; o DO UPDATE sem mudança existe só para o RETURNING trazer a
-- linha, e criado (xmax = 0) separa o novo da repetição.
INSERT INTO lembretes (tenant_id, para_usuario_id, criado_por, mensagem, chave_idempotencia)
SELECT @tenant_id, u.id, @criado_por, @mensagem, sqlc.narg(chave_idempotencia)
FROM usuarios u
WHERE u.tenant_id = @tenant_id AND u.id = @para_usuario_id AND u.ativo
ON CONFLICT (tenant_id, criado_por, chave_idempotencia) DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING id, para_usuario_id, criado_por, mensagem, status, criado_em, concluido_em, (xmax = 0)::boolean AS criado;

-- name: MudarStatusLembrete :one
-- Cenário 17: só o destinatário muda; sem linha (outro usuário, outro tenant ou id inexistente) vira 404.
UPDATE lembretes
SET status = @status,
    concluido_em = CASE WHEN @status::text = 'concluido' THEN coalesce(concluido_em, now()) END
WHERE tenant_id = @tenant_id AND id = @id AND para_usuario_id = @para_usuario_id
RETURNING id, para_usuario_id, criado_por, mensagem, status, criado_em, concluido_em;


-- name: DetalhesDasTarefas :many
-- Cenário 5 e 6: prioridade, cliente, CNJ do processo e área do direito do cliente das tarefas do painel.
SELECT t.id, t.prioridade, t.cliente_id, COALESCE(c.nome, '')::text AS cliente_nome,
       COALESCE(p.numero_cnj, '')::text AS numero_processo, COALESCE(c.area, '')::text AS area
FROM tarefas t
LEFT JOIN clientes c ON c.tenant_id = t.tenant_id AND c.id = t.cliente_id
LEFT JOIN processos p ON p.tenant_id = t.tenant_id AND p.id = t.processo_id
WHERE t.tenant_id = @tenant_id AND t.id = ANY(@ids::uuid[]);

-- name: RecebimentosAguardando :one
-- Cenário 5: cartão "Painel do Escritório", recebimentos com status aguardando.
SELECT count(*)::bigint AS total, COALESCE(sum(valor_centavos), 0)::bigint AS centavos
FROM recebimentos
WHERE tenant_id = @tenant_id AND status = 'aguardando';

-- name: AlvoDaMeta :one
-- Cenário 11: a meta do período (mesmo período e início).
SELECT valor_alvo_centavos
FROM metas_financeiras
WHERE tenant_id = @tenant_id AND periodo = @periodo AND inicio = @inicio::date;

-- name: ContarComprovantes :one
-- Cenário 10: comprovantes recebidos no intervalo [de, ate), sem os descartados; conferidos são os confirmados.
SELECT count(*)::bigint AS total,
       count(*) FILTER (WHERE situacao = 'confirmado')::bigint AS conferidos,
       COALESCE(sum(valor_centavos), 0)::bigint AS soma_centavos
FROM comprovantes
WHERE tenant_id = @tenant_id AND situacao <> 'descartado' AND recebido_em >= @recebido_de AND recebido_em < @recebido_ate;

-- name: ComprovantesAConferir :many
-- Cenário 10: os até 5 comprovantes mais novos que esperam conferência.
SELECT c.id, ct.nome AS cliente, COALESCE(c.valor_centavos, 0)::bigint AS valor_centavos, c.recebido_em
FROM comprovantes c
JOIN contatos ct ON ct.tenant_id = c.tenant_id AND ct.id = c.contato_id
WHERE c.tenant_id = @tenant_id AND c.situacao = 'novo'
ORDER BY c.recebido_em DESC
LIMIT 5;

-- name: ProximasParcelas :many
-- Cenário 13: as até 6 parcelas abertas que vencem de hoje a hoje + 7, com o nome do contato do honorário.
SELECT p.id, ct.nome AS cliente, p.vencimento, p.valor_centavos
FROM parcelas_honorario p
JOIN honorarios h ON h.tenant_id = p.tenant_id AND h.id = p.honorario_id AND h.situacao <> 'cancelado'
JOIN contatos ct ON ct.tenant_id = h.tenant_id AND ct.id = h.contato_id
WHERE p.tenant_id = @tenant_id AND p.situacao = 'aberta'
  AND p.vencimento BETWEEN @de_vencimento::date AND @ate_vencimento::date
ORDER BY p.vencimento, p.numero
LIMIT 6;

-- Spec 088, painel da semana. A semana [inicio, fim) é segunda 00:00 a segunda seguinte 00:00 em America/Sao_Paulo e
-- [hoje_de, hoje_ate) é o dia de hoje no mesmo fuso, as duas calculadas no Go. responsavel_id nulo = todas as tarefas
-- (admin); preenchido = só as da pessoa (atendente), a mesma regra do painel jurídico.

-- name: SemanaPorDia :many
-- Quadro 1: audiências agendadas e prazos de tarefas não concluídas em cada dia da semana, 7 linhas com zero incluso.
SELECT d::date AS dia,
       (SELECT count(*) FROM audiencias a
        WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.status = 'agendada'
          AND a.data_hora >= d AT TIME ZONE 'America/Sao_Paulo'
          AND a.data_hora < (d + interval '1 day') AT TIME ZONE 'America/Sao_Paulo')::bigint AS audiencias,
       (SELECT count(*) FROM tarefas t
        WHERE t.tenant_id = sqlc.arg(tenant_id) AND t.status <> 'concluida'
          AND (sqlc.narg(responsavel_id)::uuid IS NULL OR t.responsavel_id = sqlc.narg(responsavel_id)::uuid)
          AND t.prazo >= d AT TIME ZONE 'America/Sao_Paulo'
          AND t.prazo < (d + interval '1 day') AT TIME ZONE 'America/Sao_Paulo')::bigint AS prazos
FROM generate_series(sqlc.arg(segunda)::date::timestamp, sqlc.arg(segunda)::date::timestamp + interval '6 days', interval '1 day') AS d
ORDER BY d;

-- name: SemanaProximasAudiencias :many
-- Quadro 1: as até 6 audiências agendadas de agora até o fim da semana; sem título, o nome do cliente.
SELECT a.id, a.data_hora::timestamptz AS data_hora,
       coalesce(nullif(btrim(a.titulo), ''), c.nome, '')::text AS titulo, a.tipo, coalesce(a.link, '')::text AS link
FROM audiencias a
LEFT JOIN clientes c ON c.tenant_id = a.tenant_id AND c.id = a.cliente_id
WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.status = 'agendada'
  AND a.data_hora >= sqlc.arg(agora)::timestamptz AND a.data_hora < sqlc.arg(fim)::timestamptz
ORDER BY a.data_hora, a.id
LIMIT 6;

-- name: SemanaFazer :one
-- Quadro 2: tarefas de hoje, atrasadas, fatais (vencidas ou em até 48 h, regra da 045-A), concluídas hoje e os
-- lembretes pendentes de quem pergunta.
SELECT count(*) FILTER (WHERE t.status <> 'concluida' AND t.prazo >= sqlc.arg(hoje_de)::timestamptz
                          AND t.prazo < sqlc.arg(hoje_ate)::timestamptz)::bigint AS hoje,
       count(*) FILTER (WHERE t.status <> 'concluida' AND t.prazo < sqlc.arg(agora)::timestamptz)::bigint AS atrasadas,
       count(*) FILTER (WHERE t.status <> 'concluida'
                          AND t.prazo <= sqlc.arg(agora)::timestamptz + interval '48 hours')::bigint AS fatais,
       count(*) FILTER (WHERE t.status = 'concluida' AND t.concluida_em >= sqlc.arg(hoje_de)::timestamptz
                          AND t.concluida_em < sqlc.arg(hoje_ate)::timestamptz)::bigint AS concluidas_hoje,
       (SELECT count(*) FROM lembretes l
        WHERE l.tenant_id = sqlc.arg(tenant_id) AND l.para_usuario_id = sqlc.arg(usuario_id) AND l.status = 'pendente')::bigint AS lembretes
FROM tarefas t
WHERE t.tenant_id = sqlc.arg(tenant_id)
  AND (sqlc.narg(responsavel_id)::uuid IS NULL OR t.responsavel_id = sqlc.narg(responsavel_id)::uuid);

-- name: SemanaTarefas :many
-- Quadro 2: até 6 tarefas não concluídas com prazo até o fim de hoje, as atrasadas primeiro e depois por prazo.
SELECT t.id, t.descricao, t.prazo::timestamptz AS prazo, (t.prazo < sqlc.arg(agora)::timestamptz)::boolean AS atrasada,
       coalesce(u.nome, '')::text AS responsavel_nome
FROM tarefas t
LEFT JOIN usuarios u ON u.tenant_id = t.tenant_id AND u.id = t.responsavel_id
WHERE t.tenant_id = sqlc.arg(tenant_id) AND t.status <> 'concluida' AND t.prazo < sqlc.arg(hoje_ate)::timestamptz
  AND (sqlc.narg(responsavel_id)::uuid IS NULL OR t.responsavel_id = sqlc.narg(responsavel_id)::uuid)
ORDER BY (t.prazo < sqlc.arg(agora)::timestamptz) DESC, t.prazo, t.id
LIMIT 6;

-- name: SemanaPastas :one
-- Quadro 3: as regras do ResumirClientes da controladoria (spec 087) e as pastas não arquivadas por status.
WITH pastas AS (
    SELECT c.status, c.urgencia,
           EXISTS (SELECT 1 FROM itens_barema ib WHERE ib.tenant_id = c.tenant_id AND ib.cliente_id = c.id
                   AND ib.status = 'pendente') AS documento_pendente,
           EXISTS (SELECT 1 FROM tarefas t WHERE t.tenant_id = c.tenant_id AND t.cliente_id = c.id
                   AND t.status <> 'concluida' AND t.prazo IS NOT NULL
                   AND t.prazo <= now() + interval '48 hours') AS prazo_fatal,
           EXISTS (SELECT 1 FROM pendencias_cliente pc WHERE pc.tenant_id = c.tenant_id AND pc.cliente_id = c.id
                   AND pc.resolvida_em IS NULL) AS pendencia_aberta,
           EXISTS (SELECT 1 FROM clientes_eventos e WHERE e.tenant_id = c.tenant_id AND e.cliente_id = c.id
                   AND e.tipo = 'status' AND e.para = 'concluido'
                   AND e.criado_em >= sqlc.arg(inicio)::timestamptz) AS concluida_semana
    FROM clientes c
    WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.arquivado_em IS NULL
)
SELECT count(*) FILTER (WHERE status <> 'concluido' AND documento_pendente)::bigint AS pendentes_documento,
       count(*) FILTER (WHERE status <> 'concluido' AND (prazo_fatal OR pendencia_aberta OR urgencia = 'urgente'))::bigint
           AS precisam_atencao,
       count(*) FILTER (WHERE status = 'concluido' AND concluida_semana)::bigint AS finalizadas_semana,
       count(*) FILTER (WHERE status = 'falta_documento')::bigint AS falta_documento,
       count(*) FILTER (WHERE status = 'em_andamento')::bigint AS em_andamento,
       count(*) FILTER (WHERE status = 'pronto_para_protocolo')::bigint AS pronto_para_protocolo,
       count(*) FILTER (WHERE status = 'feito_protocolo')::bigint AS feito_protocolo,
       count(*) FILTER (WHERE status = 'concluido')::bigint AS concluido,
       count(*) FILTER (WHERE status = 'acompanhar')::bigint AS acompanhar
FROM pastas;

-- name: SemanaComprovantesPorDia :many
-- Quadro 4: comprovantes recebidos em cada dia da semana (recebido_em), sem os descartados; 7 linhas com zero incluso.
SELECT d::date AS dia,
       count(c.id)::bigint AS total,
       count(c.id) FILTER (WHERE c.situacao = 'confirmado')::bigint AS confirmados,
       count(c.id) FILTER (WHERE c.situacao = 'novo')::bigint AS a_confirmar,
       coalesce(sum(c.valor_centavos), 0)::bigint AS centavos
FROM generate_series(sqlc.arg(segunda)::date::timestamp, sqlc.arg(segunda)::date::timestamp + interval '6 days', interval '1 day') AS d
LEFT JOIN comprovantes c ON c.tenant_id = sqlc.arg(tenant_id) AND c.situacao <> 'descartado'
     AND c.recebido_em >= d AT TIME ZONE 'America/Sao_Paulo'
     AND c.recebido_em < (d + interval '1 day') AT TIME ZONE 'America/Sao_Paulo'
GROUP BY d
ORDER BY d;

-- name: SemanaParcelas :one
-- Quadro 4: parcelas abertas ou pagas que vencem na semana (honorário não cancelado), clientes distintos pelo contato
-- do honorário; atrasadas = abertas com vencimento antes de hoje.
SELECT count(DISTINCT h.contato_id)::bigint AS clientes,
       count(*)::bigint AS parcelas,
       count(*) FILTER (WHERE p.situacao = 'paga')::bigint AS pagas,
       coalesce(sum(p.valor_centavos) FILTER (WHERE p.situacao = 'aberta'), 0)::bigint AS a_receber_centavos,
       (SELECT count(*) FROM parcelas_honorario pa
        JOIN honorarios ha ON ha.tenant_id = pa.tenant_id AND ha.id = pa.honorario_id AND ha.situacao <> 'cancelado'
        WHERE pa.tenant_id = sqlc.arg(tenant_id) AND pa.situacao = 'aberta' AND pa.vencimento < sqlc.arg(hoje)::date)::bigint AS atrasadas
FROM parcelas_honorario p
JOIN honorarios h ON h.tenant_id = p.tenant_id AND h.id = p.honorario_id AND h.situacao <> 'cancelado'
WHERE p.tenant_id = sqlc.arg(tenant_id) AND p.situacao IN ('aberta', 'paga')
  AND p.vencimento BETWEEN sqlc.arg(segunda)::date AND sqlc.arg(segunda)::date + 6;

-- name: ParcelasEmAtraso :many
-- Bom dia, situação 3 (spec 093): parcelas abertas vencidas antes de hoje, honorário não cancelado (o join de
-- SemanaParcelas). Total e soma pela janela, lista até 100.
SELECT p.id, c.nome, p.vencimento, p.valor_centavos,
       count(*) OVER () AS total, (sum(p.valor_centavos) OVER ())::bigint AS soma_centavos
FROM parcelas_honorario p
JOIN honorarios h ON h.tenant_id = p.tenant_id AND h.id = p.honorario_id AND h.situacao <> 'cancelado'
JOIN contatos c ON c.tenant_id = h.tenant_id AND c.id = h.contato_id
WHERE p.tenant_id = sqlc.arg(tenant_id) AND p.situacao = 'aberta' AND p.vencimento < sqlc.arg(hoje)::date
ORDER BY p.vencimento, p.id
LIMIT 100;

-- name: SalvarBomDia :one
-- Idempotente por (tenant_id, dia); refazer não troca prioridades já aprovadas.
INSERT INTO bom_dia (tenant_id, dia, situacoes, texto, prioridades)
VALUES (sqlc.arg(tenant_id), sqlc.arg(dia), sqlc.arg(situacoes), sqlc.arg(texto), sqlc.arg(prioridades))
ON CONFLICT (tenant_id, dia) DO UPDATE SET situacoes = EXCLUDED.situacoes, texto = EXCLUDED.texto, gerado_em = now(),
    prioridades = CASE WHEN bom_dia.aprovadas_em IS NULL THEN EXCLUDED.prioridades ELSE bom_dia.prioridades END
RETURNING *;

-- name: LerBomDia :one
SELECT * FROM bom_dia WHERE tenant_id = sqlc.arg(tenant_id) AND dia = sqlc.arg(dia);

-- name: AprovarPrioridades :one
-- Só o Bom dia que já existe; aprovar de novo (Ajustar) troca a lista e quem aprovou.
UPDATE bom_dia SET prioridades = sqlc.arg(prioridades), aprovadas_por = sqlc.arg(por), aprovadas_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND dia = sqlc.arg(dia)
RETURNING *;
