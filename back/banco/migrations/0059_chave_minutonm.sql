-- Dono: módulo plataforma/chaves (spec 025; spec 019, item 19). A chave própria do MinutoNM entra na Central de chaves
-- (Thiago, 28/10/2026: "Terceira chave na tela").

-- +goose Up
ALTER TABLE chaves_plataforma DROP CONSTRAINT chaves_plataforma_provedor_check;
ALTER TABLE chaves_plataforma ADD CONSTRAINT chaves_plataforma_provedor_check
    CHECK (provedor IN ('anthropic', 'openai', 'minutonm'));

-- +goose Down
DELETE FROM chaves_plataforma WHERE provedor = 'minutonm';
ALTER TABLE chaves_plataforma DROP CONSTRAINT chaves_plataforma_provedor_check;
ALTER TABLE chaves_plataforma ADD CONSTRAINT chaves_plataforma_provedor_check
    CHECK (provedor IN ('anthropic', 'openai'));
