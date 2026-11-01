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
