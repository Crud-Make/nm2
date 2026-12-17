-- Spec 088 (informe da equipe). Todas filtram tenant_id.

-- name: ListarInformesAtivos :many
-- Critérios 1 e 3: os ativos, mais recente primeiro, até 3; autor apagado vem com nome vazio.
SELECT i.id, i.texto, COALESCE(u.nome, '')::text AS autor_nome, i.criado_em
FROM informes i
LEFT JOIN usuarios u ON u.tenant_id = i.tenant_id AND u.id = i.autor_id
WHERE i.tenant_id = @tenant_id AND i.encerrado_em IS NULL
ORDER BY i.criado_em DESC
LIMIT 3;

-- name: CriarInforme :one
-- Critério 2: repetir a Idempotency-Key devolve o existente; o DO UPDATE sem mudança existe só para o RETURNING
-- trazer a linha.
WITH novo AS (
    INSERT INTO informes (tenant_id, texto, autor_id, chave_idempotencia)
    VALUES (@tenant_id, @texto, @autor_id, sqlc.narg(chave_idempotencia))
    ON CONFLICT (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL
        DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
    RETURNING id, texto, autor_id, criado_em
)
SELECT n.id, n.texto, COALESCE(u.nome, '')::text AS autor_nome, n.criado_em
FROM novo n
LEFT JOIN usuarios u ON u.tenant_id = @tenant_id AND u.id = n.autor_id;

-- name: EncerrarInforme :execrows
-- Critério 3: update condicional; já encerrado, inexistente ou de outro tenant devolve 0 (404).
UPDATE informes SET encerrado_em = now(), encerrado_por = @encerrado_por
WHERE tenant_id = @tenant_id AND id = @id AND encerrado_em IS NULL;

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
