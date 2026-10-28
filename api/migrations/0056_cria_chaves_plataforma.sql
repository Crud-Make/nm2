-- Dono: módulo plataforma/chaves (spec 025, "Dados"; decisão 013).
-- Sem tenant_id, de propósito: a chave do provedor de IA é da plataforma, não de um escritório (decisão 013).
-- A chave vai cifrada (plataforma/cifra); só os 4 últimos caracteres ficam em claro para a tela.

-- +goose Up
CREATE TABLE chaves_plataforma (
    provedor    text        PRIMARY KEY CHECK (provedor IN ('anthropic', 'openai')),
    cifrada     bytea       NOT NULL,
    final       text        NOT NULL CHECK (char_length(final) = 4),
    trocada_por text        NOT NULL,
    trocada_em  timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE chaves_plataforma;
