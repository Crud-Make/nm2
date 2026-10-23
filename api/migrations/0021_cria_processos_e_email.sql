-- Dono: módulo processo (spec 004, parte A). Movimentações dos processos lidas do e-mail do escritório.

-- +goose Up
-- Uma caixa por provedor e escritório; o token da Microsoft só entra cifrado.
CREATE TABLE contas_email (
    id            uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    provedor      text        NOT NULL CHECK (provedor IN ('outlook')),
    endereco      text        NOT NULL,
    token_cifrado bytea       NOT NULL,
    cursor_delta  text,
    ler_desde     timestamptz NOT NULL DEFAULT now(), -- e-mail anterior não vira movimentação: a conexão ou o último recomeço
    lido_em       timestamptz,
    UNIQUE (tenant_id, provedor)
);

-- contato_id nulo: processo ainda sem cliente.
CREATE TABLE processos (
    id         uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    numero_cnj text        NOT NULL CHECK (numero_cnj ~ '^[0-9]{20}$'),
    contato_id uuid        REFERENCES contatos (id),
    criado_em  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, numero_cnj)
);
CREATE INDEX idx_processos_tenant_id_contato_id ON processos (tenant_id, contato_id);

-- Um e-mail vira no máximo uma movimentação: a chave é o id do e-mail no provedor.
CREATE TABLE movimentacoes (
    id               uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id        uuid        NOT NULL REFERENCES tenants (id),
    processo_id      uuid        NOT NULL REFERENCES processos (id),
    email_id_externo text        NOT NULL,
    remetente        text        NOT NULL,
    assunto          text        NOT NULL,
    recebido_em      timestamptz NOT NULL,
    texto            text        NOT NULL,
    criado_em        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, email_id_externo)
);
CREATE INDEX idx_movimentacoes_tenant_id_processo_id_recebido_em
    ON movimentacoes (tenant_id, processo_id, recebido_em DESC);
