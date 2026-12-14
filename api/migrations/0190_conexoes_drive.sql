-- Dono: módulo minutas (spec 066-I). Conexão do Google Drive de cada usuário para importar fonte e exportar a minuta.

-- +goose Up
-- Uma conexão por usuário; o token do Google só entra cifrado (plataforma/cifra, tenant como dado associado).
CREATE TABLE conexoes_drive (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    usuario_id    uuid        NOT NULL REFERENCES usuarios (id) ON DELETE CASCADE,
    token_cifrado bytea       NOT NULL,
    conectada_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, usuario_id)
);

-- +goose Down
DROP TABLE conexoes_drive;
