-- Spec 031-D ("Dados"). Dono: controladoria. Anexos da pasta do cliente; o arquivo fica na mídia (decisão 008).
-- midias nasceu presa a uma mensagem (0033); o anexo da pasta é mídia sem mensagem, por isso mensagem_id vira opcional
-- e midias ganha UNIQUE (tenant_id, id) para a chave estrangeira composta.
-- A FK itens_barema.anexo_id -> anexos_cliente (coluna da 0092) está aqui; a exclusão do anexo solta o item
-- (ON DELETE SET NULL) e a query volta o item a pendente.
-- chave_idempotencia vale por cliente (Thiago, 04/11): a mesma Idempotency-Key na mesma pasta devolve o anexo já
-- criado; em outra pasta cria normalmente.

-- +goose Up
ALTER TABLE midias ALTER COLUMN mensagem_id DROP NOT NULL;
ALTER TABLE midias ADD CONSTRAINT midias_tenant_id_id_key UNIQUE (tenant_id, id);

CREATE TABLE anexos_cliente (
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    id          uuid        NOT NULL DEFAULT uuidv7(),
    cliente_id  uuid        NOT NULL,
    nome        text        NOT NULL CHECK (btrim(nome) <> ''),
    midia_id    uuid        NOT NULL,
    origem      text        NOT NULL DEFAULT 'upload' CHECK (origem IN ('upload', 'scanner', 'celular', 'whatsapp')),
    versao      integer     NOT NULL DEFAULT 1 CHECK (versao > 0),
    enviado_por uuid,
    chave_idempotencia uuid,
    criado_em   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, midia_id),
    FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id),
    FOREIGN KEY (tenant_id, midia_id) REFERENCES midias (tenant_id, id),
    FOREIGN KEY (tenant_id, enviado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (enviado_por)
);
CREATE INDEX idx_anexos_cliente_tenant_id_cliente_id ON anexos_cliente (tenant_id, cliente_id, criado_em DESC, id DESC);
-- Cobre a FK (tenant_id, enviado_por) para o DELETE de usuário.
CREATE INDEX idx_anexos_cliente_tenant_id_enviado_por ON anexos_cliente (tenant_id, enviado_por)
    WHERE enviado_por IS NOT NULL;
CREATE UNIQUE INDEX uq_anexos_cliente_tenant_id_cliente_id_chave_idempotencia
    ON anexos_cliente (tenant_id, cliente_id, chave_idempotencia)
    WHERE chave_idempotencia IS NOT NULL;
ALTER TABLE itens_barema ADD CONSTRAINT itens_barema_tenant_id_anexo_id_fkey
    FOREIGN KEY (tenant_id, anexo_id) REFERENCES anexos_cliente (tenant_id, id) ON DELETE SET NULL (anexo_id);
-- Cobre a FK (tenant_id, anexo_id) para o DELETE do anexo.
CREATE INDEX idx_itens_barema_tenant_id_anexo_id ON itens_barema (tenant_id, anexo_id) WHERE anexo_id IS NOT NULL;

-- +goose Down
DROP INDEX idx_itens_barema_tenant_id_anexo_id;
ALTER TABLE itens_barema DROP CONSTRAINT itens_barema_tenant_id_anexo_id_fkey;
DROP TABLE anexos_cliente;
ALTER TABLE midias DROP CONSTRAINT midias_tenant_id_id_key;
DELETE FROM midias WHERE mensagem_id IS NULL;
ALTER TABLE midias ALTER COLUMN mensagem_id SET NOT NULL;
