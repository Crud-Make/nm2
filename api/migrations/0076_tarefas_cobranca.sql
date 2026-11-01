-- Spec 045-B, item 11 (cobrança diária). Dono: tarefa.
-- cobrada_em: o dia (São Paulo) em que a tarefa fatal já avisou o responsável; escalada_em: o dia em que a urgente
-- parada já avisou o admin. Uma marca por dia: o job que repete no mesmo dia não abre o aviso de novo (retry seguro).
-- Colunas nulas, sem padrão: o ALTER não reescreve a tabela (sql-altertable.md:308).

-- +goose Up
ALTER TABLE tarefas
    ADD COLUMN cobrada_em  date,
    ADD COLUMN escalada_em date;

-- +goose Down
ALTER TABLE tarefas DROP COLUMN escalada_em, DROP COLUMN cobrada_em;
