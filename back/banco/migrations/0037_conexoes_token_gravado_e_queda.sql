-- Dono: módulos whatsapp e instagram (spec 007). token_gravado_em conta os 60 dias do token do Instagram;
-- caiu_em marca o erro 190 da Meta no envio e é apagado quando o admin grava um token novo.

-- +goose Up
ALTER TABLE canais_whatsapp
    ADD COLUMN token_gravado_em timestamptz,
    ADD COLUMN caiu_em          timestamptz;
ALTER TABLE canais_instagram
    ADD COLUMN token_gravado_em timestamptz,
    ADD COLUMN caiu_em          timestamptz;

-- +goose Down
ALTER TABLE canais_instagram DROP COLUMN caiu_em, DROP COLUMN token_gravado_em;
ALTER TABLE canais_whatsapp DROP COLUMN caiu_em, DROP COLUMN token_gravado_em;
