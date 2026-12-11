-- Queries do módulo minutas (spec 019). Toda query filtra tenant_id.

-- name: CriarArquivo :one
-- Mesmo sha256 no mesmo contato e tipo devolve o arquivo que já existe; o que ficou ilegível volta a extraindo
-- (reenviar é tentar ler de novo, e a transcrição recomeça do zero). origem, titulo e url só no documento do processo
-- e só na linha nova: a repetida fica como nasceu.
INSERT INTO arquivos_minuta (tenant_id, contato_id, tipo, nome_arquivo, mime, tamanho, sha256, criado_por, origem, titulo,
    url)
VALUES (@tenant_id, sqlc.narg(contato_id), @tipo, @nome_arquivo, @mime, @tamanho, @sha256, @criado_por,
    sqlc.narg(origem), sqlc.narg(titulo), sqlc.narg(url))
ON CONFLICT (tenant_id, contato_id, tipo, sha256) WHERE tipo NOT IN ('estilo', 'revisao', 'biblioteca', 'planilha') DO UPDATE SET
    estado = CASE WHEN arquivos_minuta.estado = 'ilegivel' THEN 'extraindo' ELSE arquivos_minuta.estado END,
    motivo = CASE WHEN arquivos_minuta.estado = 'ilegivel' THEN '' ELSE arquivos_minuta.motivo END,
    texto = CASE WHEN arquivos_minuta.estado = 'ilegivel' THEN '' ELSE arquivos_minuta.texto END,
    partes_transcritas = CASE WHEN arquivos_minuta.estado = 'ilegivel' THEN 0 ELSE arquivos_minuta.partes_transcritas END
RETURNING *;

-- name: CriarArquivoBiblioteca :one
-- Igual ao CriarArquivo, mas a Biblioteca deduplica por quem enviou: o item só aceita o arquivo de quem o criou.
INSERT INTO arquivos_minuta (tenant_id, contato_id, tipo, nome_arquivo, mime, tamanho, sha256, criado_por, origem, titulo,
    url)
VALUES (@tenant_id, sqlc.narg(contato_id), @tipo, @nome_arquivo, @mime, @tamanho, @sha256, @criado_por,
    sqlc.narg(origem), sqlc.narg(titulo), sqlc.narg(url))
ON CONFLICT (tenant_id, criado_por, sha256) WHERE tipo = 'biblioteca' DO UPDATE SET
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
    duracao_seg, texto_escondido, trecho_escondido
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
-- biblioteca_item_ids: os itens documento e peca que o back já conferiu (ItensBibliotecaDoPedido); nulo = nenhum.
WITH docs AS (
    SELECT a.sigiloso FROM arquivos_minuta a
    WHERE a.tenant_id = @tenant_id AND a.id = ANY(@documento_ids::uuid[])
    FOR SHARE
), resumo AS (SELECT count(*) AS achados, coalesce(bool_or(sigiloso), false) AS algum_sigiloso FROM docs)
INSERT INTO minutas (tenant_id, contato_id, modelo_id, titulo, instrucao, documento_ids, chave_idempotencia, criada_por,
    lote_id, sigilosa, esforco, tamanho, planejamento, modo, origem_id, perfil_id, aderencia, artigos, pesquisa_web,
    biblioteca_item_ids, julgados, pesquisa_profunda_id, estado)
SELECT @tenant_id, @contato_id, sqlc.narg(modelo_id), @titulo, @instrucao, @documento_ids::uuid[], @chave_idempotencia,
    sqlc.narg(criada_por), sqlc.narg(lote_id), @sigilosa::boolean OR resumo.algum_sigiloso, @esforco, @tamanho, @planejamento,
    @modo, sqlc.narg(origem_id), sqlc.narg(perfil_id), @aderencia, sqlc.narg(artigos),
    @pesquisa_web, coalesce(sqlc.narg(biblioteca_item_ids)::uuid[], '{}'), sqlc.narg(julgados), sqlc.narg(pesquisa_profunda_id),
    CASE WHEN @modo = 'chat' THEN 'pronta' ELSE 'gerando' END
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
-- Mesma chave devolve o lote que já existe; criado indica se nasceu agora. minuta: contato_ids[1] é o molde e nasce
-- aguardando_molde; analise nasce gerando (CriarMinutasAnaliseLote na mesma transação); mala_direta nasce concluido, com
-- a planilha e as linhas calculadas pelo back.
INSERT INTO lotes_minuta (tenant_id, tipo, modelo_id, titulo, instrucao, contato_ids, colunas, planilha_id, linhas,
    chave_idempotencia, criado_por, estado)
VALUES (@tenant_id, @tipo, sqlc.narg(modelo_id), @titulo, @instrucao, @contato_ids::uuid[], coalesce(sqlc.narg(colunas)::text[], '{}'),
    sqlc.narg(planilha_id), sqlc.narg(linhas), @chave_idempotencia, @criado_por,
    CASE @tipo::text WHEN 'analise' THEN 'gerando' WHEN 'mala_direta' THEN 'concluido' ELSE 'aguardando_molde' END)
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

-- name: MarcarTextoEscondido :execrows
-- Texto escondido achado na extração (retirado do texto que vai para a IA): marca e guarda o começo do trecho. Antes do
-- MarcarExtracao, na mesma transação; só em extraindo, o job repetido regrava o mesmo.
UPDATE arquivos_minuta SET texto_escondido = true, trecho_escondido = left(@trecho_escondido::text, 500)
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'extraindo';

-- name: AcharMinutaParaAlterar :one
-- Trava a minuta na transação de aceitar alteração ou conferir citações (a versão atual não muda no meio).
SELECT * FROM minutas WHERE tenant_id = @tenant_id AND id = @id FOR UPDATE;

-- name: InserirAlteracoes :many
-- As alterações de uma resposta do chat do documento, em lote, nascem pendentes sobre a versão atual.
INSERT INTO alteracoes_minuta (tenant_id, minuta_id, mensagem_id, versao_base, paragrafo, antes, depois)
SELECT @tenant_id, @minuta_id, @mensagem_id, @versao_base, unnest(@paragrafos::integer[]), unnest(@antes::text[]),
    unnest(@depois::text[])
RETURNING *;

-- name: ListarAlteracoesMinuta :many
SELECT * FROM alteracoes_minuta
WHERE tenant_id = @tenant_id AND minuta_id = @minuta_id
ORDER BY criada_em DESC, id
LIMIT 500;

-- name: AcharAlteracaoParaDecidir :one
SELECT * FROM alteracoes_minuta WHERE tenant_id = @tenant_id AND minuta_id = @minuta_id AND id = @id FOR UPDATE;

-- name: DecidirAlteracoes :execrows
-- pendente -> aceita ou recusada, uma vez só, as travadas numa ida. Aceitar exige que a versão base ainda seja a atual
-- da minuta. Linha a menos: já decidida, vencida ou a versão mudou (o back vence com VencerAlteracoesAntigas).
UPDATE alteracoes_minuta AS al SET estado = @estado, decidida_por = sqlc.narg(decidida_por), decidida_em = now()
FROM minutas m
WHERE al.tenant_id = @tenant_id AND al.id = ANY(@ids::uuid[]) AND al.estado = 'pendente'
    AND m.tenant_id = al.tenant_id AND m.id = al.minuta_id AND (@estado <> 'aceita' OR al.versao_base = m.versao_atual);

-- name: ListarPendentesDaVersao :many
SELECT * FROM alteracoes_minuta
WHERE tenant_id = @tenant_id AND minuta_id = @minuta_id AND versao_base = @versao_base AND estado = 'pendente'
ORDER BY paragrafo, criada_em, id
FOR UPDATE;

-- name: RebasearAlteracoes :execrows
-- As pendentes cujo trecho não mudou passam a valer sobre a versão nova, numa ida.
UPDATE alteracoes_minuta SET versao_base = @versao_base
WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]) AND estado = 'pendente';

-- name: VencerAlteracoesAntigas :execrows
-- As pendentes de versão anterior à atual não podem mais ser aceitas.
UPDATE alteracoes_minuta SET estado = 'vencida', decidida_em = now()
WHERE tenant_id = @tenant_id AND minuta_id = @minuta_id AND estado = 'pendente' AND versao_base < @versao_atual;

-- name: ApagarCitacoesDaVersao :exec
-- Conferir de novo a mesma versão substitui as citações dela (com InserirCitacoes na mesma transação).
DELETE FROM citacoes_minuta WHERE tenant_id = @tenant_id AND minuta_id = @minuta_id AND versao = @versao;

-- name: InserirCitacoes :execrows
-- As citações de uma versão, em lote; a mesma citação repetida na versão fica uma só.
INSERT INTO citacoes_minuta (tenant_id, minuta_id, versao, texto, tipo, norma, numero, estado, motivo)
SELECT @tenant_id, @minuta_id, @versao, unnest(@textos::text[]), unnest(@tipos::text[]), unnest(@normas::text[]),
    unnest(@numeros::text[]), unnest(@estados::text[]), unnest(@motivos::text[])
ON CONFLICT (tenant_id, minuta_id, versao, texto) DO NOTHING;

-- name: ListarCitacoesDaVersao :many
SELECT * FROM citacoes_minuta
WHERE tenant_id = @tenant_id AND minuta_id = @minuta_id AND versao = @versao
ORDER BY criada_em, id
LIMIT 500;

-- name: CriarPromptMinuta :one
-- Mesma chave devolve o que já existe (criado = false). Nome repetido do mesmo dono (ou do escritório): 23505 em
-- prompts_minuta_nome_key. dono_id nulo = do escritório (escopo escritorio).
INSERT INTO prompts_minuta (tenant_id, dono_id, nome, texto, modo, escopo, chave_idempotencia)
VALUES (@tenant_id, sqlc.narg(dono_id), @nome, @texto, @modo, @escopo, @chave_idempotencia)
ON CONFLICT ON CONSTRAINT prompts_minuta_chave_key DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING *, (xmax = 0)::boolean AS criado;

-- name: ListarPromptsMinuta :many
-- Os meus, os compartilhados da equipe e os do escritório.
SELECT * FROM prompts_minuta
WHERE tenant_id = @tenant_id AND (dono_id = @usuario_id OR escopo IN ('compartilhado', 'escritorio'))
ORDER BY nome, id
LIMIT 500;

-- name: AcharPromptMinuta :one
SELECT * FROM prompts_minuta WHERE tenant_id = @tenant_id AND id = @id;

-- name: EditarPromptMinuta :one
-- Nome repetido: 23505 em prompts_minuta_nome_key.
UPDATE prompts_minuta SET nome = @nome, texto = @texto, modo = @modo, escopo = @escopo, dono_id = sqlc.narg(dono_id),
    atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING *;

-- name: ApagarPromptMinuta :execrows
DELETE FROM prompts_minuta WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListarPastasBiblioteca :many
-- Só as que o usuário vê (dono, compartilhada com ele ou com a equipe, nela ou numa ancestral).
SELECT p.id, p.pai_id, p.nome, p.dono_id, p.criada_em,
    (CASE n.nivel WHEN 3 THEN 'dono' WHEN 2 THEN 'editar' ELSE 'ver' END)::text AS permissao
FROM biblioteca_pastas p
CROSS JOIN LATERAL (SELECT biblioteca_nivel_pasta(@tenant_id, @usuario_id, p.id) AS nivel) n
WHERE p.tenant_id = @tenant_id AND n.nivel > 0
ORDER BY p.nome, p.id;

-- name: PermissaoPastaBiblioteca :one
-- Sem linha: não existe ou o usuário não vê.
SELECT p.id, p.pai_id, p.nome, p.dono_id, p.criada_em,
    (CASE n.nivel WHEN 3 THEN 'dono' WHEN 2 THEN 'editar' ELSE 'ver' END)::text AS permissao
FROM biblioteca_pastas p
CROSS JOIN LATERAL (SELECT biblioteca_nivel_pasta(@tenant_id, @usuario_id, p.id) AS nivel) n
WHERE p.tenant_id = @tenant_id AND p.id = @id AND n.nivel > 0;

-- name: CriarPastaBiblioteca :one
-- Mesma chave devolve a que já existe (criada = false). Nome repetido no mesmo pai: 23505 em biblioteca_pastas_nome_key.
INSERT INTO biblioteca_pastas (tenant_id, dono_id, pai_id, nome, chave_idempotencia)
VALUES (@tenant_id, @dono_id, sqlc.narg(pai_id), @nome, @chave_idempotencia)
ON CONFLICT ON CONSTRAINT biblioteca_pastas_chave_key DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING *, (xmax = 0)::boolean AS criada;

-- name: EditarPastaBiblioteca :one
-- Renomear ou mover; o back recusa mover para dentro dela mesma (PastaDescendeDe). Nome repetido: 23505.
UPDATE biblioteca_pastas SET nome = @nome, pai_id = sqlc.narg(pai_id), atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING *;

-- name: PastaDescendeDe :one
-- A pasta id está sob ancestral_id (ou é ela).
SELECT biblioteca_pasta_descende(@tenant_id, @id, @ancestral_id)::boolean AS descende;

-- name: ApagarPastaBibliotecaVazia :execrows
-- Só sem subpasta e sem item; 0 linhas: não existe ou não está vazia.
DELETE FROM biblioteca_pastas p
WHERE p.tenant_id = @tenant_id AND p.id = @id
    AND NOT EXISTS (SELECT 1 FROM biblioteca_pastas s WHERE s.tenant_id = p.tenant_id AND s.pai_id = p.id)
    AND NOT EXISTS (SELECT 1 FROM biblioteca_itens i WHERE i.tenant_id = p.tenant_id AND i.pasta_id = p.id);

-- name: ApagarCompartilhamentosPasta :exec
-- Trocar os compartilhamentos: apaga e insere (InserirCompartilhamentos) na mesma transação.
DELETE FROM biblioteca_compartilhamentos WHERE tenant_id = @tenant_id AND pasta_id = @pasta_id;

-- name: ApagarCompartilhamentosItem :exec
DELETE FROM biblioteca_compartilhamentos WHERE tenant_id = @tenant_id AND item_id = @item_id;

-- name: ListarCompartilhamentos :many
-- Com quem a pasta ou o item está compartilhado hoje (a equipe primeiro).
SELECT usuario_id, permissao FROM biblioteca_compartilhamentos
WHERE tenant_id = @tenant_id
    AND (pasta_id = sqlc.narg(pasta_id)::uuid OR item_id = sqlc.narg(item_id)::uuid)
ORDER BY usuario_id NULLS FIRST;

-- name: InserirCompartilhamentos :execrows
-- Os compartilhamentos de uma pasta ou de um item, em lote; usuario_id nulo = com a equipe. Usuário de outro tenant ou
-- inexistente: 23503. O mesmo alvo repetido fica o primeiro.
INSERT INTO biblioteca_compartilhamentos (tenant_id, pasta_id, item_id, com, usuario_id, permissao)
SELECT @tenant_id, sqlc.narg(pasta_id)::uuid, sqlc.narg(item_id)::uuid,
    CASE WHEN c.usuario_id IS NULL THEN 'equipe' ELSE 'usuario' END, c.usuario_id, c.permissao
FROM (SELECT unnest(@usuario_ids::uuid[]) AS usuario_id, unnest(@permissoes::text[]) AS permissao) AS c
ON CONFLICT DO NOTHING;

-- name: ListarItensBiblioteca :many
-- Só os que o usuário vê; o modelo desativado sai. q procura no nome sem diferenciar maiúscula.
SELECT i.id, i.pasta_id, i.tipo, i.nome, i.arquivo_id, i.modelo_id, i.prompt_id, i.norma, i.numero, i.dono_id,
    i.criado_em, a.estado AS estado_arquivo,
    (CASE n.nivel WHEN 3 THEN 'dono' WHEN 2 THEN 'editar' ELSE 'ver' END)::text AS permissao
FROM biblioteca_itens i
LEFT JOIN arquivos_minuta a ON a.tenant_id = i.tenant_id AND a.id = i.arquivo_id
LEFT JOIN modelos_peca m ON m.tenant_id = i.tenant_id AND m.id = i.modelo_id
CROSS JOIN LATERAL (SELECT biblioteca_nivel_item(@tenant_id, @usuario_id, i.id) AS nivel) n
WHERE i.tenant_id = @tenant_id AND n.nivel > 0 AND (i.modelo_id IS NULL OR m.ativo)
    AND (sqlc.narg(pasta_id)::uuid IS NULL OR i.pasta_id = sqlc.narg(pasta_id))
    AND (sqlc.narg(tipo)::text IS NULL OR i.tipo = sqlc.narg(tipo))
    AND (sqlc.narg(q)::text IS NULL OR strpos(lower(i.nome), lower(sqlc.narg(q))) > 0)
ORDER BY i.nome, i.id
LIMIT 200;

-- name: PermissaoItemBiblioteca :one
-- Sem linha: não existe ou o usuário não vê.
SELECT i.id, i.pasta_id, i.tipo, i.nome, i.arquivo_id, i.modelo_id, i.prompt_id, i.norma, i.numero, i.dono_id,
    i.criado_em, a.estado AS estado_arquivo,
    (CASE n.nivel WHEN 3 THEN 'dono' WHEN 2 THEN 'editar' ELSE 'ver' END)::text AS permissao
FROM biblioteca_itens i
LEFT JOIN arquivos_minuta a ON a.tenant_id = i.tenant_id AND a.id = i.arquivo_id
CROSS JOIN LATERAL (SELECT biblioteca_nivel_item(@tenant_id, @usuario_id, i.id) AS nivel) n
WHERE i.tenant_id = @tenant_id AND i.id = @id AND n.nivel > 0;

-- name: CriarItemBiblioteca :one
-- Mesma chave devolve o que já existe. Referência errada para o tipo: 23514 em biblioteca_itens_referencia.
INSERT INTO biblioteca_itens (tenant_id, pasta_id, tipo, nome, arquivo_id, modelo_id, prompt_id, norma, numero, dono_id,
    chave_idempotencia)
VALUES (@tenant_id, @pasta_id, @tipo, @nome, sqlc.narg(arquivo_id), sqlc.narg(modelo_id), sqlc.narg(prompt_id),
    sqlc.narg(norma), sqlc.narg(numero), sqlc.narg(dono_id), @chave_idempotencia)
ON CONFLICT ON CONSTRAINT biblioteca_itens_chave_key DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING id;

-- name: EditarItemBiblioteca :execrows
UPDATE biblioteca_itens SET nome = @nome, pasta_id = @pasta_id, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id;

-- name: ApagarItemBiblioteca :execrows
DELETE FROM biblioteca_itens WHERE tenant_id = @tenant_id AND id = @id;

-- name: GarantirPastaModelos :one
-- A pasta do escritório "Modelos de peça" (raiz, sem dono), criada vista pela equipe se ainda não existe.
WITH nova AS (
    INSERT INTO biblioteca_pastas (tenant_id, nome, chave_idempotencia)
    VALUES (@tenant_id, 'Modelos de peça', uuidv7())
    ON CONFLICT ON CONSTRAINT biblioteca_pastas_nome_key DO NOTHING
    RETURNING id
), compartilhada AS (
    INSERT INTO biblioteca_compartilhamentos (tenant_id, pasta_id, com, permissao)
    SELECT @tenant_id, id, 'equipe', 'ver' FROM nova
)
SELECT id FROM nova
UNION ALL
SELECT id FROM biblioteca_pastas
WHERE tenant_id = @tenant_id AND pai_id IS NULL AND dono_id IS NULL AND nome = 'Modelos de peça';

-- name: CriarItemModeloBiblioteca :exec
-- O item do modelo novo na pasta "Modelos de peça"; a chave é o id do modelo (como na migration), repetir não duplica.
INSERT INTO biblioteca_itens (tenant_id, pasta_id, tipo, nome, modelo_id, chave_idempotencia)
VALUES (@tenant_id, @pasta_id, 'modelo', @nome, @modelo_id, @modelo_id)
ON CONFLICT ON CONSTRAINT biblioteca_itens_chave_key DO NOTHING;

-- name: ItensBibliotecaDoPedido :many
-- Os itens "@" do pedido que o usuário vê, com o estado do arquivo; o back exige documento ou peca prontos.
SELECT i.id, i.tipo, i.nome, a.estado AS estado_arquivo
FROM biblioteca_itens i
LEFT JOIN arquivos_minuta a ON a.tenant_id = i.tenant_id AND a.id = i.arquivo_id
WHERE i.tenant_id = @tenant_id AND i.id = ANY(@ids::uuid[]) AND biblioteca_nivel_item(@tenant_id, @usuario_id, i.id) > 0;

-- name: ListarTextosBiblioteca :many
-- Textos dos itens documento e peca da minuta para o contexto, só os prontos, na ordem do pedido (conferidos no pedido).
SELECT i.id, i.nome, a.texto
FROM biblioteca_itens i
JOIN arquivos_minuta a ON a.tenant_id = i.tenant_id AND a.id = i.arquivo_id
WHERE i.tenant_id = @tenant_id AND i.id = ANY(@ids::uuid[]) AND i.tipo IN ('documento', 'peca') AND a.estado = 'pronto'
ORDER BY array_position(@ids::uuid[], i.id);

-- name: CriarMinutasAnaliseLote :many
-- Análise em lote: uma minuta modo analise por contato, com os documentos prontos do processo dele, num só INSERT na
-- transação de CriarLote. Contato sem documento pronto nasce falhou "sem documento lido" (o back só enfileira as gerando
-- e chama ConcluirLote em seguida, que fecha o lote se nenhuma ficou gerando). Os documentos ficam travados (FOR SHARE),
-- como no CriarMinuta. Repetir não duplica (uq_minutas_lote_contato) e devolve só as que nasceram agora.
WITH contatos AS (
    SELECT l.tenant_id, l.id AS lote_id, l.titulo, l.instrucao, l.criado_por, c.contato_id, c.numero
    FROM lotes_minuta l, unnest(l.contato_ids) WITH ORDINALITY AS c (contato_id, numero)
    WHERE l.tenant_id = @tenant_id AND l.id = @lote_id AND l.tipo = 'analise' AND l.estado = 'gerando'
), docs AS (
    SELECT a.contato_id, a.id, a.sigiloso, a.criado_em FROM arquivos_minuta a
    WHERE a.tenant_id = @tenant_id AND a.tipo = 'processo' AND a.estado = 'pronto'
      AND a.contato_id IN (SELECT contato_id FROM contatos)
    FOR SHARE
), por_contato AS (
    SELECT contato_id, array_agg(id ORDER BY criado_em, id) AS ids, bool_or(sigiloso) AS sigiloso FROM docs GROUP BY contato_id
)
INSERT INTO minutas (tenant_id, contato_id, titulo, instrucao, documento_ids, chave_idempotencia, criada_por, lote_id,
    sigilosa, modo, estado, motivo_falha)
SELECT c.tenant_id, c.contato_id, c.titulo, c.instrucao, coalesce(d.ids, '{}'), uuidv7(), c.criado_por, c.lote_id,
    coalesce(d.sigiloso, false), 'analise', CASE WHEN d.ids IS NULL THEN 'falhou' ELSE 'gerando' END,
    CASE WHEN d.ids IS NULL THEN 'sem documento lido' ELSE '' END
FROM contatos c
LEFT JOIN por_contato d ON d.contato_id = c.contato_id
ORDER BY c.numero
ON CONFLICT (tenant_id, lote_id, contato_id) WHERE lote_id IS NOT NULL DO NOTHING
RETURNING id, contato_id, estado;

-- name: ListarLinhasAnalise :many
-- Uma linha por contato do lote de análise, na ordem do pedido (numero começa em 1). O nome do contato vem do contato.Nomes.
SELECT c.numero::integer AS numero, m.id AS minuta_id, m.contato_id, m.estado, m.motivo_falha, m.valores_colunas
FROM lotes_minuta l
CROSS JOIN LATERAL unnest(l.contato_ids) WITH ORDINALITY AS c (contato_id, numero)
JOIN minutas m ON m.tenant_id = l.tenant_id AND m.lote_id = l.id AND m.contato_id = c.contato_id
WHERE l.tenant_id = @tenant_id AND l.id = @lote_id AND l.tipo = 'analise'
ORDER BY c.numero;

-- name: GravarValoresColunas :execrows
-- Respostas das colunas (coluna → resposta); na transação do concluir, antes de ConcluirMinuta. Sem linha: não está gerando.
UPDATE minutas SET valores_colunas = @valores_colunas, atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'gerando';

-- name: GuardarPlanilha :one
-- A planilha da mala direta já lida (decisão 024): nasce pronta, sem contato, com {colunas, linhas} em planilha. O mesmo
-- arquivo do mesmo usuário é a mesma planilha (devolve a que já existe, como nasceu).
INSERT INTO arquivos_minuta (tenant_id, tipo, nome_arquivo, mime, tamanho, sha256, criado_por, estado, planilha)
VALUES (@tenant_id, 'planilha', @nome_arquivo, @mime, @tamanho, @sha256, @criado_por, 'pronto', @planilha)
ON CONFLICT (tenant_id, criado_por, sha256) WHERE tipo = 'planilha' DO UPDATE SET sha256 = EXCLUDED.sha256
RETURNING id, nome_arquivo, planilha, criado_em;

-- name: AcharPlanilha :one
-- Só a do próprio usuário: a de outro usuário não aparece (404).
SELECT id, nome_arquivo, planilha, criado_em FROM arquivos_minuta
WHERE tenant_id = @tenant_id AND id = @id AND tipo = 'planilha' AND criado_por = @criado_por;

-- name: AcharPlanilhaDoLote :one
-- A planilha de um lote de mala direta, para quem vê o lote (o lote é do escritório).
SELECT a.id, a.nome_arquivo, a.planilha, a.criado_em FROM lotes_minuta l
JOIN arquivos_minuta a ON a.tenant_id = l.tenant_id AND a.id = l.planilha_id
WHERE l.tenant_id = @tenant_id AND l.id = @lote_id;

-- name: MarcarExportada :execrows
-- Primeiro .docx ou PDF baixado; os seguintes não mudam a data.
UPDATE minutas SET exportada_em = now() WHERE tenant_id = @tenant_id AND id = @id AND exportada_em IS NULL;

-- name: PainelUso :many
-- Uso do MinutoNM por pessoa em [inicio, fim) (o back calcula o mês em America/Sao_Paulo); usuario_id nulo = todos.
-- Minutas, chats, análises e descartadas pelas criadas no período; exportadas pela exportada_em; revisões pela criação.
-- O custo das mensagens do chat já está somado na minuta: o da minuta entra sem ele e cada mensagem entra no mês em que
-- nasceu, com o dono da minuta. Tempo: da criação à versão 1, só das minutas (modo minuta) com versão 1; o back divide
-- tempo_soma_seg por tempo_minutas. O nome vem do usuario.Nomes. Do maior custo para o menor.
WITH partes AS (
    SELECT m.criada_por AS usuario_id, (m.modo = 'minuta')::integer AS minutas, (m.modo = 'chat')::integer AS chats,
        (m.modo = 'analise')::integer AS analises, (m.estado = 'descartada')::integer AS descartadas, 0 AS exportadas,
        0 AS revisoes, m.custo_centavos - coalesce(conv.custo, 0) AS custo,
        CASE WHEN m.modo = 'minuta' THEN extract(epoch FROM v.criada_em - m.criada_em) END AS segundos
    FROM minutas m
    LEFT JOIN versoes_minuta v ON v.tenant_id = m.tenant_id AND v.minuta_id = m.id AND v.numero = 1
    LEFT JOIN LATERAL (
        SELECT sum(mc.custo_centavos) AS custo FROM conversas_minuta c
        JOIN mensagens_conversa_minuta mc ON mc.tenant_id = c.tenant_id AND mc.conversa_id = c.id
        WHERE c.tenant_id = m.tenant_id AND c.minuta_id = m.id
    ) conv ON true
    WHERE m.tenant_id = @tenant_id AND m.criada_em >= @inicio AND m.criada_em < @fim AND m.criada_por IS NOT NULL
      AND (sqlc.narg(usuario_id)::uuid IS NULL OR m.criada_por = sqlc.narg(usuario_id))
    UNION ALL
    SELECT m.criada_por, 0, 0, 0, 0, 1, 0, 0, NULL FROM minutas m
    WHERE m.tenant_id = @tenant_id AND m.exportada_em >= @inicio AND m.exportada_em < @fim AND m.criada_por IS NOT NULL
      AND (sqlc.narg(usuario_id)::uuid IS NULL OR m.criada_por = sqlc.narg(usuario_id))
    UNION ALL
    SELECT m.criada_por, 0, 0, 0, 0, 0, 0, mc.custo_centavos, NULL FROM mensagens_conversa_minuta mc
    JOIN conversas_minuta c ON c.tenant_id = mc.tenant_id AND c.id = mc.conversa_id
    JOIN minutas m ON m.tenant_id = c.tenant_id AND m.id = c.minuta_id
    WHERE mc.tenant_id = @tenant_id AND mc.criada_em >= @inicio AND mc.criada_em < @fim AND m.criada_por IS NOT NULL
      AND (sqlc.narg(usuario_id)::uuid IS NULL OR m.criada_por = sqlc.narg(usuario_id))
    UNION ALL
    SELECT r.criado_por, 0, 0, 0, 0, 0, 1, r.custo_centavos, NULL FROM revisoes_peca r
    WHERE r.tenant_id = @tenant_id AND r.criado_em >= @inicio AND r.criado_em < @fim
      AND (sqlc.narg(usuario_id)::uuid IS NULL OR r.criado_por = sqlc.narg(usuario_id))
)
SELECT usuario_id::uuid AS usuario_id, sum(minutas)::integer AS minutas, sum(chats)::integer AS chats,
    sum(analises)::integer AS analises, sum(descartadas)::integer AS descartadas, sum(exportadas)::integer AS exportadas,
    sum(revisoes)::integer AS revisoes, sum(custo)::numeric AS custo_centavos,
    coalesce(sum(segundos), 0)::bigint AS tempo_soma_seg, count(segundos)::integer AS tempo_minutas
FROM partes
GROUP BY usuario_id
ORDER BY sum(custo) DESC, usuario_id;

-- name: GravarConexaoDrive :exec
INSERT INTO conexoes_drive (tenant_id, usuario_id, token_cifrado) VALUES (@tenant_id, @usuario_id, @token_cifrado)
ON CONFLICT (tenant_id, usuario_id) DO UPDATE SET token_cifrado = EXCLUDED.token_cifrado, conectada_em = now();

-- name: TokenDrive :one
SELECT token_cifrado FROM conexoes_drive WHERE tenant_id = @tenant_id AND usuario_id = @usuario_id;

-- name: ApagarConexaoDrive :exec
DELETE FROM conexoes_drive WHERE tenant_id = @tenant_id AND usuario_id = @usuario_id;
-- name: CriarPesquisaProfunda :one
-- Pesquisa profunda (spec 066-E); a mesma chave devolve a que existe, criada indica se nasceu agora.
INSERT INTO pesquisas_profundas (tenant_id, pergunta, sigilosa, chave_idempotencia, criado_por)
VALUES (@tenant_id, @pergunta, @sigilosa, @chave_idempotencia, @criado_por)
ON CONFLICT (tenant_id, chave_idempotencia) DO UPDATE SET chave_idempotencia = EXCLUDED.chave_idempotencia
RETURNING *, (xmax = 0)::boolean AS criada;

-- name: AcharPesquisaProfunda :one
-- Só quem pediu vê a pesquisa (como a revisão de peça).
SELECT * FROM pesquisas_profundas WHERE tenant_id = @tenant_id AND id = @id AND criado_por = @criado_por;

-- name: AcharPesquisaProfundaDoJob :one
SELECT * FROM pesquisas_profundas WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListarPesquisasProfundas :many
SELECT * FROM pesquisas_profundas WHERE tenant_id = @tenant_id AND criado_por = @criado_por
ORDER BY criado_em DESC LIMIT 50;

-- name: GravarPlanoPesquisa :execrows
UPDATE pesquisas_profundas SET plano = @plano, estado = 'pesquisando', atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'planejando';

-- name: AvancarPassoPesquisa :execrows
UPDATE pesquisas_profundas SET passos_feitos = @passos_feitos, estado = @estado, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado IN ('pesquisando', 'escrevendo');

-- name: ConcluirPesquisaProfunda :execrows
UPDATE pesquisas_profundas SET estado = 'concluida', relatorio = @relatorio, fontes = sqlc.narg(fontes),
    web_indisponivel = @web_indisponivel, tokens_entrada = @tokens_entrada, tokens_saida = @tokens_saida,
    custo_centavos = @custo_centavos, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado IN ('pesquisando', 'escrevendo');

-- name: FalharPesquisaProfunda :execrows
UPDATE pesquisas_profundas SET estado = 'falhou', motivo_falha = @motivo_falha, tokens_entrada = @tokens_entrada,
    tokens_saida = @tokens_saida, custo_centavos = @custo_centavos, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado NOT IN ('concluida', 'falhou');

-- name: EditarRelatorioPesquisa :execrows
-- O advogado revisa o relatório depois de concluída; só quem pediu.
UPDATE pesquisas_profundas SET relatorio = @relatorio, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND criado_por = @criado_por AND estado = 'concluida';

-- name: CriarTeseMinuta :one
INSERT INTO teses_minuta (tenant_id, titulo, area, texto, fundamentos, criado_por)
VALUES (@tenant_id, @titulo, @area, @texto, @fundamentos, @criado_por)
RETURNING id, titulo, area, texto, fundamentos, criado_por, criado_em;

-- name: ListarTesesMinuta :many
-- Filtro opcional por área e por palavras (qualquer uma: websearch com "or"); as mais aderentes primeiro.
SELECT id, titulo, area, texto, fundamentos, criado_por, criado_em FROM teses_minuta
WHERE tenant_id = @tenant_id
  AND (sqlc.narg(area)::text IS NULL OR area = sqlc.narg(area))
  AND (sqlc.narg(busca)::text IS NULL OR busca @@ websearch_to_tsquery('portuguese', sqlc.narg(busca)))
ORDER BY CASE WHEN sqlc.narg(busca)::text IS NULL THEN 0
    ELSE ts_rank(busca, websearch_to_tsquery('portuguese', sqlc.narg(busca))) END DESC, titulo, id
LIMIT @limite;

-- name: AcharTeseMinuta :one
SELECT id, titulo, area, texto, fundamentos, criado_por, criado_em FROM teses_minuta
WHERE tenant_id = @tenant_id AND id = @id;

-- name: EditarTeseMinuta :one
UPDATE teses_minuta SET titulo = @titulo, area = @area, texto = @texto, fundamentos = @fundamentos, atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id
RETURNING id, titulo, area, texto, fundamentos, criado_por, criado_em;

-- name: ApagarTeseMinuta :execrows
DELETE FROM teses_minuta WHERE tenant_id = @tenant_id AND id = @id;
-- name: AlgumDocumentoSigiloso :one
-- Pesquisa de jurisprudência (spec 066-A): documento sigiloso do tenant entre os escolhidos barra a busca externa
-- (spec 019, item 15).
SELECT coalesce(bool_or(sigiloso), false)::boolean FROM arquivos_minuta
WHERE tenant_id = @tenant_id AND id = ANY(@ids::uuid[]);
