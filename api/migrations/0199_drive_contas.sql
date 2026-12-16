-- Dono: módulo drive (spec 076). Google Drive do escritório, importado para a base de conhecimento a cada 5 min.

-- +goose Up
-- Uma por escritório; o token do Google só entra cifrado (plataforma/cifra, tenant como dado associado).
-- cursor = modifiedTime do último arquivo tratado; erro preenchido = token revogado (o card pede "Reconectar").
CREATE TABLE drive_contas (
    tenant_id     uuid        PRIMARY KEY REFERENCES tenants (id),
    endereco      text        NOT NULL,
    token_cifrado bytea       NOT NULL,
    cursor        timestamptz NOT NULL DEFAULT 'epoch',
    conectada_em  timestamptz NOT NULL DEFAULT now(),
    erro          text
);

-- Cada arquivo do Drive já tratado, na versão (modifiedTime) tratada; fonte_id nulo = pulado (tipo recusado ou > 20 MB).
CREATE TABLE drive_arquivos (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    arquivo_id    text        NOT NULL,
    modificado_em timestamptz NOT NULL,
    fonte_id      uuid        REFERENCES fontes_conhecimento (id) ON DELETE SET NULL,
    PRIMARY KEY (tenant_id, arquivo_id)
);

-- +goose Down
DROP TABLE drive_arquivos;
DROP TABLE drive_contas;
