-- Dono: módulo instagram. O Instagram tem uma URL de webhook por app: o corpo pode trazer contas de vários escritórios.

-- +goose Up
CREATE TABLE canais_instagram (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    ig_conta_id text        NOT NULL UNIQUE,
    criado_em   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_canais_instagram_tenant_id ON canais_instagram (tenant_id);

-- Sem tenant_id: o corpo é do app e só o worker separa por conta.
CREATE TABLE webhooks_instagram (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    corpo       bytea       NOT NULL,
    quarentena  text,
    recebido_em timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_webhooks_instagram_recebido_em ON webhooks_instagram (recebido_em);
