-- Spec 084: atribuir_responsavel do Caco guarda o responsável anterior da tarefa para o Desfazer voltar.
-- +goose Up
ALTER TABLE caco_acoes ADD COLUMN responsavel_anterior uuid;

-- +goose Down
ALTER TABLE caco_acoes DROP COLUMN responsavel_anterior;
