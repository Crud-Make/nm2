-- Spec 055-E0 ("contrato e dados fixados"). Dono: automacao. Qual gatilho existe passa a ser decidido em Go
-- (gatilho.Valido); o banco só garante o formato (entidade.fato, minúsculas e sublinhado, até 60). O nome do CHECK é
-- o que a 0051 criou inline. NOT VALID e validado em seguida, no padrão da 0135; a
-- migration roda numa transação só, então o lock da tabela vai até o commit (tabela pequena).

-- +goose Up
ALTER TABLE regras_automacao
    DROP CONSTRAINT regras_automacao_gatilho_check,
    ADD CONSTRAINT regras_automacao_gatilho_check
        CHECK (char_length(gatilho) <= 60 AND gatilho ~ '^[a-z_]+(\.[a-z_]+)*$') NOT VALID;
ALTER TABLE regras_automacao VALIDATE CONSTRAINT regras_automacao_gatilho_check;

-- +goose Down
-- As regras de gatilho fora dos cinco de conversa não cabem no CHECK antigo (as execuções vão no cascade).
DELETE FROM regras_automacao
WHERE gatilho NOT IN ('lead.recebido', 'mensagem.recebida', 'reuniao.marcada', 'reuniao.desmarcada', 'sem_resposta');
ALTER TABLE regras_automacao
    DROP CONSTRAINT regras_automacao_gatilho_check,
    ADD CONSTRAINT regras_automacao_gatilho_check
        CHECK (gatilho IN ('lead.recebido', 'mensagem.recebida', 'reuniao.marcada', 'reuniao.desmarcada', 'sem_resposta'));
