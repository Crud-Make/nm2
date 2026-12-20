-- +goose Up
-- Spec 092 (autonomia): o cartão guarda o hash do que mostrou (tipo, resumo, rascunho); o aceite só vale se o
-- conteúdo e o destino atuais baterem. Nulo nas propostas antigas e nas de tarefa (o cartão completa o rascunho).
ALTER TABLE propostas_agente_interno ADD COLUMN hash_conteudo text CHECK (char_length(hash_conteudo) = 64);

-- +goose Down
ALTER TABLE propostas_agente_interno DROP COLUMN hash_conteudo;
