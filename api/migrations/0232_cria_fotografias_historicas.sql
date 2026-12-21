-- Spec 094 ("Dados") e decisão 034. Dono: historico. Cada arquivo carregado é uma fotografia (versão), identificada
-- pelo sha256; os registros dela são a cópia sanitizada e não mudam mais (gatilhos abaixo). O original fica só cifrado
-- em disco, no caminho relativo de caminho_original. FKs compostas com tenant: usuarios tem UNIQUE (tenant_id, id).
-- Sem índices de filtro: 573 linhas por versão, a varredura ganha (decisão 003:20).

-- +goose Up
CREATE TABLE IF NOT EXISTS fotografias_historicas (
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    id                 uuid        NOT NULL DEFAULT uuidv7(),
    fonte              text        NOT NULL CHECK (fonte IN ('clickup')),
    entidade           text        NOT NULL CHECK (entidade IN ('tarefa')),
    nome_arquivo       text        NOT NULL CHECK (char_length(nome_arquivo) BETWEEN 1 AND 255),
    drive_arquivo_id   text,
    md5                text        NOT NULL CHECK (md5 ~ '^[0-9a-f]{32}$'),
    sha256             text        NOT NULL CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    tamanho_bytes      bigint      NOT NULL CHECK (tamanho_bytes > 0),
    linhas             integer     NOT NULL CHECK (linhas >= 0),
    ids_distintos      integer     NOT NULL CHECK (ids_distintos >= 0 AND ids_distintos <= linhas),
    inventario         jsonb       NOT NULL DEFAULT '{}',
    caminho_original   text        NOT NULL,
    estado             text        NOT NULL DEFAULT 'carregada' CHECK (estado IN ('carregada', 'validada', 'rejeitada')),
    referencia         boolean     NOT NULL DEFAULT false,
    motivo             text,
    carregada_por      uuid,
    carregada_em       timestamptz NOT NULL DEFAULT now(),
    validada_por       uuid,
    validada_em        timestamptz,
    chave_idempotencia uuid,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, sha256),
    -- Só fotografia validada é referência.
    CHECK (NOT referencia OR estado = 'validada'),
    FOREIGN KEY (tenant_id, carregada_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (carregada_por),
    FOREIGN KEY (tenant_id, validada_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (validada_por)
);
-- Uma referência por (tenant, fonte, entidade); a troca é um UPDATE só (a unicidade é conferida por comando).
CREATE UNIQUE INDEX IF NOT EXISTS idx_fotografias_historicas_referencia
    ON fotografias_historicas (tenant_id, fonte, entidade) WHERE referencia;
-- Idempotency-Key da carga.
CREATE UNIQUE INDEX IF NOT EXISTS idx_fotografias_historicas_chave
    ON fotografias_historicas (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL;

-- Colunas da "Estrutura real do arquivo": todas aceitam nulo; responsaveis NULL é diferente de '{}'.
CREATE TABLE IF NOT EXISTS registros_historicos_clickup (
    tenant_id             uuid        NOT NULL REFERENCES tenants (id),
    fotografia_id         uuid        NOT NULL,
    id_externo            text        NOT NULL CHECK (id_externo <> ''),
    linha                 integer     NOT NULL CHECK (linha > 0),
    dados                 jsonb       NOT NULL,
    hash_linha_original   text        NOT NULL CHECK (hash_linha_original ~ '^[0-9a-f]{64}$'),
    hash_linha            text        NOT NULL CHECK (hash_linha ~ '^[0-9a-f]{64}$'),
    campos_sanitizados    text[]      NOT NULL DEFAULT '{}',
    campos_ausentes       text[]      NOT NULL DEFAULT '{}',
    a_revisar             boolean     NOT NULL DEFAULT false,
    titulo                text,
    espaco                text,
    pasta                 text,
    lista                 text,
    status_historico      text,
    prioridade_historica  text,
    inicio_texto          text,
    inicio_em             timestamptz,
    prazo_texto           text,
    prazo_em              timestamptz,
    arquivada_historico   text,
    metadados_parciais    jsonb,
    link_original         text,
    fonte_origem          text,
    validacao_operacional text,
    responsaveis          text[],
    criado_em             timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, fotografia_id, id_externo),
    UNIQUE (tenant_id, fotografia_id, linha),
    FOREIGN KEY (tenant_id, fotografia_id) REFERENCES fotografias_historicas (tenant_id, id)
);

-- Imutável (decisão 034): UPDATE, DELETE e TRUNCATE levantam exceção. Correção é fotografia nova.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION recusar_alteracao_historica() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'registro histórico é imutável: % em % recusado', TG_OP, TG_TABLE_NAME
        USING ERRCODE = 'restrict_violation';
END;
$$;
-- +goose StatementEnd
DROP TRIGGER IF EXISTS registros_historicos_clickup_imutavel ON registros_historicos_clickup;
CREATE TRIGGER registros_historicos_clickup_imutavel BEFORE UPDATE OR DELETE ON registros_historicos_clickup
    FOR EACH ROW EXECUTE FUNCTION recusar_alteracao_historica();
DROP TRIGGER IF EXISTS registros_historicos_clickup_sem_truncate ON registros_historicos_clickup;
CREATE TRIGGER registros_historicos_clickup_sem_truncate BEFORE TRUNCATE ON registros_historicos_clickup
    FOR EACH STATEMENT EXECUTE FUNCTION recusar_alteracao_historica();

-- +goose Down
-- Decisão 034: o Down não apaga fotografia nem registro histórico; só tira a versão de goose_db_version, e o Up
-- seguinte reaplica sem erro (IF NOT EXISTS). Desfazer de verdade é migration nova mais a chave desligada.
SELECT 1;
