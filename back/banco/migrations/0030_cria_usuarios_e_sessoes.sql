-- Dono: módulo usuario (spec 002). E-mail e token_hash são buscados antes de saber o tenant: é por eles que se descobre.

-- +goose Up
CREATE TABLE usuarios (
    id         uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    email      text        NOT NULL UNIQUE CHECK (email = lower(btrim(email))),
    nome       text        NOT NULL,
    papel      text        NOT NULL CHECK (papel IN ('admin', 'atendente')),
    senha_hash text        NOT NULL,
    ativo      boolean     NOT NULL DEFAULT true,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id)
);
CREATE INDEX idx_usuarios_tenant_id_nome ON usuarios (tenant_id, nome);

CREATE TABLE sessoes (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    usuario_id         uuid        NOT NULL,
    token_hash         bytea       NOT NULL UNIQUE,
    criada_em          timestamptz NOT NULL DEFAULT now(),
    ultimo_uso_em      timestamptz NOT NULL DEFAULT now(),
    expira_em          timestamptz NOT NULL,
    expira_absoluta_em timestamptz NOT NULL,
    revogada_em        timestamptz,
    ip                 text        NOT NULL DEFAULT '',
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_sessoes_tenant_id_usuario_id ON sessoes (tenant_id, usuario_id) WHERE revogada_em IS NULL;
