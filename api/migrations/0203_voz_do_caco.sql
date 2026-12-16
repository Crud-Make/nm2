-- Spec 079: a fala gerada da resposta do Caco fica guardada como mídia avulsa (cache: não paga a OpenAI de novo).
-- Coluna nula sem default: o ADD COLUMN não reescreve a tabela.

-- +goose Up
ALTER TABLE chat_mensagens ADD COLUMN voz_midia_id uuid;

-- +goose Down
ALTER TABLE chat_mensagens DROP COLUMN voz_midia_id;
