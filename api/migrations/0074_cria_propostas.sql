-- Spec 044 ("Dados"). Dono: orquestrador. O tipo de aviso proposta_do_agente não precisa de migration: avisos.tipo é
-- validado no Go (0045), sem CHECK.
-- Um único índice parcial cobre os cenários 11 e 6: uma proposta aberta por fato e, depois de aprovada ou recusada,
-- nenhuma nova para o mesmo fato (a resposta do cliente à ação aprovada não gera outra). Só "não se aplica" libera.
-- executando: aprovada com o envio em curso (reserva antes da chamada externa); conta como aprovada no índice.
-- conversas não tem UNIQUE (tenant_id, id): conversa_id referencia só o id (como 0064).

-- +goose Up
CREATE TABLE propostas (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    id            uuid        NOT NULL DEFAULT uuidv7(),
    regra         text        NOT NULL CHECK (regra IN ('audiencia_sem_confirmacao', 'prazo_vencendo')),
    fato_id       uuid        NOT NULL,
    cliente_id    uuid        NOT NULL,
    conversa_id   uuid        REFERENCES conversas (id) ON DELETE SET NULL,
    ferramenta    text        NOT NULL CHECK (btrim(ferramenta) <> ''),
    motivo        text        NOT NULL CHECK (btrim(motivo) <> ''),
    status        text        NOT NULL DEFAULT 'aberta'
                  CHECK (status IN ('aberta', 'executando', 'aprovada', 'recusada', 'nao_se_aplica')),
    decidida_por  uuid,
    decidida_em   timestamptz,
    motivo_recusa text,
    criada_em     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id),
    FOREIGN KEY (tenant_id, decidida_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (decidida_por),
    CHECK ((status = 'aberta') = (decidida_em IS NULL))
);
CREATE UNIQUE INDEX uq_propostas_fato ON propostas (tenant_id, regra, fato_id)
    WHERE status IN ('aberta', 'executando', 'aprovada', 'recusada');
CREATE INDEX idx_propostas_status ON propostas (tenant_id, status, criada_em);

-- Auditoria: evento_id sem FK porque eventos são apagados em 30 dias (0073).
CREATE TABLE decisoes_orquestrador (
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    id          uuid        NOT NULL DEFAULT uuidv7(),
    evento_id   uuid        NOT NULL,
    regra       text        NOT NULL CHECK (regra IN ('audiencia_sem_confirmacao', 'prazo_vencendo')),
    resultado   text        NOT NULL CHECK (resultado IN ('propos', 'nada_a_fazer')),
    proposta_id uuid,
    criada_em   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, evento_id, regra),
    FOREIGN KEY (tenant_id, proposta_id) REFERENCES propostas (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX idx_decisoes_orquestrador_proposta ON decisoes_orquestrador (tenant_id, proposta_id);
-- Limpeza diária de todos os tenants (decisões sem proposta, 30 dias).
CREATE INDEX idx_decisoes_orquestrador_limpeza ON decisoes_orquestrador (criada_em) WHERE proposta_id IS NULL;

-- +goose Down
DROP TABLE decisoes_orquestrador;
DROP TABLE propostas;
