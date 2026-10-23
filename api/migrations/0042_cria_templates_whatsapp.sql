-- Dono: módulo whatsapp (spec 009). Espelho dos templates da conta do WhatsApp do escritório; a verdade é a Meta.
-- A chave é nome + idioma (pt_BR e pt são dois). Quem sumiu da Meta vira 'desativado': a linha nunca é apagada pelo sync.
-- meta_id é o hsm_id da variante, a única forma de apagar um idioma sem apagar todos pelo nome.

-- +goose Up
CREATE TABLE templates_whatsapp (
    id              uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id       uuid        NOT NULL REFERENCES tenants (id),
    waba_id         text        NOT NULL,
    meta_id         text        NOT NULL,
    nome            text        NOT NULL,
    idioma          text        NOT NULL,
    categoria       text        NOT NULL CHECK (categoria IN ('utilidade', 'marketing', 'autenticacao')),
    situacao        text        NOT NULL CHECK (situacao IN ('aprovado', 'em_analise', 'recusado', 'pausado', 'desativado')),
    motivo_recusa   text,
    componentes     jsonb       NOT NULL,
    contrato_hash   text        NOT NULL,
    sincronizado_em timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, waba_id, nome, idioma)
);
CREATE INDEX idx_templates_whatsapp_tenant_id_nome ON templates_whatsapp (tenant_id, nome, idioma);

-- +goose Down
DROP TABLE templates_whatsapp;
