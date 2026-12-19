-- +goose Up
-- Áreas do escritório: fonte com áreas só volta ao Caco de quem é dessas áreas e da direção (admin); vazio = toda a equipe.
ALTER TABLE fontes_conhecimento ADD COLUMN areas text[] NOT NULL DEFAULT '{}'
    CHECK (areas <@ ARRAY['juridico', 'comercial', 'marketing', 'financeiro', 'atendimento']::text[]);
ALTER TABLE usuarios ADD COLUMN areas text[] NOT NULL DEFAULT '{}'
    CHECK (areas <@ ARRAY['juridico', 'comercial', 'marketing', 'financeiro', 'atendimento']::text[]);

-- +goose Down
ALTER TABLE usuarios DROP COLUMN areas;
ALTER TABLE fontes_conhecimento DROP COLUMN areas;
