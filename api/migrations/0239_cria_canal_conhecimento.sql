-- Spec 095 ("Dados"), decisão 034. Dono: conhecimento. A chave do canal do Claude guarda só o SHA-256 do segredo;
-- a base enviada pelo canal aponta para a fonte interna que o canal criou. Vínculos por FK composta (tenant_id, x).
-- O hash é único no sistema todo: o middleware acha o tenant pela chave, antes de saber de quem ela é.

-- +goose Up
CREATE TABLE tokens_canal_conhecimento (
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    id          uuid        NOT NULL DEFAULT uuidv7(),
    nome        text        NOT NULL CHECK (char_length(nome) BETWEEN 1 AND 80),
    hash        bytea       NOT NULL UNIQUE CHECK (octet_length(hash) = 32),
    criado_por  uuid        NOT NULL,
    criado_em   timestamptz NOT NULL DEFAULT now(),
    revogado_em timestamptz,
    usado_em    timestamptz,
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_tokens_canal_conhecimento_tenant_id_criado_em ON tokens_canal_conhecimento (tenant_id, criado_em DESC);
-- Cobre a FK (tenant_id, criado_por) no DELETE do usuário.
CREATE INDEX idx_tokens_canal_conhecimento_tenant_id_criado_por ON tokens_canal_conhecimento (tenant_id, criado_por);

CREATE TABLE bases_canal_conhecimento (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    chave         text        NOT NULL CHECK (chave ~ '^[a-z0-9][a-z0-9._-]{2,79}$'),
    fonte_id      uuid        NOT NULL,
    hash_conteudo text        NOT NULL CHECK (hash_conteudo ~ '^[0-9a-f]{64}$'),
    atualizado_em timestamptz NOT NULL DEFAULT now(),
    token_id      uuid        NOT NULL,
    PRIMARY KEY (tenant_id, chave),
    FOREIGN KEY (tenant_id, fonte_id) REFERENCES fontes_conhecimento (tenant_id, id),
    FOREIGN KEY (tenant_id, token_id) REFERENCES tokens_canal_conhecimento (tenant_id, id)
);
-- A busca do canal filtra pelas fontes do tenant; cobre também a FK (tenant_id, fonte_id).
CREATE INDEX idx_bases_canal_conhecimento_tenant_id_fonte_id ON bases_canal_conhecimento (tenant_id, fonte_id);
CREATE INDEX idx_bases_canal_conhecimento_tenant_id_token_id ON bases_canal_conhecimento (tenant_id, token_id);

-- +goose Down
DROP TABLE bases_canal_conhecimento;
DROP TABLE tokens_canal_conhecimento;
