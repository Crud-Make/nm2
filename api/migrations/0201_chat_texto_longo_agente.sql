-- +goose Up
-- Na conversa com o agente interno (Caco) o texto vai até 100000 caracteres, resposta e pergunta. O CHECK não vê o
-- tipo da conversa: o teto de 4000 das outras conversas fica no Go (chat.paraGravar).
ALTER TABLE chat_mensagens DROP CONSTRAINT chat_mensagens_texto_check;
ALTER TABLE chat_mensagens ADD CONSTRAINT chat_mensagens_texto_check CHECK (char_length(texto) <= 100000);

-- +goose Down
UPDATE chat_mensagens SET texto = left(texto, 4000) WHERE char_length(texto) > 4000;
ALTER TABLE chat_mensagens DROP CONSTRAINT chat_mensagens_texto_check;
ALTER TABLE chat_mensagens ADD CONSTRAINT chat_mensagens_texto_check CHECK (char_length(texto) <= 4000);
