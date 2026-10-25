-- Queries do módulo minutas (spec 019). Toda query filtra tenant_id.

-- name: CriarArquivo :one
-- Mesmo sha256 no mesmo contato e tipo devolve o arquivo que já existe; o que ficou ilegível volta a extraindo
-- (reenviar é tentar ler de novo).
INSERT INTO arquivos_minuta (tenant_id, contato_id, tipo, nome_arquivo, mime, tamanho, sha256, criado_por)
VALUES (@tenant_id, sqlc.narg(contato_id), @tipo, @nome_arquivo, @mime, @tamanho, @sha256, @criado_por)
ON CONFLICT (tenant_id, contato_id, tipo, sha256) DO UPDATE SET
    estado = CASE WHEN arquivos_minuta.estado = 'ilegivel' THEN 'extraindo' ELSE arquivos_minuta.estado END,
    motivo = CASE WHEN arquivos_minuta.estado = 'ilegivel' THEN '' ELSE arquivos_minuta.motivo END
RETURNING *;

-- name: TrocarTimbrado :one
-- O timbrado é um por tenant: o novo ocupa a linha do antigo, que volta a extrair.
INSERT INTO arquivos_minuta (tenant_id, tipo, nome_arquivo, mime, tamanho, sha256, criado_por)
VALUES (@tenant_id, 'timbrado', @nome_arquivo, @mime, @tamanho, @sha256, @criado_por)
ON CONFLICT (tenant_id) WHERE tipo = 'timbrado' DO UPDATE SET
    nome_arquivo = EXCLUDED.nome_arquivo, mime = EXCLUDED.mime, tamanho = EXCLUDED.tamanho, sha256 = EXCLUDED.sha256,
    paginas = 0, texto = '', estado = 'extraindo', motivo = '', criado_por = EXCLUDED.criado_por, criado_em = now()
RETURNING *;

-- name: AcharTimbrado :one
SELECT * FROM arquivos_minuta WHERE tenant_id = @tenant_id AND tipo = 'timbrado';

-- name: AcharArquivo :one
SELECT * FROM arquivos_minuta WHERE tenant_id = @tenant_id AND id = @id;

-- name: MarcarExtracao :one
-- Só sai de extraindo uma vez: o job repetido não sobrescreve.
UPDATE arquivos_minuta SET estado = @estado, texto = @texto, paginas = @paginas, motivo = @motivo
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'extraindo'
RETURNING *;

-- name: ListarDocumentosContato :many
SELECT id, nome_arquivo, mime, tamanho, paginas, estado, motivo, criado_por, criado_em
FROM arquivos_minuta
WHERE tenant_id = @tenant_id AND contato_id = @contato_id AND tipo = 'processo'
ORDER BY criado_em DESC, id DESC;

-- name: ListarTextosDocumentos :many
-- Textos dos documentos escolhidos para a geração, só os prontos do contato.
SELECT id, nome_arquivo, texto FROM arquivos_minuta
WHERE tenant_id = @tenant_id AND contato_id = @contato_id AND id = ANY(@ids::uuid[]) AND estado = 'pronto'
ORDER BY criado_em, id;

-- name: CriarModelo :one
INSERT INTO modelos_peca (tenant_id, nome, arquivo_id) VALUES (@tenant_id, @nome, @arquivo_id)
RETURNING *;

-- name: ListarModelos :many
SELECT m.id, m.nome, m.arquivo_id, m.criado_em, a.estado, a.nome_arquivo, a.motivo, a.mime, a.tamanho, a.paginas
FROM modelos_peca m
JOIN arquivos_minuta a ON a.tenant_id = m.tenant_id AND a.id = m.arquivo_id
WHERE m.tenant_id = @tenant_id AND m.ativo
ORDER BY m.criado_em DESC, m.id DESC;

-- name: AcharModelo :one
SELECT m.id, m.nome, m.arquivo_id, m.ativo, a.estado, a.texto
FROM modelos_peca m
JOIN arquivos_minuta a ON a.tenant_id = m.tenant_id AND a.id = m.arquivo_id
WHERE m.tenant_id = @tenant_id AND m.id = @id;

-- name: DesativarModelo :execrows
UPDATE modelos_peca SET ativo = false WHERE tenant_id = @tenant_id AND id = @id AND ativo;

-- name: CriarMinuta :one
-- Mesma chave de idempotência devolve a minuta que já existe; criada indica se nasceu agora.
INSERT INTO minutas (tenant_id, contato_id, modelo_id, titulo, instrucao, documento_ids, chave_idempotencia, criada_por)
VALUES (@tenant_id, @contato_id, sqlc.narg(modelo_id), @titulo, @instrucao, @documento_ids::uuid[], @chave_idempotencia,
    sqlc.narg(criada_por))
ON CONFLICT (tenant_id, chave_idempotencia) DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING *, (xmax = 0)::boolean AS criada;

-- name: AcharMinuta :one
SELECT * FROM minutas WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListarMinutasContato :many
-- Cursor (criada_em, id) da última linha da página anterior; nulos na primeira página.
SELECT * FROM minutas
WHERE tenant_id = @tenant_id AND contato_id = @contato_id
  AND (sqlc.narg(cursor_em)::timestamptz IS NULL OR (criada_em, id) < (sqlc.narg(cursor_em), sqlc.narg(cursor_id)::uuid))
ORDER BY criada_em DESC, id DESC
LIMIT @limite;

-- name: ListarMinutas :many
SELECT * FROM minutas
WHERE tenant_id = @tenant_id
  AND (sqlc.narg(cursor_em)::timestamptz IS NULL OR (criada_em, id) < (sqlc.narg(cursor_em), sqlc.narg(cursor_id)::uuid))
ORDER BY criada_em DESC, id DESC
LIMIT @limite;

-- name: ConcluirMinuta :one
-- gerando -> pronta; abre a versão 1, gravada na mesma transação com InserirVersao. Sem linha: não estava gerando.
UPDATE minutas SET estado = 'pronta', versao_atual = 1, tokens_entrada = @tokens_entrada, tokens_saida = @tokens_saida,
    custo_centavos = @custo_centavos, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'gerando'
RETURNING versao_atual;

-- name: FalharMinuta :execrows
UPDATE minutas SET estado = 'falhou', motivo_falha = @motivo_falha, tokens_entrada = @tokens_entrada,
    tokens_saida = @tokens_saida, custo_centavos = @custo_centavos, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'gerando';

-- name: RetomarMinuta :one
-- Tentar de novo: só de falhou volta a gerando. Sem linha: não achou ou não estava em falhou.
UPDATE minutas SET estado = 'gerando', motivo_falha = '', atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'falhou'
RETURNING *;

-- name: DescartarMinuta :execrows
UPDATE minutas SET estado = 'descartada', atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado <> 'descartada';

-- name: AvancarVersao :one
-- Corrida do salvar: só avança se ninguém salvou depois de versaoBase. Sem linha: 409. Na mesma transação de InserirVersao.
UPDATE minutas SET versao_atual = versao_atual + 1, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'pronta' AND versao_atual = @versao_base
RETURNING versao_atual;

-- name: InserirVersao :one
INSERT INTO versoes_minuta (tenant_id, minuta_id, numero, conteudo, criada_por)
VALUES (@tenant_id, @minuta_id, @numero, @conteudo, sqlc.narg(criada_por))
RETURNING *;

-- name: ListarVersoes :many
SELECT id, numero, criada_por, criada_em FROM versoes_minuta
WHERE tenant_id = @tenant_id AND minuta_id = @minuta_id
ORDER BY numero DESC;

-- name: AcharVersao :one
SELECT * FROM versoes_minuta WHERE tenant_id = @tenant_id AND minuta_id = @minuta_id AND numero = @numero;
