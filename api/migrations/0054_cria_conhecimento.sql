-- Dono: módulo conhecimento (spec 022, "Dados"; decisão 012). Fonte, versão, trecho e agente são do mesmo tenant:
-- as FKs compostas garantem. A versão ativa e cada trecho pertencem à própria fonte (FK por tenant, fonte e versão).

-- +goose Up
-- Em public e com nome qualificado: quem migra com outro search_path (teste em schema isolado) acha o tipo.
CREATE EXTENSION IF NOT EXISTS vector SCHEMA public;

CREATE TABLE fontes_conhecimento (
    id              uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id       uuid        NOT NULL REFERENCES tenants (id),
    nome            text        NOT NULL CHECK (char_length(nome) BETWEEN 1 AND 120),
    tipo            text        NOT NULL CHECK (tipo IN ('faq', 'documento')),
    estado          text        NOT NULL DEFAULT 'indexando'
        CHECK (estado IN ('indexando', 'pronta', 'sem_texto', 'sem_credencial', 'falhou', 'arquivada')),
    motivo          text        NOT NULL DEFAULT '',
    texto           text        NOT NULL DEFAULT '',
    hash_conteudo   text        NOT NULL,
    nome_arquivo    text,
    versao_ativa_id uuid,
    criada_por      uuid        NOT NULL,
    criada_em       timestamptz NOT NULL DEFAULT now(),
    atualizada_em   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, criada_por) REFERENCES usuarios (tenant_id, id)
);
-- Nome único por tenant entre as não arquivadas.
CREATE UNIQUE INDEX uq_fontes_conhecimento_nome ON fontes_conhecimento (tenant_id, lower(nome))
    WHERE estado <> 'arquivada';
CREATE INDEX ix_fontes_conhecimento_tenant ON fontes_conhecimento (tenant_id, criada_em DESC);

CREATE TABLE versoes_conhecimento (
    id               uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id        uuid        NOT NULL REFERENCES tenants (id),
    fonte_id         uuid        NOT NULL,
    numero           integer     NOT NULL CHECK (numero > 0),
    modelo_embedding text        NOT NULL,
    -- Hash do conteúdo que a versão indexou: o job compara com o da fonte para não reindexar o mesmo texto.
    hash_conteudo    text        NOT NULL,
    trechos          integer     NOT NULL DEFAULT 0 CHECK (trechos >= 0),
    tokens           integer     NOT NULL DEFAULT 0 CHECK (tokens >= 0),
    criada_em        timestamptz NOT NULL DEFAULT now(),
    ativada_em       timestamptz,
    UNIQUE (tenant_id, fonte_id, numero),
    UNIQUE (tenant_id, fonte_id, id),
    FOREIGN KEY (tenant_id, fonte_id) REFERENCES fontes_conhecimento (tenant_id, id) ON DELETE CASCADE
);

ALTER TABLE fontes_conhecimento ADD FOREIGN KEY (tenant_id, id, versao_ativa_id)
    REFERENCES versoes_conhecimento (tenant_id, fonte_id, id);

CREATE TABLE trechos_conhecimento (
    id        uuid         PRIMARY KEY DEFAULT uuidv7(),
    tenant_id uuid         NOT NULL REFERENCES tenants (id),
    versao_id uuid         NOT NULL,
    fonte_id  uuid         NOT NULL,
    posicao   integer      NOT NULL CHECK (posicao >= 0),
    conteudo  text         NOT NULL,
    embedding public.vector(1536) NOT NULL,
    UNIQUE (versao_id, posicao),
    FOREIGN KEY (tenant_id, fonte_id, versao_id) REFERENCES versoes_conhecimento (tenant_id, fonte_id, id)
        ON DELETE CASCADE
);
CREATE INDEX ix_trechos_conhecimento_versao ON trechos_conhecimento (tenant_id, versao_id);
-- Busca por cosseno (decisão 012). O filtro por tenant vem depois do índice: a busca liga o scan iterativo.
CREATE INDEX ix_trechos_conhecimento_embedding ON trechos_conhecimento USING hnsw (embedding public.vector_cosine_ops);

CREATE TABLE fontes_agente (
    tenant_id uuid NOT NULL REFERENCES tenants (id),
    agente_id uuid NOT NULL,
    fonte_id  uuid NOT NULL,
    PRIMARY KEY (tenant_id, agente_id, fonte_id),
    FOREIGN KEY (tenant_id, agente_id) REFERENCES agentes (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, fonte_id) REFERENCES fontes_conhecimento (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX ix_fontes_agente_fonte ON fontes_agente (tenant_id, fonte_id);

-- Telemetria da busca (spec 022): sem o texto da pergunta.
CREATE TABLE consultas_conhecimento (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    agente_id   uuid,
    acertos     integer     NOT NULL CHECK (acertos >= 0),
    melhor_nota real,
    limiar      real        NOT NULL,
    fonte_ids   uuid[]      NOT NULL DEFAULT '{}',
    criada_em   timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, agente_id) REFERENCES agentes (tenant_id, id)
);
CREATE INDEX ix_consultas_conhecimento_tenant ON consultas_conhecimento (tenant_id, criada_em DESC);

-- +goose Down
DROP TABLE consultas_conhecimento;
DROP TABLE fontes_agente;
DROP TABLE trechos_conhecimento;
ALTER TABLE fontes_conhecimento DROP COLUMN versao_ativa_id;
DROP TABLE versoes_conhecimento;
DROP TABLE fontes_conhecimento;
