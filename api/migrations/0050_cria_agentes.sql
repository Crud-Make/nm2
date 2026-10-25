-- Dono: módulo agente (spec 018, "Dados"); as colunas novas de conversas são do módulo conversa.
-- agentes e versoes_agente se apontam: a versão publicada nasce no mesmo comando do agente (GarantirPapeis), e a FK
-- é conferida no fim do comando. Usuário e versão são do mesmo tenant da linha: as FKs compostas garantem.

-- +goose Up
CREATE TABLE agentes (
    id                  uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id           uuid        NOT NULL REFERENCES tenants (id),
    papel               text        NOT NULL CHECK (papel IN ('atendimento', 'operador')),
    ligado              boolean     NOT NULL DEFAULT false,
    versao_publicada_id uuid,
    criado_em           timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, papel),
    UNIQUE (tenant_id, id)
);

CREATE TABLE versoes_agente (
    id                uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id         uuid        NOT NULL REFERENCES tenants (id),
    agente_id         uuid        NOT NULL,
    numero            integer     NOT NULL CHECK (numero > 0),
    status            text        NOT NULL CHECK (status IN ('rascunho', 'publicada', 'superada')),
    instrucoes        text        NOT NULL,
    palavras_passagem text[]      NOT NULL DEFAULT '{}',
    criada_por        uuid,
    criada_em         timestamptz NOT NULL DEFAULT now(),
    publicada_por     uuid,
    publicada_em      timestamptz,
    UNIQUE (tenant_id, agente_id, numero),
    UNIQUE (tenant_id, id),
    CHECK ((status = 'rascunho') = (publicada_em IS NULL)),
    FOREIGN KEY (tenant_id, agente_id) REFERENCES agentes (tenant_id, id),
    FOREIGN KEY (tenant_id, criada_por) REFERENCES usuarios (tenant_id, id),
    FOREIGN KEY (tenant_id, publicada_por) REFERENCES usuarios (tenant_id, id)
);
-- Um rascunho por agente.
CREATE UNIQUE INDEX uq_versoes_agente_rascunho ON versoes_agente (tenant_id, agente_id) WHERE status = 'rascunho';

ALTER TABLE agentes
    ADD FOREIGN KEY (tenant_id, versao_publicada_id) REFERENCES versoes_agente (tenant_id, id);

-- Uma resposta por mensagem: o gatilho é único no tenant. resultado e terminado_em chegam juntos no fechamento.
CREATE TABLE turnos_agente (
    id                  uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id           uuid        NOT NULL REFERENCES tenants (id),
    conversa_id         uuid        NOT NULL REFERENCES conversas (id),
    mensagem_gatilho_id uuid        NOT NULL REFERENCES mensagens (id),
    resultado           text        CHECK (resultado IN ('respondeu', 'passou', 'filtrado', 'falhou')),
    motivo              text        NOT NULL DEFAULT '',
    vetos               jsonb       NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(vetos) = 'array'),
    ferramentas         jsonb       NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(ferramentas) = 'array'),
    modelo              text        NOT NULL DEFAULT '',
    tokens_entrada      integer     NOT NULL DEFAULT 0 CHECK (tokens_entrada >= 0),
    tokens_saida        integer     NOT NULL DEFAULT 0 CHECK (tokens_saida >= 0),
    custo_centavos      numeric     NOT NULL DEFAULT 0 CHECK (custo_centavos >= 0),
    iniciado_em         timestamptz NOT NULL DEFAULT now(),
    terminado_em        timestamptz,
    UNIQUE (tenant_id, mensagem_gatilho_id),
    CHECK ((resultado IS NULL) = (terminado_em IS NULL))
);
CREATE INDEX idx_turnos_agente_tenant_id_conversa_id_iniciado_em ON turnos_agente (tenant_id, conversa_id, iniciado_em);

-- Um turno por conversa (cenário 4): a trava é uma linha com prazo, para não prender conexão enquanto o modelo pensa.
CREATE TABLE travas_turno (
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    conversa_id uuid        NOT NULL REFERENCES conversas (id),
    ate         timestamptz NOT NULL,
    PRIMARY KEY (tenant_id, conversa_id)
);

-- Colunas novas com padrão constante: o ALTER não reescreve a tabela.
ALTER TABLE conversas
    ADD COLUMN resumo       text        NOT NULL DEFAULT '',
    ADD COLUMN compromissos jsonb       NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(compromissos) = 'array'),
    ADD COLUMN resumo_em    timestamptz;

-- +goose Down
ALTER TABLE conversas DROP COLUMN resumo_em, DROP COLUMN compromissos, DROP COLUMN resumo;
DROP TABLE travas_turno;
DROP TABLE turnos_agente;
ALTER TABLE agentes DROP COLUMN versao_publicada_id;
DROP TABLE versoes_agente;
DROP TABLE agentes;
