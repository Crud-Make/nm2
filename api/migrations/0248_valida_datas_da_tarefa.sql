-- Spec 055-B (tarefas). A 0135 criou a regra "início não passa do prazo" sem conferir as linhas que já existiam. Conferidas em
-- produção em 28/12/2026: nenhuma fora da regra.

-- +goose Up
ALTER TABLE tarefas VALIDATE CONSTRAINT tarefas_inicio_prazo_check;

-- +goose Down
ALTER TABLE tarefas
    DROP CONSTRAINT tarefas_inicio_prazo_check,
    ADD CONSTRAINT tarefas_inicio_prazo_check CHECK (inicio IS NULL OR prazo IS NULL OR inicio <= prazo) NOT VALID;
