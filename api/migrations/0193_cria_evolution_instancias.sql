-- Dono: módulo evolution (spec 068, decisão 031). Instância da Evolution API de cada escritório.
-- conversas.canal não tem CHECK (0004): 'evolution' já cabe sem alteração.

-- +goose Up
-- Uma instância por escritório; o segredo vai no caminho do webhook e identifica o escritório.
CREATE TABLE evolution_instancias (
    tenant_id       uuid        PRIMARY KEY REFERENCES tenants (id),
    nome_instancia  text        NOT NULL UNIQUE,
    numero          text        NOT NULL DEFAULT '',
    estado          text        NOT NULL DEFAULT 'pareando' CHECK (estado IN ('pareando', 'conectado', 'desconectado')),
    segredo_webhook text        NOT NULL UNIQUE,
    criada_em       timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE evolution_instancias;
