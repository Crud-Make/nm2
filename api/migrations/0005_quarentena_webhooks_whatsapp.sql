-- Dono: módulo whatsapp. Motivo de o webhook não ter entrado na caixa de entrada; nulo quando entrou.

-- +goose Up
ALTER TABLE webhooks_whatsapp ADD COLUMN quarentena text;
