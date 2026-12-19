-- +goose Up
-- Pastas de clientes da Controladoria (spec 092): agrupamento com nome livre; apagar a pasta deixa os clientes sem pasta.
CREATE TABLE grupos_clientes (
    id            uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    nome          text        NOT NULL CHECK (btrim(nome) <> '' AND char_length(nome) <= 80),
    criado_em     timestamptz NOT NULL DEFAULT now(),
    atualizado_em timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id)
);
CREATE UNIQUE INDEX grupos_clientes_nome ON grupos_clientes (tenant_id, lower(nome));

ALTER TABLE clientes ADD COLUMN grupo_id uuid;
ALTER TABLE clientes ADD CONSTRAINT clientes_grupo_fk FOREIGN KEY (tenant_id, grupo_id)
    REFERENCES grupos_clientes (tenant_id, id) ON DELETE SET NULL (grupo_id);
CREATE INDEX clientes_grupo ON clientes (tenant_id, grupo_id) WHERE grupo_id IS NOT NULL;

-- +goose Down
ALTER TABLE clientes DROP COLUMN grupo_id;
DROP TABLE grupos_clientes;
