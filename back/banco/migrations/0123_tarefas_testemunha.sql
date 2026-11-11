-- Spec 033, decisões de 05/11 (item 20, "Agendar orientação"). Dono: tarefa. A orientação da testemunha vira tarefa
-- ligada a ela; FK composta com o tenant (testemunhas_audiencia tem UNIQUE (tenant_id, id) desde a 0096).
-- Remover a testemunha não apaga a tarefa: só solta o vínculo.

-- +goose Up
ALTER TABLE tarefas
    ADD COLUMN testemunha_id uuid,
    ADD FOREIGN KEY (tenant_id, testemunha_id) REFERENCES testemunhas_audiencia (tenant_id, id)
        ON DELETE SET NULL (testemunha_id);
CREATE INDEX idx_tarefas_tenant_id_testemunha_id ON tarefas (tenant_id, testemunha_id) WHERE testemunha_id IS NOT NULL;

-- +goose Down
DROP INDEX idx_tarefas_tenant_id_testemunha_id;
ALTER TABLE tarefas DROP COLUMN testemunha_id;
