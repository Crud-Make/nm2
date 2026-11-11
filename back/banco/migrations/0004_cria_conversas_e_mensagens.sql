-- Dono: módulo conversa. A ordem vale pelo timestamp da Meta (enviada_em), nunca pela chegada.

-- +goose Up
CREATE TABLE conversas (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    contato_id         uuid        NOT NULL REFERENCES contatos (id),
    canal              text        NOT NULL,
    status             text        NOT NULL DEFAULT 'aberta',
    ultima_mensagem_em timestamptz NOT NULL,
    previa             text        NOT NULL DEFAULT '',
    nao_lidas          integer     NOT NULL DEFAULT 0,
    janela_aberta_ate  timestamptz,
    criada_em          timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, contato_id, canal)
);
CREATE INDEX idx_conversas_tenant_id_ultima_mensagem_em ON conversas (tenant_id, ultima_mensagem_em DESC);

CREATE TABLE mensagens (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    conversa_id uuid        NOT NULL REFERENCES conversas (id),
    canal       text        NOT NULL,
    id_externo  text        NOT NULL,
    direcao     text        NOT NULL CHECK (direcao IN ('entrada', 'saida')),
    tipo        text        NOT NULL,
    conteudo    jsonb       NOT NULL,
    status      text        NOT NULL,
    erro_codigo integer,
    enviada_em  timestamptz NOT NULL,
    criada_em   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, canal, id_externo)
);
CREATE INDEX idx_mensagens_tenant_id_conversa_id_enviada_em ON mensagens (tenant_id, conversa_id, enviada_em);
