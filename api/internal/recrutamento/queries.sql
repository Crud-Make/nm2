-- Dono: recrutamento (spec 048 parte a). Toda query filtra tenant_id.

-- name: CriarCandidato :one
INSERT INTO candidatos (tenant_id, nome, email, whatsapp_e164, vaga, notas, responsavel_id, criado_por)
VALUES (@tenant_id, @nome, sqlc.narg(email), @whatsapp_e164, @vaga, @notas, sqlc.narg(responsavel_id), @criado_por)
RETURNING *;

-- name: AcharCandidato :one
SELECT * FROM candidatos WHERE tenant_id = @tenant_id AND id = @id;

-- name: AcharCandidatoPorWhatsapp :one
-- O candidato que é o contato da conversa do agente; o mesmo número cadastrado duas vezes devolve o mais novo.
SELECT * FROM candidatos WHERE tenant_id = @tenant_id AND whatsapp_e164 = @whatsapp_e164
ORDER BY criado_em DESC, id DESC LIMIT 1;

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

-- Spec 048 partes b e c.

-- Muda o status só se ainda está num dos esperados (ex.: agendar de registrado ou agendado); sem linha → 409.
-- name: MudarStatusCandidatoDe :one
UPDATE candidatos SET status = @novo, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND status = ANY(@esperados::text[])
RETURNING *;

-- name: CriarEntrevista :one
INSERT INTO entrevistas (tenant_id, candidato_id, inicio, fim, link_reuniao, tarefa_id, criado_por)
VALUES (@tenant_id, @candidato_id, @inicio, @fim, @link_reuniao, sqlc.narg(tarefa_id), sqlc.narg(criado_por))
RETURNING *;

-- name: AcharEntrevista :one
SELECT * FROM entrevistas WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListarEntrevistasCandidato :many
SELECT * FROM entrevistas WHERE tenant_id = @tenant_id AND candidato_id = @candidato_id
ORDER BY inicio DESC, id DESC;

-- Nova transcrição zera a avaliação: ela valia para o texto anterior.
-- name: GravarTranscricao :one
UPDATE entrevistas
SET transcricao = @transcricao, avaliacao = NULL, nota_geral = NULL, situacao_avaliacao = 'pendente'
WHERE tenant_id = @tenant_id AND id = @id
RETURNING *;

-- Pedido de avaliação: só com transcrição gravada; o job grava o resultado com GravarAvaliacao.
-- name: MarcarAvaliacaoPendente :one
UPDATE entrevistas SET avaliacao = NULL, nota_geral = NULL, situacao_avaliacao = 'pendente'
WHERE tenant_id = @tenant_id AND id = @id AND transcricao IS NOT NULL
RETURNING *;

-- Resultado da IA (pronta com avaliação e nota; falhou com os dois nulos); depois de pronta não regrava (job roda duas vezes).
-- name: GravarAvaliacao :one
UPDATE entrevistas
SET avaliacao = sqlc.narg(avaliacao), nota_geral = sqlc.narg(nota_geral), situacao_avaliacao = @situacao
WHERE tenant_id = @tenant_id AND id = @id AND situacao_avaliacao IN ('pendente', 'falhou')
RETURNING *;

-- Nota da última avaliação pronta de cada candidato da página da lista (uma query, sem for).
-- name: NotasCandidatos :many
SELECT DISTINCT ON (candidato_id) candidato_id, nota_geral::numeric AS nota_geral FROM entrevistas
WHERE tenant_id = @tenant_id AND candidato_id = ANY(@candidato_ids::uuid[]) AND situacao_avaliacao = 'pronta'
ORDER BY candidato_id, inicio DESC, id DESC;

-- Convite repetido não cria outro: sem linha, o caso de uso lê o existente com AcharConvite.
-- name: CriarConvite :one
INSERT INTO convites_entrevista (tenant_id, entrevista_id, template)
VALUES (@tenant_id, @entrevista_id, @template)
ON CONFLICT (tenant_id, entrevista_id) DO NOTHING
RETURNING *;

-- name: AcharConvite :one
SELECT * FROM convites_entrevista WHERE tenant_id = @tenant_id AND entrevista_id = @entrevista_id;

-- name: MarcarConviteEnviado :one
UPDATE convites_entrevista SET situacao = 'enviado', mensagem_id_meta = @mensagem_id_meta, enviado_em = now(), motivo = NULL
WHERE tenant_id = @tenant_id AND entrevista_id = @entrevista_id AND situacao = 'na_fila'
RETURNING *;

-- name: MarcarConviteFalhou :one
UPDATE convites_entrevista SET situacao = 'falhou', motivo = @motivo
WHERE tenant_id = @tenant_id AND entrevista_id = @entrevista_id AND situacao = 'na_fila'
RETURNING *;

-- Convites das entrevistas do candidato, para o detalhe sem uma query por entrevista.
-- name: ListarConvitesCandidato :many
SELECT ce.* FROM convites_entrevista ce
JOIN entrevistas e ON e.tenant_id = ce.tenant_id AND e.id = ce.entrevista_id
WHERE ce.tenant_id = @tenant_id AND e.candidato_id = @candidato_id;

-- Convite que falhou volta à fila com o template do novo pedido; enviado ou na_fila não muda (cenário 16).
-- name: ReabrirConvite :one
UPDATE convites_entrevista SET situacao = 'na_fila', motivo = NULL, template = @template
WHERE tenant_id = @tenant_id AND entrevista_id = @entrevista_id AND situacao = 'falhou'
RETURNING *;

-- Spec 107, item 2: os nomes de candidato que dividem alguma palavra com o tema da pesquisa.
-- name: NomesDeCandidatosComPalavra :many
SELECT DISTINCT nome FROM candidatos
WHERE tenant_id = @tenant_id AND regexp_split_to_array(nome_normalizado(nome), '[^[:alnum:]]+') && @palavras::text[];
