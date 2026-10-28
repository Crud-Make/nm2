-- Dono: módulo plataforma/chaves (spec 025, "Dados"; decisão 013).
-- Sem tenant_id, de propósito: a chave do provedor de IA é da plataforma, não de um escritório (decisão 013).
-- A chave vai cifrada (plataforma/cifra); os 4 últimos caracteres da tela saem da chave decifrada.

-- +goose Up
CREATE TABLE chaves_plataforma (
    provedor    text        PRIMARY KEY CHECK (provedor IN ('anthropic', 'openai')),
    cifrada     bytea       NOT NULL,
    trocada_por text        NOT NULL,
    trocada_em  timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE chaves_plataforma;
