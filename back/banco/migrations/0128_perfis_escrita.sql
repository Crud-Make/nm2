-- Dono: módulo minutas (spec 056-B1). Perfis de escrita do advogado: os campos de como ele escreve, as peças de estilo
-- de exemplo em ordem, e o perfil usado em cada minuta (estilo = perfil). O perfil é só de quem criou (dono_id).
-- minutas já tem linhas: CHECK e FK nascem NOT VALID (lock curto, sem varrer), o VALIDATE roda na própria transação só com
-- SHARE UPDATE EXCLUSIVE e o índice é CONCURRENTLY (o SET NULL do apagar perfil não varre a tabela).
-- Cada comando pode rodar de novo se o anterior parar no lock_timeout do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
CREATE TABLE IF NOT EXISTS perfis_escrita (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    dono_id            uuid        NOT NULL,
    nome               text        NOT NULL CHECK (char_length(nome) BETWEEN 1 AND 80),
    campos             jsonb       NOT NULL CHECK (jsonb_typeof(campos) = 'object'),
    chave_idempotencia uuid        NOT NULL,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    atualizado_em      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    CONSTRAINT perfis_escrita_nome_unico UNIQUE (tenant_id, dono_id, nome),
    UNIQUE (tenant_id, dono_id, chave_idempotencia),
    FOREIGN KEY (tenant_id, dono_id) REFERENCES usuarios (tenant_id, id)
);

-- Apagar o perfil ou a peça de estilo tira a peça do perfil. A posição guarda a ordem escolhida (no máximo 10).
CREATE TABLE IF NOT EXISTS perfis_escrita_pecas (
    tenant_id  uuid    NOT NULL REFERENCES tenants (id),
    perfil_id  uuid    NOT NULL,
    arquivo_id uuid    NOT NULL,
    posicao    integer NOT NULL CHECK (posicao BETWEEN 1 AND 10),
    PRIMARY KEY (tenant_id, perfil_id, arquivo_id),
    UNIQUE (tenant_id, perfil_id, posicao),
    FOREIGN KEY (tenant_id, perfil_id) REFERENCES perfis_escrita (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, arquivo_id) REFERENCES arquivos_minuta (tenant_id, id) ON DELETE CASCADE
);
-- O CASCADE do apagar a peça de estilo acha as linhas pelo arquivo.
CREATE INDEX IF NOT EXISTS ix_perfis_escrita_pecas_arquivo ON perfis_escrita_pecas (tenant_id, arquivo_id);

ALTER TABLE minutas
    ADD COLUMN IF NOT EXISTS perfil_id uuid,
    DROP CONSTRAINT IF EXISTS minutas_estilo_check,
    DROP CONSTRAINT IF EXISTS minutas_perfil_fk,
    ADD CONSTRAINT minutas_estilo_check CHECK (estilo IN ('proprio', 'neutro', 'perfil')) NOT VALID,
    -- Apagar o perfil não apaga a minuta que o usou: só zera o perfil.
    ADD CONSTRAINT minutas_perfil_fk FOREIGN KEY (tenant_id, perfil_id) REFERENCES perfis_escrita (tenant_id, id)
        ON DELETE SET NULL (perfil_id) NOT VALID;
ALTER TABLE minutas VALIDATE CONSTRAINT minutas_estilo_check;
ALTER TABLE minutas VALIDATE CONSTRAINT minutas_perfil_fk;
CREATE INDEX CONCURRENTLY IF NOT EXISTS ix_minutas_perfil ON minutas (tenant_id, perfil_id) WHERE perfil_id IS NOT NULL;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS ix_minutas_perfil;
UPDATE minutas SET estilo = NULL WHERE estilo = 'perfil';
ALTER TABLE minutas
    DROP CONSTRAINT IF EXISTS minutas_perfil_fk,
    DROP CONSTRAINT IF EXISTS minutas_estilo_check,
    DROP COLUMN IF EXISTS perfil_id,
    ADD CONSTRAINT minutas_estilo_check CHECK (estilo IN ('proprio', 'neutro'));
DROP TABLE IF EXISTS perfis_escrita_pecas;
DROP TABLE IF EXISTS perfis_escrita;
