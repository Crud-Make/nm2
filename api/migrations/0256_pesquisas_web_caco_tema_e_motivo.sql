-- Spec 115 ("Dados"), decisão 039. Dono: orquestrador. A direção audita o que saiu para a internet: tema é o texto
-- exatamente como saiu, já limpo; a recusada guarda só o motivo, nunca o texto, e não conta no limite do dia.

-- +goose Up
ALTER TABLE pesquisas_web_caco DROP CONSTRAINT pesquisas_web_caco_resultado_check,
    ADD CONSTRAINT pesquisas_web_caco_resultado_check
        CHECK (resultado IN ('iniciada', 'ok', 'sem_fonte', 'falhou', 'demorou', 'desligada', 'recusada')),
    ADD COLUMN tema text CHECK (char_length(tema) <= 200),
    ADD COLUMN motivo text CHECK (motivo IN ('dado_do_escritorio', 'sem_assunto', 'limite', 'falha'));

-- +goose Down
DELETE FROM pesquisas_web_caco WHERE resultado = 'recusada';
ALTER TABLE pesquisas_web_caco DROP COLUMN tema, DROP COLUMN motivo, DROP CONSTRAINT pesquisas_web_caco_resultado_check,
    ADD CONSTRAINT pesquisas_web_caco_resultado_check
        CHECK (resultado IN ('iniciada', 'ok', 'sem_fonte', 'falhou', 'demorou', 'desligada'));
