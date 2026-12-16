-- Busca híbrida da base de conhecimento: o texto de cada trecho também é buscado por palavra (nome próprio, número
-- de processo, sigla), somado à busca por significado.

-- +goose Up
ALTER TABLE trechos_conhecimento
    ADD COLUMN busca tsvector GENERATED ALWAYS AS (to_tsvector('portuguese', conteudo)) STORED;
CREATE INDEX ix_trechos_conhecimento_busca ON trechos_conhecimento USING gin (busca);

-- +goose Down
DROP INDEX ix_trechos_conhecimento_busca;
ALTER TABLE trechos_conhecimento DROP COLUMN busca;
