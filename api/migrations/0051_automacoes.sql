-- Dono: módulo automacao (spec 018). Regras do escritório, o que cada uma executou, os disparos do "sem resposta" e o
-- último envio de automação por contato (item 11: 1 mensagem a cada 24 h).
-- Execução: uma por (regra, evento) pela UNIQUE (item 12). Disparo de tempo: um por (regra, conversa, âncora) (item 5).
-- conversas não tem UNIQUE (tenant_id, id): conversa_id referencia só o id; o tenant vem da regra.

-- +goose Up
CREATE TABLE regras_automacao (
    id             uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    nome           text        NOT NULL CHECK (char_length(nome) BETWEEN 1 AND 80),
    gatilho        text        NOT NULL CHECK (gatilho IN ('lead.recebido', 'mensagem.recebida', 'reuniao.marcada',
                                                           'reuniao.desmarcada', 'sem_resposta')),
    config_gatilho jsonb       NOT NULL DEFAULT '{}',
    condicoes      jsonb       NOT NULL DEFAULT '[]',
    acoes          jsonb       NOT NULL,
    ativa          boolean     NOT NULL DEFAULT false,
    alterada_por   uuid,
    alterada_em    timestamptz NOT NULL DEFAULT now(),
    criada_em      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, alterada_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (alterada_por)
);
CREATE INDEX idx_regras_automacao_tenant_id_criada_em ON regras_automacao (tenant_id, criada_em, id);
CREATE INDEX idx_regras_automacao_tenant_id_gatilho_ativa ON regras_automacao (tenant_id, gatilho) WHERE ativa;

CREATE TABLE execucoes_automacao (
    id            uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id     uuid        NOT NULL,
    regra_id      uuid        NOT NULL,
    chave_evento  text        NOT NULL,
    conversa_id   uuid        REFERENCES conversas (id),
    resultado     text        NOT NULL DEFAULT 'em_andamento'
                              CHECK (resultado IN ('em_andamento', 'sucesso', 'parcial', 'falhou', 'aguardando_horario', 'pulada')),
    acoes         jsonb       NOT NULL DEFAULT '[]',
    aguardar_ate  timestamptz,
    tentativas    integer     NOT NULL DEFAULT 0,
    criada_em     timestamptz NOT NULL DEFAULT now(),
    atualizada_em timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, regra_id) REFERENCES regras_automacao (tenant_id, id) ON DELETE CASCADE,
    UNIQUE (regra_id, chave_evento),
    CHECK (resultado <> 'aguardando_horario' OR aguardar_ate IS NOT NULL)
);
CREATE INDEX idx_execucoes_automacao_tenant_id_criada_em_id ON execucoes_automacao (tenant_id, criada_em DESC, id DESC);
CREATE INDEX idx_execucoes_automacao_tenant_id_regra_id_criada_em_id
    ON execucoes_automacao (tenant_id, regra_id, criada_em DESC, id DESC);
CREATE INDEX idx_execucoes_automacao_aguardar_ate ON execucoes_automacao (aguardar_ate)
    WHERE resultado = 'aguardando_horario';

CREATE TABLE disparos_tempo (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id   uuid        NOT NULL,
    regra_id    uuid        NOT NULL,
    conversa_id uuid        NOT NULL REFERENCES conversas (id),
    ancora      timestamptz NOT NULL,
    criado_em   timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, regra_id) REFERENCES regras_automacao (tenant_id, id) ON DELETE CASCADE,
    UNIQUE (regra_id, conversa_id, ancora)
);

-- Uma linha por contato: a reserva é um upsert condicional, e a linha travada serializa envios concorrentes.
CREATE TABLE ultimo_envio_automacao (
    tenant_id  uuid        NOT NULL,
    contato_id uuid        NOT NULL,
    enviado_em timestamptz NOT NULL,
    PRIMARY KEY (tenant_id, contato_id),
    FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE ultimo_envio_automacao;
DROP TABLE disparos_tempo;
DROP TABLE execucoes_automacao;
DROP TABLE regras_automacao;
