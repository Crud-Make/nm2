-- +goose Up
-- O client id e o secret do app OAuth do Google cadastrados pela tela Chaves, quando o .env da VPS não os tem.
ALTER TABLE chaves_plataforma DROP CONSTRAINT chaves_plataforma_provedor_check;
ALTER TABLE chaves_plataforma ADD CONSTRAINT chaves_plataforma_provedor_check
    CHECK (provedor IN ('anthropic', 'openai', 'minutonm', 'google_client_id', 'google_client_secret'));

-- +goose Down
DELETE FROM chaves_plataforma WHERE provedor IN ('google_client_id', 'google_client_secret');
ALTER TABLE chaves_plataforma DROP CONSTRAINT chaves_plataforma_provedor_check;
ALTER TABLE chaves_plataforma ADD CONSTRAINT chaves_plataforma_provedor_check
    CHECK (provedor IN ('anthropic', 'openai', 'minutonm'));
