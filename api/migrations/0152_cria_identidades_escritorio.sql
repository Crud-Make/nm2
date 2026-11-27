-- Spec 062 ("Dados"). Dono: agente. Identidade do escritório: texto que entra no prompt de todo agente do tenant.
-- Versões só se acrescentam; restaurar publica uma cópia. Uma publicada por tenant (único parcial).
-- Usuário é do mesmo tenant da linha: a FK composta garante, como em versoes_agente.

-- +goose Up
CREATE TABLE identidades_escritorio (
    id         uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    versao     integer     NOT NULL CHECK (versao > 0),
    texto      text        NOT NULL CHECK (char_length(texto) BETWEEN 10 AND 20000),
    publicada  boolean     NOT NULL DEFAULT false,
    criado_por uuid        NOT NULL,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, versao),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id)
);
CREATE UNIQUE INDEX uq_identidades_escritorio_publicada ON identidades_escritorio (tenant_id) WHERE publicada;

-- +goose Down
DROP TABLE identidades_escritorio;
