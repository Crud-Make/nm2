-- Spec 068, item 2. Dono: módulo evolution. Última vez que alguém do escritório escreveu ao cliente pelo celular do número
-- conectado por QR code: só o telefone e a hora, uma linha por telefone, com ou sem conversa. A mensagem não é gravada.
-- telefone sem o 9º dígito do celular (55 + DDD + 8): o WhatsApp e a ficha escrevem o mesmo número das duas formas.

-- +goose Up
CREATE TABLE evolution_uso_celular (
    tenant_id uuid        NOT NULL REFERENCES tenants (id),
    telefone  text        NOT NULL,
    usado_em  timestamptz NOT NULL,
    PRIMARY KEY (tenant_id, telefone)
);

-- +goose Down
DROP TABLE evolution_uso_celular;
