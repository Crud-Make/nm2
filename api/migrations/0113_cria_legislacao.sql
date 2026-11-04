-- Dono: producao (spec 034-B, "Dados"). Normas e artigos da Fundamentação.
-- Sem tenant_id, de propósito: lei é pública e a carga é da plataforma, igual para todo escritório (spec 034, "Dados").
-- Só o job de carga escreve; as rotas só leem. Nenhum dado de cliente entra aqui.

-- +goose Up
CREATE TABLE normas_legislacao (
    id            uuid        PRIMARY KEY DEFAULT uuidv7(),
    apelido       text        NOT NULL UNIQUE CHECK (char_length(apelido) BETWEEN 1 AND 40),
    nome_oficial  text        NOT NULL,
    url_fonte     text        NOT NULL CHECK (url_fonte LIKE 'https://www.planalto.gov.br/%'),
    area          text,
    ordem         integer     NOT NULL DEFAULT 100,
    artigos_count integer     NOT NULL DEFAULT 0,
    carregada_em  timestamptz
);

CREATE TABLE artigos_legislacao (
    id       uuid    PRIMARY KEY DEFAULT uuidv7(),
    norma_id uuid    NOT NULL REFERENCES normas_legislacao (id) ON DELETE CASCADE,
    numero   text    NOT NULL,
    ordem    integer NOT NULL,
    texto    text    NOT NULL,
    -- 'portuguese' tira o radical e a palavra vazia (spec 034, item 14).
    busca    tsvector GENERATED ALWAYS AS (to_tsvector('portuguese', texto)) STORED,
    UNIQUE (norma_id, numero, ordem)
);

CREATE INDEX artigos_legislacao_busca_idx ON artigos_legislacao USING gin (busca);

-- As normas que o NM ONE carregava (20260830000000_legislacao.sql); outras entram depois sem migration.
INSERT INTO normas_legislacao (apelido, nome_oficial, url_fonte, area, ordem) VALUES
  ('CF/88', 'Constituição da República Federativa do Brasil de 1988',
   'https://www.planalto.gov.br/ccivil_03/constituicao/constituicao.htm', 'Constitucional', 1),
  ('Código Civil', 'Lei nº 10.406/2002 — Código Civil',
   'https://www.planalto.gov.br/ccivil_03/leis/2002/l10406compilada.htm', 'Civil', 2),
  ('CPC', 'Lei nº 13.105/2015 — Código de Processo Civil',
   'https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2015/lei/l13105.htm', 'Processual', 3),
  ('CLT', 'Decreto-Lei nº 5.452/1943 — Consolidação das Leis do Trabalho',
   'https://www.planalto.gov.br/ccivil_03/decreto-lei/del5452.htm', 'Trabalhista', 4),
  ('CDC', 'Lei nº 8.078/1990 — Código de Defesa do Consumidor',
   'https://www.planalto.gov.br/ccivil_03/leis/l8078compilado.htm', 'Consumidor', 5),
  ('Lei 8.213/91', 'Lei nº 8.213/1991 — Planos de Benefícios da Previdência Social',
   'https://www.planalto.gov.br/ccivil_03/leis/l8213cons.htm', 'Previdenciário', 6),
  ('Lei 8.212/91', 'Lei nº 8.212/1991 — Custeio da Seguridade Social',
   'https://www.planalto.gov.br/ccivil_03/leis/l8212cons.htm', 'Previdenciário', 7),
  ('Código Penal', 'Decreto-Lei nº 2.848/1940 — Código Penal',
   'https://www.planalto.gov.br/ccivil_03/decreto-lei/del2848compilado.htm', 'Criminal', 8),
  ('CPP', 'Decreto-Lei nº 3.689/1941 — Código de Processo Penal',
   'https://www.planalto.gov.br/ccivil_03/decreto-lei/del3689compilado.htm', 'Criminal', 9),
  ('ECA', 'Lei nº 8.069/1990 — Estatuto da Criança e do Adolescente',
   'https://www.planalto.gov.br/ccivil_03/leis/l8069.htm', 'Família', 10);

-- +goose Down
DROP TABLE artigos_legislacao;
DROP TABLE normas_legislacao;
