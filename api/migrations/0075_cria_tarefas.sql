-- Spec 045-A ("Dados"). Dono: tarefa.
-- Vínculos por FK composta (tenant_id, x): clientes, processos, movimentacoes, audiencias e usuarios têm
-- UNIQUE (tenant_id, id) (0069, 0060, 0071, 0030). ON DELETE SET NULL (coluna) zera só o vínculo, não o tenant_id
-- (cenários 18 e 19).
-- chave_origem: fato do agente (nunca duplica, cenário 17) ou o Idempotency-Key quando a pessoa manda um (cenário 6);
-- pessoa sem chave fica NULL, e NULLs não colidem no UNIQUE.

-- +goose Up
CREATE TABLE tarefas (
    tenant_id       uuid        NOT NULL REFERENCES tenants (id),
    id              uuid        NOT NULL DEFAULT uuidv7(),
    descricao       text        NOT NULL CHECK (char_length(btrim(descricao)) BETWEEN 1 AND 500),
    responsavel_id  uuid,
    prioridade      text        NOT NULL DEFAULT 'media' CHECK (prioridade IN ('baixa', 'media', 'alta', 'urgente')),
    prazo           timestamptz,
    status          text        NOT NULL DEFAULT 'pendente' CHECK (status IN ('pendente', 'em_andamento', 'concluida')),
    precisa_ajuda   boolean     NOT NULL DEFAULT false,
    cliente_id      uuid,
    processo_id     uuid,
    audiencia_id    uuid,
    movimentacao_id uuid,
    origem          text        NOT NULL
                    CHECK (origem IN ('pessoa', 'agente_tarefas', 'agente_processos', 'orquestrador')),
    motivo          text        CHECK (btrim(motivo) <> ''),
    chave_origem    text,
    criada_por      uuid,
    concluida_por   uuid,
    concluida_em    timestamptz,
    criada_em       timestamptz NOT NULL DEFAULT now(),
    atualizada_em   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, origem, chave_origem),
    CHECK (origem = 'pessoa' OR (chave_origem IS NOT NULL AND motivo IS NOT NULL)),
    CHECK ((status = 'concluida') = (concluida_em IS NOT NULL)),
    FOREIGN KEY (tenant_id, responsavel_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (responsavel_id),
    FOREIGN KEY (tenant_id, criada_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (criada_por),
    FOREIGN KEY (tenant_id, concluida_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (concluida_por),
    FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id) ON DELETE SET NULL (cliente_id),
    FOREIGN KEY (tenant_id, processo_id) REFERENCES processos (tenant_id, id) ON DELETE SET NULL (processo_id),
    FOREIGN KEY (tenant_id, audiencia_id) REFERENCES audiencias (tenant_id, id) ON DELETE SET NULL (audiencia_id),
    FOREIGN KEY (tenant_id, movimentacao_id) REFERENCES movimentacoes (tenant_id, id)
        ON DELETE SET NULL (movimentacao_id)
);
CREATE INDEX idx_tarefas_responsavel ON tarefas (tenant_id, responsavel_id, status, prazo);
CREATE INDEX idx_tarefas_processo ON tarefas (tenant_id, processo_id);
CREATE INDEX idx_tarefas_cliente ON tarefas (tenant_id, cliente_id);
-- Sem estes, apagar audiência, movimentação ou usuário varreria tarefas para o SET NULL.
CREATE INDEX idx_tarefas_audiencia ON tarefas (tenant_id, audiencia_id);
CREATE INDEX idx_tarefas_movimentacao ON tarefas (tenant_id, movimentacao_id);

CREATE TABLE tarefas_observacoes (
    tenant_id uuid        NOT NULL REFERENCES tenants (id),
    id        uuid        NOT NULL DEFAULT uuidv7(),
    tarefa_id uuid        NOT NULL,
    autor_id  uuid,
    texto     text        NOT NULL CHECK (char_length(btrim(texto)) BETWEEN 1 AND 2000),
    criada_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, autor_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (autor_id)
);
CREATE INDEX idx_tarefas_observacoes_tarefa ON tarefas_observacoes (tenant_id, tarefa_id, criada_em);

-- +goose Down
DROP TABLE tarefas_observacoes;
DROP TABLE tarefas;
