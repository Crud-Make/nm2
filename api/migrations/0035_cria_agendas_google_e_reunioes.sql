-- Dono: módulo agenda (spec 006). Uma agenda do Google por escritório; o token só cifrado (tenant como dado associado).
-- Quem conectou é do mesmo tenant: a FK composta garante. Sem escolha, vale o calendário principal (cenário 2).

-- +goose Up
CREATE TABLE agendas_google (
    tenant_id       uuid        PRIMARY KEY REFERENCES tenants (id),
    calendario_id   text        NOT NULL DEFAULT 'primary',
    calendario_nome text        NOT NULL DEFAULT 'Principal',
    token_cifrado   bytea       NOT NULL,
    status          text        NOT NULL CHECK (status IN ('conectada', 'desconectada')),
    conectada_por   uuid        NOT NULL,
    conectada_em    timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, conectada_por) REFERENCES usuarios (tenant_id, id)
);

-- Cenário 10: a chave de idempotência dá o id do evento no Google. Cenário 11: uma reunião futura por conversa; reunião
-- passada continua 'marcada' e não bloqueia, então a regra é do caso de uso (confere a data sob trava da conversa),
-- não de índice único.
CREATE TABLE reunioes (
    id                 uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    conversa_id        uuid        NOT NULL REFERENCES conversas (id),
    evento_google_id   text        NOT NULL,
    link               text        NOT NULL DEFAULT '',
    inicio             timestamptz NOT NULL,
    fim                timestamptz NOT NULL,
    status             text        NOT NULL DEFAULT 'marcada' CHECK (status IN ('marcada', 'desmarcada')),
    marcada_por        text        NOT NULL CHECK (marcada_por IN ('ia', 'usuario')),
    chave_idempotencia uuid        NOT NULL,
    criada_em          timestamptz NOT NULL DEFAULT now(),
    desmarcada_em      timestamptz,
    CHECK (fim > inicio),
    CHECK ((status = 'desmarcada') = (desmarcada_em IS NOT NULL))
);
CREATE UNIQUE INDEX uq_reunioes_tenant_id_chave_idempotencia ON reunioes (tenant_id, chave_idempotencia);
CREATE INDEX idx_reunioes_tenant_id_conversa_id_marcada ON reunioes (tenant_id, conversa_id) WHERE status = 'marcada';
CREATE INDEX idx_reunioes_tenant_id_conversa_id_inicio ON reunioes (tenant_id, conversa_id, inicio DESC);
