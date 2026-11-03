-- Dono: recrutamento (spec 048 parte a). Toda query filtra tenant_id.

-- name: CriarCandidato :one
INSERT INTO candidatos (tenant_id, nome, email, whatsapp_e164, vaga, notas, responsavel_id, criado_por)
VALUES (@tenant_id, @nome, sqlc.narg(email), @whatsapp_e164, @vaga, @notas, sqlc.narg(responsavel_id), @criado_por)
RETURNING *;

-- name: AcharCandidato :one
SELECT * FROM candidatos WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListarCandidatos :many
-- Busca sem diferença de caixa em nome e vaga; o % e o _ da busca chegam escapados pelo caso de uso.
SELECT * FROM candidatos
WHERE tenant_id = @tenant_id AND (sqlc.narg(status)::text IS NULL OR status = sqlc.narg(status))
  AND (sqlc.narg(busca)::text IS NULL OR nome ILIKE '%' || sqlc.narg(busca) || '%' OR vaga ILIKE '%' || sqlc.narg(busca) || '%')
ORDER BY criado_em DESC, id DESC
LIMIT @limite OFFSET @deslocamento;

-- name: EditarCandidato :one
UPDATE candidatos
SET nome = @nome, email = sqlc.narg(email), whatsapp_e164 = @whatsapp_e164, vaga = @vaga, notas = @notas,
    responsavel_id = sqlc.narg(responsavel_id), atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING *;

-- name: ApagarCandidato :execrows
DELETE FROM candidatos WHERE tenant_id = @tenant_id AND id = @id;

-- Muda o status só se ainda está no esperado; sem linha, o caso de uso devolve 409.
-- decidido_* só é gravado ao aprovar ou rejeitar.
-- name: MudarStatusCandidato :one
UPDATE candidatos
SET status = @novo,
    decidido_por = CASE WHEN @novo::text IN ('aprovado', 'rejeitado') THEN sqlc.narg(decidido_por)::uuid ELSE decidido_por END,
    decidido_em  = CASE WHEN @novo::text IN ('aprovado', 'rejeitado') THEN now() ELSE decidido_em END,
    atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND status = @esperado
RETURNING *;

-- name: CriarLinkCandidato :one
INSERT INTO links_candidato (tenant_id, candidato_id, token_hash)
VALUES (@tenant_id, @candidato_id, @token_hash)
RETURNING *;

-- Rota pública: o tenant vem do link. Só devolve link válido (não usado, não vencido); o resto é 404 igual.
-- name: AcharLinkValido :one
SELECT * FROM links_candidato WHERE token_hash = @token_hash AND usado_em IS NULL AND expira_em > now();

-- Fecha os links do candidato na decisão: até lá o mesmo link reenvia a foto.
-- name: FecharLinks :exec
UPDATE links_candidato SET usado_em = now()
WHERE tenant_id = @tenant_id AND candidato_id = @candidato_id AND usado_em IS NULL;

-- Reenvio substitui a foto e zera a análise enquanto a assinatura não foi decidida.
-- name: GravarAssinatura :one
INSERT INTO assinaturas_candidato (tenant_id, candidato_id, midia_id, mime)
VALUES (@tenant_id, @candidato_id, @midia_id, @mime)
ON CONFLICT (tenant_id, candidato_id) DO UPDATE
SET midia_id = EXCLUDED.midia_id, mime = EXCLUDED.mime, analise = NULL, situacao_analise = 'pendente', criado_em = now()
WHERE assinaturas_candidato.decisao = 'pendente'
RETURNING *;

-- Trava a linha no reenvio: dois envios ao mesmo tempo não apagam a foto um do outro.
-- name: AcharAssinaturaParaTrocar :one
SELECT * FROM assinaturas_candidato WHERE tenant_id = @tenant_id AND candidato_id = @candidato_id FOR UPDATE;

-- name: AcharAssinatura :one
SELECT * FROM assinaturas_candidato WHERE tenant_id = @tenant_id AND candidato_id = @candidato_id;

-- Grava o resultado da IA só se a análise ainda está pendente da mesma foto (job pode rodar duas vezes).
-- name: GravarAnalise :one
UPDATE assinaturas_candidato
SET analise = sqlc.narg(analise), situacao_analise = @situacao
WHERE tenant_id = @tenant_id AND candidato_id = @candidato_id AND midia_id = @midia_id AND situacao_analise = 'pendente'
RETURNING *;

-- name: DecidirAssinatura :one
UPDATE assinaturas_candidato
SET decisao = @decisao, decidido_por = @decidido_por, decidido_em = now()
WHERE tenant_id = @tenant_id AND candidato_id = @candidato_id AND decisao = 'pendente'
RETURNING *;
