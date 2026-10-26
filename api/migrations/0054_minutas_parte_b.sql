-- Dono: módulo minutas (spec 019, parte b). Estilo do advogado, habilidades do escritório, orientação do modelo,
-- etapas da geração e lote. O aviso ocr_indisponivel não muda o banco: avisos.tipo é validado no Go (0045).
--
-- Dependência circular minutas.lote_id <-> lotes_minuta.molde_minuta_id: o lote nasce sem molde, a minuta do molde
-- nasce com lote_id e DefinirMoldeLote grava o molde, tudo na mesma transação. Assim nenhuma FK precisa ser
-- DEFERRABLE e a ordem do DDL é linear (lotes referencia minutas; depois minutas ganha a FK para lotes).
-- contato_ids guarda os contatos pedidos (o primeiro é o molde): os demais só viram minuta ao aprovar o molde.

-- +goose Up
ALTER TABLE arquivos_minuta DROP CONSTRAINT arquivos_minuta_tipo_check;
ALTER TABLE arquivos_minuta ADD CONSTRAINT arquivos_minuta_tipo_check
    CHECK (tipo IN ('modelo', 'processo', 'timbrado', 'estilo'));
CREATE INDEX ix_arquivos_minuta_estilo ON arquivos_minuta (tenant_id, criado_por, criado_em DESC) WHERE tipo = 'estilo';
-- O estilo é de cada advogado: a mesma peça enviada por dois advogados são duas peças. Por isso a unicidade do upload
-- deixa o estilo de fora e o estilo ganha a sua, por quem enviou.
ALTER TABLE arquivos_minuta DROP CONSTRAINT arquivos_minuta_tenant_id_contato_id_tipo_sha256_key;
CREATE UNIQUE INDEX uq_arquivos_minuta_conteudo ON arquivos_minuta (tenant_id, contato_id, tipo, sha256) NULLS NOT DISTINCT
    WHERE tipo <> 'estilo';
CREATE UNIQUE INDEX uq_arquivos_minuta_estilo ON arquivos_minuta (tenant_id, criado_por, sha256) WHERE tipo = 'estilo';

CREATE TABLE habilidades_minuta (
    id        uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id uuid        NOT NULL REFERENCES tenants (id),
    nome      text        NOT NULL CHECK (char_length(nome) BETWEEN 1 AND 120),
    texto     text        NOT NULL CHECK (char_length(texto) BETWEEN 1 AND 4000),
    ativa     boolean     NOT NULL DEFAULT true,
    criado_em timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id)
);
CREATE INDEX ix_habilidades_minuta_tenant ON habilidades_minuta (tenant_id, criado_em DESC);

ALTER TABLE modelos_peca ADD COLUMN orientacao text NOT NULL DEFAULT '' CHECK (char_length(orientacao) <= 4000);

CREATE TABLE lotes_minuta (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    modelo_id          uuid,
    titulo             text        NOT NULL CHECK (char_length(titulo) BETWEEN 1 AND 160),
    instrucao          text        NOT NULL DEFAULT '' CHECK (char_length(instrucao) <= 4000),
    contato_ids        uuid[]      NOT NULL CHECK (cardinality(contato_ids) BETWEEN 2 AND 50),
    molde_minuta_id    uuid,
    estado             text        NOT NULL DEFAULT 'aguardando_molde'
        CHECK (estado IN ('aguardando_molde', 'gerando', 'concluido')),
    chave_idempotencia uuid        NOT NULL,
    criado_por         uuid        NOT NULL,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, chave_idempotencia),
    FOREIGN KEY (tenant_id, modelo_id) REFERENCES modelos_peca (tenant_id, id),
    FOREIGN KEY (tenant_id, molde_minuta_id) REFERENCES minutas (tenant_id, id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id)
);

ALTER TABLE minutas
    ADD COLUMN etapa text CHECK (etapa IN ('fatos', 'estrutura', 'redacao')),
    ADD COLUMN estilo text CHECK (estilo IN ('proprio', 'neutro')),
    ADD COLUMN habilidade_ids uuid[] NOT NULL DEFAULT '{}',
    ADD COLUMN lote_id uuid,
    ADD COLUMN usou_orientacao_modelo boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT minutas_etapa_so_gerando CHECK (etapa IS NULL OR estado = 'gerando'),
    ADD CONSTRAINT minutas_lote_fk FOREIGN KEY (tenant_id, lote_id) REFERENCES lotes_minuta (tenant_id, id);
-- Um contato aparece uma vez no lote: gerar os demais duas vezes não duplica.
CREATE UNIQUE INDEX uq_minutas_lote_contato ON minutas (tenant_id, lote_id, contato_id) WHERE lote_id IS NOT NULL;

-- +goose Down
DROP INDEX uq_minutas_lote_contato;
ALTER TABLE minutas DROP CONSTRAINT minutas_lote_fk, DROP CONSTRAINT minutas_etapa_so_gerando,
    DROP COLUMN usou_orientacao_modelo, DROP COLUMN lote_id, DROP COLUMN habilidade_ids, DROP COLUMN estilo, DROP COLUMN etapa;
DROP TABLE lotes_minuta;
ALTER TABLE modelos_peca DROP COLUMN orientacao;
DROP TABLE habilidades_minuta;
DROP INDEX uq_arquivos_minuta_estilo;
DROP INDEX uq_arquivos_minuta_conteudo;
ALTER TABLE arquivos_minuta ADD CONSTRAINT arquivos_minuta_tenant_id_contato_id_tipo_sha256_key
    UNIQUE NULLS NOT DISTINCT (tenant_id, contato_id, tipo, sha256);
DROP INDEX ix_arquivos_minuta_estilo;
ALTER TABLE arquivos_minuta DROP CONSTRAINT arquivos_minuta_tipo_check;
ALTER TABLE arquivos_minuta ADD CONSTRAINT arquivos_minuta_tipo_check
    CHECK (tipo IN ('modelo', 'processo', 'timbrado'));
