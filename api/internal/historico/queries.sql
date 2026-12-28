-- Spec 094. Dono: historico. Só as tabelas do módulo (decisão 003:19); toda query filtra tenant_id.
-- O predicado de permissão (spec 094, "Permissões") se repete em cada consulta de registros: admin vê tudo do
-- próprio tenant; os outros, só o registro em que todas as dimensões valem e que não está a revisar. Dimensão
-- nao_identificada, ou registro sem linha de permissão (LEFT JOIN nulo), é restrito.

-- ---------------------------------------------------------------- fotografias

-- name: TravarCargaDoTenant :exec
-- Uma carga ativa por escritório: segura até o fim da transação.
SELECT pg_advisory_xact_lock(hashtextextended('historico-carga:' || sqlc.arg(tenant_id)::uuid::text, 0));

-- name: CriarFotografia :one
-- Idempotente pelo sha256: o mesmo arquivo de novo não devolve linha (ler com LerFotografiaPorSha256). O caminho do
-- original é relativo ao diretório de mídia: <tenant>/historico-original/<fotografia>.
WITH novo AS (SELECT uuidv7() AS id)
INSERT INTO fotografias_historicas (tenant_id, id, fonte, entidade, nome_arquivo, drive_arquivo_id, md5, sha256,
    tamanho_bytes, linhas, ids_distintos, inventario, caminho_original, carregada_por, chave_idempotencia)
SELECT @tenant_id, novo.id, @fonte, @entidade, @nome_arquivo, sqlc.narg(drive_arquivo_id), @md5, @sha256,
    @tamanho_bytes, @linhas, @ids_distintos, @inventario,
    sqlc.arg(tenant_id)::uuid::text || '/historico-original/' || novo.id::text,
    sqlc.narg(carregada_por), sqlc.narg(chave_idempotencia)
FROM novo
ON CONFLICT (tenant_id, sha256) DO NOTHING
RETURNING *;

-- name: LerFotografiaPorSha256 :one
SELECT * FROM fotografias_historicas WHERE tenant_id = @tenant_id AND sha256 = @sha256;

-- name: LerFotografiaPorChave :one
SELECT * FROM fotografias_historicas WHERE tenant_id = @tenant_id AND chave_idempotencia = @chave_idempotencia;

-- name: LerFotografia :one
SELECT * FROM fotografias_historicas WHERE tenant_id = @tenant_id AND id = @id;

-- name: ListarFotografias :many
SELECT * FROM fotografias_historicas WHERE tenant_id = @tenant_id ORDER BY carregada_em DESC, id DESC;

-- name: DecidirFotografia :one
-- Validar ou rejeitar só a que ainda está carregada (update condicional); sem linha = já decidida ou não existe.
UPDATE fotografias_historicas
SET estado = @estado, motivo = sqlc.narg(motivo), validada_por = sqlc.narg(validada_por), validada_em = now()
WHERE tenant_id = @tenant_id AND id = @id AND estado = 'carregada' AND @estado::text IN ('validada', 'rejeitada')
RETURNING *;

-- name: TornarReferencia :execrows
-- Troca a referência num só comando (o índice único parcial confere no fim do comando). 0 linhas: a escolhida não
-- existe ou não está validada.
UPDATE fotografias_historicas f
SET referencia = (f.id = @id)
WHERE f.tenant_id = @tenant_id AND f.fonte = @fonte AND f.entidade = @entidade AND (f.referencia OR f.id = @id)
    AND EXISTS (SELECT 1 FROM fotografias_historicas e
        WHERE e.tenant_id = @tenant_id AND e.id = @id AND e.fonte = @fonte AND e.entidade = @entidade
            AND e.estado = 'validada');

-- name: FotografiaReferencia :one
SELECT * FROM fotografias_historicas
WHERE tenant_id = @tenant_id AND fonte = @fonte AND entidade = @entidade AND referencia AND estado = 'validada';

-- ---------------------------------------------------------------- carga

-- name: InserirRegistrosHistoricos :copyfrom
INSERT INTO registros_historicos_clickup (tenant_id, fotografia_id, id_externo, linha, dados, hmac_linha_original,
    chave_hmac_versao, hash_linha, campos_sanitizados, campos_ausentes, a_revisar, titulo, espaco, pasta, lista, status_historico,
    prioridade_historica, inicio_texto, inicio_em, prazo_texto, prazo_em, arquivada_historico, metadados_parciais,
    link_original, fonte_origem, validacao_operacional, responsaveis)
VALUES (@tenant_id, @fotografia_id, @id_externo, @linha, @dados, @hmac_linha_original, @chave_hmac_versao,
    @hash_linha, @campos_sanitizados, @campos_ausentes, @a_revisar, @titulo, @espaco, @pasta, @lista, @status_historico,
    @prioridade_historica, @inicio_texto, @inicio_em, @prazo_texto, @prazo_em, @arquivada_historico,
    @metadados_parciais, @link_original, @fonte_origem, @validacao_operacional, @responsaveis);

-- name: InserirPermissoesHistoricas :copyfrom
INSERT INTO permissoes_registros_historicos (tenant_id, fotografia_id, id_externo, espaco_estado, espaco_id,
    area_estado, areas, cliente_estado, cliente_id, direcao_estado, restrita_direcao, a_revisar)
VALUES (@tenant_id, @fotografia_id, @id_externo, @espaco_estado, @espaco_id, @area_estado, @areas, @cliente_estado,
    @cliente_id, @direcao_estado, @restrita_direcao, @a_revisar);

-- ---------------------------------------------------------------- consulta

-- name: ContarRegistrosHistoricos :one
-- total (IDs distintos) tem de bater com linhas; a assinatura é o sha256 dos pares id_externo:hash_linha contados.
SELECT count(DISTINCT r.id_externo)::bigint AS total, count(*)::bigint AS linhas,
    encode(sha256(convert_to(coalesce(
        string_agg(r.id_externo || ':' || r.hash_linha, ',' ORDER BY r.id_externo), ''), 'UTF8')), 'hex')::text
        AS assinatura
FROM registros_historicos_clickup r
LEFT JOIN permissoes_registros_historicos p
    ON p.tenant_id = r.tenant_id AND p.fotografia_id = r.fotografia_id AND p.id_externo = r.id_externo
WHERE r.tenant_id = @tenant_id AND r.fotografia_id = @fotografia_id
    AND (sqlc.arg(eh_admin)::boolean OR (
        p.tenant_id IS NOT NULL AND NOT p.a_revisar
        AND (p.espaco_estado = 'liberada_admin'
            OR (p.espaco_estado = 'identificada' AND p.espaco_id = ANY(sqlc.arg(espacos_visiveis)::uuid[])))
        AND (p.area_estado = 'liberada_admin'
            OR (p.area_estado = 'identificada' AND p.areas && sqlc.arg(areas_usuario)::text[]))
        AND (p.cliente_estado = 'liberada_admin' OR (p.cliente_estado = 'identificada'
            AND p.cliente_id = ANY(sqlc.arg(clientes_validos)::uuid[])))
        AND (p.cliente_id IS NULL OR p.cliente_id <> ALL(coalesce(sqlc.arg(clientes_travados)::uuid[], '{}')))
        AND (p.direcao_estado = 'liberada_admin' OR (p.direcao_estado = 'identificada' AND NOT p.restrita_direcao))))
    AND (sqlc.narg(espacos)::text[] IS NULL OR r.espaco = ANY(sqlc.narg(espacos)::text[]))
    AND (sqlc.narg(pastas)::text[] IS NULL OR r.pasta = ANY(sqlc.narg(pastas)::text[]))
    AND (sqlc.narg(listas)::text[] IS NULL OR r.lista = ANY(sqlc.narg(listas)::text[]))
    AND (sqlc.narg(status)::text[] IS NULL OR r.status_historico = ANY(sqlc.narg(status)::text[]))
    AND (sqlc.narg(prioridades)::text[] IS NULL OR r.prioridade_historica = ANY(sqlc.narg(prioridades)::text[]))
    AND (sqlc.narg(arquivada)::text[] IS NULL OR r.arquivada_historico = ANY(sqlc.narg(arquivada)::text[]))
    AND (sqlc.narg(validacao)::text[] IS NULL OR r.validacao_operacional = ANY(sqlc.narg(validacao)::text[]))
    AND (sqlc.narg(responsaveis)::text[] IS NULL OR r.responsaveis && sqlc.narg(responsaveis)::text[])
    AND (sqlc.narg(situacao_responsaveis)::text[] IS NULL OR (CASE
            WHEN r.responsaveis IS NULL THEN 'nulo'
            WHEN cardinality(r.responsaveis) = 0 THEN 'lista_vazia'
            ELSE 'com_responsavel' END) = ANY(sqlc.narg(situacao_responsaveis)::text[]))
    AND (sqlc.narg(situacao_prazo)::text[] IS NULL OR (CASE
            WHEN r.prazo_em IS NOT NULL THEN 'valido'
            WHEN r.prazo_texto IS NULL THEN 'nulo'
            ELSE 'texto_nao_data' END) = ANY(sqlc.narg(situacao_prazo)::text[]))
    AND (sqlc.narg(prazo_de)::timestamptz IS NULL OR r.prazo_em >= sqlc.narg(prazo_de)::timestamptz)
    AND (sqlc.narg(prazo_ate)::timestamptz IS NULL OR r.prazo_em < sqlc.narg(prazo_ate)::timestamptz)
    AND (sqlc.narg(inicio_de)::timestamptz IS NULL OR r.inicio_em >= sqlc.narg(inicio_de)::timestamptz)
    AND (sqlc.narg(inicio_ate)::timestamptz IS NULL OR r.inicio_em < sqlc.narg(inicio_ate)::timestamptz)
    AND (sqlc.narg(ids)::text[] IS NULL OR r.id_externo = ANY(sqlc.narg(ids)::text[]));

-- name: AgruparRegistrosHistoricos :many
-- dimensao: espaco, pasta, lista, status, prioridade, responsavel, situacao_prazo, mes_prazo, validacao_operacional.
-- tipo distingue as lacunas: valor (chave preenchida), nulo, lista_vazia (responsável), texto_nao_data (mes_prazo);
-- fora de valor, a chave vem ''.
-- Por responsável um registro conta uma vez em cada pessoa (multiValor): grafias e pessoas são pares paralelos
-- (grafia crua do arquivo -> rótulo da pessoa) montados no Go só com o que a pessoa vê; grafia sem par fica como veio.
SELECT coalesce(g.chave, '')::text AS chave, g.tipo::text AS tipo, count(DISTINCT r.id_externo)::bigint AS total
FROM registros_historicos_clickup r
LEFT JOIN permissoes_registros_historicos p
    ON p.tenant_id = r.tenant_id AND p.fotografia_id = r.fotografia_id AND p.id_externo = r.id_externo
CROSS JOIN LATERAL (
    SELECT coalesce((sqlc.arg(pessoas)::text[])[array_position(sqlc.arg(grafias)::text[], u.v)], u.v) AS chave,
        CASE WHEN u.v IS NULL THEN 'nulo' ELSE 'valor' END AS tipo
    FROM unnest(r.responsaveis) AS u (v)
    WHERE sqlc.arg(dimensao)::text = 'responsavel'
    UNION ALL
    SELECT NULL, CASE WHEN r.responsaveis IS NULL THEN 'nulo' ELSE 'lista_vazia' END
    WHERE sqlc.arg(dimensao)::text = 'responsavel' AND coalesce(cardinality(r.responsaveis), 0) = 0
    UNION ALL
    SELECT d.chave, CASE
            WHEN d.chave IS NOT NULL THEN 'valor'
            WHEN sqlc.arg(dimensao)::text = 'mes_prazo' AND r.prazo_texto IS NOT NULL THEN 'texto_nao_data'
            ELSE 'nulo' END
    FROM (SELECT CASE sqlc.arg(dimensao)::text
            WHEN 'espaco' THEN r.espaco
            WHEN 'pasta' THEN r.pasta
            WHEN 'lista' THEN r.lista
            WHEN 'status' THEN r.status_historico
            WHEN 'prioridade' THEN r.prioridade_historica
            WHEN 'validacao_operacional' THEN r.validacao_operacional
            WHEN 'situacao_prazo' THEN CASE
                WHEN r.prazo_em IS NOT NULL THEN 'valido'
                WHEN r.prazo_texto IS NULL THEN 'nulo'
                ELSE 'texto_nao_data' END
            WHEN 'mes_prazo' THEN to_char(r.prazo_em AT TIME ZONE 'America/Sao_Paulo', 'YYYY-MM')
            END AS chave) AS d
    WHERE sqlc.arg(dimensao)::text <> 'responsavel'
) AS g
WHERE r.tenant_id = @tenant_id AND r.fotografia_id = @fotografia_id
    AND (sqlc.arg(eh_admin)::boolean OR (
        p.tenant_id IS NOT NULL AND NOT p.a_revisar
        AND (p.espaco_estado = 'liberada_admin'
            OR (p.espaco_estado = 'identificada' AND p.espaco_id = ANY(sqlc.arg(espacos_visiveis)::uuid[])))
        AND (p.area_estado = 'liberada_admin'
            OR (p.area_estado = 'identificada' AND p.areas && sqlc.arg(areas_usuario)::text[]))
        AND (p.cliente_estado = 'liberada_admin' OR (p.cliente_estado = 'identificada'
            AND p.cliente_id = ANY(sqlc.arg(clientes_validos)::uuid[])))
        AND (p.cliente_id IS NULL OR p.cliente_id <> ALL(coalesce(sqlc.arg(clientes_travados)::uuid[], '{}')))
        AND (p.direcao_estado = 'liberada_admin' OR (p.direcao_estado = 'identificada' AND NOT p.restrita_direcao))))
    AND (sqlc.narg(espacos)::text[] IS NULL OR r.espaco = ANY(sqlc.narg(espacos)::text[]))
    AND (sqlc.narg(pastas)::text[] IS NULL OR r.pasta = ANY(sqlc.narg(pastas)::text[]))
    AND (sqlc.narg(listas)::text[] IS NULL OR r.lista = ANY(sqlc.narg(listas)::text[]))
    AND (sqlc.narg(status)::text[] IS NULL OR r.status_historico = ANY(sqlc.narg(status)::text[]))
    AND (sqlc.narg(prioridades)::text[] IS NULL OR r.prioridade_historica = ANY(sqlc.narg(prioridades)::text[]))
    AND (sqlc.narg(arquivada)::text[] IS NULL OR r.arquivada_historico = ANY(sqlc.narg(arquivada)::text[]))
    AND (sqlc.narg(validacao)::text[] IS NULL OR r.validacao_operacional = ANY(sqlc.narg(validacao)::text[]))
    AND (sqlc.narg(responsaveis)::text[] IS NULL OR r.responsaveis && sqlc.narg(responsaveis)::text[])
    AND (sqlc.narg(situacao_responsaveis)::text[] IS NULL OR (CASE
            WHEN r.responsaveis IS NULL THEN 'nulo'
            WHEN cardinality(r.responsaveis) = 0 THEN 'lista_vazia'
            ELSE 'com_responsavel' END) = ANY(sqlc.narg(situacao_responsaveis)::text[]))
    AND (sqlc.narg(situacao_prazo)::text[] IS NULL OR (CASE
            WHEN r.prazo_em IS NOT NULL THEN 'valido'
            WHEN r.prazo_texto IS NULL THEN 'nulo'
            ELSE 'texto_nao_data' END) = ANY(sqlc.narg(situacao_prazo)::text[]))
    AND (sqlc.narg(prazo_de)::timestamptz IS NULL OR r.prazo_em >= sqlc.narg(prazo_de)::timestamptz)
    AND (sqlc.narg(prazo_ate)::timestamptz IS NULL OR r.prazo_em < sqlc.narg(prazo_ate)::timestamptz)
    AND (sqlc.narg(inicio_de)::timestamptz IS NULL OR r.inicio_em >= sqlc.narg(inicio_de)::timestamptz)
    AND (sqlc.narg(inicio_ate)::timestamptz IS NULL OR r.inicio_em < sqlc.narg(inicio_ate)::timestamptz)
    AND (sqlc.narg(ids)::text[] IS NULL OR r.id_externo = ANY(sqlc.narg(ids)::text[]))
GROUP BY g.chave, g.tipo
ORDER BY g.tipo, g.chave COLLATE "C";

-- name: ListarRegistrosHistoricos :many
-- Keyset por (chave, linha), comparação em COLLATE "C". ordenar: linha (padrão), id ou prazo (sem data vai por
-- último, '~'). Primeira página: ultima_chave '' e ultima_linha 0.
SELECT r.id_externo, r.linha, r.titulo, r.espaco, r.pasta, r.lista, r.status_historico, r.prioridade_historica,
    r.inicio_texto, r.inicio_em, r.prazo_texto, r.prazo_em, r.arquivada_historico, r.responsaveis,
    r.validacao_operacional, r.link_original, r.fonte_origem, r.hash_linha, r.campos_ausentes,
    k.chave::text AS chave
FROM registros_historicos_clickup r
LEFT JOIN permissoes_registros_historicos p
    ON p.tenant_id = r.tenant_id AND p.fotografia_id = r.fotografia_id AND p.id_externo = r.id_externo
CROSS JOIN LATERAL (SELECT (CASE sqlc.arg(ordenar)::text
        WHEN 'id' THEN r.id_externo
        WHEN 'prazo' THEN coalesce(to_char(r.prazo_em AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS'), '~')
        ELSE lpad(r.linha::text, 10, '0') END) COLLATE "C" AS chave) AS k
WHERE r.tenant_id = @tenant_id AND r.fotografia_id = @fotografia_id
    AND (sqlc.arg(eh_admin)::boolean OR (
        p.tenant_id IS NOT NULL AND NOT p.a_revisar
        AND (p.espaco_estado = 'liberada_admin'
            OR (p.espaco_estado = 'identificada' AND p.espaco_id = ANY(sqlc.arg(espacos_visiveis)::uuid[])))
        AND (p.area_estado = 'liberada_admin'
            OR (p.area_estado = 'identificada' AND p.areas && sqlc.arg(areas_usuario)::text[]))
        AND (p.cliente_estado = 'liberada_admin' OR (p.cliente_estado = 'identificada'
            AND p.cliente_id = ANY(sqlc.arg(clientes_validos)::uuid[])))
        AND (p.cliente_id IS NULL OR p.cliente_id <> ALL(coalesce(sqlc.arg(clientes_travados)::uuid[], '{}')))
        AND (p.direcao_estado = 'liberada_admin' OR (p.direcao_estado = 'identificada' AND NOT p.restrita_direcao))))
    AND (sqlc.narg(espacos)::text[] IS NULL OR r.espaco = ANY(sqlc.narg(espacos)::text[]))
    AND (sqlc.narg(pastas)::text[] IS NULL OR r.pasta = ANY(sqlc.narg(pastas)::text[]))
    AND (sqlc.narg(listas)::text[] IS NULL OR r.lista = ANY(sqlc.narg(listas)::text[]))
    AND (sqlc.narg(status)::text[] IS NULL OR r.status_historico = ANY(sqlc.narg(status)::text[]))
    AND (sqlc.narg(prioridades)::text[] IS NULL OR r.prioridade_historica = ANY(sqlc.narg(prioridades)::text[]))
    AND (sqlc.narg(arquivada)::text[] IS NULL OR r.arquivada_historico = ANY(sqlc.narg(arquivada)::text[]))
    AND (sqlc.narg(validacao)::text[] IS NULL OR r.validacao_operacional = ANY(sqlc.narg(validacao)::text[]))
    AND (sqlc.narg(responsaveis)::text[] IS NULL OR r.responsaveis && sqlc.narg(responsaveis)::text[])
    AND (sqlc.narg(situacao_responsaveis)::text[] IS NULL OR (CASE
            WHEN r.responsaveis IS NULL THEN 'nulo'
            WHEN cardinality(r.responsaveis) = 0 THEN 'lista_vazia'
            ELSE 'com_responsavel' END) = ANY(sqlc.narg(situacao_responsaveis)::text[]))
    AND (sqlc.narg(situacao_prazo)::text[] IS NULL OR (CASE
            WHEN r.prazo_em IS NOT NULL THEN 'valido'
            WHEN r.prazo_texto IS NULL THEN 'nulo'
            ELSE 'texto_nao_data' END) = ANY(sqlc.narg(situacao_prazo)::text[]))
    AND (sqlc.narg(prazo_de)::timestamptz IS NULL OR r.prazo_em >= sqlc.narg(prazo_de)::timestamptz)
    AND (sqlc.narg(prazo_ate)::timestamptz IS NULL OR r.prazo_em < sqlc.narg(prazo_ate)::timestamptz)
    AND (sqlc.narg(inicio_de)::timestamptz IS NULL OR r.inicio_em >= sqlc.narg(inicio_de)::timestamptz)
    AND (sqlc.narg(inicio_ate)::timestamptz IS NULL OR r.inicio_em < sqlc.narg(inicio_ate)::timestamptz)
    AND (sqlc.narg(ids)::text[] IS NULL OR r.id_externo = ANY(sqlc.narg(ids)::text[]))
    AND (k.chave, r.linha) > (sqlc.arg(ultima_chave)::text COLLATE "C", sqlc.arg(ultima_linha)::integer)
ORDER BY k.chave, r.linha
LIMIT sqlc.arg(limite)::integer;

-- name: ValoresDosFiltrosHistoricos :many
-- Candidatos de cada filtro de texto, só entre os registros que a pessoa vê.
SELECT v.dimensao::text AS dimensao, v.valor::text AS valor, count(DISTINCT r.id_externo)::bigint AS total
FROM registros_historicos_clickup r
LEFT JOIN permissoes_registros_historicos p
    ON p.tenant_id = r.tenant_id AND p.fotografia_id = r.fotografia_id AND p.id_externo = r.id_externo
CROSS JOIN LATERAL (
    SELECT (ARRAY['espaco', 'pasta', 'lista', 'status', 'prioridade', 'arquivada', 'validacao_operacional']::text[]
            || array_fill('responsavel'::text, ARRAY[coalesce(cardinality(r.responsaveis), 0)]))[i.n] AS dimensao,
        (ARRAY[r.espaco, r.pasta, r.lista, r.status_historico, r.prioridade_historica, r.arquivada_historico,
            r.validacao_operacional]::text[] || coalesce(r.responsaveis, '{}'::text[]))[i.n] AS valor
    FROM generate_series(1, 7 + coalesce(cardinality(r.responsaveis), 0)) AS i (n)
) AS v
WHERE r.tenant_id = @tenant_id AND r.fotografia_id = @fotografia_id
    AND (sqlc.arg(eh_admin)::boolean OR (
        p.tenant_id IS NOT NULL AND NOT p.a_revisar
        AND (p.espaco_estado = 'liberada_admin'
            OR (p.espaco_estado = 'identificada' AND p.espaco_id = ANY(sqlc.arg(espacos_visiveis)::uuid[])))
        AND (p.area_estado = 'liberada_admin'
            OR (p.area_estado = 'identificada' AND p.areas && sqlc.arg(areas_usuario)::text[]))
        AND (p.cliente_estado = 'liberada_admin' OR (p.cliente_estado = 'identificada'
            AND p.cliente_id = ANY(sqlc.arg(clientes_validos)::uuid[])))
        AND (p.cliente_id IS NULL OR p.cliente_id <> ALL(coalesce(sqlc.arg(clientes_travados)::uuid[], '{}')))
        AND (p.direcao_estado = 'liberada_admin' OR (p.direcao_estado = 'identificada' AND NOT p.restrita_direcao))))
    AND v.valor IS NOT NULL
GROUP BY v.dimensao, v.valor
ORDER BY v.dimensao, v.valor COLLATE "C";

-- ---------------------------------------------------------------- permissões (admin)

-- name: ListarPermissoesHistoricas :many
-- Por registro da fotografia; sem linha de permissão conta como nao_identificada. situacao: '' (todas), restrito
-- (alguma dimensão nao_identificada ou a revisar), liberado (nenhuma e não a revisar), a_revisar.
SELECT r.id_externo, r.titulo, r.espaco, r.lista,
    coalesce(p.espaco_estado, 'nao_identificada')::text AS espaco_estado, p.espaco_id,
    coalesce(p.area_estado, 'nao_identificada')::text AS area_estado, coalesce(p.areas, '{}')::text[] AS areas,
    coalesce(p.cliente_estado, 'nao_identificada')::text AS cliente_estado, p.cliente_id,
    coalesce(p.direcao_estado, 'nao_identificada')::text AS direcao_estado,
    coalesce(p.restrita_direcao, false)::boolean AS restrita_direcao,
    coalesce(p.a_revisar, false)::boolean AS a_revisar, p.validada_por, p.validada_em
FROM registros_historicos_clickup r
LEFT JOIN permissoes_registros_historicos p
    ON p.tenant_id = r.tenant_id AND p.fotografia_id = r.fotografia_id AND p.id_externo = r.id_externo
CROSS JOIN LATERAL (SELECT p.tenant_id IS NULL OR p.a_revisar OR 'nao_identificada' IN
    (p.espaco_estado, p.area_estado, p.cliente_estado, p.direcao_estado) AS restrito) AS s
WHERE r.tenant_id = @tenant_id AND r.fotografia_id = @fotografia_id
    AND r.id_externo COLLATE "C" > sqlc.arg(depois)::text COLLATE "C"
    AND (sqlc.arg(situacao)::text = ''
        OR (sqlc.arg(situacao)::text = 'restrito' AND s.restrito)
        OR (sqlc.arg(situacao)::text = 'liberado' AND NOT s.restrito)
        OR (sqlc.arg(situacao)::text = 'a_revisar' AND coalesce(p.a_revisar, false)))
ORDER BY r.id_externo COLLATE "C"
LIMIT sqlc.arg(limite)::integer;

-- name: ValidarPermissoesEmLote :one
-- Upsert só dos ids que existem na fotografia; dimensão sem "mexe" fica como estava (no insert, nao_identificada);
-- a_revisar nulo fica como estava. No mesmo comando grava um evento por registro cujo retrato mudou (antes nulo =
-- não havia linha); falhou o evento, nada muda. Devolve quantos registros o upsert tocou.
WITH antes AS (
    SELECT a.id_externo, retrato_permissao_historica(a.espaco_estado, a.espaco_id, a.area_estado, a.areas, a.cliente_estado,
        a.cliente_id, a.direcao_estado, a.restrita_direcao, a.a_revisar) AS retrato
    FROM permissoes_registros_historicos a
    WHERE a.tenant_id = @tenant_id AND a.fotografia_id = @fotografia_id AND a.id_externo = ANY(@ids::text[])
), mudou AS (
INSERT INTO permissoes_registros_historicos AS p (tenant_id, fotografia_id, id_externo, espaco_estado, espaco_id,
    area_estado, areas, cliente_estado, cliente_id, direcao_estado, restrita_direcao, a_revisar, validada_por,
    validada_em)
SELECT r.tenant_id, r.fotografia_id, r.id_externo,
    CASE WHEN @mexe_espaco::boolean THEN @espaco_estado::text ELSE 'nao_identificada' END,
    CASE WHEN @mexe_espaco::boolean THEN sqlc.narg(espaco_id)::uuid END,
    CASE WHEN @mexe_area::boolean THEN @area_estado::text ELSE 'nao_identificada' END,
    CASE WHEN @mexe_area::boolean THEN @areas::text[] ELSE '{}'::text[] END,
    CASE WHEN @mexe_cliente::boolean THEN @cliente_estado::text ELSE 'nao_identificada' END,
    CASE WHEN @mexe_cliente::boolean THEN sqlc.narg(cliente_id)::uuid END,
    CASE WHEN @mexe_direcao::boolean THEN @direcao_estado::text ELSE 'nao_identificada' END,
    @mexe_direcao::boolean AND @restrita_direcao::boolean,
    coalesce(sqlc.narg(a_revisar)::boolean, false),
    sqlc.narg(usuario_id)::uuid, now()
FROM registros_historicos_clickup r
WHERE r.tenant_id = @tenant_id AND r.fotografia_id = @fotografia_id AND r.id_externo = ANY(@ids::text[])
ON CONFLICT (tenant_id, fotografia_id, id_externo) DO UPDATE SET
    espaco_estado = CASE WHEN @mexe_espaco::boolean THEN excluded.espaco_estado ELSE p.espaco_estado END,
    espaco_id = CASE WHEN @mexe_espaco::boolean THEN excluded.espaco_id ELSE p.espaco_id END,
    area_estado = CASE WHEN @mexe_area::boolean THEN excluded.area_estado ELSE p.area_estado END,
    areas = CASE WHEN @mexe_area::boolean THEN excluded.areas ELSE p.areas END,
    cliente_estado = CASE WHEN @mexe_cliente::boolean THEN excluded.cliente_estado ELSE p.cliente_estado END,
    -- só identificada troca o cliente; liberada_admin e nao_identificada guardam o que já havia (o do mapa), para a
    -- trava do cliente (clientes_travados) continuar valendo: liberar pelo admin não fura a trava.
    cliente_id = CASE WHEN @mexe_cliente::boolean AND excluded.cliente_estado = 'identificada' THEN excluded.cliente_id
        ELSE p.cliente_id END,
    direcao_estado = CASE WHEN @mexe_direcao::boolean THEN excluded.direcao_estado ELSE p.direcao_estado END,
    restrita_direcao = CASE WHEN @mexe_direcao::boolean THEN excluded.restrita_direcao ELSE p.restrita_direcao END,
    a_revisar = coalesce(sqlc.narg(a_revisar)::boolean, p.a_revisar),
    validada_por = excluded.validada_por, validada_em = excluded.validada_em
RETURNING p.id_externo, retrato_permissao_historica(p.espaco_estado, p.espaco_id, p.area_estado, p.areas, p.cliente_estado,
        p.cliente_id, p.direcao_estado, p.restrita_direcao, p.a_revisar) AS retrato
), eventos AS (
INSERT INTO eventos_permissoes_historicas (tenant_id, fotografia_id, id_externo, origem, antes, depois,
    versao_permissoes, usuario_id)
SELECT @tenant_id, @fotografia_id, m.id_externo, 'validacao_lote', a.retrato, m.retrato, @versao::bigint,
    @usuario_id::uuid
FROM mudou m LEFT JOIN antes a ON a.id_externo = m.id_externo
WHERE a.retrato IS DISTINCT FROM m.retrato
)
SELECT count(*)::bigint FROM mudou;

-- name: SubirVersaoPermissoes :one
-- Sobe a versão só se ainda é a esperada (0 = sem linha). Sem linha devolvida: outra validação passou na frente.
-- Com a linha existindo, o SELECT gera uma linha para cair no conflito, e o UPDATE só passa com a versão esperada.
INSERT INTO versoes_permissoes_historicas AS v (tenant_id, versao)
SELECT @tenant_id, 1
WHERE @esperada::bigint = 0 OR EXISTS (SELECT 1 FROM versoes_permissoes_historicas WHERE tenant_id = @tenant_id)
ON CONFLICT (tenant_id) DO UPDATE SET versao = v.versao + 1 WHERE v.versao = @esperada::bigint
RETURNING versao;

-- name: LerVersaoPermissoes :one
SELECT coalesce((SELECT versao FROM versoes_permissoes_historicas WHERE tenant_id = @tenant_id), 0)::bigint AS versao;

-- ---------------------------------------------------------------- reconciliação (admin)

-- name: RegistrosDaFotografia :many
SELECT id_externo, titulo, status_historico, lista
FROM registros_historicos_clickup
WHERE tenant_id = @tenant_id AND fotografia_id = @fotografia_id
ORDER BY id_externo COLLATE "C";

-- ---------------------------------------------------------------- revisão dos sanitizados (admin)

-- name: ListarRegistrosEmRevisao :many
-- Registros com campo sanitizado, a revisar ou já revisados, só a cópia sanitizada (o original nunca é lido). Em revisão: a_revisar
-- da permissão, ou do registro quando não há linha de permissão. situacao: a_revisar, revisados (com alguma decisão)
-- ou todos. Sem decisão: ultima_decisao '' e ultima_em nulo. Keyset por id_externo em COLLATE "C"; primeira página: depois ''.
SELECT r.id_externo, r.linha, r.titulo, r.campos_sanitizados,
    jsonb_build_object('titulo', r.titulo, 'espaco', r.espaco, 'pasta', r.pasta, 'lista', r.lista,
        'status_historico', r.status_historico, 'prioridade_historica', r.prioridade_historica,
        'inicio_historico', r.inicio_texto, 'prazo_historico', r.prazo_texto,
        'arquivada_historico', r.arquivada_historico, 'metadados_parciais', r.metadados_parciais,
        'link_original', r.link_original, 'fonte', r.fonte_origem,
        'validacao_operacional', r.validacao_operacional, 'responsaveis_historicos', r.responsaveis)::jsonb AS dados,
    coalesce(p.a_revisar, r.a_revisar)::boolean AS a_revisar,
    coalesce(u.decisao, '')::text AS ultima_decisao, coalesce(u.motivo, '')::text AS ultimo_motivo,
    u.usuario_id AS ultimo_usuario_id, u.em AS ultima_em
FROM registros_historicos_clickup r
LEFT JOIN permissoes_registros_historicos p
    ON p.tenant_id = r.tenant_id AND p.fotografia_id = r.fotografia_id AND p.id_externo = r.id_externo
LEFT JOIN LATERAL (
    SELECT v.decisao, v.motivo, v.usuario_id, v.em
    FROM revisoes_registros_historicos v
    WHERE v.tenant_id = r.tenant_id AND v.fotografia_id = r.fotografia_id AND v.id_externo = r.id_externo
    ORDER BY v.em DESC, v.id DESC
    LIMIT 1
) AS u ON true
WHERE r.tenant_id = @tenant_id AND r.fotografia_id = @fotografia_id
    AND (cardinality(r.campos_sanitizados) > 0 OR r.a_revisar OR coalesce(p.a_revisar, false) OR u.decisao IS NOT NULL)
    AND r.id_externo COLLATE "C" > sqlc.arg(depois)::text COLLATE "C"
    AND (sqlc.arg(situacao)::text = 'todos'
        OR (sqlc.arg(situacao)::text = 'a_revisar' AND coalesce(p.a_revisar, r.a_revisar))
        OR (sqlc.arg(situacao)::text = 'revisados' AND u.decisao IS NOT NULL))
ORDER BY r.id_externo COLLATE "C"
LIMIT sqlc.arg(limite)::integer;

-- name: GravarRevisao :copyfrom
INSERT INTO revisoes_registros_historicos (tenant_id, fotografia_id, id_externo, decisao, motivo, usuario_id)
VALUES (@tenant_id, @fotografia_id, @id_externo, @decisao, @motivo, @usuario_id);

-- name: LiberarRevisao :execrows
-- Tira o a_revisar dos ids da fotografia; registro sem linha de permissão ganha uma (as dimensões ficam
-- nao_identificada, então continua restrito até a validação). Grava, no mesmo comando, um evento por registro cujo retrato mudou; linhas = eventos gravados.
WITH antes AS (
    SELECT a.id_externo, retrato_permissao_historica(a.espaco_estado, a.espaco_id, a.area_estado, a.areas, a.cliente_estado,
        a.cliente_id, a.direcao_estado, a.restrita_direcao, a.a_revisar) AS retrato
    FROM permissoes_registros_historicos a
    WHERE a.tenant_id = @tenant_id AND a.fotografia_id = @fotografia_id AND a.id_externo = ANY(@ids::text[])
), mudou AS (
INSERT INTO permissoes_registros_historicos AS p (tenant_id, fotografia_id, id_externo, a_revisar)
SELECT r.tenant_id, r.fotografia_id, r.id_externo, false
FROM registros_historicos_clickup r
WHERE r.tenant_id = @tenant_id AND r.fotografia_id = @fotografia_id
    AND r.id_externo = ANY(@ids::text[])
ON CONFLICT (tenant_id, fotografia_id, id_externo) DO UPDATE SET a_revisar = false
RETURNING p.id_externo, retrato_permissao_historica(p.espaco_estado, p.espaco_id, p.area_estado, p.areas, p.cliente_estado,
        p.cliente_id, p.direcao_estado, p.restrita_direcao, p.a_revisar) AS retrato
)
INSERT INTO eventos_permissoes_historicas (tenant_id, fotografia_id, id_externo, origem, antes, depois,
    versao_permissoes, usuario_id)
SELECT @tenant_id, @fotografia_id, m.id_externo, 'revisao_liberar', a.retrato, m.retrato, @versao::bigint,
    @usuario_id::uuid
FROM mudou m LEFT JOIN antes a ON a.id_externo = m.id_externo
WHERE a.retrato IS DISTINCT FROM m.retrato;

-- name: RestringirRevisao :execrows
-- manter_restrito: volta o a_revisar dos ids da fotografia (desfaz um liberar anterior); registro sem linha de
-- permissão ganha uma com as dimensões nao_identificada. Grava, no mesmo comando, um evento por registro cujo retrato mudou; linhas = eventos gravados.
WITH antes AS (
    SELECT a.id_externo, retrato_permissao_historica(a.espaco_estado, a.espaco_id, a.area_estado, a.areas, a.cliente_estado,
        a.cliente_id, a.direcao_estado, a.restrita_direcao, a.a_revisar) AS retrato
    FROM permissoes_registros_historicos a
    WHERE a.tenant_id = @tenant_id AND a.fotografia_id = @fotografia_id AND a.id_externo = ANY(@ids::text[])
), mudou AS (
INSERT INTO permissoes_registros_historicos AS p (tenant_id, fotografia_id, id_externo, a_revisar)
SELECT r.tenant_id, r.fotografia_id, r.id_externo, true
FROM registros_historicos_clickup r
WHERE r.tenant_id = @tenant_id AND r.fotografia_id = @fotografia_id
    AND r.id_externo = ANY(@ids::text[])
ON CONFLICT (tenant_id, fotografia_id, id_externo) DO UPDATE SET a_revisar = true
RETURNING p.id_externo, retrato_permissao_historica(p.espaco_estado, p.espaco_id, p.area_estado, p.areas, p.cliente_estado,
        p.cliente_id, p.direcao_estado, p.restrita_direcao, p.a_revisar) AS retrato
)
INSERT INTO eventos_permissoes_historicas (tenant_id, fotografia_id, id_externo, origem, antes, depois,
    versao_permissoes, usuario_id)
SELECT @tenant_id, @fotografia_id, m.id_externo, 'revisao_manter_restrito', a.retrato, m.retrato, @versao::bigint,
    @usuario_id::uuid
FROM mudou m LEFT JOIN antes a ON a.id_externo = m.id_externo
WHERE a.retrato IS DISTINCT FROM m.retrato;

-- name: ListarEventosPermissoesHistoricas :many
-- Eventos da fotografia do mais novo ao mais antigo (id uuidv7); id_externo vazio = todos; antes_de nulo = primeira página.
SELECT id, id_externo, origem, antes, depois, versao_permissoes, usuario_id, criado_em
FROM eventos_permissoes_historicas
WHERE tenant_id = @tenant_id AND fotografia_id = @fotografia_id
    AND (sqlc.arg(id_externo)::text = '' OR id_externo = sqlc.arg(id_externo)::text)
    AND (sqlc.narg(antes_de)::uuid IS NULL OR id < sqlc.narg(antes_de)::uuid)
ORDER BY id DESC
LIMIT sqlc.arg(limite)::integer;
