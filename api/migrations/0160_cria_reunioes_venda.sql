-- +goose Up
CREATE TABLE reunioes_venda (
    id            uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    contato_id    uuid        NOT NULL REFERENCES contatos (id),
    titulo        text        NOT NULL CHECK (char_length(titulo) BETWEEN 1 AND 200),
    inicio        timestamptz,
    link_reuniao  text,
    transcricao   text,
    analise       jsonb,
    analisada_em  timestamptz,
    criado_por    uuid        NOT NULL,
    criado_em     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX reunioes_venda_contato ON reunioes_venda (tenant_id, contato_id, criado_em DESC);

-- +goose Down
DROP TABLE reunioes_venda;
