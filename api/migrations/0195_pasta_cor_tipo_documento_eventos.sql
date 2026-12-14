-- Spec 074 ("Dados"). Dono: controladoria (listas_opcoes é das listas). A cor da pasta, o tipo do anexo (chave da lista
-- tipo_documento, validada no servidor como a área) e o histórico da pasta que a conversa intercala.
-- clientes_eventos é gravada na mesma transação da mudança (PATCH da pasta e envio de anexo), nunca à parte.

-- +goose Up
ALTER TABLE clientes ADD COLUMN cor text
    CHECK (cor IN ('azul', 'verde', 'roxo', 'laranja', 'vermelho', 'rosa', 'amarelo', 'cinza'));

ALTER TABLE anexos_cliente ADD COLUMN tipo text CHECK (tipo ~ '^[a-z0-9_]{1,60}$');

ALTER TABLE listas_opcoes DROP CONSTRAINT listas_opcoes_tipo_check;
ALTER TABLE listas_opcoes ADD CONSTRAINT listas_opcoes_tipo_check
    CHECK (tipo IN ('area_direito', 'tipo_audiencia', 'motivo_perda', 'tipo_documento'));

CREATE TABLE clientes_eventos (
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    id         uuid        NOT NULL DEFAULT uuidv7(),
    cliente_id uuid        NOT NULL,
    tipo       text        NOT NULL CHECK (tipo IN ('criada', 'status', 'responsavel', 'urgencia', 'cor', 'anexo')),
    de         text,
    para       text,
    autor_id   uuid,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, autor_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (autor_id)
);
CREATE INDEX idx_clientes_eventos_tenant_id_cliente_id ON clientes_eventos (tenant_id, cliente_id, criado_em DESC, id DESC);

-- +goose Down
DROP TABLE clientes_eventos;
DELETE FROM listas_opcoes WHERE tipo = 'tipo_documento';
ALTER TABLE listas_opcoes DROP CONSTRAINT listas_opcoes_tipo_check;
ALTER TABLE listas_opcoes ADD CONSTRAINT listas_opcoes_tipo_check
    CHECK (tipo IN ('area_direito', 'tipo_audiencia', 'motivo_perda'));
ALTER TABLE anexos_cliente DROP COLUMN tipo;
ALTER TABLE clientes DROP COLUMN cor;
