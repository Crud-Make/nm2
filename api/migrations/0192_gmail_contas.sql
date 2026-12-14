-- Dono: módulo processo (spec 067). Caixa do Gmail do escritório, lida pela History API no mesmo job do Outlook.

-- +goose Up
-- Uma por escritório; o token do Google só entra cifrado (plataforma/cifra, tenant como dado associado).
-- erro preenchido = token revogado: a leitura para e o card pede "Reconectar".
CREATE TABLE gmail_contas (
    tenant_id     uuid        PRIMARY KEY REFERENCES tenants (id),
    endereco      text        NOT NULL,
    token_cifrado bytea       NOT NULL,
    history_id    text        NOT NULL,
    conectada_em  timestamptz NOT NULL DEFAULT now(),
    erro          text
);

-- +goose Down
DROP TABLE gmail_contas;
