-- Dono: producao (spec 054, "Dados"). O acervo de legislação ganha embedding por artigo para a busca híbrida do agente.
-- Sem tenant_id, como na 0113: lei é pública e a carga é da plataforma. Nenhum dado de cliente entra aqui.

-- +goose Up
ALTER TABLE artigos_legislacao
    ADD COLUMN embedding        public.vector(1536),
    ADD COLUMN hash_texto       text,
    ADD COLUMN modelo_embedding text;

CREATE INDEX artigos_legislacao_embedding_idx ON artigos_legislacao USING hnsw (embedding public.vector_cosine_ops);

ALTER TABLE normas_legislacao
    ADD COLUMN erro_carga text,
    ADD COLUMN tentou_em  timestamptz;

-- Q4 da spec 054: Lei 8.213/91 e Lei 8.212/91 já vieram na 0113; entram as três que faltam.
INSERT INTO normas_legislacao (apelido, nome_oficial, url_fonte, area, ordem) VALUES
  ('Decreto 3.048/99', 'Decreto nº 3.048/1999 — Regulamento da Previdência Social',
   'https://www.planalto.gov.br/ccivil_03/decreto/d3048.htm', 'Previdenciário', 11),
  ('EC 103/2019', 'Emenda Constitucional nº 103/2019 — Reforma da Previdência',
   'https://www.planalto.gov.br/ccivil_03/constituicao/emendas/emc/emc103.htm', 'Previdenciário', 12),
  ('Lei 13.467/17', 'Lei nº 13.467/2017 — Reforma Trabalhista',
   'https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2017/lei/l13467.htm', 'Trabalhista', 13)
ON CONFLICT (apelido) DO NOTHING;

-- +goose Down
DELETE FROM normas_legislacao WHERE apelido IN ('Decreto 3.048/99', 'EC 103/2019', 'Lei 13.467/17');
ALTER TABLE normas_legislacao DROP COLUMN tentou_em, DROP COLUMN erro_carga;
DROP INDEX artigos_legislacao_embedding_idx;
ALTER TABLE artigos_legislacao DROP COLUMN modelo_embedding, DROP COLUMN hash_texto, DROP COLUMN embedding;
