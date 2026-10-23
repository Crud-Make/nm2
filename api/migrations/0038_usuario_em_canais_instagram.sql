-- Dono: módulo instagram (spec 007). O @ da conta, para o cartão de Conexões mostrar quem está ligado
-- (o ig_conta_id não diz nada a ninguém); preenchido quando o admin troca o token.

-- +goose Up
ALTER TABLE canais_instagram ADD COLUMN usuario text;

-- +goose Down
ALTER TABLE canais_instagram DROP COLUMN usuario;
