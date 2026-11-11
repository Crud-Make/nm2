-- Spec 051-A ("Dados"). Dono: tarefa. A agenda do NM ONE lia lead_tasks; no NM 2.0 o evento é a tarefa com hora.
-- Todas as colunas são opcionais ou têm padrão: a tela de Tarefas (spec 045) não muda.
-- contato_id por FK composta: contatos tem UNIQUE (tenant_id, id) desde a 0041.

-- +goose Up
ALTER TABLE tarefas
    ADD COLUMN tipo         text NOT NULL DEFAULT 'tarefa'
                            CHECK (tipo IN ('tarefa', 'ligacao', 'reuniao', 'compromisso', 'audiencia')),
    ADD COLUMN inicio       timestamptz,
    ADD COLUMN duracao_min  int  CHECK (duracao_min BETWEEN 15 AND 120),
    ADD COLUMN contato_id   uuid,
    ADD COLUMN link_reuniao text CHECK (char_length(link_reuniao) BETWEEN 1 AND 500),
    ADD FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id) ON DELETE SET NULL (contato_id);
CREATE INDEX idx_tarefas_inicio ON tarefas (tenant_id, inicio);

-- +goose Down
DROP INDEX idx_tarefas_inicio;
ALTER TABLE tarefas DROP COLUMN link_reuniao, DROP COLUMN contato_id, DROP COLUMN duracao_min, DROP COLUMN inicio,
    DROP COLUMN tipo;
