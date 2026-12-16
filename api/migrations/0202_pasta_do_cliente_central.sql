-- Spec 077 ("Dados"). Dono: controladoria (anexos, pendências, histórico) e conhecimento (fontes).
-- FKs compostas com tenant: processos e clientes têm UNIQUE (tenant_id, id) (0060, 0069).

-- +goose Up
ALTER TABLE anexos_cliente ADD COLUMN processo_id uuid,
    ADD FOREIGN KEY (tenant_id, processo_id) REFERENCES processos (tenant_id, id) ON DELETE SET NULL (processo_id);
CREATE INDEX idx_anexos_cliente_tenant_id_processo_id ON anexos_cliente (tenant_id, processo_id)
    WHERE processo_id IS NOT NULL;
ALTER TABLE anexos_cliente DROP CONSTRAINT anexos_cliente_origem_check,
    ADD CONSTRAINT anexos_cliente_origem_check
    CHECK (origem IN ('upload', 'scanner', 'celular', 'whatsapp', 'importacao', 'agente'));
-- Idempotência da importação: o mesmo arquivo (hash) na mesma pasta não entra duas vezes.
ALTER TABLE anexos_cliente ADD COLUMN hash_arquivo text;
CREATE UNIQUE INDEX uq_anexos_cliente_tenant_id_cliente_id_hash_arquivo
    ON anexos_cliente (tenant_id, cliente_id, hash_arquivo) WHERE hash_arquivo IS NOT NULL;

ALTER TABLE fontes_conhecimento ADD COLUMN cliente_id uuid, ADD COLUMN processo_id uuid,
    ADD FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id) ON DELETE SET NULL (cliente_id),
    ADD FOREIGN KEY (tenant_id, processo_id) REFERENCES processos (tenant_id, id) ON DELETE SET NULL (processo_id);
CREATE INDEX ix_fontes_conhecimento_tenant_cliente ON fontes_conhecimento (tenant_id, cliente_id)
    WHERE cliente_id IS NOT NULL;
CREATE INDEX ix_fontes_conhecimento_tenant_processo ON fontes_conhecimento (tenant_id, processo_id)
    WHERE processo_id IS NOT NULL;

-- Pendência para conferência humana (sem_processo, divergencia, cliente_novo...). chave: idempotência da importação.
CREATE TABLE pendencias_cliente (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    id            uuid        NOT NULL DEFAULT uuidv7(),
    cliente_id    uuid        NOT NULL,
    tipo          text        NOT NULL
                  CHECK (tipo IN ('sem_processo', 'divergencia', 'falta_documento', 'cliente_novo', 'outro')),
    descricao     text        NOT NULL DEFAULT '',
    chave         text,
    criado_em     timestamptz NOT NULL DEFAULT now(),
    resolvida_em  timestamptz,
    resolvida_por uuid,
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, resolvida_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (resolvida_por)
);
CREATE INDEX idx_pendencias_cliente_tenant_id_cliente_id ON pendencias_cliente (tenant_id, cliente_id, criado_em DESC);
CREATE UNIQUE INDEX uq_pendencias_cliente_tenant_id_cliente_id_chave
    ON pendencias_cliente (tenant_id, cliente_id, chave) WHERE chave IS NOT NULL;
CREATE INDEX idx_pendencias_cliente_tenant_id_resolvida_por ON pendencias_cliente (tenant_id, resolvida_por)
    WHERE resolvida_por IS NOT NULL;

-- Linha do tempo da pasta: quem (usuário ou "Caco") fez o quê.
CREATE TABLE clientes_historico (
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    id         uuid        NOT NULL DEFAULT uuidv7(),
    cliente_id uuid        NOT NULL,
    autor_id   uuid,
    autor_nome text        NOT NULL DEFAULT '',
    acao       text        NOT NULL CHECK (btrim(acao) <> ''),
    antes      jsonb,
    depois     jsonb,
    chave      text,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, autor_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (autor_id)
);
CREATE INDEX idx_clientes_historico_tenant_id_cliente_id ON clientes_historico (tenant_id, cliente_id, criado_em DESC, id DESC);
CREATE UNIQUE INDEX uq_clientes_historico_tenant_id_cliente_id_chave
    ON clientes_historico (tenant_id, cliente_id, chave) WHERE chave IS NOT NULL;
CREATE INDEX idx_clientes_historico_tenant_id_autor_id ON clientes_historico (tenant_id, autor_id)
    WHERE autor_id IS NOT NULL;

-- +goose Down
DROP TABLE clientes_historico;
DROP TABLE pendencias_cliente;
ALTER TABLE fontes_conhecimento DROP COLUMN processo_id, DROP COLUMN cliente_id;
DROP INDEX uq_anexos_cliente_tenant_id_cliente_id_hash_arquivo;
ALTER TABLE anexos_cliente DROP COLUMN hash_arquivo, DROP COLUMN processo_id;
UPDATE anexos_cliente SET origem = 'upload' WHERE origem IN ('importacao', 'agente');
ALTER TABLE anexos_cliente DROP CONSTRAINT anexos_cliente_origem_check,
    ADD CONSTRAINT anexos_cliente_origem_check CHECK (origem IN ('upload', 'scanner', 'celular', 'whatsapp'));
