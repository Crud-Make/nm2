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
