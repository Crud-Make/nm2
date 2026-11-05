-- Dono: módulo agente (spec 053). A resposta do agente represada pelo modo assistido até a equipe decidir.
-- Um pendente por conversa (cenário 6): o índice único parcial é a trava da corrida, como uq_retornos_vivo (0062).
-- Um rascunho por turno: a retentativa do turno não duplica. conversas e turnos_agente não têm UNIQUE (tenant_id, id):
-- referenciam só o id (como retornos); usuarios (0030) vai por FK composta.

-- +goose Up
CREATE TABLE respostas_pendentes (
    id              uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id       uuid        NOT NULL REFERENCES tenants (id),
    conversa_id     uuid        NOT NULL REFERENCES conversas (id),
    turno_id        uuid        NOT NULL REFERENCES turnos_agente (id),
    texto_original  text        NOT NULL CHECK (char_length(texto_original) BETWEEN 1 AND 12000),
    texto_editado   text        CHECK (char_length(texto_editado) BETWEEN 1 AND 12000),
    estado          text        NOT NULL DEFAULT 'pendente'
        CHECK (estado IN ('pendente', 'enviada', 'editada_e_enviada', 'descartada')),
    decidido_por_id uuid,
    decidido_em     timestamptz,
    criado_em       timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, turno_id),
    CHECK ((estado = 'pendente') = (decidido_em IS NULL)),
    CHECK (decidido_por_id IS NULL OR decidido_em IS NOT NULL),
    CHECK (estado <> 'editada_e_enviada' OR texto_editado IS NOT NULL),
    FOREIGN KEY (tenant_id, decidido_por_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (decidido_por_id)
);
CREATE UNIQUE INDEX uq_respostas_pendentes_pendente ON respostas_pendentes (tenant_id, conversa_id)
    WHERE estado = 'pendente';
CREATE INDEX idx_respostas_pendentes_tenant_id_conversa_id ON respostas_pendentes (tenant_id, conversa_id);
CREATE INDEX idx_respostas_pendentes_tenant_id_decidido_por_id ON respostas_pendentes (tenant_id, decidido_por_id)
    WHERE decidido_por_id IS NOT NULL;

-- Padrão constante: o ALTER não reescreve agentes (cenário 8: liga por papel).
ALTER TABLE agentes ADD COLUMN modo_assistido boolean NOT NULL DEFAULT false;

-- O turno represado fecha 'aguardando_aprovacao' e vira 'respondeu' no envio. O CHECK novo nasce NOT VALID (lock
-- curto, sem varrer turnos_agente); a 0120 valida sem travar a escrita, como a 0062/0063.
ALTER TABLE turnos_agente
    DROP CONSTRAINT turnos_agente_resultado_check,
    ADD CONSTRAINT turnos_agente_resultado_check
        CHECK (resultado IN ('respondeu', 'passou', 'filtrado', 'falhou', 'aguardando_aprovacao')) NOT VALID;

-- +goose Down
ALTER TABLE turnos_agente
    DROP CONSTRAINT turnos_agente_resultado_check,
    ADD CONSTRAINT turnos_agente_resultado_check CHECK (resultado IN ('respondeu', 'passou', 'filtrado', 'falhou'));
ALTER TABLE agentes DROP COLUMN modo_assistido;
DROP TABLE respostas_pendentes;
