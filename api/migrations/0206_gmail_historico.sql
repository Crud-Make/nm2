-- Dono: módulo processo (spec 086). Marca que a conta já pôs na fila a leitura dos últimos 90 dias da INBOX.

-- +goose Up
ALTER TABLE gmail_contas ADD COLUMN historico_em timestamptz;

-- +goose Down
ALTER TABLE gmail_contas DROP COLUMN historico_em;
