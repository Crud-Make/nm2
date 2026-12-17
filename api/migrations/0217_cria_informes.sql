-- Spec 088 ("Dados"). Dono: painel. Recado do admin para toda a equipe, no topo do Meu Painel.
-- FKs compostas com tenant: usuarios tem UNIQUE (tenant_id, id).

-- +goose Up
CREATE TABLE informes (
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    id                 uuid        NOT NULL DEFAULT uuidv7(),
    texto              text        NOT NULL CHECK (char_length(btrim(texto)) BETWEEN 1 AND 500),
    autor_id           uuid,
    chave_idempotencia uuid,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    encerrado_em       timestamptz,
    encerrado_por      uuid,
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, autor_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (autor_id),
    FOREIGN KEY (tenant_id, encerrado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (encerrado_por)
);
-- Os ativos, mais recente primeiro (GET /v1/informes).
CREATE INDEX idx_informes_tenant_id_ativos ON informes (tenant_id, criado_em DESC) WHERE encerrado_em IS NULL;
-- Repetir a Idempotency-Key devolve o mesmo informe.
CREATE UNIQUE INDEX uq_informes_tenant_id_chave_idempotencia
    ON informes (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL;
-- FKs com SET NULL: índice para o apagar do usuário não varrer a tabela.
CREATE INDEX idx_informes_tenant_id_autor_id ON informes (tenant_id, autor_id) WHERE autor_id IS NOT NULL;
CREATE INDEX idx_informes_tenant_id_encerrado_por ON informes (tenant_id, encerrado_por) WHERE encerrado_por IS NOT NULL;

-- +goose Down
DROP TABLE informes;
