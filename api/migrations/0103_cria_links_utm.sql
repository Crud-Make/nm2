-- Spec 047 B1 ("Dados"). Dono: captacao. Link de campanha com UTM que leva ao /track e dali ao WhatsApp.
-- O codigo é público (vai na URL do /track), por isso UNIQUE global: a rota pública acha o tenant por ele.

-- +goose Up
CREATE TABLE links_utm (
    id            uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    codigo        text        NOT NULL UNIQUE CHECK (codigo ~ '^[A-Za-z0-9_-]{6,32}$'),
    utm_source    text        NOT NULL CHECK (btrim(utm_source) <> ''),
    utm_medium    text,
    utm_campaign  text,
    utm_term      text,
    utm_content   text,
    whatsapp_e164 text        NOT NULL CHECK (whatsapp_e164 ~ '^\+55\d{10,11}$'),
    criado_por    text        NOT NULL CHECK (btrim(criado_por) <> ''),
    criado_em     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id)
);
CREATE INDEX idx_links_utm_tenant_id_criado_em ON links_utm (tenant_id, criado_em DESC);

-- +goose Down
DROP TABLE links_utm;
