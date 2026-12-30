-- name: CriarFonte :one
-- Nome repetido entre as não arquivadas viola uq_fontes_conhecimento_nome (23505): o caso de uso responde 409.
INSERT INTO fontes_conhecimento (tenant_id, nome, tipo, texto, hash_conteudo, nome_arquivo, criada_por, cliente_id, processo_id, interno, restrita_direcao)
VALUES (sqlc.arg(tenant_id), sqlc.arg(nome), sqlc.arg(tipo), sqlc.arg(texto), sqlc.arg(hash_conteudo),
        sqlc.narg(nome_arquivo), sqlc.arg(criada_por), sqlc.narg(cliente_id), sqlc.narg(processo_id), sqlc.arg(interno), sqlc.arg(restrita_direcao))
RETURNING *;

-- name: ListarFontes :many
-- indexada_em: quando a versão ativa foi ativada; trechos: os da versão ativa.
SELECT f.id, f.nome, f.tipo, f.estado, f.motivo, f.nome_arquivo, f.criada_em, f.atualizada_em, f.restrita_direcao, f.areas,
       coalesce(v.trechos, 0)::integer AS trechos, v.ativada_em AS indexada_em,
       f.situacao, f.vale_ate, s.situacao AS situacao_atual
FROM fontes_conhecimento f
JOIN situacoes_fontes s ON s.tenant_id = f.tenant_id AND s.fonte_id = f.id
LEFT JOIN versoes_conhecimento v ON v.tenant_id = f.tenant_id AND v.id = f.versao_ativa_id
WHERE f.tenant_id = @tenant_id AND (@incluir_arquivadas::boolean OR f.estado <> 'arquivada')
  AND (@direcao::boolean OR NOT f.restrita_direcao)
  AND (@direcao::boolean OR cardinality(f.areas) = 0 OR f.areas && @areas::text[])
ORDER BY f.criada_em DESC;

-- name: LerFonte :one
SELECT f.*, v.modelo_embedding AS modelo_ativo, v.hash_conteudo AS hash_ativo,
       coalesce(v.trechos, 0)::integer AS trechos, v.ativada_em AS indexada_em,
       coalesce(v.fragmentador, 0)::smallint AS fragmentador_ativo, s.situacao AS situacao_atual
FROM fontes_conhecimento f
JOIN situacoes_fontes s ON s.tenant_id = f.tenant_id AND s.fonte_id = f.id
LEFT JOIN versoes_conhecimento v ON v.tenant_id = f.tenant_id AND v.id = f.versao_ativa_id
WHERE f.tenant_id = @tenant_id AND f.id = @id;

-- name: EditarFonte :one
-- Só os campos enviados mudam, numa instrução: dois PATCH simultâneos não apagam o campo um do outro.
-- Conteúdo novo volta a indexar; a versão ativa continua respondendo até a nova ser ativada.
UPDATE fontes_conhecimento
SET nome = coalesce(sqlc.narg(nome), nome), texto = coalesce(sqlc.narg(texto), texto),
    hash_conteudo = coalesce(sqlc.narg(hash_conteudo), hash_conteudo),
    estado = 'indexando', motivo = '', atualizada_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND estado <> 'arquivada'
RETURNING *;

-- name: MarcarRestritaDirecao :one
-- Só a direção (rota admin) marca ou desmarca; não reindexa.
UPDATE fontes_conhecimento SET restrita_direcao = sqlc.arg(restrita), atualizada_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND estado <> 'arquivada'
RETURNING *;

-- name: MarcarAreas :one
-- Só a direção (rota admin) troca as áreas; não reindexa.
UPDATE fontes_conhecimento SET areas = sqlc.arg(areas)::text[], atualizada_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND estado <> 'arquivada'
RETURNING *;

-- name: MarcarSituacao :one
-- Só a direção (rota admin); situacao nula volta à regra automática. Devolve o que valia antes, para o registro.
WITH antes AS (
    SELECT a.id, a.situacao, a.vale_ate FROM fontes_conhecimento a
    WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.id = sqlc.arg(id) AND a.estado <> 'arquivada' FOR UPDATE
)
UPDATE fontes_conhecimento f
SET situacao = sqlc.narg(situacao), vale_ate = sqlc.narg(vale_ate), situacao_por = sqlc.arg(por), situacao_em = now(), atualizada_em = now()
FROM antes WHERE f.tenant_id = sqlc.arg(tenant_id) AND f.id = antes.id
RETURNING antes.situacao, antes.vale_ate, uuidv7()::uuid AS mudanca_id;

-- name: SituacoesDasFontes :many
-- Só as fontes dos trechos já escolhidos pela busca.
SELECT fonte_id, situacao, vale_ate FROM situacoes_fontes WHERE tenant_id = @tenant_id AND fonte_id = ANY (@fonte_ids::uuid[]);

-- name: ArquivarFonte :execrows
-- Idempotente: arquivar de novo afeta 0 linhas sem erro.
UPDATE fontes_conhecimento SET estado = 'arquivada', atualizada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado <> 'arquivada';

-- name: MarcarEstadoFonte :execrows
-- Fonte arquivada não volta por um job atrasado. Com hash, só marca se o conteúdo ainda é o que o job leu.
UPDATE fontes_conhecimento SET estado = sqlc.arg(estado), motivo = sqlc.arg(motivo), atualizada_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND estado <> 'arquivada'
  AND (sqlc.narg(hash_conteudo)::text IS NULL OR hash_conteudo = sqlc.narg(hash_conteudo)::text);

-- name: AbrirVersao :one
-- Corre num job único por fonte; duas aberturas simultâneas violam (tenant_id, fonte_id, numero).
-- fragmentador: a versão do fragmentador que dividiu o texto (spec 091, item 9).
INSERT INTO versoes_conhecimento (tenant_id, fonte_id, numero, modelo_embedding, hash_conteudo, fragmentador)
SELECT @tenant_id, @fonte_id, coalesce(max(numero), 0) + 1, @modelo_embedding, @hash_conteudo, @fragmentador
FROM versoes_conhecimento WHERE tenant_id = @tenant_id AND fonte_id = @fonte_id
RETURNING *;

-- name: InserirTrechos :execrows
-- Em lote: posicoes, conteudos, embeddings e tarefa_ids alinhados; embedding em texto no formato '[0.1,0.2,...]';
-- tarefa_id vazio (trecho sem tarefa do ClickUp) grava nulo.
INSERT INTO trechos_conhecimento (tenant_id, versao_id, fonte_id, posicao, conteudo, embedding, tarefa_id)
SELECT @tenant_id, @versao_id, @fonte_id, unnest(@posicoes::integer[]), unnest(@conteudos::text[]),
       unnest(@embeddings::text[])::vector, NULLIF(unnest(@tarefa_ids::text[]), '');

-- name: ListarParaRefragmentar :many
-- Job de sistema (todos os escritórios, spec 091 item 9 e spec 105 item 5): fontes prontas, de qualquer origem, cuja
-- versão ativa veio de um fragmentador anterior. Só as prontas: a que falhou não volta sozinha a cada rodada; a lida em
-- parte (número negativo) só volta quando o fragmentador sobe. A pasta TREINAMENTO CACO e as bases CACO-* vão primeiro.
SELECT f.tenant_id, f.id FROM fontes_conhecimento f
JOIN versoes_conhecimento v ON v.tenant_id = f.tenant_id AND v.id = f.versao_ativa_id
WHERE f.estado = 'pronta' AND abs(v.fragmentador) < @fragmentador::smallint
ORDER BY NOT (f.nome LIKE 'CACO-%' OR EXISTS (SELECT 1 FROM drive_arquivos d
             WHERE d.tenant_id = f.tenant_id AND d.fonte_id = f.id AND d.caminho ILIKE 'TREINAMENTO CACO/%')), f.tenant_id, f.id
LIMIT @limite;

-- name: ContarFontesPorEstado :many
-- Auditoria do acervo (spec 091, item 8).
SELECT estado, count(*)::integer AS fontes FROM fontes_conhecimento WHERE tenant_id = @tenant_id GROUP BY estado ORDER BY estado;

-- name: ContarTrechosAtivos :one
-- Trechos das versões ativas: total, com tarefa do ClickUp e tarefas distintas.
SELECT count(*)::integer AS trechos, count(t.tarefa_id)::integer AS com_tarefa,
       count(DISTINCT t.tarefa_id)::integer AS tarefas
FROM trechos_conhecimento t
JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
WHERE t.tenant_id = @tenant_id AND f.estado <> 'arquivada';

-- name: ListarTrechosComPalavraDeCredencial :many
-- Pré-filtro largo: rótulo, palavra com símbolo de senha, chave de serviço ou o que vem ao lado do login. O código
-- confere com a máscara e só conta (o valor nunca sai); a bateria testdata/mascara.json prova que nada fica de fora.
SELECT t.conteudo, f.nome AS fonte_nome
FROM trechos_conhecimento t
JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
WHERE t.tenant_id = @tenant_id AND f.estado <> 'arquivada' AND (
    t.conteudo ~* '(senha|pass|pwd|token|chave|pin|2fa|otp|c[oó]digo de |meu\s+inss|gov\.?br|bearer|basic|private key)'
    OR t.conteudo ~ '[0-9][[:alnum:]]*[@#$!]|[[:alnum:]][@#!]+[[:alpha:]]*[0-9]|[[:alpha:]]{2}\$'
    OR t.conteudo ~ '(eyJ|sk-|k_live_|k_test_|pk_|glpat-|AKIA|ASIA|gh[pousr]_|github_pat_|xox|AIza|EAA|://[^\s/:@]+:[^\s/@]+@)'
    OR t.conteudo ~ '\d{3}\.\d{3}\.\d{3}-\d{2}\s*[/|–-]?\s*[[:alpha:]]+\d|\n[ \t>*_-]*[[:alpha:]]+\d{3,}\.?\s*(\n|$)');

-- name: ContarInternasEmAgente :one
-- Fontes internas ligadas a agente de atendimento: o vínculo é recusado, então tem de ser 0 (isolamento).
SELECT count(DISTINCT fa.fonte_id)::integer FROM fontes_agente fa
JOIN fontes_conhecimento f ON f.tenant_id = fa.tenant_id AND f.id = fa.fonte_id
WHERE fa.tenant_id = @tenant_id AND f.interno;

-- name: AtivarVersao :execrows
-- Uma instrução só: troca a ativa se ainda for a anterior (nula na primeira) e se o conteúdo da fonte ainda é o
-- desta versão. 0 linhas: outra ativação venceu, a fonte foi arquivada ou editada no meio (o job seguinte indexa).
WITH fonte AS (
    UPDATE fontes_conhecimento f
    SET versao_ativa_id = sqlc.arg(versao_id), estado = 'pronta', motivo = sqlc.arg(motivo), atualizada_em = now()
    FROM versoes_conhecimento nova
    WHERE f.tenant_id = sqlc.arg(tenant_id) AND f.id = sqlc.arg(fonte_id) AND f.estado <> 'arquivada'
      AND f.versao_ativa_id IS NOT DISTINCT FROM sqlc.narg(anterior_id)::uuid
      AND nova.tenant_id = f.tenant_id AND nova.id = sqlc.arg(versao_id) AND nova.fonte_id = f.id
      AND nova.hash_conteudo = f.hash_conteudo
    RETURNING f.id
)
UPDATE versoes_conhecimento v
SET trechos = sqlc.arg(trechos), tokens = sqlc.arg(tokens), ativada_em = now()
WHERE v.tenant_id = sqlc.arg(tenant_id) AND v.id = sqlc.arg(versao_id) AND v.fonte_id IN (SELECT id FROM fonte);

-- name: ConfirmarVersao :execrows
-- O corte novo deu os mesmos trechos: a versão ativa segue no ar e só passa a contar como do fragmentador atual.
-- 0 linhas: a fonte mudou no meio (o job relê).
WITH fonte AS (
    UPDATE fontes_conhecimento f SET estado = 'pronta', motivo = sqlc.arg(motivo), atualizada_em = now()
    WHERE f.tenant_id = sqlc.arg(tenant_id) AND f.id = sqlc.arg(fonte_id) AND f.estado <> 'arquivada'
      AND f.versao_ativa_id = sqlc.arg(versao_id)::uuid AND f.hash_conteudo = sqlc.arg(hash_conteudo)
    RETURNING f.id
)
UPDATE versoes_conhecimento v SET fragmentador = sqlc.arg(fragmentador)
WHERE v.tenant_id = sqlc.arg(tenant_id) AND v.id = sqlc.arg(versao_id)::uuid AND v.fonte_id IN (SELECT id FROM fonte);

-- name: LigarBuscaIterativa :exec
-- Na mesma transação da BuscarTrechos: o HNSW filtra depois do índice e, sem isto, devolve menos de k. ef_search 100:
-- medido em produção (10 perguntas), acha 99% dos 10 mais próximos em 3 a 362 ms; os 40 do padrão acham 96%, e 200 acha
-- os mesmos 99% em 8 a 742 ms, por ler mais disco. O plano é refeito a cada busca: o genérico, guardado na conexão,
-- ignoraria os filtros e a escolha da EscolherPlanoDaBusca.
SELECT set_config('hnsw.iterative_scan', 'strict_order', true), set_config('hnsw.ef_search', '100', true),
       set_config('plan_cache_mode', 'force_custom_plan', true);

-- name: EscolherPlanoDaBusca :exec
-- Vale até o fim da transação, só para a BuscarTrechos. pelo_indice: sem sort, sobra o HNSW, que o planejador evita por
-- não contar o custo de ler o vetor fora da linha. Senão, o exato (sem index scan, docs/referencia/postgres/pgvector.md:772).
SELECT set_config('enable_sort', CASE WHEN sqlc.arg(pelo_indice)::boolean THEN 'off' ELSE 'on' END, true),
       set_config('enable_indexscan', CASE WHEN sqlc.arg(pelo_indice)::boolean THEN 'on' ELSE 'off' END, true);

-- name: FontesInstitucionais :many
-- Spec 103, item 2, e 106, item 4: o que vai em toda área é o oficial e vigente e, depois dele, o histórico; nunca o não
-- validado nem o de cliente, processo ou tarefa do ClickUp, mesmo marcado. Quem vê o quê continua nas buscas.
SELECT f.id, s.situacao FROM fontes_conhecimento f
JOIN situacoes_fontes s ON s.tenant_id = f.tenant_id AND s.fonte_id = f.id
WHERE f.tenant_id = @tenant_id AND f.estado <> 'arquivada' AND f.versao_ativa_id IS NOT NULL
  AND s.situacao IN ('oficial', 'historica') AND s.geral;

-- name: BuscarTrechos :many
-- fontes: só essas (spec 103); nulo, todas.
-- so_canal: só as fontes que chegaram pelo canal do Claude (spec 099, consulta de conferência).
-- Fonte não arquivada com trecho da versão ativa (reindexando segue respondendo pela ativa) e do mesmo modelo. agente nulo: todas as fontes; com agente: as dele.
-- clientes_travados e tarefas_travadas: o que não é para quem não é da direção (LerTravados, spec 116, item 1a).
-- Sem corte por limiar: o código corta e guarda a melhor nota.
SELECT t.conteudo, f.id AS fonte_id, f.nome AS fonte_nome,
       (1 - (t.embedding <=> sqlc.arg(embedding)::text::vector))::real AS nota
FROM trechos_conhecimento t
JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
JOIN versoes_conhecimento v ON v.tenant_id = t.tenant_id AND v.id = t.versao_id
WHERE t.tenant_id = sqlc.arg(tenant_id) AND f.estado <> 'arquivada' AND v.modelo_embedding = sqlc.arg(modelo_embedding)
  AND (sqlc.narg(agente_id)::uuid IS NULL OR NOT f.interno AND f.id IN (
      SELECT fa.fonte_id FROM fontes_agente fa
      WHERE fa.tenant_id = sqlc.arg(tenant_id) AND fa.agente_id = sqlc.narg(agente_id)::uuid))
  AND (sqlc.narg(cliente_id)::uuid IS NULL OR f.cliente_id = sqlc.narg(cliente_id)::uuid)
  AND (sqlc.arg(direcao)::boolean OR NOT f.restrita_direcao)
  AND (sqlc.arg(direcao)::boolean OR cardinality(f.areas) = 0 OR f.areas && sqlc.arg(areas)::text[])
  AND NOT coalesce(f.cliente_id = ANY (sqlc.arg(clientes_travados)::uuid[]), false)
  AND NOT coalesce(t.tarefa_id = ANY (sqlc.arg(tarefas_travadas)::text[]), false)
  AND (NOT sqlc.arg(so_canal)::boolean OR f.id IN (
      SELECT bc.fonte_id FROM bases_canal_conhecimento bc WHERE bc.tenant_id = sqlc.arg(tenant_id)))
  AND (sqlc.narg(fontes)::uuid[] IS NULL OR f.id = ANY (sqlc.narg(fontes)::uuid[]))
ORDER BY t.embedding <=> sqlc.arg(embedding)::text::vector
LIMIT sqlc.arg(k);

-- name: BuscarTrechosPorPalavra :many
-- Mesmo filtro da BuscarTrechos, por palavra: qualquer termo da pergunta (OU), sem acento e sem caixa (índice 0222),
-- no texto do trecho ou no nome da fonte (o arquivo do ClickUp traz o Espaço e a Lista), ordenado pelo ts_rank_cd; a
-- nota é o cosseno, para o mesmo corte e a mesma melhor nota; embedding nulo (provedor fora, cenário 20) dá nota 0.
-- Os candidatos vêm por UNION, e não por OR, para cada lado usar o seu índice; q nulo (só stopword) não acha nenhum.
WITH consulta AS (
    SELECT NULLIF(replace(plainto_tsquery('portuguese', translate(lower(sqlc.arg(pergunta)::text),
        'áàâãäéèêëíìîïóòôõöúùûüç', 'aaaaaeeeeiiiiooooouuuuc'))::text, '&', '|'), '')::tsquery AS q
), candidatos AS (
    SELECT t.id FROM trechos_conhecimento t CROSS JOIN consulta c
    WHERE t.tenant_id = sqlc.arg(tenant_id)
      AND to_tsvector('portuguese', translate(lower(t.conteudo), 'áàâãäéèêëíìîïóòôõöúùûüç', 'aaaaaeeeeiiiiooooouuuuc')) @@ c.q
    UNION
    SELECT t.id FROM fontes_conhecimento f CROSS JOIN consulta c
    JOIN trechos_conhecimento t ON t.tenant_id = f.tenant_id AND t.versao_id = f.versao_ativa_id
    WHERE f.tenant_id = sqlc.arg(tenant_id)
      AND to_tsvector('portuguese', translate(lower(f.nome), 'áàâãäéèêëíìîïóòôõöúùûüç', 'aaaaaeeeeiiiiooooouuuuc')) @@ c.q
)
SELECT t.conteudo, f.id AS fonte_id, f.nome AS fonte_nome,
       coalesce(1 - (t.embedding <=> sqlc.narg(embedding)::text::vector), 0)::real AS nota
FROM candidatos
JOIN trechos_conhecimento t ON t.id = candidatos.id
CROSS JOIN consulta c
JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
JOIN versoes_conhecimento v ON v.tenant_id = t.tenant_id AND v.id = t.versao_id
WHERE t.tenant_id = sqlc.arg(tenant_id) AND f.estado <> 'arquivada' AND v.modelo_embedding = sqlc.arg(modelo_embedding)
  AND (sqlc.narg(agente_id)::uuid IS NULL OR NOT f.interno AND f.id IN (
      SELECT fa.fonte_id FROM fontes_agente fa
      WHERE fa.tenant_id = sqlc.arg(tenant_id) AND fa.agente_id = sqlc.narg(agente_id)::uuid))
  AND (sqlc.narg(cliente_id)::uuid IS NULL OR f.cliente_id = sqlc.narg(cliente_id)::uuid)
  AND (sqlc.arg(direcao)::boolean OR NOT f.restrita_direcao)
  AND (sqlc.arg(direcao)::boolean OR cardinality(f.areas) = 0 OR f.areas && sqlc.arg(areas)::text[])
  AND NOT coalesce(f.cliente_id = ANY (sqlc.arg(clientes_travados)::uuid[]), false)
  AND NOT coalesce(t.tarefa_id = ANY (sqlc.arg(tarefas_travadas)::text[]), false)
  AND (NOT sqlc.arg(so_canal)::boolean OR f.id IN (
      SELECT bc.fonte_id FROM bases_canal_conhecimento bc WHERE bc.tenant_id = sqlc.arg(tenant_id)))
  AND (sqlc.narg(fontes)::uuid[] IS NULL OR f.id = ANY (sqlc.narg(fontes)::uuid[]))
ORDER BY ts_rank_cd(to_tsvector('portuguese', translate(lower(f.nome || ' ' || t.conteudo),
    'áàâãäéèêëíìîïóòôõöúùûüç', 'aaaaaeeeeiiiiooooouuuuc')), c.q) DESC, t.id
LIMIT sqlc.arg(k);

-- name: LerDocumentosPequenos :many
-- Todos os trechos, na ordem, dos documentos de fonte_ids com até max_trechos na versão ativa. Mesmo filtro da
-- BuscarTrechos; trecho de tarefa do ClickUp fica fora: o arquivo exportado junta tarefas de clientes diferentes.
SELECT t.conteudo, f.nome AS fonte_nome,
       (1 - (t.embedding <=> sqlc.arg(embedding)::text::vector))::real AS nota
FROM trechos_conhecimento t
JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
JOIN versoes_conhecimento v ON v.tenant_id = t.tenant_id AND v.id = t.versao_id
WHERE t.tenant_id = sqlc.arg(tenant_id) AND f.estado <> 'arquivada' AND v.modelo_embedding = sqlc.arg(modelo_embedding)
  AND f.id = ANY (sqlc.arg(fonte_ids)::uuid[]) AND v.trechos <= sqlc.arg(max_trechos) AND t.tarefa_id IS NULL
  AND (sqlc.narg(agente_id)::uuid IS NULL OR NOT f.interno AND f.id IN (
      SELECT fa.fonte_id FROM fontes_agente fa
      WHERE fa.tenant_id = sqlc.arg(tenant_id) AND fa.agente_id = sqlc.narg(agente_id)::uuid))
  AND (sqlc.narg(cliente_id)::uuid IS NULL OR f.cliente_id = sqlc.narg(cliente_id)::uuid)
  AND (sqlc.arg(direcao)::boolean OR NOT f.restrita_direcao)
  AND (sqlc.arg(direcao)::boolean OR cardinality(f.areas) = 0 OR f.areas && sqlc.arg(areas)::text[])
ORDER BY f.id, t.posicao;

-- name: TemFontes :one
-- Se o agente tem alguma fonte com versão ativa (agente nulo: o tenant).
SELECT EXISTS (
    SELECT 1 FROM fontes_conhecimento f
    WHERE f.tenant_id = sqlc.arg(tenant_id) AND f.versao_ativa_id IS NOT NULL AND f.estado <> 'arquivada'
      AND (sqlc.narg(agente_id)::uuid IS NULL OR NOT f.interno AND f.id IN (
          SELECT fa.fonte_id FROM fontes_agente fa
          WHERE fa.tenant_id = sqlc.arg(tenant_id) AND fa.agente_id = sqlc.narg(agente_id)::uuid))
  AND (sqlc.narg(cliente_id)::uuid IS NULL OR f.cliente_id = sqlc.narg(cliente_id)::uuid)
  AND (sqlc.arg(direcao)::boolean OR NOT f.restrita_direcao)
  AND (sqlc.arg(direcao)::boolean OR cardinality(f.areas) = 0 OR f.areas && sqlc.arg(areas)::text[])
);

-- name: LerFontesAgente :many
-- O agente_id vem do módulo agente (agente.IDDoPapel): a tabela agentes não é deste módulo (decisão 003).
SELECT fa.fonte_id FROM fontes_agente fa
JOIN fontes_conhecimento f ON f.tenant_id = fa.tenant_id AND f.id = fa.fonte_id
WHERE fa.tenant_id = @tenant_id AND fa.agente_id = @agente_id AND f.estado <> 'arquivada' AND NOT f.interno
ORDER BY f.nome;

-- name: LimparFontesAgente :exec
-- Troca inteira: na mesma transação de VincularFontesAgente.
DELETE FROM fontes_agente WHERE tenant_id = @tenant_id AND agente_id = @agente_id;

-- name: VincularFontesAgente :execrows
-- Só vincula fonte do tenant e não arquivada: menos linhas que ids pedidos, o caso de uso desfaz a transação.
INSERT INTO fontes_agente (tenant_id, agente_id, fonte_id)
SELECT f.tenant_id, @agente_id, f.id FROM fontes_conhecimento f
WHERE f.tenant_id = @tenant_id AND f.id = ANY (@fonte_ids::uuid[]) AND f.estado <> 'arquivada' AND NOT f.interno;

-- name: ContarInternas :one
-- Quantas das fontes pedidas são material interno: vínculo com agente de atendimento é recusado (409).
SELECT count(*) FROM fontes_conhecimento WHERE tenant_id = @tenant_id AND id = ANY (@fonte_ids::uuid[]) AND interno;

-- name: GravarConsulta :one
INSERT INTO consultas_conhecimento (tenant_id, agente_id, acertos, melhor_nota, limiar, fonte_ids)
VALUES (sqlc.arg(tenant_id), sqlc.narg(agente_id), sqlc.arg(acertos), sqlc.narg(melhor_nota)::real, sqlc.arg(limiar),
        sqlc.arg(fonte_ids)::uuid[])
RETURNING id;

-- name: CopiarFontesDoAgente :execrows
-- Duplicar agente (spec 029, cenário 5): o novo consulta o mesmo material da origem, na transação do duplicar.
INSERT INTO fontes_agente (tenant_id, agente_id, fonte_id)
SELECT f.tenant_id, sqlc.arg(para)::uuid, f.fonte_id
FROM fontes_agente f
JOIN fontes_conhecimento c ON c.tenant_id = f.tenant_id AND c.id = f.fonte_id AND NOT c.interno
WHERE f.tenant_id = sqlc.arg(tenant_id) AND f.agente_id = sqlc.arg(de)::uuid
ON CONFLICT DO NOTHING;

-- name: AcertoDasConsultas :one
-- Spec 052, cenário 2: consultas gravadas (o ensaio não grava) desde a data e quantas tiveram a melhor nota no limiar.
SELECT count(*) AS total, count(*) FILTER (WHERE c.melhor_nota >= sqlc.arg(limiar)::real) AS boas
FROM consultas_conhecimento c
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.criada_em >= sqlc.arg(desde)::timestamptz
  AND (sqlc.narg(agente_id)::uuid IS NULL OR c.agente_id = sqlc.narg(agente_id)::uuid);

-- name: BuscarTrechosLiteral :many
-- Spec 091, item 1: ID do ClickUp citado na pergunta, achado como texto literal (o ID não tem significado nem vira
-- palavra no tsvector quando está numa URL). Mesmo filtro da BuscarTrechos; os padrões já vêm com % e só [0-9a-z].
SELECT t.conteudo, f.id AS fonte_id, f.nome AS fonte_nome
FROM trechos_conhecimento t
JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
JOIN versoes_conhecimento v ON v.tenant_id = t.tenant_id AND v.id = t.versao_id
WHERE t.tenant_id = sqlc.arg(tenant_id) AND f.estado <> 'arquivada' AND v.modelo_embedding = sqlc.arg(modelo_embedding)
  AND t.conteudo ILIKE ANY (sqlc.arg(padroes)::text[])
  AND (sqlc.narg(agente_id)::uuid IS NULL OR NOT f.interno AND f.id IN (
      SELECT fa.fonte_id FROM fontes_agente fa
      WHERE fa.tenant_id = sqlc.arg(tenant_id) AND fa.agente_id = sqlc.narg(agente_id)::uuid))
  AND (sqlc.narg(cliente_id)::uuid IS NULL OR f.cliente_id = sqlc.narg(cliente_id)::uuid)
  AND (sqlc.arg(direcao)::boolean OR NOT f.restrita_direcao)
  AND (sqlc.arg(direcao)::boolean OR cardinality(f.areas) = 0 OR f.areas && sqlc.arg(areas)::text[])
  AND NOT coalesce(f.cliente_id = ANY (sqlc.arg(clientes_travados)::uuid[]), false)
  AND NOT coalesce(t.tarefa_id = ANY (sqlc.arg(tarefas_travadas)::text[]), false)
ORDER BY f.nome, t.posicao
LIMIT sqlc.arg(k);

-- name: BuscarTrechosPorTarefa :many
-- Spec 091, 2ª rodada, item 1: pergunta com ID do ClickUp lê os trechos pelo tarefa_id (filtro exato, índice
-- (tenant_id, tarefa_id) da 0221, sem embedding), na ordem dos IDs da pergunta, por fonte e parte. Mesmo filtro da BuscarTrechos.
SELECT t.conteudo, t.posicao, coalesce(t.tarefa_id, '')::text AS tarefa_id, f.id AS fonte_id, f.nome AS fonte_nome
FROM trechos_conhecimento t
JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
JOIN versoes_conhecimento v ON v.tenant_id = t.tenant_id AND v.id = t.versao_id
WHERE t.tenant_id = sqlc.arg(tenant_id) AND f.estado <> 'arquivada' AND v.modelo_embedding = sqlc.arg(modelo_embedding)
  AND t.tarefa_id = ANY (sqlc.arg(ids)::text[])
  AND (sqlc.narg(agente_id)::uuid IS NULL OR NOT f.interno AND f.id IN (
      SELECT fa.fonte_id FROM fontes_agente fa
      WHERE fa.tenant_id = sqlc.arg(tenant_id) AND fa.agente_id = sqlc.narg(agente_id)::uuid))
  AND (sqlc.narg(cliente_id)::uuid IS NULL OR f.cliente_id = sqlc.narg(cliente_id)::uuid)
  AND (sqlc.arg(direcao)::boolean OR NOT f.restrita_direcao)
  AND (sqlc.arg(direcao)::boolean OR cardinality(f.areas) = 0 OR f.areas && sqlc.arg(areas)::text[])
  AND NOT coalesce(f.cliente_id = ANY (sqlc.arg(clientes_travados)::uuid[]), false)
  AND NOT coalesce(t.tarefa_id = ANY (sqlc.arg(tarefas_travadas)::text[]), false)
ORDER BY array_position(sqlc.arg(ids)::text[], t.tarefa_id), f.nome, t.posicao
LIMIT sqlc.arg(k);

-- Spec 094 (consulta estruturada do Caco): o que o módulo historico lê do acervo.

-- name: FontesDasTarefas :many
-- Para cada ID do ClickUp, as fontes não arquivadas com trecho dele na versão ativa que a pessoa da equipe pode ver:
-- os mesmos filtros de direção e área da BuscarTrechos sem agente (a equipe vê as internas). Caminho = nome_arquivo.
SELECT DISTINCT t.tarefa_id::text AS tarefa_id, f.nome AS fonte_nome, coalesce(f.nome_arquivo, '')::text AS caminho
FROM trechos_conhecimento t
JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
WHERE t.tenant_id = @tenant_id AND f.estado <> 'arquivada' AND t.tarefa_id = ANY(@ids::text[])
  AND (@direcao::boolean OR NOT f.restrita_direcao)
  AND (@direcao::boolean OR cardinality(f.areas) = 0 OR f.areas && @areas::text[])
ORDER BY 1, 2;

-- name: TarefasNoAcervo :many
-- Reconciliação (admin): por tarefa_id, se há trecho da versão ativa em fonte não arquivada, se só há em fonte
-- arquivada, e os nomes das fontes.
SELECT t.tarefa_id::text AS tarefa_id,
       bool_or(f.estado <> 'arquivada')::boolean AS ativo,
       bool_and(f.estado = 'arquivada')::boolean AS so_arquivada,
       array_agg(DISTINCT f.nome ORDER BY f.nome)::text[] AS fontes
FROM trechos_conhecimento t
JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
WHERE t.tenant_id = @tenant_id AND t.tarefa_id IS NOT NULL
GROUP BY t.tarefa_id
ORDER BY t.tarefa_id;

-- Canal do Claude (spec 099, decisão 037).

-- name: CriarTokenCanal :one
INSERT INTO tokens_canal_conhecimento (tenant_id, nome, hash, criado_por)
VALUES (sqlc.arg(tenant_id), sqlc.arg(nome), sqlc.arg(hash), sqlc.arg(criado_por))
RETURNING id, nome, criado_em, usado_em, revogado_em;

-- name: ListarTokensCanal :many
SELECT id, nome, criado_em, usado_em, revogado_em FROM tokens_canal_conhecimento
WHERE tenant_id = sqlc.arg(tenant_id) ORDER BY criado_em DESC;

-- name: RevogarTokenCanal :execrows
-- Revogar de novo não muda a data: afeta 0 linhas, e o caso de uso confere se a chave existe.
UPDATE tokens_canal_conhecimento SET revogado_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND revogado_em IS NULL;

-- name: ExisteTokenCanal :one
SELECT EXISTS (SELECT 1 FROM tokens_canal_conhecimento WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id));

-- name: UsarTokenCanal :one
-- Acha a chave não revogada pelo hash e marca o uso na mesma instrução; o tenant e o autor vêm da linha.
-- A chave vale enquanto quem a criou for admin ativo: desligar a pessoa desliga a chave dela.
UPDATE tokens_canal_conhecimento k SET usado_em = now()
WHERE k.hash = sqlc.arg(hash) AND k.revogado_em IS NULL
  AND EXISTS (SELECT 1 FROM usuarios u WHERE u.tenant_id = k.tenant_id AND u.id = k.criado_por AND u.ativo AND u.papel = 'admin')
RETURNING k.tenant_id, k.id, k.criado_por;

-- name: TravarBaseCanal :exec
-- Dois envios da mesma chave de base esperam um pelo outro: sem isso, os dois criariam fonte nova.
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(tenant_id)::uuid::text || '/' || sqlc.arg(chave)::text, 95));

-- name: LerBaseCanal :one
-- O hash é o da fonte: texto editado pela tela também conta como diferente do enviado.
SELECT b.fonte_id, f.hash_conteudo, f.estado
FROM bases_canal_conhecimento b
JOIN fontes_conhecimento f ON f.tenant_id = b.tenant_id AND f.id = b.fonte_id
WHERE b.tenant_id = sqlc.arg(tenant_id) AND b.chave = sqlc.arg(chave);

-- name: GravarBaseCanal :exec
INSERT INTO bases_canal_conhecimento (tenant_id, chave, fonte_id, hash_conteudo, token_id)
VALUES (sqlc.arg(tenant_id), sqlc.arg(chave), sqlc.arg(fonte_id), sqlc.arg(hash_conteudo), sqlc.arg(token_id))
ON CONFLICT (tenant_id, chave) DO UPDATE
SET fonte_id = excluded.fonte_id, hash_conteudo = excluded.hash_conteudo, token_id = excluded.token_id, atualizado_em = now();

-- name: MarcarAcessoFonteCanal :execrows
-- O canal só aperta: põe a marca da direção e só troca as áreas por outras já dentro das atuais (sem área, a fonte é
-- da equipe toda). Soltar é da direção, na tela. Não reindexa; 0 linhas = nada a apertar.
UPDATE fontes_conhecimento SET restrita_direcao = restrita_direcao OR sqlc.arg(restrita)::boolean, atualizada_em = now(),
    areas = CASE WHEN cardinality(areas) = 0 OR cardinality(sqlc.arg(areas)::text[]) > 0 AND sqlc.arg(areas)::text[] <@ areas
        THEN sqlc.arg(areas)::text[] ELSE areas END
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND estado <> 'arquivada'
  AND (sqlc.arg(restrita)::boolean AND NOT restrita_direcao
       OR areas <> sqlc.arg(areas)::text[]
          AND (cardinality(areas) = 0 OR cardinality(sqlc.arg(areas)::text[]) > 0 AND sqlc.arg(areas)::text[] <@ areas));

-- name: ListarBasesCanal :many
-- Uma linha por base, com o estado da fonte e os trechos da versão ativa; a mais recente primeiro.
SELECT b.chave, f.nome, b.fonte_id, f.hash_conteudo, f.estado, coalesce(v.trechos, 0)::integer AS trechos, b.atualizado_em
FROM bases_canal_conhecimento b
JOIN fontes_conhecimento f ON f.tenant_id = b.tenant_id AND f.id = b.fonte_id
LEFT JOIN versoes_conhecimento v ON v.tenant_id = f.tenant_id AND v.id = f.versao_ativa_id
WHERE b.tenant_id = sqlc.arg(tenant_id)
ORDER BY b.atualizado_em DESC;

-- name: ChavesDasFontesCanal :many
-- Nome da fonte → chave da base, para a consulta devolver a chave de cada trecho.
SELECT b.chave, f.nome FROM bases_canal_conhecimento b
JOIN fontes_conhecimento f ON f.tenant_id = b.tenant_id AND f.id = b.fonte_id
WHERE b.tenant_id = sqlc.arg(tenant_id) AND f.estado <> 'arquivada';

-- name: SugerirConhecimento :one
-- A mesma correção de duas pessoas é uma proposta só (spec 112, item 9): a segunda entra em outros_autores, e a mensagem dela, em
-- outras_mensagens.
INSERT INTO conhecimentos_propostos AS p (tenant_id, pergunta, pergunta_chave, resposta_dada, resposta_sugerida, resposta_chave, autor_id, mensagem_id)
VALUES (sqlc.arg(tenant_id), sqlc.arg(pergunta), sqlc.arg(pergunta_chave), sqlc.arg(resposta_dada), sqlc.arg(resposta_sugerida),
        sqlc.arg(resposta_chave), sqlc.arg(autor_id), sqlc.narg(mensagem_id))
ON CONFLICT (tenant_id, pergunta_chave, resposta_chave) WHERE estado = 'proposta' DO UPDATE
SET outros_autores = CASE WHEN p.autor_id = excluded.autor_id OR excluded.autor_id = ANY (p.outros_autores) THEN p.outros_autores
        ELSE array_append(p.outros_autores, excluded.autor_id) END,
    outras_mensagens = CASE WHEN excluded.mensagem_id IS NULL OR p.mensagem_id = excluded.mensagem_id OR excluded.mensagem_id = ANY (p.outras_mensagens)
        THEN p.outras_mensagens ELSE array_append(p.outras_mensagens, excluded.mensagem_id) END, atualizado_em = now()
RETURNING id, (xmax = 0)::boolean AS nova;

-- name: RetirarSugestao :exec
-- Reavaliar a mesma resposta do Caco troca a sugestão anterior da pessoa; a que outra pessoa também fez fica, e a que veio
-- igual de novo (@manter é a chave dela) também, para a direção não receber o mesmo recado. A que fica, por outra pessoa ou outra
-- mensagem, solta esta; a que a direção aprovou para si não, que o 👍 ainda a desfaz (RetirarEnsinamento).
WITH solta AS (
    UPDATE conhecimentos_propostos o
    SET mensagem_id = CASE WHEN o.mensagem_id = @mensagem_id::uuid THEN o.outras_mensagens[1] ELSE o.mensagem_id END,
        outras_mensagens = CASE WHEN o.mensagem_id = @mensagem_id::uuid THEN o.outras_mensagens[2:] ELSE array_remove(o.outras_mensagens, @mensagem_id::uuid) END
    WHERE o.tenant_id = @tenant_id AND o.resposta_chave <> @manter
      AND (@mensagem_id::uuid = ANY (o.outras_mensagens) OR o.mensagem_id = @mensagem_id::uuid AND o.autor_id IS DISTINCT FROM o.decidido_por
          AND NOT (o.estado = 'proposta' AND o.autor_id = @autor_id AND o.outros_autores = '{}' AND o.outras_mensagens = '{}'))
)
DELETE FROM conhecimentos_propostos p
WHERE p.tenant_id = @tenant_id AND p.autor_id = @autor_id AND p.mensagem_id = @mensagem_id AND p.estado = 'proposta' AND p.outros_autores = '{}'
  AND p.outras_mensagens = '{}' AND p.resposta_chave <> @manter;

-- name: EnsinouPelaMensagem :one
-- Antes da trava das correções: a avaliação comum, sem nada no ar para retirar, não mexe na FAQ.
SELECT EXISTS (SELECT 1 FROM conhecimentos_propostos
    WHERE tenant_id = @tenant_id AND estado = 'aprovada' AND mensagem_id = @mensagem_id
      AND autor_id = @quem AND decidido_por = @quem AND outros_autores = '{}');

-- name: RetirarEnsinamento :many
-- Reavaliar tira do ar o que a própria pessoa ensinou e aprovou por esta resposta do Caco; o que outra também ensinou fica.
UPDATE conhecimentos_propostos SET estado = 'substituida', atualizado_em = now()
WHERE tenant_id = @tenant_id AND estado = 'aprovada' AND mensagem_id = @mensagem_id
  AND autor_id = @quem AND decidido_por = @quem AND outros_autores = '{}'
RETURNING pergunta;

-- name: DevolverSubstituido :exec
-- Retirada a correção desta resposta, volta ao ar o que ela, ou a anterior da mesma resposta, tinha tirado: no prazo, sem outra que já
-- responda à pergunta e uma só por pergunta (spec 116, item 28).
UPDATE conhecimentos_propostos p SET estado = 'aprovada', substituido_por = NULL, atualizado_em = now()
WHERE p.tenant_id = @tenant_id AND p.id IN (
    SELECT DISTINCT ON (o.pergunta_chave) o.id FROM conhecimentos_propostos o
    JOIN conhecimentos_propostos c ON c.tenant_id = o.tenant_id AND c.id = o.substituido_por
    WHERE o.tenant_id = @tenant_id AND o.estado = 'substituida' AND o.mensagem_id IS DISTINCT FROM @mensagem_id
      AND c.mensagem_id = @mensagem_id AND c.autor_id = @quem AND c.decidido_por = @quem
      AND (o.vale_ate IS NULL OR o.vale_ate >= (now() AT TIME ZONE 'America/Sao_Paulo')::date)
      AND NOT EXISTS (SELECT 1 FROM conhecimentos_propostos v
          WHERE v.tenant_id = o.tenant_id AND v.estado = 'aprovada' AND v.pergunta_chave = o.pergunta_chave)
    ORDER BY o.pergunta_chave, o.atualizado_em DESC, o.id DESC);

-- name: MensagensSemEnsinamento :many
-- As respostas do Caco cuja correção, com as palavras de quem corrigiu, não vale nem espera decisão; a reavaliada tem mais de uma.
SELECT m.id::uuid AS mensagem_id FROM conhecimentos_propostos p CROSS JOIN LATERAL unnest(array_append(p.outras_mensagens, p.mensagem_id)) AS m (id)
WHERE p.tenant_id = @tenant_id AND m.id IS NOT NULL
GROUP BY m.id HAVING NOT bool_or(p.estado = 'proposta' OR (p.estado = 'aprovada' AND p.resposta = p.resposta_sugerida));

-- name: ListarPropostas :many
-- A fila é o que espera decisão (proposta e vencida); o histórico, o resto.
SELECT * FROM conhecimentos_propostos
WHERE tenant_id = @tenant_id AND (estado IN ('proposta', 'vencida')) <> @historico::boolean
ORDER BY atualizado_em DESC, id DESC LIMIT 200;

-- name: LerProposta :one
SELECT * FROM conhecimentos_propostos WHERE tenant_id = @tenant_id AND id = @id;

-- name: TravarCorrecoes :exec
-- Uma mudança por vez na FAQ das correções de cada escritório.
SELECT pg_advisory_xact_lock(hashtextextended('correcoes-caco:' || sqlc.arg(tenant_id)::uuid::text, 0));

-- name: FonteDasCorrecoes :one
SELECT id, texto FROM fontes_conhecimento
WHERE tenant_id = @tenant_id AND nome = @nome AND tipo = 'faq' AND estado <> 'arquivada' FOR UPDATE;

-- name: EnsinamentosVigentes :many
SELECT pergunta, pergunta_chave, resposta FROM conhecimentos_propostos
WHERE tenant_id = @tenant_id AND estado = 'aprovada' ORDER BY id;

-- name: AdotarPares :exec
-- Os pares da FAQ que a tabela não conhece: os de antes da spec 112 e os que a direção mudou na tela.
INSERT INTO conhecimentos_propostos (tenant_id, pergunta, pergunta_chave, resposta_sugerida, resposta_chave, resposta, estado)
SELECT @tenant_id, unnest(@perguntas::text[]), unnest(@chaves::text[]), unnest(@respostas::text[]), unnest(@respostas_chaves::text[]),
       unnest(@respostas::text[]), 'aprovada';

-- name: SubstituirEnsinamentos :many
UPDATE conhecimentos_propostos SET estado = 'substituida', substituido_por = sqlc.narg(por), atualizado_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND estado IN ('aprovada', 'vencida') AND pergunta_chave = ANY (sqlc.arg(chaves)::text[])
  AND id IS DISTINCT FROM sqlc.narg(por)
RETURNING id, pergunta, pergunta_chave;

-- name: AprovarProposta :execrows
UPDATE conhecimentos_propostos
SET estado = 'aprovada', pergunta = @pergunta, pergunta_chave = @pergunta_chave, resposta = @resposta, vale_ate = sqlc.narg(vale_ate),
    decidido_por = @por, decidido_em = now(), motivo = '', atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado IN ('proposta', 'vencida');

-- name: RecusarProposta :execrows
UPDATE conhecimentos_propostos
SET estado = 'recusada', motivo = @motivo, decidido_por = @por, decidido_em = now(), atualizado_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado IN ('proposta', 'vencida');

-- name: TenantsComVencidos :many
-- Cruza escritórios de propósito: é a lista do job, só ids.
SELECT DISTINCT tenant_id FROM conhecimentos_propostos
WHERE estado = 'aprovada' AND vale_ate < (now() AT TIME ZONE 'America/Sao_Paulo')::date;

-- name: VencerEnsinamentos :many
UPDATE conhecimentos_propostos SET estado = 'vencida', atualizado_em = now()
WHERE tenant_id = @tenant_id AND estado = 'aprovada' AND vale_ate < (now() AT TIME ZONE 'America/Sao_Paulo')::date
RETURNING id, pergunta;

-- name: TirarDaVersaoNoAr :exec
-- O substituído e o vencido param de responder na hora, sem esperar a indexação, que pode falhar. O hash vazio faz o
-- mesmo texto ser indexado de novo se voltar.
WITH f AS (
    SELECT x.id AS fonte, x.versao_ativa_id AS versao FROM fontes_conhecimento x
    WHERE x.tenant_id = @tenant_id AND x.id = @fonte_id AND x.versao_ativa_id IS NOT NULL
), tirados AS (
    DELETE FROM trechos_conhecimento t USING f
    WHERE t.tenant_id = @tenant_id AND t.fonte_id = f.fonte AND t.versao_id = f.versao
      AND EXISTS (SELECT 1 FROM unnest(@perguntas::text[]) p WHERE starts_with(t.conteudo, 'Pergunta: ' || p || E'\nResposta: '))
)
UPDATE versoes_conhecimento v SET hash_conteudo = '' FROM f WHERE v.tenant_id = @tenant_id AND v.id = f.versao;

-- name: ListarSemLeitura :many
-- Cruza escritórios de propósito: é a lista do reler-sem-texto, só ids.
SELECT tenant_id, id FROM fontes_conhecimento
WHERE estado IN ('sem_texto', 'falhou', 'sem_credencial') ORDER BY criada_em;

-- name: OrigensNoDrive :many
SELECT f.nome, a.arquivo_id, coalesce(a.caminho, '')::text AS caminho
FROM drive_arquivos a
JOIN fontes_conhecimento f ON f.tenant_id = a.tenant_id AND f.id = a.fonte_id
WHERE a.tenant_id = @tenant_id AND f.nome = ANY(@nomes::text[]) AND f.estado <> 'arquivada';

-- name: AdminMaisAntigo :one
SELECT id FROM usuarios WHERE tenant_id = @tenant_id AND papel = 'admin' AND ativo ORDER BY criado_em LIMIT 1;

-- name: AdminsAtivos :many
SELECT id FROM usuarios WHERE tenant_id = @tenant_id AND papel = 'admin' AND ativo ORDER BY criado_em;

-- name: TemFonteRestrita :one
-- Só da direção ou de uma área: o que veio dela nem toda a equipe pode ler.
SELECT EXISTS (SELECT 1 FROM fontes_conhecimento WHERE tenant_id = @tenant_id AND nome = ANY(@nomes::text[]) AND (restrita_direcao OR cardinality(areas) > 0));

-- name: TemTarefaRestrita :one
-- Diz se a base tem texto de tarefa do ClickUp numa fonte de área ou só da direção (spec 116, item 29).
SELECT EXISTS (SELECT 1 FROM fontes_conhecimento f
               JOIN trechos_conhecimento t ON t.tenant_id = f.tenant_id AND t.versao_id = f.versao_ativa_id AND t.tarefa_id IS NOT NULL
               WHERE f.tenant_id = @tenant_id AND f.estado <> 'arquivada' AND (f.restrita_direcao OR cardinality(f.areas) > 0));

-- name: PastaDoRemetente :one
SELECT id FROM clientes WHERE tenant_id = @tenant_id AND arquivado_em IS NULL AND lower(email) = @email::text LIMIT 1;

-- name: LigarFonteAoCliente :exec
UPDATE fontes_conhecimento SET cliente_id = @cliente_id WHERE tenant_id = @tenant_id AND id = @id;
