-- Spec 049-C ("Dados"). Dono: painel.
-- FKs compostas (tenant_id, x) para usuarios, que tem UNIQUE (tenant_id, id) (0030): lembrete nunca aponta para
-- usuário de outro tenant.
-- chave_idempotencia: o Idempotency-Key de quem criou; sem chave fica NULL, e NULLs não colidem no UNIQUE (como 0075).

-- +goose Up
CREATE TABLE lembretes (
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    id                 uuid        NOT NULL DEFAULT uuidv7(),
    para_usuario_id    uuid        NOT NULL,
    criado_por         uuid        NOT NULL,
    mensagem           text        NOT NULL CHECK (char_length(mensagem) BETWEEN 1 AND 500),
    status             text        NOT NULL DEFAULT 'pendente' CHECK (status IN ('pendente', 'concluido')),
    chave_idempotencia text,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    concluido_em       timestamptz,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, criado_por, chave_idempotencia),
    CHECK ((status = 'concluido') = (concluido_em IS NOT NULL)),
    FOREIGN KEY (tenant_id, para_usuario_id) REFERENCES usuarios (tenant_id, id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_lembretes_destinatario ON lembretes (tenant_id, para_usuario_id, status);

-- +goose Down
DROP TABLE lembretes;
