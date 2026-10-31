-- Spec 033-A ("Dados"). Donos: audiencia (audiencias, itens_barema_audiencia), processo (as 4
-- colunas novas de processos). Acordo e pós (033-C), testemunhas (033-B) e pauta (033-D) chegam com as suas partes.
-- As colunas novas de processos são nulas, sem padrão: o ALTER não reescreve a tabela (sql-altertable.md:308).
-- Semáforo e % de preparo são calculados no servidor a partir das contagens, nunca guardados (cenários 8 e 9).
-- FKs compostas com tenant_id: cliente, processo, usuário e item são sempre do mesmo escritório da audiência.

-- +goose Up
ALTER TABLE processos
    ADD COLUMN posicao_cliente text CHECK (posicao_cliente IN ('autor', 'reu', 'outro')),
    ADD COLUMN tribunal        text,
    ADD COLUMN vara            text,
    ADD COLUMN sistema         text;

CREATE TABLE audiencias (
    id                     uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id              uuid        NOT NULL REFERENCES tenants (id),
    cliente_id             uuid        NOT NULL,
    processo_id            uuid,
    numero_processo_manual text,
    tipo                   text        NOT NULL CHECK (tipo IN ('conciliacao', 'mediacao', 'instrucao_julgamento', 'una',
                                                                'inicial', 'justificacao', 'custodia', 'outras')),
    data_hora              timestamptz NOT NULL,
    local                  text,
    link                   text,
    status                 text        NOT NULL DEFAULT 'agendada'
        CHECK (status IN ('agendada', 'realizada', 'cancelada', 'redesignada')),
    advogado_id            uuid,
    colaborador_id         uuid,
    chave_idempotencia     text,
    criado_por             uuid        NOT NULL,
    criado_em              timestamptz NOT NULL DEFAULT now(),
    atualizado_em          timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id),
    FOREIGN KEY (tenant_id, processo_id) REFERENCES processos (tenant_id, id),
    FOREIGN KEY (tenant_id, advogado_id) REFERENCES usuarios (tenant_id, id),
    FOREIGN KEY (tenant_id, colaborador_id) REFERENCES usuarios (tenant_id, id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_audiencias_tenant_id_data_hora ON audiencias (tenant_id, data_hora, id);
CREATE INDEX idx_audiencias_tenant_id_cliente_id ON audiencias (tenant_id, cliente_id);
CREATE INDEX idx_audiencias_tenant_id_processo_id ON audiencias (tenant_id, processo_id);
CREATE INDEX idx_audiencias_tenant_id_advogado_id ON audiencias (tenant_id, advogado_id);
-- Criar com o mesmo Idempotency-Key devolve a mesma audiência (cenários 5 e 32).
CREATE UNIQUE INDEX idx_audiencias_tenant_id_chave_idempotencia ON audiencias (tenant_id, chave_idempotencia)
    WHERE chave_idempotencia IS NOT NULL;

-- Concluído grava quem e quando; pendente não guarda nenhum dos dois (cenário 7).
CREATE TABLE itens_barema_audiencia (
    id             uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    audiencia_id   uuid        NOT NULL,
    categoria      text        NOT NULL CHECK (categoria IN ('geral', 'conciliacao', 'testemunhas')),
    rotulo         text        NOT NULL CHECK (btrim(rotulo) <> ''),
    ordem          integer     NOT NULL,
    status         text        NOT NULL DEFAULT 'pendente' CHECK (status IN ('pendente', 'concluido')),
    responsavel_id uuid,
    concluido_em   timestamptz,
    observacao     text,
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, audiencia_id) REFERENCES audiencias (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, responsavel_id) REFERENCES usuarios (tenant_id, id),
    CHECK ((status = 'concluido') = (concluido_em IS NOT NULL)),
    CHECK (status = 'concluido' OR responsavel_id IS NULL)
);
CREATE INDEX idx_itens_barema_audiencia_tenant_id_audiencia_id
    ON itens_barema_audiencia (tenant_id, audiencia_id, categoria, ordem);

-- +goose Down
DROP TABLE itens_barema_audiencia;
DROP TABLE audiencias;
ALTER TABLE processos
    DROP COLUMN sistema, DROP COLUMN vara, DROP COLUMN tribunal, DROP COLUMN posicao_cliente;
