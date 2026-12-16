-- Dono: módulo drive (spec 076).

-- name: SalvarConta :exec
-- Reconectar troca o token e limpa o erro, sem perder o cursor.
INSERT INTO drive_contas (tenant_id, endereco, token_cifrado)
VALUES (sqlc.arg(tenant_id), sqlc.arg(endereco), sqlc.arg(token_cifrado))
ON CONFLICT (tenant_id) DO UPDATE SET endereco = EXCLUDED.endereco, token_cifrado = EXCLUDED.token_cifrado, erro = NULL;

-- name: LerConta :one
SELECT tenant_id, endereco, token_cifrado, cursor, erro FROM drive_contas WHERE tenant_id = sqlc.arg(tenant_id);

-- name: ListarContas :many
SELECT tenant_id FROM drive_contas WHERE erro IS NULL;

-- name: AvancarCursor :exec
UPDATE drive_contas SET cursor = sqlc.arg(cursor) WHERE tenant_id = sqlc.arg(tenant_id) AND cursor < sqlc.arg(cursor);

-- name: MarcarErro :exec
UPDATE drive_contas SET erro = sqlc.arg(erro) WHERE tenant_id = sqlc.arg(tenant_id);

-- name: ApagarConta :exec
DELETE FROM drive_contas WHERE tenant_id = sqlc.arg(tenant_id);

-- name: LerArquivo :one
SELECT modificado_em, fonte_id FROM drive_arquivos WHERE tenant_id = sqlc.arg(tenant_id) AND arquivo_id = sqlc.arg(arquivo_id);

-- name: GravarArquivo :exec
INSERT INTO drive_arquivos (tenant_id, arquivo_id, modificado_em, fonte_id, nome, motivo, mime, caminho)
VALUES (sqlc.arg(tenant_id), sqlc.arg(arquivo_id), sqlc.arg(modificado_em), sqlc.narg(fonte_id), sqlc.arg(nome), sqlc.narg(motivo),
    sqlc.arg(mime), sqlc.narg(caminho))
ON CONFLICT (tenant_id, arquivo_id) DO UPDATE SET modificado_em = EXCLUDED.modificado_em, fonte_id = EXCLUDED.fonte_id,
    nome = EXCLUDED.nome, motivo = EXCLUDED.motivo, mime = EXCLUDED.mime, caminho = EXCLUDED.caminho;

-- name: AdminMaisAntigo :one
-- A fonte precisa de um autor (criada_por): o admin mais antigo do escritório.
SELECT id FROM usuarios WHERE tenant_id = sqlc.arg(tenant_id) AND papel = 'admin' AND ativo ORDER BY criado_em LIMIT 1;

-- name: ArquivosSemFonte :many
-- Pulados pelo importador, para o `nm drive-reprocessar` tentar de novo.
SELECT arquivo_id FROM drive_arquivos WHERE tenant_id = sqlc.arg(tenant_id) AND fonte_id IS NULL ORDER BY arquivo_id;
