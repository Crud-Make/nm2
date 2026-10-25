-- Dono: módulo minutas (spec 019, "Dados"; decisão 011). O arquivo fica no disco (decisão 008); o banco guarda
-- metadados e o texto extraído. Contato, usuário, arquivo, modelo e minuta são do mesmo tenant: as FKs compostas garantem.

-- +goose Up
CREATE TABLE arquivos_minuta (
    id           uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id    uuid        NOT NULL REFERENCES tenants (id),
    contato_id   uuid,
    tipo         text        NOT NULL CHECK (tipo IN ('modelo', 'processo', 'timbrado')),
    nome_arquivo text        NOT NULL,
    mime         text        NOT NULL,
    tamanho      bigint      NOT NULL CHECK (tamanho >= 0),
    sha256       text        NOT NULL,
    paginas      integer     NOT NULL DEFAULT 0 CHECK (paginas >= 0),
    texto        text        NOT NULL DEFAULT '',
    estado       text        NOT NULL DEFAULT 'extraindo'
        CHECK (estado IN ('extraindo', 'pronto', 'ilegivel', 'grande_demais')),
    motivo       text        NOT NULL DEFAULT '',
    criado_por   uuid        NOT NULL,
    criado_em    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    -- Idempotência do upload: o mesmo conteúdo no mesmo contato e tipo é o mesmo arquivo (contato nulo conta como igual).
    UNIQUE NULLS NOT DISTINCT (tenant_id, contato_id, tipo, sha256),
    CHECK ((tipo = 'processo') = (contato_id IS NOT NULL)),
    FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id)
);
-- Um timbrado por tenant.
CREATE UNIQUE INDEX uq_arquivos_minuta_timbrado ON arquivos_minuta (tenant_id) WHERE tipo = 'timbrado';

CREATE TABLE modelos_peca (
    id         uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    nome       text        NOT NULL CHECK (char_length(nome) BETWEEN 1 AND 120),
    arquivo_id uuid        NOT NULL,
    ativo      boolean     NOT NULL DEFAULT true,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, arquivo_id) REFERENCES arquivos_minuta (tenant_id, id)
);
CREATE INDEX ix_modelos_peca_tenant ON modelos_peca (tenant_id, criado_em DESC);

CREATE TABLE minutas (
    id                 uuid          PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid          NOT NULL REFERENCES tenants (id),
    contato_id         uuid          NOT NULL,
    modelo_id          uuid,
    titulo             text          NOT NULL CHECK (char_length(titulo) BETWEEN 1 AND 160),
    instrucao          text          NOT NULL DEFAULT '' CHECK (char_length(instrucao) <= 4000),
    documento_ids      uuid[]        NOT NULL DEFAULT '{}',
    estado             text          NOT NULL DEFAULT 'gerando'
        CHECK (estado IN ('gerando', 'pronta', 'falhou', 'descartada')),
    motivo_falha       text          NOT NULL DEFAULT '',
    chave_idempotencia uuid          NOT NULL,
    versao_atual       integer       NOT NULL DEFAULT 0 CHECK (versao_atual >= 0),
    tokens_entrada     integer       NOT NULL DEFAULT 0 CHECK (tokens_entrada >= 0),
    tokens_saida       integer       NOT NULL DEFAULT 0 CHECK (tokens_saida >= 0),
    custo_centavos     numeric(12,4) NOT NULL DEFAULT 0 CHECK (custo_centavos >= 0),
    criada_por         uuid,
    criada_em          timestamptz   NOT NULL DEFAULT now(),
    atualizada_em      timestamptz   NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, chave_idempotencia),
    FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id),
    FOREIGN KEY (tenant_id, modelo_id) REFERENCES modelos_peca (tenant_id, id),
    FOREIGN KEY (tenant_id, criada_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX ix_minutas_contato ON minutas (tenant_id, contato_id, criada_em DESC);
CREATE INDEX ix_minutas_tenant ON minutas (tenant_id, criada_em DESC);

-- criada_por nulo: versão escrita pela geração.
CREATE TABLE versoes_minuta (
    id         uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    minuta_id  uuid        NOT NULL,
    numero     integer     NOT NULL CHECK (numero > 0),
    conteudo   jsonb       NOT NULL CHECK (jsonb_typeof(conteudo) = 'object'),
    criada_por uuid,
    criada_em  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (minuta_id, numero),
    FOREIGN KEY (tenant_id, minuta_id) REFERENCES minutas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, criada_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX ix_versoes_minuta_tenant ON versoes_minuta (tenant_id, minuta_id, numero DESC);

-- +goose Down
DROP TABLE versoes_minuta;
DROP TABLE minutas;
DROP TABLE modelos_peca;
DROP TABLE arquivos_minuta;
