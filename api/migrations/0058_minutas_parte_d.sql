-- Dono: módulo minutas (spec 019, parte d). Sigilo do documento e da minuta; revisão de peça.
-- A peça para revisão é de quem enviou (como o estilo): sai da unicidade por contato e ganha a sua, por quem enviou.

-- +goose Up
ALTER TABLE arquivos_minuta ADD COLUMN sigiloso boolean NOT NULL DEFAULT false;
ALTER TABLE arquivos_minuta DROP CONSTRAINT arquivos_minuta_tipo_check;
ALTER TABLE arquivos_minuta ADD CONSTRAINT arquivos_minuta_tipo_check
    CHECK (tipo IN ('modelo', 'processo', 'timbrado', 'estilo', 'revisao'));
DROP INDEX uq_arquivos_minuta_conteudo;
CREATE UNIQUE INDEX uq_arquivos_minuta_conteudo ON arquivos_minuta (tenant_id, contato_id, tipo, sha256) NULLS NOT DISTINCT
    WHERE tipo NOT IN ('estilo', 'revisao');
CREATE UNIQUE INDEX uq_arquivos_minuta_revisao ON arquivos_minuta (tenant_id, criado_por, sha256) WHERE tipo = 'revisao';

ALTER TABLE minutas ADD COLUMN sigilosa boolean NOT NULL DEFAULT false;

CREATE TABLE revisoes_peca (
    id                 uuid          PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid          NOT NULL REFERENCES tenants (id),
    arquivo_id         uuid          NOT NULL,
    estado             text          NOT NULL DEFAULT 'revisando' CHECK (estado IN ('revisando', 'pronta', 'falhou')),
    motivo             text          NOT NULL DEFAULT '',
    apontamentos       jsonb         NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(apontamentos) = 'array'),
    tokens_entrada     integer       NOT NULL DEFAULT 0 CHECK (tokens_entrada >= 0),
    tokens_saida       integer       NOT NULL DEFAULT 0 CHECK (tokens_saida >= 0),
    custo_centavos     numeric(12,4) NOT NULL DEFAULT 0 CHECK (custo_centavos >= 0),
    chave_idempotencia uuid          NOT NULL,
    criado_por         uuid          NOT NULL,
    criado_em          timestamptz   NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, chave_idempotencia),
    FOREIGN KEY (tenant_id, arquivo_id) REFERENCES arquivos_minuta (tenant_id, id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX ix_revisoes_peca_usuario ON revisoes_peca (tenant_id, criado_por, criado_em DESC);

-- +goose Down
DROP TABLE revisoes_peca;
ALTER TABLE minutas DROP COLUMN sigilosa;
DELETE FROM arquivos_minuta WHERE tipo = 'revisao';
DROP INDEX uq_arquivos_minuta_revisao;
DROP INDEX uq_arquivos_minuta_conteudo;
CREATE UNIQUE INDEX uq_arquivos_minuta_conteudo ON arquivos_minuta (tenant_id, contato_id, tipo, sha256) NULLS NOT DISTINCT
    WHERE tipo <> 'estilo';
ALTER TABLE arquivos_minuta DROP CONSTRAINT arquivos_minuta_tipo_check;
ALTER TABLE arquivos_minuta ADD CONSTRAINT arquivos_minuta_tipo_check
    CHECK (tipo IN ('modelo', 'processo', 'timbrado', 'estilo'));
ALTER TABLE arquivos_minuta DROP COLUMN sigiloso;
