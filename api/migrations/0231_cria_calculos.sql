-- Spec 094 ("Dados"). Dono: calculo. O cálculo é imutável: refazer grava outra linha com refaz_id apontando para a
-- anterior, sem corrida de edição. Vínculos por FK composta (tenant_id, x): processos, clientes e usuarios têm
-- UNIQUE (tenant_id, id) (0060, 0069, 0030).
-- Tenant: como nas demais tabelas do repo, a trava é a query filtrar tenant_id (o teste prova que A não lê B); a RLS do
-- Postgres como segunda trava continua adiada pela decisão 006 (nenhuma tabela do repo tem POLICY).
-- calculo_arquivos: o UNIQUE com NULLS NOT DISTINCT deixa uma linha por (cálculo, formato) baixado sem anexo, que o
-- download repetido atualiza; cada anexo à pasta é outra linha. O anexo apagado leva a linha junto (CASCADE), para
-- o SET NULL não colidir com a linha sem anexo.
-- indices_economicos: séries novas da spec 094 e valor com 8 casas (o fator da SGS 29541 vem como 1.01164156).

-- +goose Up
CREATE TABLE calculos (
    tenant_id       uuid        NOT NULL REFERENCES tenants (id),
    id              uuid        NOT NULL DEFAULT uuidv7(),
    tipo            text        NOT NULL CHECK (tipo ~ '^[a-z0-9_]{1,60}$'),
    versao_regras   text        NOT NULL CHECK (btrim(versao_regras) <> ''),
    processo_id     uuid,
    cliente_id      uuid,
    formulario      jsonb       NOT NULL CHECK (jsonb_typeof(formulario) = 'object'),
    observacoes     text        CHECK (char_length(observacoes) <= 4000),
    ajustes_do_caco jsonb       NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(ajustes_do_caco) = 'array'),
    resultado       jsonb       NOT NULL CHECK (jsonb_typeof(resultado) = 'object'),
    criado_por      uuid,
    origem          text        NOT NULL CHECK (origem IN ('tela', 'caco')),
    refaz_id        uuid,
    criado_em       timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, processo_id) REFERENCES processos (tenant_id, id) ON DELETE SET NULL (processo_id),
    FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id) ON DELETE SET NULL (cliente_id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (criado_por),
    FOREIGN KEY (tenant_id, refaz_id) REFERENCES calculos (tenant_id, id)
);
CREATE INDEX idx_calculos_tenant_id_processo_id_criado_em ON calculos (tenant_id, processo_id, criado_em DESC);
CREATE INDEX idx_calculos_tenant_id_criado_em ON calculos (tenant_id, criado_em DESC);
-- Filtro por cliente de listarCalculos e a FK (tenant_id, cliente_id) no DELETE da pasta.
CREATE INDEX idx_calculos_tenant_id_cliente_id_criado_em ON calculos (tenant_id, cliente_id, criado_em DESC)
    WHERE cliente_id IS NOT NULL;
-- Cobrem as FKs (tenant_id, criado_por) e (tenant_id, refaz_id) no DELETE do usuário e do cálculo refeito.
CREATE INDEX idx_calculos_tenant_id_criado_por ON calculos (tenant_id, criado_por) WHERE criado_por IS NOT NULL;
CREATE INDEX idx_calculos_tenant_id_refaz_id ON calculos (tenant_id, refaz_id) WHERE refaz_id IS NOT NULL;

CREATE TABLE calculo_arquivos (
    tenant_id        uuid        NOT NULL REFERENCES tenants (id),
    id               uuid        NOT NULL DEFAULT uuidv7(),
    calculo_id       uuid        NOT NULL,
    formato          text        NOT NULL CHECK (formato IN ('pdf', 'docx', 'xlsx')),
    anexo_cliente_id uuid,
    gerado_em        timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE NULLS NOT DISTINCT (tenant_id, calculo_id, formato, anexo_cliente_id),
    FOREIGN KEY (tenant_id, calculo_id) REFERENCES calculos (tenant_id, id),
    FOREIGN KEY (tenant_id, anexo_cliente_id) REFERENCES anexos_cliente (tenant_id, id) ON DELETE CASCADE
);
-- Cobre a FK (tenant_id, anexo_cliente_id) no DELETE do anexo.
CREATE INDEX idx_calculo_arquivos_tenant_id_anexo_cliente_id ON calculo_arquivos (tenant_id, anexo_cliente_id)
    WHERE anexo_cliente_id IS NOT NULL;

ALTER TABLE indices_economicos DROP CONSTRAINT indices_economicos_indice_check,
    ADD CONSTRAINT indices_economicos_indice_check CHECK (indice IN ('inpc', 'selic', 'poupanca', 'salario_minimo',
        'ipca', 'ipca15', 'ipcae', 'tr', 'taxa_legal', 'fator_selic_taxa_legal', 'meta_selic')),
    ALTER COLUMN valor TYPE numeric(16,8);

-- +goose Down
-- As séries novas saem antes do CHECK antigo voltar; o valor volta a 6 casas (as 8 casas do fator se perdem).
DELETE FROM indices_economicos WHERE indice NOT IN ('inpc', 'selic', 'poupanca', 'salario_minimo');
ALTER TABLE indices_economicos DROP CONSTRAINT indices_economicos_indice_check,
    ADD CONSTRAINT indices_economicos_indice_check CHECK (indice IN ('inpc', 'selic', 'poupanca', 'salario_minimo')),
    ALTER COLUMN valor TYPE numeric(12,6);
DROP TABLE calculo_arquivos;
DROP TABLE calculos;
