-- Spec 055-D2 ("Calendário, Gantt e Tabela, fixados"). Dono: tarefa. As três são visualizações presas ao nó, como
-- Lista, Quadro e Painel; a config (datas, escala, calculos) é validada no Go e a consulta é montada em Go (decisão
-- 025). O CHECK do tipo mantém o painel da 0143: NOT VALID e validado em seguida, no mesmo padrão (a migration roda
-- numa transação só; tabela pequena).

-- +goose Up
ALTER TABLE visualizacoes
    DROP CONSTRAINT visualizacoes_tipo_check,
    ADD CONSTRAINT visualizacoes_tipo_check
        CHECK (tipo IN ('lista', 'quadro', 'painel', 'calendario', 'gantt', 'tabela')) NOT VALID;
ALTER TABLE visualizacoes VALIDATE CONSTRAINT visualizacoes_tipo_check;

-- +goose Down
-- As visualizações novas não cabem no CHECK antigo.
DELETE FROM visualizacoes WHERE tipo IN ('calendario', 'gantt', 'tabela');
ALTER TABLE visualizacoes
    DROP CONSTRAINT visualizacoes_tipo_check,
    ADD CONSTRAINT visualizacoes_tipo_check CHECK (tipo IN ('lista', 'quadro', 'painel'));
