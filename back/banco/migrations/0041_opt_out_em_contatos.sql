-- Dono: módulo contato (spec 008, opt-out). Colunas novas e vazias: o ALTER não reescreve a tabela.
-- bloqueios_contato é só de inserção: cada pedido, desbloqueio e envio confirmado vira uma linha (auditoria).
-- O contato e o usuário são do mesmo tenant da linha: as FKs compostas garantem.

-- +goose Up
ALTER TABLE contatos
    ADD COLUMN bloqueado_em   timestamptz,
    ADD COLUMN bloqueio_motivo text,
    ADD CHECK ((bloqueado_em IS NULL) = (bloqueio_motivo IS NULL));

ALTER TABLE contatos ADD UNIQUE (tenant_id, id);

CREATE TABLE bloqueios_contato (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    contato_id  uuid        NOT NULL,
    motivo      text        NOT NULL CHECK (motivo IN ('pediu_para_parar', 'desbloqueio', 'envio_confirmado')),
    mensagem_id uuid        REFERENCES mensagens (id),
    usuario_id  uuid,
    criado_em   timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id),
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_bloqueios_contato_tenant_id_contato_id_criado_em ON bloqueios_contato (tenant_id, contato_id, criado_em);

-- +goose Down
DROP TABLE bloqueios_contato;
ALTER TABLE contatos DROP CONSTRAINT contatos_tenant_id_id_key;
ALTER TABLE contatos DROP COLUMN bloqueio_motivo, DROP COLUMN bloqueado_em;
