-- Sem filtro de tenant: indices_economicos é dado público do Bacen, sem dado de cliente (migration 0070).

-- name: SalvarIndices :execrows
-- Grava os meses de uma série de uma vez (o job não faz query dentro de for); o Bacen revisado sobrescreve.
INSERT INTO indices_economicos (indice, mes, valor, fonte)
SELECT @indice::text, unnest(@meses::date[]), unnest(@valores::numeric[]), @fonte::text
ON CONFLICT (indice, mes) DO UPDATE SET
    valor        = excluded.valor,
    fonte        = excluded.fonte,
    importado_em = now()
WHERE (indices_economicos.valor, indices_economicos.fonte) IS DISTINCT FROM (excluded.valor, excluded.fonte);

-- name: ListarIndices :many
-- Série de um índice entre dois meses (inclusive), em ordem, para o cálculo dos atrasados.
SELECT mes, valor
FROM indices_economicos
WHERE indice = @indice AND mes BETWEEN @de::date AND @ate::date
ORDER BY indice, mes;

-- name: ListarMesesFaltantes :many
-- Meses do intervalo sem valor na série: o cálculo devolve 422 com eles e o job sabe o que buscar.
SELECT g.mes::date AS mes
FROM generate_series(date_trunc('month', @de::date), date_trunc('month', @ate::date), interval '1 month') AS g (mes)
WHERE NOT EXISTS (
    SELECT 1 FROM indices_economicos i WHERE i.indice = @indice AND i.mes = g.mes::date
)
ORDER BY g.mes;

-- name: ListarUltimosMeses :many
-- Último mês importado de cada série, para a rota de situação dos índices.
SELECT indice, max(mes)::date AS ultimo_mes, max(importado_em)::timestamptz AS importado_em
FROM indices_economicos
GROUP BY indice
ORDER BY indice;

-- Cálculos da spec 094 (dono: calculo). Toda query filtra tenant_id; recurso de outro tenant volta vazio (404).

-- name: ConferirVinculoDoCalculo :one
-- Processo, cliente e cálculo refeito são do tenant da sessão? O cliente do processo sai pelo contato (spec 077).
SELECT
    (sqlc.narg(processo_id)::uuid IS NULL OR EXISTS (
        SELECT 1 FROM processos p WHERE p.tenant_id = @tenant_id AND p.id = sqlc.narg(processo_id)::uuid))::boolean AS processo_ok,
    (SELECT cc.cliente_id FROM processos p
     JOIN clientes_contatos cc ON cc.tenant_id = p.tenant_id AND cc.contato_id = p.contato_id
     WHERE p.tenant_id = @tenant_id AND p.id = sqlc.narg(processo_id)::uuid)::uuid AS cliente_do_processo,
    (sqlc.narg(cliente_id)::uuid IS NULL OR EXISTS (
        SELECT 1 FROM clientes c WHERE c.tenant_id = @tenant_id AND c.id = sqlc.narg(cliente_id)::uuid))::boolean AS cliente_ok,
    (sqlc.narg(refaz_id)::uuid IS NULL OR EXISTS (
        SELECT 1 FROM calculos k WHERE k.tenant_id = @tenant_id AND k.id = sqlc.narg(refaz_id)::uuid))::boolean AS refaz_ok;

-- name: InserirCalculo :one
-- Linha imutável: refazer insere outra com refaz_id.
INSERT INTO calculos (tenant_id, tipo, versao_regras, processo_id, cliente_id, formulario, observacoes, ajustes_do_caco,
                      resultado, criado_por, origem, refaz_id)
VALUES (@tenant_id, @tipo, @versao_regras, sqlc.narg(processo_id), sqlc.narg(cliente_id), @formulario,
        sqlc.narg(observacoes), @ajustes_do_caco, @resultado, sqlc.narg(criado_por), @origem, sqlc.narg(refaz_id))
RETURNING id, criado_em;

-- name: ListarCalculos :many
-- Um cálculo (id) ou a lista por processo ou cliente, do mais novo ao mais velho, com os arquivos já gerados e o
-- número do processo (nome do arquivo).
SELECT k.id, k.tipo, k.versao_regras, k.processo_id, k.cliente_id, k.formulario, k.observacoes, k.ajustes_do_caco,
       k.resultado, k.origem, k.criado_em, k.refaz_id,
       coalesce((SELECT p.numero_cnj FROM processos p WHERE p.tenant_id = k.tenant_id AND p.id = k.processo_id), '')::text AS numero_cnj,
       coalesce((SELECT jsonb_agg(jsonb_build_object('formato', a.formato, 'anexoClienteId', a.anexo_cliente_id,
                                                     'geradoEm', a.gerado_em) ORDER BY a.gerado_em, a.id)
                 FROM calculo_arquivos a WHERE a.tenant_id = k.tenant_id AND a.calculo_id = k.id), '[]')::jsonb AS arquivos
FROM calculos k
WHERE k.tenant_id = @tenant_id
  AND (sqlc.narg(id)::uuid IS NULL OR k.id = sqlc.narg(id)::uuid)
  AND (sqlc.narg(processo_id)::uuid IS NULL OR k.processo_id = sqlc.narg(processo_id)::uuid)
  AND (sqlc.narg(cliente_id)::uuid IS NULL OR k.cliente_id = sqlc.narg(cliente_id)::uuid)
ORDER BY k.criado_em DESC, k.id DESC
LIMIT @limite;

-- name: ClienteDoProcesso :one
-- Cliente ligado ao processo pelo contato; sem cliente, nulo.
SELECT (SELECT cc.cliente_id FROM processos p
        JOIN clientes_contatos cc ON cc.tenant_id = p.tenant_id AND cc.contato_id = p.contato_id
        WHERE p.tenant_id = @tenant_id AND p.id = @processo_id)::uuid AS cliente_id;

-- name: RegistrarArquivoDoCalculo :exec
-- Uma linha por (cálculo, formato, anexo): baixar de novo só atualiza gerado_em (UNIQUE NULLS NOT DISTINCT).
INSERT INTO calculo_arquivos (tenant_id, calculo_id, formato, anexo_cliente_id)
SELECT k.tenant_id, k.id, @formato, sqlc.narg(anexo_cliente_id)
FROM calculos k WHERE k.tenant_id = @tenant_id AND k.id = @calculo_id
ON CONFLICT (tenant_id, calculo_id, formato, anexo_cliente_id) DO UPDATE SET gerado_em = now();
