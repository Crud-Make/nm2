-- Dono: módulo conversa (spec 018, item 13). Marca a mensagem que uma regra de automação mandou: ela não é âncora do
-- "sem resposta", senão a regra cobraria o cliente para sempre. Coluna com default constante: o ADD não reescreve a
-- tabela (só metadado). autor continua 'ia' para a tela; a origem fica nesta coluna, sem mexer no CHECK de autor.

-- +goose Up
ALTER TABLE mensagens ADD COLUMN da_automacao boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE mensagens DROP COLUMN da_automacao;
