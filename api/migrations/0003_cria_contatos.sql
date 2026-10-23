-- Dono: módulo contato. Um contato por canal: o mesmo cliente no WhatsApp e no Instagram são dois.

-- +goose Up
CREATE TABLE contatos (
    id         uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    canal      text        NOT NULL,
    id_externo text        NOT NULL,
    nome       text        NOT NULL DEFAULT '',
    criado_em  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, canal, id_externo)
);
