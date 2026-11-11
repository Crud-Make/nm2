-- Spec 040-B ("Dados"). Dono: usuario. Convite de uso único para entrar no escritório; vale 72 h.
-- Só o SHA-256 do token fica gravado; o token cru sai uma vez, no link da resposta do POST /v1/convites.
-- uq_convites_vivo: um convite em aberto por e-mail no escritório (repetição devolve o que já existe, cenário 14);
-- o vencido sem uso é apagado antes de convidar de novo.

-- +goose Up
CREATE TABLE convites (
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    id         uuid        NOT NULL DEFAULT uuidv7(),
    nome       text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 120),
    email      text        NOT NULL CHECK (email = lower(btrim(email)) AND char_length(email) <= 254),
    papel      text        NOT NULL CHECK (papel IN ('admin', 'gestor', 'atendente')),
    token_hash bytea       NOT NULL UNIQUE,
    criado_por uuid        NOT NULL,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    expira_em  timestamptz NOT NULL,
    usado_em   timestamptz,
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id)
);
CREATE UNIQUE INDEX uq_convites_vivo ON convites (tenant_id, email) WHERE usado_em IS NULL;
CREATE INDEX idx_convites_criado_em ON convites (tenant_id, criado_em);
CREATE INDEX idx_convites_criado_por ON convites (tenant_id, criado_por);

-- +goose Down
DROP TABLE convites;
