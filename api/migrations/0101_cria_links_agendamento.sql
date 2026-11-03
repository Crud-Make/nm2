-- Spec 047 parte A ("Dados"). Dono: agenda. Link público de agendamento; guarda só o sha256 do token.

-- +goose Up
CREATE TABLE links_agendamento (
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    id             uuid        NOT NULL DEFAULT uuidv7(),
    token_hash     bytea       NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    contato_id     uuid        NOT NULL,
    conversa_id    uuid,
    criado_por     text        NOT NULL CHECK (criado_por IN ('ia', 'usuario')),
    criado_em      timestamptz NOT NULL DEFAULT now(),
    expira_em      timestamptz NOT NULL DEFAULT now() + interval '3 days',
    usado_em       timestamptz,
    atendimento_id uuid,
    PRIMARY KEY (tenant_id, id),
    CHECK ((usado_em IS NULL) = (atendimento_id IS NULL)),
    FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id),
    -- Tenant e contato da conversa são conferidos no insert (CriarLinkAgendamento); conversas só tem PK em id.
    FOREIGN KEY (conversa_id) REFERENCES conversas (id) ON DELETE SET NULL
);
CREATE INDEX idx_links_agendamento_tenant_id_contato_id ON links_agendamento (tenant_id, contato_id);

-- +goose Down
DROP TABLE links_agendamento;
