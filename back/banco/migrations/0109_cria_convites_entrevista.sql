-- Spec 048 parte c ("Dados"). Dono: recrutamento. Um convite por entrevista: o UNIQUE é a idempotência do cenário 16.

-- +goose Up
CREATE TABLE convites_entrevista (
    id               uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id        uuid        NOT NULL REFERENCES tenants (id),
    entrevista_id    uuid        NOT NULL,
    template         text        NOT NULL,
    mensagem_id_meta text,
    situacao         text        NOT NULL DEFAULT 'na_fila' CHECK (situacao IN ('na_fila', 'enviado', 'falhou')),
    motivo           text,
    enviado_em       timestamptz,
    criado_em        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, entrevista_id),
    CHECK (situacao <> 'enviado' OR (mensagem_id_meta IS NOT NULL AND enviado_em IS NOT NULL)),
    FOREIGN KEY (tenant_id, entrevista_id) REFERENCES entrevistas (tenant_id, id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE convites_entrevista;
