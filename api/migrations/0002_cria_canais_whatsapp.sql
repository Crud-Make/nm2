-- Dono: módulo whatsapp. Um canal é um número do WhatsApp conectado a um escritório.
-- Tokens nunca ficam em claro: só o sha256, comparado em tempo constante.

-- +goose Up
CREATE TABLE canais_whatsapp (
    id                uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id         uuid        NOT NULL REFERENCES tenants (id),
    waba_id           text        NOT NULL,
    phone_number_id   text        NOT NULL UNIQUE,
    token_hash        bytea       NOT NULL UNIQUE,
    verify_token_hash bytea       NOT NULL,
    criado_em         timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_canais_whatsapp_tenant_id ON canais_whatsapp (tenant_id);

-- Corpo cru de cada webhook, exatamente como a Meta assinou. Guardado 30 dias (spec 001).
CREATE TABLE webhooks_whatsapp (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    canal_id    uuid        NOT NULL REFERENCES canais_whatsapp (id),
    corpo       bytea       NOT NULL,
    recebido_em timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_webhooks_whatsapp_tenant_id_recebido_em ON webhooks_whatsapp (tenant_id, recebido_em);
