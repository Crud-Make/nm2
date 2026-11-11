-- Dono: módulo conversa. Reação do cliente a uma mensagem; nula quando não há ou foi removida.

-- +goose Up
ALTER TABLE mensagens ADD COLUMN reacao text;
