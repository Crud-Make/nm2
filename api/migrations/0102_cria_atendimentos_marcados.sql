-- Spec 047 parte A ("Dados"). Dono: agenda. Atendimento marcado pelo link público.
-- A reserva serializa por tenant (pg_advisory_xact_lock); o EXCLUDE é a segunda barreira contra sobreposição.

-- +goose Up
CREATE EXTENSION IF NOT EXISTS btree_gist SCHEMA public;

CREATE TABLE atendimentos_marcados (
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    id             uuid        NOT NULL DEFAULT uuidv7(),
    contato_id     uuid        NOT NULL,
    responsavel_id uuid,
    inicio         timestamptz NOT NULL,
    fim            timestamptz NOT NULL,
    modalidade     text        NOT NULL CHECK (modalidade IN ('presencial', 'telefone')),
    tarefa_id      uuid,
    link_id        uuid        NOT NULL,
    status         text        NOT NULL DEFAULT 'marcado' CHECK (status IN ('marcado', 'desmarcado')),
    criado_em      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, link_id),
    CHECK (inicio < fim),
    FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id),
    FOREIGN KEY (tenant_id, responsavel_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (responsavel_id),
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE SET NULL (tarefa_id),
    FOREIGN KEY (tenant_id, link_id) REFERENCES links_agendamento (tenant_id, id),
    CONSTRAINT ex_atendimentos_marcados_sobreposicao
        EXCLUDE USING gist (tenant_id WITH =, tstzrange(inicio, fim) WITH &&) WHERE (status = 'marcado')
);

ALTER TABLE links_agendamento
    ADD FOREIGN KEY (tenant_id, atendimento_id) REFERENCES atendimentos_marcados (tenant_id, id);

-- +goose Down
ALTER TABLE links_agendamento DROP CONSTRAINT links_agendamento_tenant_id_atendimento_id_fkey;
DROP TABLE atendimentos_marcados;
