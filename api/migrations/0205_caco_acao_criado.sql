-- Spec 078: o que a ação do Caco criou (para o Desfazer real) e a mensagem do aviso ligada à ação.

-- +goose Up
ALTER TABLE caco_acoes ADD COLUMN criado_id uuid, ADD COLUMN cliente_id uuid;
ALTER TABLE chat_mensagens ADD COLUMN caco_acao_id uuid;

-- +goose Down
ALTER TABLE chat_mensagens DROP COLUMN caco_acao_id;
ALTER TABLE caco_acoes DROP COLUMN criado_id, DROP COLUMN cliente_id;
