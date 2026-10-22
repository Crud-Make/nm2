-- Dono: módulo tenant. Cada escritório cliente do NM 2.0 é um tenant.

-- +goose Up
CREATE TABLE tenants (
    id        uuid        PRIMARY KEY DEFAULT uuidv7(),
    nome      text        NOT NULL,
    criado_em timestamptz NOT NULL DEFAULT now()
);
