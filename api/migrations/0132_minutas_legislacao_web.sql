-- Dono: módulo minutas (spec 056-C3). O pedido guarda os artigos de lei escolhidos para o contexto (lista de
-- {norma, numero}) e se a redação pode pesquisar na web; a conclusão guarda as fontes da web citadas (lista de
-- {url, titulo, trecho}) e se a pesquisa ficou indisponível. Default constante e colunas nulas: o ADD COLUMN não
-- reescreve a tabela. minutas já tem linhas: os CHECK nascem NOT VALID num só ALTER (lock curto, sem varrer) e cada
-- VALIDATE roda na própria transação só com SHARE UPDATE EXCLUSIVE.
-- Cada comando pode rodar de novo se o anterior parar no lock_timeout do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE minutas
    ADD COLUMN IF NOT EXISTS artigos jsonb,
    ADD COLUMN IF NOT EXISTS pesquisa_web boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS pesquisa_web_indisponivel boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS fontes jsonb,
    DROP CONSTRAINT IF EXISTS minutas_artigos_check,
    DROP CONSTRAINT IF EXISTS minutas_fontes_check,
    ADD CONSTRAINT minutas_artigos_check CHECK (jsonb_typeof(artigos) = 'array') NOT VALID,
    ADD CONSTRAINT minutas_fontes_check CHECK (jsonb_typeof(fontes) = 'array') NOT VALID;
ALTER TABLE minutas VALIDATE CONSTRAINT minutas_artigos_check;
ALTER TABLE minutas VALIDATE CONSTRAINT minutas_fontes_check;

-- +goose Down
ALTER TABLE minutas
    DROP CONSTRAINT IF EXISTS minutas_fontes_check,
    DROP CONSTRAINT IF EXISTS minutas_artigos_check,
    DROP COLUMN IF EXISTS fontes,
    DROP COLUMN IF EXISTS pesquisa_web_indisponivel,
    DROP COLUMN IF EXISTS pesquisa_web,
    DROP COLUMN IF EXISTS artigos;
