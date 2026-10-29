-- Dono: módulo agente (spec 021). A consulta que o agente abre para a equipe sem passar a conversa, e o histórico dela.
-- Aberta = aguardando_equipe ou aguardando_cliente; uma aberta por conversa (cenário 3). Transição = UPDATE condicional
-- com o estado de origem no WHERE + INSERT do evento, na mesma transação.
-- conversas não tem UNIQUE (tenant_id, id): conversa_id referencia só o id (como retornos e turnos_agente).
-- aguardando_desde: desde quando espera a equipe (abrir e atualizar); a cobrança conta por ela e nunca a mexe (cenário 10).
-- O turno da resposta (cenário 7) tem o evento da resposta como gatilho: a mesma consulta pode ser respondida mais de
-- uma vez (preciso_do_cliente, atualizar, resolvi). evento_consulta_id nasce nulo: o ALTER não reescreve turnos_agente.

-- +goose Up
CREATE TABLE consultas (
    id               uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id        uuid        NOT NULL REFERENCES tenants (id),
    conversa_id      uuid        NOT NULL REFERENCES conversas (id),
    status           text        NOT NULL DEFAULT 'aguardando_equipe'
        CHECK (status IN ('aguardando_equipe', 'aguardando_cliente', 'resolvida', 'assumida', 'cancelada')),
    tipo             text        NOT NULL CHECK (tipo IN ('agendamento', 'duvida', 'documento', 'financeiro', 'outro')),
    titulo           text        NOT NULL CHECK (char_length(titulo) BETWEEN 1 AND 200),
    situacao         text        NOT NULL CHECK (char_length(situacao) BETWEEN 1 AND 4000),
    falta            text        NOT NULL CHECK (char_length(falta) BETWEEN 1 AND 1000),
    origem           text        NOT NULL CHECK (origem IN ('agente', 'veto')),
    falas            jsonb       NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(falas) = 'array'),
    cobrancas        smallint    NOT NULL DEFAULT 0 CHECK (cobrancas BETWEEN 0 AND 3),
    aberta_em        timestamptz NOT NULL DEFAULT now(),
    aguardando_desde timestamptz NOT NULL DEFAULT now(),
    fechada_em       timestamptz,
    UNIQUE (tenant_id, id),
    CHECK ((status IN ('resolvida', 'assumida', 'cancelada')) = (fechada_em IS NOT NULL))
);
CREATE UNIQUE INDEX uq_consultas_aberta ON consultas (tenant_id, conversa_id)
    WHERE status IN ('aguardando_equipe', 'aguardando_cliente');
-- Histórico da conversa (GET /v1/conversas/{id}/consultas).
CREATE INDEX idx_consultas_tenant_id_conversa_id ON consultas (tenant_id, conversa_id);
-- Job da cobrança (cenário 10): só as que esperam a equipe e ainda podem ser cobradas.
CREATE INDEX idx_consultas_cobranca ON consultas (aguardando_desde) WHERE status = 'aguardando_equipe' AND cobrancas < 3;

CREATE TABLE eventos_consulta (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    consulta_id uuid        NOT NULL,
    tipo        text        NOT NULL CHECK (tipo IN ('aberta', 'respondida', 'atualizada', 'fechada', 'cobrada')),
    quem        text        NOT NULL CHECK (quem IN ('agente', 'equipe', 'cliente', 'sistema')),
    usuario_id  uuid,
    acao        text        CHECK (acao IN ('resolvi', 'preciso_do_cliente', 'assumir')),
    texto       text        CHECK (char_length(texto) BETWEEN 1 AND 4000),
    criado_em   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, consulta_id) REFERENCES consultas (tenant_id, id),
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (usuario_id),
    CHECK ((tipo = 'respondida') = (acao IS NOT NULL)),
    CHECK (usuario_id IS NULL OR quem = 'equipe')
);
CREATE INDEX idx_eventos_consulta_tenant_id_consulta_id ON eventos_consulta (tenant_id, consulta_id, criado_em);

-- turnos_agente já tem linhas: a FK e o CHECK novos nascem NOT VALID (lock curto, sem varrer a tabela); a 0065 valida
-- e cria o índice único sem travar a escrita.
ALTER TABLE turnos_agente
    ADD COLUMN evento_consulta_id uuid,
    DROP CONSTRAINT turnos_agente_gatilho_ou_retorno,
    ADD CONSTRAINT turnos_agente_evento_consulta_fk FOREIGN KEY (tenant_id, evento_consulta_id)
        REFERENCES eventos_consulta (tenant_id, id) NOT VALID,
    ADD CONSTRAINT turnos_agente_um_gatilho
        CHECK (num_nonnulls(mensagem_gatilho_id, retorno_id, evento_consulta_id) = 1) NOT VALID;

-- +goose Down
DELETE FROM turnos_agente WHERE evento_consulta_id IS NOT NULL;
ALTER TABLE turnos_agente
    DROP CONSTRAINT turnos_agente_um_gatilho,
    DROP COLUMN evento_consulta_id,
    ADD CONSTRAINT turnos_agente_gatilho_ou_retorno CHECK ((mensagem_gatilho_id IS NULL) <> (retorno_id IS NULL));
DROP TABLE eventos_consulta;
DROP TABLE consultas;
