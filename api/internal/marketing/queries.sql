-- Spec 037-B. Todas filtram tenant_id.

-- name: AnotarConteudo :one
-- Cenário 21: a mesma Idempotency-Key devolve o conteúdo já anotado. O DO UPDATE sem mudança existe só para o
-- RETURNING trazer a linha.
INSERT INTO conteudos_marketing (tenant_id, titulo, tema, canal, formato, roteiro, link, fonte_nome,
                                 chave_idempotencia, criado_por)
VALUES (@tenant_id, @titulo, sqlc.narg(tema), @canal, @formato, sqlc.narg(roteiro), sqlc.narg(link),
        sqlc.narg(fonte_nome), sqlc.narg(chave_idempotencia), @criado_por)
ON CONFLICT (tenant_id, chave_idempotencia) DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING id;

-- name: BuscarConteudo :one
SELECT * FROM conteudos_marketing WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListarConteudos :many
SELECT * FROM conteudos_marketing
WHERE tenant_id = @tenant_id AND (sqlc.narg(situacao)::text IS NULL OR situacao = sqlc.narg(situacao))
ORDER BY criado_em DESC, id DESC
LIMIT @limite OFFSET @deslocamento;

-- name: ContarConteudos :one
SELECT count(*) FROM conteudos_marketing
WHERE tenant_id = @tenant_id AND (sqlc.narg(situacao)::text IS NULL OR situacao = sqlc.narg(situacao));

-- name: EditarConteudo :execrows
-- Cenário 12: a transição foi conferida contra a situação lida; se outra pessoa mudou antes, 0 linhas.
UPDATE conteudos_marketing
SET titulo = @titulo, tema = sqlc.narg(tema), canal = @canal, formato = @formato, roteiro = sqlc.narg(roteiro),
    link = sqlc.narg(link), fonte_nome = sqlc.narg(fonte_nome), situacao = @situacao, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND situacao = @situacao_lida;

-- name: ConferirConteudo :execrows
-- Cenários 13 e 21: só sai de aguardando_revisao; conferir de novo não sobrescreve a primeira conferência.
UPDATE conteudos_marketing
SET situacao = 'publicado', conferido_por = @conferido_por, conferido_em = now(),
    observacao_conferencia = sqlc.narg(observacao),
    publicado_em = (now() AT TIME ZONE 'America/Sao_Paulo')::date, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND situacao = 'aguardando_revisao';

-- Spec 037-A. Lê contatos, conversas e clientes_contatos só para contar (como o funil); a etapa vem de funil.

-- name: RegistrarIndicacao :one
-- Cenários 7 e 21: sem conflito-alvo, tanto o indicado repetido quanto a chave repetida devolvem 0 linhas.
INSERT INTO indicacoes (tenant_id, indicado_contato_id, indicador_contato_id, indicador_nome, tipo_indicador,
                        observacao, registrado_por, chave_idempotencia)
VALUES (@tenant_id, @indicado_contato_id, sqlc.narg(indicador_contato_id), sqlc.narg(indicador_nome),
        @tipo_indicador, sqlc.narg(observacao), @registrado_por, sqlc.narg(chave_idempotencia))
ON CONFLICT DO NOTHING
RETURNING id;

-- name: IndicacaoDaChave :one
SELECT id FROM indicacoes WHERE tenant_id = @tenant_id AND chave_idempotencia = @chave;

-- name: ListarIndicacoes :many
SELECT i.id, i.indicado_contato_id, ido.nome AS indicado_nome, i.indicador_contato_id,
       COALESCE(NULLIF(ind.nome, ''), i.indicador_nome, '')::text AS indicador_nome, i.tipo_indicador, i.observacao,
       i.registrado_por, i.registrado_pelo_agente, i.registrado_em
FROM indicacoes i
JOIN contatos ido ON ido.tenant_id = i.tenant_id AND ido.id = i.indicado_contato_id
LEFT JOIN contatos ind ON ind.tenant_id = i.tenant_id AND ind.id = i.indicador_contato_id
WHERE i.tenant_id = @tenant_id AND (sqlc.narg(id)::uuid IS NULL OR i.id = sqlc.narg(id))
ORDER BY i.registrado_em DESC, i.id DESC
LIMIT @limite OFFSET @deslocamento;

-- name: ContarIndicacoes :one
SELECT count(*) FROM indicacoes WHERE tenant_id = @tenant_id;

-- name: OrigemDosContatos :many
-- Cenários 2 a 4: uma linha por contato criado no período; indicação vence a fonte da conversa mais antiga.
SELECT c.id AS contato_id,
       (CASE WHEN i.id IS NOT NULL THEN 'indicacao' WHEN o.origem IS NOT NULL THEN 'link' ELSE 'direto' END)::text AS grupo,
       (CASE WHEN i.id IS NOT NULL THEN COALESCE(NULLIF(ind.nome, ''), i.indicador_nome, '')
             ELSE COALESCE(o.origem, '') END)::text AS detalhe,
       i.indicador_contato_id AS detalhe_contato_id,
       (cc.contato_id IS NOT NULL)::boolean AS fechou
FROM contatos c
LEFT JOIN indicacoes i ON i.tenant_id = c.tenant_id AND i.indicado_contato_id = c.id
LEFT JOIN contatos ind ON ind.tenant_id = i.tenant_id AND ind.id = i.indicador_contato_id
LEFT JOIN clientes_contatos cc ON cc.tenant_id = c.tenant_id AND cc.contato_id = c.id
LEFT JOIN LATERAL (
    SELECT cv.origem FROM conversas cv
    WHERE cv.tenant_id = c.tenant_id AND cv.contato_id = c.id
    ORDER BY cv.criada_em, cv.id LIMIT 1
) o ON true
WHERE c.tenant_id = @tenant_id AND c.criado_em >= now() - make_interval(days => @dias::int);

-- name: QuemMaisIndica :many
-- Cenário 8: por indicador (contato ou nome) e tipo, do maior para o menor.
SELECT i.indicador_contato_id, COALESCE(NULLIF(ind.nome, ''), i.indicador_nome, '')::text AS nome, i.tipo_indicador,
       count(*) AS indicacoes, count(cc.contato_id) AS fecharam, max(i.registrado_em)::timestamptz AS ultima
FROM indicacoes i
LEFT JOIN contatos ind ON ind.tenant_id = i.tenant_id AND ind.id = i.indicador_contato_id
LEFT JOIN clientes_contatos cc ON cc.tenant_id = i.tenant_id AND cc.contato_id = i.indicado_contato_id
WHERE i.tenant_id = @tenant_id AND i.registrado_em >= now() - make_interval(days => @dias::int)
GROUP BY 1, 2, 3
ORDER BY indicacoes DESC, ultima DESC
LIMIT 50;
