-- Queries do módulo minutas (spec 019). Toda query filtra tenant_id.

-- name: CriarArquivo :one
-- Mesmo sha256 no mesmo contato e tipo devolve o arquivo que já existe; o que ficou ilegível volta a extraindo
-- (reenviar é tentar ler de novo, e a transcrição recomeça do zero). origem, titulo e url só no documento do processo
-- e só na linha nova: a repetida fica como nasceu.
INSERT INTO arquivos_minuta (tenant_id, contato_id, tipo, nome_arquivo, mime, tamanho, sha256, criado_por, origem, titulo,
    url)
VALUES (@tenant_id, sqlc.narg(contato_id), @tipo, @nome_arquivo, @mime, @tamanho, @sha256, @criado_por,
    sqlc.narg(origem), sqlc.narg(titulo), sqlc.narg(url))
ON CONFLICT (tenant_id, contato_id, tipo, sha256) WHERE tipo NOT IN ('estilo', 'revisao') DO UPDATE SET
    estado = CASE WHEN arquivos_minuta.estado = 'ilegivel' THEN 'extraindo' ELSE arquivos_minuta.estado END,
    motivo = CASE WHEN arquivos_minuta.estado = 'ilegivel' THEN '' ELSE arquivos_minuta.motivo END,
    texto = CASE WHEN arquivos_minuta.estado = 'ilegivel' THEN '' ELSE arquivos_minuta.texto END,
    partes_transcritas = CASE WHEN arquivos_minuta.estado = 'ilegivel' THEN 0 ELSE arquivos_minuta.partes_transcritas END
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
-- Só sai de extraindo uma vez: o job repetido não sobrescreve. Serve à extração do PDF e à transcrição do áudio e do
-- vídeo (pronto com o texto e paginas = 0; ilegivel com o motivo).
UPDATE arquivos_minuta SET estado = @estado, texto = @texto, paginas = @paginas, motivo = @motivo
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'extraindo'
RETURNING *;

-- name: GravarDuracao :one
-- A duração que o ffprobe leu, antes de transcrever; só no áudio ou vídeo ainda em extraindo (o job repetido regrava a
-- mesma). Sem linha: não achou ou já terminou.
UPDATE arquivos_minuta SET duracao_seg = @duracao_seg
WHERE tenant_id = @tenant_id AND id = @id AND origem IN ('audio', 'video') AND estado = 'extraindo'
RETURNING *;

-- name: GravarParteTranscrita :one
-- Depois de cada parte de 10 min: o texto parcial acumulado e quantas partes já foram feitas, para o job repetido
-- retomar dali (lê com AcharArquivo). Só no áudio ou vídeo em extraindo; sem linha: não achou ou já terminou.
UPDATE arquivos_minuta SET texto = @texto, partes_transcritas = @partes_transcritas
WHERE tenant_id = @tenant_id AND id = @id AND origem IN ('audio', 'video') AND estado = 'extraindo'
RETURNING *;

-- name: ListarDocumentosContato :many
SELECT id, nome_arquivo, mime, tamanho, paginas, estado, motivo, sigiloso, criado_por, criado_em, origem, titulo, url,
    duracao_seg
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
SELECT m.id, m.nome, m.arquivo_id, m.orientacao, m.criado_em, a.estado, a.nome_arquivo, a.motivo, a.mime, a.tamanho, a.paginas
FROM modelos_peca m
JOIN arquivos_minuta a ON a.tenant_id = m.tenant_id AND a.id = m.arquivo_id
WHERE m.tenant_id = @tenant_id AND m.ativo
ORDER BY m.criado_em DESC, m.id DESC;

-- name: AcharModelo :one
SELECT m.id, m.nome, m.arquivo_id, m.ativo, m.orientacao, a.estado, a.texto, a.mime
FROM modelos_peca m
JOIN arquivos_minuta a ON a.tenant_id = m.tenant_id AND a.id = m.arquivo_id
WHERE m.tenant_id = @tenant_id AND m.id = @id;

-- name: DesativarModelo :execrows
UPDATE modelos_peca SET ativo = false WHERE tenant_id = @tenant_id AND id = @id AND ativo;

-- name: CriarMinuta :one
-- Mesma chave de idempotência devolve a minuta que já existe; criada indica se nasceu agora.
-- Os documentos escolhidos ficam travados (FOR SHARE) até o commit, para ApagarDocumentosOrfaos esperar por esta
-- minuta. Sem linha: algum documento não existe mais (apagado com outra minuta) e nada é criado.
-- sigilosa: pedida pelo advogado ou, sozinha, quando algum documento escolhido é sigiloso.
-- Chat nasce pronta, sem versão (a conversa não tem documento); os outros modos nascem gerando.
-- Perfil apagado entre a conferência e o INSERT: 23503 em minutas_perfil_fk.
-- artigos: a lista {norma, numero} que o back já conferiu no acervo, ou nulo sem legislação escolhida.
WITH docs AS (
    SELECT a.sigiloso FROM arquivos_minuta a
    WHERE a.tenant_id = @tenant_id AND a.id = ANY(@documento_ids::uuid[])
    FOR SHARE
), resumo AS (SELECT count(*) AS achados, coalesce(bool_or(sigiloso), false) AS algum_sigiloso FROM docs)
INSERT INTO minutas (tenant_id, contato_id, modelo_id, titulo, instrucao, documento_ids, chave_idempotencia, criada_por,
    lote_id, sigilosa, esforco, tamanho, planejamento, modo, origem_id, perfil_id, aderencia, artigos, pesquisa_web, estado)
SELECT @tenant_id, @contato_id, sqlc.narg(modelo_id), @titulo, @instrucao, @documento_ids::uuid[], @chave_idempotencia,
    sqlc.narg(criada_por), sqlc.narg(lote_id), @sigilosa::boolean OR resumo.algum_sigiloso, @esforco, @tamanho, @planejamento,
    @modo, sqlc.narg(origem_id), sqlc.narg(perfil_id), @aderencia, sqlc.narg(artigos),
    @pesquisa_web, CASE WHEN @modo = 'chat' THEN 'pronta' ELSE 'gerando' END
FROM resumo
WHERE resumo.achados = (SELECT count(DISTINCT d) FROM unnest(@documento_ids::uuid[]) AS d)
ON CONFLICT (tenant_id, chave_idempotencia) DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING *, (xmax = 0)::boolean AS criada;

-- name: AcharMinuta :one
SELECT * FROM minutas WHERE tenant_id = @tenant_id AND id = @id;

-- name: AcharMinutaPorChave :one
-- Repetir o pedido com a mesma chave devolve a minuta, mesmo que o perfil tenha sido apagado depois.
SELECT * FROM minutas WHERE tenant_id = @tenant_id AND chave_idempotencia = @chave_idempotencia;

-- name: ListarMinutasContato :many
-- Sigilosa só aparece para quem criou ou para o admin (as duas listas).
-- Cursor (criada_em, id) da última linha da página anterior; nulos na primeira página.
SELECT * FROM minutas
WHERE tenant_id = @tenant_id AND contato_id = @contato_id
  AND (NOT sigilosa OR @admin::boolean OR criada_por = sqlc.narg(usuario_id)::uuid)
  AND (sqlc.narg(cursor_em)::timestamptz IS NULL OR (criada_em, id) < (sqlc.narg(cursor_em), sqlc.narg(cursor_id)::uuid))
ORDER BY criada_em DESC, id DESC
LIMIT @limite;

-- name: ListarMinutas :many
SELECT * FROM minutas
WHERE tenant_id = @tenant_id
  AND (NOT sigilosa OR @admin::boolean OR criada_por = sqlc.narg(usuario_id)::uuid)
  AND (sqlc.narg(cursor_em)::timestamptz IS NULL OR (criada_em, id) < (sqlc.narg(cursor_em), sqlc.narg(cursor_id)::uuid))
ORDER BY criada_em DESC, id DESC
LIMIT @limite;

-- name: ConcluirMinuta :one
-- gerando -> pronta; abre a versão 1, gravada na mesma transação com InserirVersao. Sem linha: não estava gerando.
UPDATE minutas SET estado = 'pronta', etapa = NULL, versao_atual = 1, tokens_entrada = @tokens_entrada, tokens_saida = @tokens_saida,
    custo_centavos = @custo_centavos, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'gerando'
RETURNING versao_atual;

-- name: GravarAlteracoesMolde :execrows
-- Molde: a lista das trocas aplicadas no .docx do modelo, na mesma transação e antes de ConcluirMinuta. Sem linha: não é
-- molde ou não estava gerando (o job rodou de novo ou a minuta foi descartada).
UPDATE minutas SET molde_alteracoes = @molde_alteracoes, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'gerando' AND aderencia = 'molde';

-- name: GravarPesquisaWeb :execrows
-- Pesquisa web: as fontes citadas pela redação (lista {url, titulo, trecho}, sem url repetida) e se a busca ficou
-- indisponível, na mesma transação e antes de ConcluirMinuta. Sem linha: não pediu pesquisa web ou não estava gerando
-- (o job rodou de novo ou a minuta foi descartada).
UPDATE minutas SET fontes = sqlc.narg(fontes), pesquisa_web_indisponivel = @pesquisa_web_indisponivel, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'gerando' AND pesquisa_web;

-- name: GravarRoteiro :one
-- Planejada, depois de fatos e estrutura: gerando -> aguardando_roteiro com o roteiro na versão 1 e o uso das etapas até
-- aqui. Só antes da aprovação; sem linha: não estava gerando (o job rodou de novo ou a minuta foi descartada).
UPDATE minutas SET estado = 'aguardando_roteiro', etapa = NULL, roteiro = @roteiro, roteiro_versao = 1,
    tokens_entrada = @tokens_entrada, tokens_saida = @tokens_saida, custo_centavos = @custo_centavos, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'gerando' AND planejamento = 'planejada'
  AND roteiro_aprovado_em IS NULL
RETURNING roteiro_versao;

-- name: EditarRoteiro :one
-- Salvar o roteiro: só em aguardando_roteiro e só se ninguém salvou depois da versão vista; sobe a versão.
-- Sem linha: não achou, não está esperando o roteiro ou a versão mudou (409).
UPDATE minutas SET roteiro = @roteiro, roteiro_versao = roteiro_versao + 1, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'aguardando_roteiro' AND roteiro_versao = @roteiro_versao
RETURNING *;

-- name: AprovarRoteiro :one
-- aguardando_roteiro -> gerando com a versão vista; aprovada_agora = true só na primeira vez (o back enfileira a redação
-- na mesma transação). Repetir depois de aprovado com a mesma versão devolve a minuta com aprovada_agora = false.
-- Sem linha: não achou, versão diferente ou estado que não aceita aprovar (o back distingue com AcharMinuta).
WITH aprovada AS (
    UPDATE minutas u SET estado = 'gerando', roteiro_aprovado_em = now(), atualizada_em = now()
    WHERE u.tenant_id = @tenant_id AND u.id = @id AND u.estado = 'aguardando_roteiro' AND u.roteiro_versao = @roteiro_versao
    RETURNING u.*
)
SELECT aprovada.*, true AS aprovada_agora FROM aprovada
UNION ALL
SELECT m.*, false AS aprovada_agora FROM minutas m
WHERE m.tenant_id = @tenant_id AND m.id = @id AND m.roteiro_aprovado_em IS NOT NULL AND m.roteiro_versao = @roteiro_versao
  AND NOT EXISTS (SELECT 1 FROM aprovada);

-- name: FalharMinuta :execrows
UPDATE minutas SET estado = 'falhou', etapa = NULL, motivo_falha = @motivo_falha, tokens_entrada = @tokens_entrada,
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

-- name: MarcarEtapa :execrows
-- Gravada antes de cada chamada da geração; sem linha: a minuta não está mais gerando.
UPDATE minutas SET etapa = @etapa, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'gerando';

-- name: GravarInsumosMinuta :execrows
UPDATE minutas SET estilo = @estilo, habilidade_ids = @habilidade_ids::uuid[],
    usou_orientacao_modelo = @usou_orientacao_modelo, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'gerando';

-- name: SomarUsoMinuta :execrows
-- A sugestão da IA soma tokens e custo na minuta; incremento atômico, sem ler antes.
UPDATE minutas SET tokens_entrada = tokens_entrada + @tokens_entrada, tokens_saida = tokens_saida + @tokens_saida,
    custo_centavos = custo_centavos + @custo_centavos, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id;

-- name: CriarPecaEstilo :one
-- Peça de estilo do advogado: o mesmo arquivo do mesmo advogado é a mesma peça; o ilegível volta a extraindo.
INSERT INTO arquivos_minuta (tenant_id, tipo, nome_arquivo, mime, tamanho, sha256, criado_por)
VALUES (@tenant_id, 'estilo', @nome_arquivo, @mime, @tamanho, @sha256, @criado_por)
ON CONFLICT (tenant_id, criado_por, sha256) WHERE tipo = 'estilo' DO UPDATE SET
    estado = CASE WHEN arquivos_minuta.estado = 'ilegivel' THEN 'extraindo' ELSE arquivos_minuta.estado END,
    motivo = CASE WHEN arquivos_minuta.estado = 'ilegivel' THEN '' ELSE arquivos_minuta.motivo END
RETURNING *;

-- name: ListarEstilo :many
SELECT * FROM arquivos_minuta
WHERE tenant_id = @tenant_id AND tipo = 'estilo' AND criado_por = @criado_por
ORDER BY criado_em DESC, id DESC;

-- name: ContarEstiloProntas :one
SELECT count(*) FROM arquivos_minuta
WHERE tenant_id = @tenant_id AND tipo = 'estilo' AND criado_por = @criado_por AND estado = 'pronto';

-- name: ListarTextosEstilo :many
SELECT texto FROM arquivos_minuta
WHERE tenant_id = @tenant_id AND tipo = 'estilo' AND criado_por = @criado_por AND estado = 'pronto'
ORDER BY criado_em DESC, id DESC
LIMIT 5;

-- name: ApagarEstilo :one
-- Apaga a linha e devolve o sha256 para o back apagar o arquivo do disco. Sem linha: já tirada (204 do mesmo jeito).
DELETE FROM arquivos_minuta
WHERE tenant_id = @tenant_id AND id = @id AND tipo = 'estilo' AND criado_por = @criado_por
RETURNING id, sha256;

-- name: ListarHabilidades :many
SELECT * FROM habilidades_minuta WHERE tenant_id = @tenant_id ORDER BY criado_em DESC, id DESC;

-- name: ListarHabilidadesAtivas :many
SELECT id, nome, texto FROM habilidades_minuta WHERE tenant_id = @tenant_id AND ativa ORDER BY criado_em, id;

-- name: AcharHabilidadesPorIds :many
SELECT id, nome FROM habilidades_minuta WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]) ORDER BY criado_em, id;

-- name: CriarHabilidade :one
INSERT INTO habilidades_minuta (tenant_id, nome, texto) VALUES (@tenant_id, @nome, @texto)
RETURNING *;

-- name: EditarHabilidade :one
UPDATE habilidades_minuta SET nome = @nome, texto = @texto, ativa = @ativa
WHERE tenant_id = @tenant_id AND id = @id
RETURNING *;

-- name: DesativarHabilidade :execrows
UPDATE habilidades_minuta SET ativa = false WHERE tenant_id = @tenant_id AND id = @id;

-- name: OrientarModelo :one
UPDATE modelos_peca m SET orientacao = @orientacao
FROM arquivos_minuta a
WHERE m.tenant_id = @tenant_id AND m.id = @id AND m.ativo AND a.tenant_id = m.tenant_id AND a.id = m.arquivo_id
RETURNING m.id, m.nome, m.arquivo_id, m.orientacao, m.criado_em, a.estado, a.nome_arquivo, a.motivo, a.mime, a.tamanho,
    a.paginas;

-- name: CriarLote :one
-- Mesma chave devolve o lote que já existe; criado indica se nasceu agora. contato_ids[1] é o molde.
INSERT INTO lotes_minuta (tenant_id, modelo_id, titulo, instrucao, contato_ids, chave_idempotencia, criado_por)
VALUES (@tenant_id, sqlc.narg(modelo_id), @titulo, @instrucao, @contato_ids::uuid[], @chave_idempotencia, @criado_por)
ON CONFLICT (tenant_id, chave_idempotencia) DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING *, (xmax = 0)::boolean AS criado;

-- name: LigarMolde :execrows
-- Na transação de CriarLote e da CriarMinuta do molde (com lote_id); só grava uma vez.
UPDATE lotes_minuta SET molde_minuta_id = @molde_minuta_id
WHERE tenant_id = @tenant_id AND id = @lote_id AND molde_minuta_id IS NULL;

-- name: AcharLote :one
SELECT * FROM lotes_minuta WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListarMinutasLote :many
-- O molde primeiro, depois na ordem de criação.
SELECT m.* FROM minutas m
JOIN lotes_minuta l ON l.tenant_id = m.tenant_id AND l.id = m.lote_id
WHERE m.tenant_id = @tenant_id AND m.lote_id = @lote_id
ORDER BY (m.id = l.molde_minuta_id) DESC, m.criada_em, m.id;

-- name: MarcarLoteGerando :execrows
-- Aprovar o molde: só de aguardando_molde e com o molde pronta. Sem linha: 409 (ou já aprovado).
UPDATE lotes_minuta l SET estado = 'gerando'
FROM minutas m
WHERE l.tenant_id = @tenant_id AND l.id = @id AND l.estado = 'aguardando_molde'
  AND m.tenant_id = l.tenant_id AND m.id = l.molde_minuta_id AND m.estado = 'pronta';

-- name: TravarLote :one
-- Primeiro passo da transação que conclui ou falha uma minuta do lote: serializa as minutas do mesmo lote, para a
-- última a terminar sempre ver as outras e fechar o lote com ConcluirLote.
SELECT id FROM lotes_minuta WHERE tenant_id = @tenant_id AND id = @id FOR UPDATE;

-- name: ConcluirLote :execrows
-- Só fecha quando nenhuma minuta do lote está gerando; sem linha: ainda falta alguma (ou já fechado).
UPDATE lotes_minuta l SET estado = 'concluido'
WHERE l.tenant_id = @tenant_id AND l.id = @id AND l.estado = 'gerando'
  AND NOT EXISTS (SELECT 1 FROM minutas m WHERE m.tenant_id = l.tenant_id AND m.lote_id = l.id AND m.estado = 'gerando');

-- name: ReabrirLote :execrows
-- Tentar de novo uma minuta de lote já concluído volta o lote a gerando, na transação do RetomarMinuta.
UPDATE lotes_minuta SET estado = 'gerando'
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'concluido';

-- name: CriarMinutasLote :many
-- Os demais contatos do lote, com o título, a instrução e o modelo do lote, em um só INSERT. Repetir não duplica
-- (uq_minutas_lote_contato); devolve só as que nasceram agora, para o back enfileirar a geração delas.
INSERT INTO minutas (tenant_id, contato_id, modelo_id, titulo, instrucao, chave_idempotencia, criada_por, lote_id)
SELECT l.tenant_id, c.contato_id, l.modelo_id, l.titulo, l.instrucao, uuidv7(), l.criado_por, l.id
FROM lotes_minuta l, unnest(l.contato_ids[2:]) AS c (contato_id)
WHERE l.tenant_id = @tenant_id AND l.id = @lote_id AND l.estado = 'gerando'
ON CONFLICT (tenant_id, lote_id, contato_id) WHERE lote_id IS NOT NULL DO NOTHING
RETURNING id;

-- name: AcharMoldeDoLote :one
-- Conteúdo da versão atual do molde, a estrutura das demais; só depois de aprovado.
SELECT v.conteudo, m.contato_id FROM lotes_minuta l
JOIN minutas m ON m.tenant_id = l.tenant_id AND m.id = l.molde_minuta_id
JOIN versoes_minuta v ON v.tenant_id = m.tenant_id AND v.minuta_id = m.id AND v.numero = m.versao_atual
WHERE l.tenant_id = @tenant_id AND l.id = @lote_id AND l.estado <> 'aguardando_molde';

-- name: MarcarSigiloDocumento :one
-- Só o PDF do processo tem sigilo. Sem linha: não achou (404).
UPDATE arquivos_minuta SET sigiloso = @sigiloso
WHERE tenant_id = @tenant_id AND id = @id AND tipo = 'processo'
RETURNING *;


-- name: ApagarMinuta :one
-- Apaga a minuta (as versões vão em cascata) e devolve os documentos dela para ApagarDocumentosOrfaos, na mesma
-- transação. Molde de lote não se apaga (molde = true) nem a minuta gerando (estado = 'gerando'): nada some (409).
-- Sem linha: não achou (404).
WITH alvo AS (
    SELECT m.id, m.documento_ids, m.estado,
        EXISTS (SELECT 1 FROM lotes_minuta l WHERE l.tenant_id = m.tenant_id AND l.molde_minuta_id = m.id) AS molde
    FROM minutas m WHERE m.tenant_id = @tenant_id AND m.id = @id
    FOR UPDATE
), apagada AS (
    DELETE FROM minutas m USING alvo WHERE m.tenant_id = @tenant_id AND m.id = alvo.id AND NOT alvo.molde AND alvo.estado <> 'gerando'
)
SELECT alvo.documento_ids::uuid[] AS documento_ids, alvo.molde::boolean AS molde, alvo.estado FROM alvo;

-- name: TravarDocumentos :exec
-- Na transação do apagar, depois de ApagarMinuta e antes de ApagarDocumentosOrfaos: espera as CriarMinuta em curso que
-- usam estes documentos (FOR SHARE) terminarem. Precisa ser um comando separado: em Read Committed o NOT EXISTS de
-- ApagarDocumentosOrfaos só enxerga o que foi confirmado antes de o comando começar.
SELECT id FROM arquivos_minuta WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]) ORDER BY id FOR UPDATE;

-- name: ApagarDocumentosOrfaos :many
-- Dos documentos dados, apaga os que nenhuma minuta usa e devolve o sha256 para o back apagar do disco depois do commit.
-- Chamar depois de TravarDocumentos, na mesma transação.
DELETE FROM arquivos_minuta a
WHERE a.tenant_id = @tenant_id AND a.id = ANY(@ids::uuid[]) AND a.tipo = 'processo'
  AND NOT EXISTS (SELECT 1 FROM minutas m WHERE m.tenant_id = a.tenant_id AND a.id = ANY(m.documento_ids))
RETURNING a.id, a.sha256;

-- name: CriarPecaRevisao :one
-- Peça enviada para revisão: o mesmo arquivo do mesmo advogado é a mesma peça; o ilegível volta a extraindo.
INSERT INTO arquivos_minuta (tenant_id, tipo, nome_arquivo, mime, tamanho, sha256, criado_por)
VALUES (@tenant_id, 'revisao', @nome_arquivo, @mime, @tamanho, @sha256, @criado_por)
ON CONFLICT (tenant_id, criado_por, sha256) WHERE tipo = 'revisao' DO UPDATE SET
    estado = CASE WHEN arquivos_minuta.estado = 'ilegivel' THEN 'extraindo' ELSE arquivos_minuta.estado END,
    motivo = CASE WHEN arquivos_minuta.estado = 'ilegivel' THEN '' ELSE arquivos_minuta.motivo END
RETURNING *;

-- name: CriarRevisao :one
-- Mesma chave devolve a revisão que já existe; criada indica se nasceu agora (só então o back enfileira o job).
INSERT INTO revisoes_peca (tenant_id, arquivo_id, chave_idempotencia, criado_por)
VALUES (@tenant_id, @arquivo_id, @chave_idempotencia, @criado_por)
ON CONFLICT (tenant_id, chave_idempotencia) DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING *, (xmax = 0)::boolean AS criada;

-- name: ListarRevisoes :many
-- As revisões de quem pede, com o arquivo, as mais novas primeiro.
SELECT sqlc.embed(r), sqlc.embed(a) FROM revisoes_peca r
JOIN arquivos_minuta a ON a.tenant_id = r.tenant_id AND a.id = r.arquivo_id
WHERE r.tenant_id = @tenant_id AND r.criado_por = @criado_por
ORDER BY r.criado_em DESC, r.id DESC
LIMIT @limite;

-- name: AcharRevisao :one
-- Só quem enviou vê; o job passa o criado_por da própria revisão.
SELECT sqlc.embed(r), sqlc.embed(a) FROM revisoes_peca r
JOIN arquivos_minuta a ON a.tenant_id = r.tenant_id AND a.id = r.arquivo_id
WHERE r.tenant_id = @tenant_id AND r.id = @id AND r.criado_por = @criado_por;

-- name: ConcluirRevisao :execrows
-- revisando -> pronta, uma vez só: o job repetido não sobrescreve.
UPDATE revisoes_peca SET estado = 'pronta', apontamentos = @apontamentos, tokens_entrada = @tokens_entrada,
    tokens_saida = @tokens_saida, custo_centavos = @custo_centavos
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'revisando';

-- name: FalharRevisao :execrows
UPDATE revisoes_peca SET estado = 'falhou', motivo = @motivo, tokens_entrada = @tokens_entrada,
    tokens_saida = @tokens_saida, custo_centavos = @custo_centavos
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'revisando';

-- name: RetomarRevisao :one
-- Tentar de novo: só de falhou, só de quem enviou. Sem linha: não achou ou não estava em falhou.
UPDATE revisoes_peca SET estado = 'revisando', motivo = ''
WHERE tenant_id = @tenant_id AND id = @id AND criado_por = @criado_por AND estado = 'falhou'
RETURNING *;

-- name: CriarConversa :one
-- Uma conversa por minuta: repetir devolve a que já existe.
INSERT INTO conversas_minuta (tenant_id, minuta_id) VALUES (@tenant_id, @minuta_id)
ON CONFLICT (tenant_id, minuta_id) DO UPDATE SET minuta_id = EXCLUDED.minuta_id
RETURNING *;

-- name: AcharConversaDaMinuta :one
SELECT * FROM conversas_minuta WHERE tenant_id = @tenant_id AND minuta_id = @minuta_id;

-- name: InserirMensagemUsuario :one
-- Sem linha: a mesma chave já gravou esta mensagem (repetição, nada novo).
INSERT INTO mensagens_conversa_minuta (tenant_id, conversa_id, papel, texto, estado, chave_idempotencia, criada_por)
VALUES (@tenant_id, @conversa_id, 'usuario', @texto, 'enviada', @chave_idempotencia, sqlc.narg(criada_por))
ON CONFLICT (tenant_id, conversa_id, chave_idempotencia) DO NOTHING
RETURNING *;

-- name: InserirResposta :one
-- A resposta nasce respondendo; já havendo uma, o índice parcial único barra com 23505 (também na corrida).
INSERT INTO mensagens_conversa_minuta (tenant_id, conversa_id, papel, estado)
VALUES (@tenant_id, @conversa_id, 'assistente', 'respondendo')
RETURNING *;

-- name: ListarMensagensConversa :many
-- Em ordem: a mensagem e a resposta gravadas na mesma transação têm o mesmo criada_em e desempatam pelo id (uuidv7).
SELECT * FROM mensagens_conversa_minuta
WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id
ORDER BY criada_em, id;

-- name: ContarMensagensConversa :one
SELECT count(*) FROM mensagens_conversa_minuta WHERE tenant_id = @tenant_id AND conversa_id = @conversa_id;

-- name: AcharMensagem :one
SELECT * FROM mensagens_conversa_minuta WHERE tenant_id = @tenant_id AND id = @id;

-- name: ResponderMensagem :execrows
-- respondendo -> respondida, uma vez só: o job repetido não sobrescreve.
UPDATE mensagens_conversa_minuta SET estado = 'respondida', texto = @texto, tokens_entrada = @tokens_entrada,
    tokens_saida = @tokens_saida, custo_centavos = @custo_centavos, modelo = @modelo, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'respondendo';

-- name: FalharMensagem :execrows
-- respondendo -> falhou com o motivo e o uso que houve; libera a conversa para a próxima mensagem.
UPDATE mensagens_conversa_minuta SET estado = 'falhou', motivo_falha = @motivo_falha, tokens_entrada = @tokens_entrada,
    tokens_saida = @tokens_saida, custo_centavos = @custo_centavos, modelo = @modelo, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'respondendo';

-- name: CriarPerfilEscrita :one
-- Mesma chave do mesmo dono devolve o perfil que já existe; criado indica se nasceu agora.
-- Nome repetido do mesmo dono: 23505 em perfis_escrita_nome_unico.
INSERT INTO perfis_escrita (tenant_id, dono_id, nome, campos, chave_idempotencia)
VALUES (@tenant_id, @dono_id, @nome, @campos, @chave_idempotencia)
ON CONFLICT (tenant_id, dono_id, chave_idempotencia) DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING *, (xmax = 0)::boolean AS criado;

-- name: AcharPerfilEscrita :one
-- Só o dono vê o perfil (nem o admin vê o dos outros).
SELECT * FROM perfis_escrita WHERE tenant_id = @tenant_id AND id = @id AND dono_id = @dono_id;

-- name: ListarPerfisEscrita :many
SELECT * FROM perfis_escrita
WHERE tenant_id = @tenant_id AND dono_id = @dono_id
ORDER BY nome, id
LIMIT 100;

-- name: EditarPerfilEscrita :one
-- Sem linha: não achou ou é de outra pessoa (404). Nome repetido do mesmo dono: 23505 em perfis_escrita_nome_unico.
UPDATE perfis_escrita SET nome = @nome, campos = @campos, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND dono_id = @dono_id
RETURNING *;

-- name: ApagarPerfilEscrita :execrows
-- As peças saem em cascata e as minutas que o usaram ficam com perfil_id nulo.
DELETE FROM perfis_escrita WHERE tenant_id = @tenant_id AND id = @id AND dono_id = @dono_id;

-- name: ApagarPecasPerfil :exec
-- Trocar as peças: na mesma transação, antes de InserirPecasPerfil.
DELETE FROM perfis_escrita_pecas WHERE tenant_id = @tenant_id AND perfil_id = @perfil_id;

-- name: InserirPecasPerfil :execrows
-- As peças na ordem dada (posição 1 em diante), só as de estilo do dono: menos linhas que ids = alguma não serve (422).
INSERT INTO perfis_escrita_pecas (tenant_id, perfil_id, arquivo_id, posicao)
SELECT @tenant_id, @perfil_id, a.id, o.posicao
FROM unnest(@arquivo_ids::uuid[]) WITH ORDINALITY AS o (id, posicao)
JOIN arquivos_minuta a ON a.tenant_id = @tenant_id AND a.id = o.id AND a.tipo = 'estilo' AND a.criado_por = @dono_id;

-- name: ListarPecasDePerfis :many
-- As peças dos perfis dados (já conferidos do dono), em ordem.
SELECT perfil_id, arquivo_id FROM perfis_escrita_pecas
WHERE tenant_id = @tenant_id AND perfil_id = ANY(@perfil_ids::uuid[])
ORDER BY perfil_id, posicao;

-- name: ListarTextosPecasPerfil :many
-- Os textos das peças prontas do perfil, para a geração; as que ainda extraem ou ficaram ilegíveis ficam de fora.
SELECT a.texto FROM perfis_escrita_pecas pp
JOIN perfis_escrita p ON p.tenant_id = pp.tenant_id AND p.id = pp.perfil_id
JOIN arquivos_minuta a ON a.tenant_id = pp.tenant_id AND a.id = pp.arquivo_id
WHERE pp.tenant_id = @tenant_id AND pp.perfil_id = @perfil_id
  AND a.tipo = 'estilo' AND a.criado_por = p.dono_id AND a.estado = 'pronto'
ORDER BY pp.posicao;

-- name: ListarPecasEstiloPorIds :many
-- As peças de estilo do advogado entre os ids dados, com o estado (o assistente só usa as prontas).
SELECT id, estado, texto FROM arquivos_minuta
WHERE tenant_id = @tenant_id AND tipo = 'estilo' AND criado_por = @criado_por AND id = ANY(@ids::uuid[])
ORDER BY criado_em, id;

-- name: NomesPerfis :many
-- O nome dos perfis das minutas mostradas (perfilNome); quem vê a minuta vê o nome do perfil que ela usou.
SELECT id, nome FROM perfis_escrita WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]);
