-- +goose Up
-- Spec 090 ("Dados"): o documento da Produção ganha a aba (categoria), o tipo fino, a área e a origem (modelo com
-- marcadores ou redigido pelo Caco). Os antigos herdam a categoria do tipo (peticao ou documento); o DEFAULT só
-- cobre quem grava sem dizer, e as queries do módulo sempre dizem. O índice serve o filtro "Meus documentos".
ALTER TABLE documentos_producao ADD COLUMN categoria text NOT NULL DEFAULT 'documento';
UPDATE documentos_producao SET categoria = tipo WHERE tipo = 'peticao';
ALTER TABLE documentos_producao ADD CONSTRAINT documentos_producao_categoria_check
    CHECK (categoria IN ('peticao', 'contrato', 'documento', 'oficio', 'outro'));
ALTER TABLE documentos_producao ADD COLUMN tipo_documento text
    CHECK (char_length(btrim(tipo_documento)) BETWEEN 1 AND 120);
ALTER TABLE documentos_producao ADD COLUMN area text CHECK (char_length(area) <= 80);
ALTER TABLE documentos_producao ADD COLUMN origem text NOT NULL DEFAULT 'modelo'
    CHECK (origem IN ('modelo', 'caco'));
CREATE INDEX idx_documentos_producao_tenant_id_autor_id_atualizado_em
    ON documentos_producao (tenant_id, autor_id, atualizado_em DESC, id DESC);

-- +goose Down
DROP INDEX idx_documentos_producao_tenant_id_autor_id_atualizado_em;
ALTER TABLE documentos_producao DROP COLUMN origem;
ALTER TABLE documentos_producao DROP COLUMN area;
ALTER TABLE documentos_producao DROP COLUMN tipo_documento;
ALTER TABLE documentos_producao DROP COLUMN categoria;
