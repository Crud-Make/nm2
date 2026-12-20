-- Spec 093 ("Dados"). Dono: painel. Um Bom dia por tenant e dia; o job e o "Refazer" fazem upsert.
-- A chave primária é o UNIQUE (tenant_id, dia) da idempotência.

-- +goose Up
CREATE TABLE bom_dia (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    dia           date        NOT NULL,
    situacoes     jsonb       NOT NULL DEFAULT '[]',
    texto         text        NOT NULL DEFAULT '',
    prioridades   jsonb       NOT NULL DEFAULT '[]',
    aprovadas_por uuid,
    aprovadas_em  timestamptz,
    gerado_em     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, dia),
    FOREIGN KEY (tenant_id, aprovadas_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (aprovadas_por)
);

-- +goose Down
DROP TABLE bom_dia;
