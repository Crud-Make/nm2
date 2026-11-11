-- Dono: módulo calculo (spec 035, "Dados").
-- Sem tenant_id, de propósito: índice econômico é dado público do Banco Central, igual para todos os escritórios,
-- sem dado de cliente (exceção declarada, rules/banco.md). Só o job importa-indices-bacen escreve.
-- A PK (indice, mes) é o alvo do ON CONFLICT: o job roda de novo sem duplicar e a revisão do Bacen sobrescreve.

-- +goose Up
CREATE TABLE indices_economicos (
    indice       text          NOT NULL CHECK (indice IN ('inpc', 'selic', 'poupanca', 'salario_minimo')),
    mes          date          NOT NULL CHECK (extract(day FROM mes) = 1),
    valor        numeric(12,6) NOT NULL,
    fonte        text          NOT NULL,
    importado_em timestamptz   NOT NULL DEFAULT now(),
    PRIMARY KEY (indice, mes)
);

-- +goose Down
DROP TABLE indices_economicos;
