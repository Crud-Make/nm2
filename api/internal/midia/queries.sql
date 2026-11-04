-- name: InserirMidia :one
-- Enviada nasce disponivel; recebida nasce baixando com o id_meta. Sem linha de volta: a mensagem já tinha mídia.
INSERT INTO midias (tenant_id, mensagem_id, mime, tamanho, nome_arquivo, legenda, voz, sha256, id_meta, estado)
VALUES (sqlc.arg(tenant_id), sqlc.arg(mensagem_id), sqlc.arg(mime), sqlc.narg(tamanho), sqlc.narg(nome_arquivo),
        sqlc.arg(legenda), sqlc.arg(voz), sqlc.narg(sha256), sqlc.narg(id_meta), sqlc.arg(estado))
ON CONFLICT (tenant_id, mensagem_id) DO NOTHING
RETURNING id;

-- name: MidiaDaMensagem :one
SELECT id, mime, tamanho, nome_arquivo, legenda, voz, sha256, id_meta, estado, tentativas
FROM midias
WHERE tenant_id = sqlc.arg(tenant_id) AND mensagem_id = sqlc.arg(mensagem_id);

-- name: MidiasDasMensagens :many
-- Uma consulta para a página do histórico, sem N+1.
SELECT mensagem_id, estado, mime, tamanho, nome_arquivo, legenda, voz
FROM midias
WHERE tenant_id = sqlc.arg(tenant_id) AND mensagem_id = ANY (sqlc.arg(mensagem_ids)::uuid[]);

-- name: MarcarDisponivel :execrows
UPDATE midias SET estado = 'disponivel', mime = sqlc.arg(mime), tamanho = sqlc.arg(tamanho)::bigint,
                  sha256 = sqlc.arg(sha256)::text
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND estado = 'baixando';

-- name: MarcarIndisponivel :execrows
UPDATE midias SET estado = 'indisponivel'
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND estado = 'baixando';

-- name: ContarTentativa :one
-- Sem linha de volta: a mídia já não está baixando.
UPDATE midias SET tentativas = tentativas + 1
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND estado = 'baixando'
RETURNING tentativas;

-- name: ListarPendentes :many
-- As que ainda baixam, da mais antiga; o job decide pelo criada_em se o media id ainda vale (7 dias).
SELECT id, mensagem_id, id_meta, tentativas, criada_em
FROM midias
WHERE tenant_id = sqlc.arg(tenant_id) AND estado = 'baixando'
ORDER BY criada_em
LIMIT sqlc.arg(limite);

-- name: MidiaAvulsa :one
-- A mídia sem mensagem (anexo da pasta, spec 031-D); as mesmas colunas da MidiaDaMensagem.
SELECT id, mime, tamanho, nome_arquivo, legenda, voz, sha256, id_meta, estado, tentativas
FROM midias
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND mensagem_id IS NULL;

-- name: ApagarMidiaAvulsa :execrows
DELETE FROM midias WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND mensagem_id IS NULL;
