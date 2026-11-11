-- Dono: módulo whatsapp (spec 007). O número como a pessoa lê (+1 555-200-2801), para o cartão de Conexões não
-- mostrar o phone_number_id; preenchido na primeira leitura com token ou na troca do token.

-- +goose Up
ALTER TABLE canais_whatsapp ADD COLUMN numero_exibido text;

-- +goose Down
ALTER TABLE canais_whatsapp DROP COLUMN numero_exibido;
