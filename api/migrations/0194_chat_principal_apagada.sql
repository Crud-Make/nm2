-- +goose Up
-- A conversa principal com o agente que a pessoa apagou (saiu) deixa de ser a principal; senão abrir dá 404.
UPDATE chat_conversas c SET principal = false
WHERE c.tipo = 'agente' AND c.principal
  AND NOT EXISTS (SELECT 1 FROM chat_participantes p WHERE p.tenant_id = c.tenant_id AND p.conversa_id = c.id);

-- +goose Down
SELECT 1;
