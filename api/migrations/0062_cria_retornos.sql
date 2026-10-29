-- Dono: módulo agente (spec 028). O retorno que o agente combinou com o cliente; o disparo é um job do River por retorno.
-- Vivo = nem disparado nem cancelado; um vivo por conversa (cenário 3). agendado_por_usuario nulo = o agente agendou.
-- conversas não tem UNIQUE (tenant_id, id): conversa_id referencia só o id (como turnos_agente e disparos_tempo).
-- O turno do disparo não tem mensagem gatilho: o gatilho é a mensagem ou o retorno, um turno por retorno (retentativa
-- do job retoma o mesmo turno). retorno_id nasce nulo: o ALTER não reescreve turnos_agente.

-- +goose Up
CREATE TABLE retornos (
    id                    uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id             uuid        NOT NULL REFERENCES tenants (id),
    conversa_id           uuid        NOT NULL REFERENCES conversas (id),
    motivo                text        NOT NULL CHECK (char_length(motivo) BETWEEN 1 AND 500),
    prometido             text        NOT NULL CHECK (char_length(prometido) BETWEEN 1 AND 1000),
    para_quando           timestamptz NOT NULL,
    agendado_por_usuario  uuid,
    disparado_em          timestamptz,
    cancelado_em          timestamptz,
    motivo_cancelamento   text        CHECK (char_length(motivo_cancelamento) BETWEEN 1 AND 500),
    cancelado_por_usuario uuid,
    criado_em             timestamptz NOT NULL DEFAULT now(),
    atualizado_em         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, agendado_por_usuario) REFERENCES usuarios (tenant_id, id)
        ON DELETE SET NULL (agendado_por_usuario),
    FOREIGN KEY (tenant_id, cancelado_por_usuario) REFERENCES usuarios (tenant_id, id)
        ON DELETE SET NULL (cancelado_por_usuario),
    CHECK (disparado_em IS NULL OR cancelado_em IS NULL),
    CHECK ((cancelado_em IS NULL) = (motivo_cancelamento IS NULL)),
    CHECK (cancelado_por_usuario IS NULL OR cancelado_em IS NOT NULL)
);
CREATE UNIQUE INDEX uq_retornos_vivo ON retornos (tenant_id, conversa_id)
    WHERE disparado_em IS NULL AND cancelado_em IS NULL;
-- Cenário 11: a automação "sem resposta" pergunta, por página de conversas, quem tem retorno vivo ou recente.
CREATE INDEX idx_retornos_tenant_id_conversa_id ON retornos (tenant_id, conversa_id);

-- turnos_agente já tem linhas: a FK e o CHECK nascem NOT VALID (lock curto, sem varrer a tabela); a 0063 valida e
-- cria o índice único sem travar a escrita.
ALTER TABLE turnos_agente
    ADD COLUMN retorno_id uuid,
    ALTER COLUMN mensagem_gatilho_id DROP NOT NULL,
    ADD CONSTRAINT turnos_agente_retorno_fk FOREIGN KEY (tenant_id, retorno_id) REFERENCES retornos (tenant_id, id) NOT VALID,
    ADD CONSTRAINT turnos_agente_gatilho_ou_retorno CHECK ((mensagem_gatilho_id IS NULL) <> (retorno_id IS NULL)) NOT VALID;

-- +goose Down
DELETE FROM turnos_agente WHERE retorno_id IS NOT NULL;
ALTER TABLE turnos_agente DROP COLUMN retorno_id, ALTER COLUMN mensagem_gatilho_id SET NOT NULL;
DROP TABLE retornos;
