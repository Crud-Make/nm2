-- Dono: módulo drive (spec 089, item 4). Pastas que a sincronização periódica percorre ([{id, nome}], até 20);
-- vazio = o Drive inteiro, como antes. Default constante: o ADD COLUMN não reescreve a tabela.

-- +goose Up
ALTER TABLE drive_contas ADD COLUMN pastas_permitidas jsonb NOT NULL DEFAULT '[]';

-- +goose Down
ALTER TABLE drive_contas DROP COLUMN pastas_permitidas;
