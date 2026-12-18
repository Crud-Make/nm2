-- Spec 091 ("Dados", itens 3, 4 e 9). Dono: módulo conhecimento. O trecho de Markdown do ClickUp guarda o ID da tarefa
-- dele (busca exata pelo ID e link para a tarefa importada no NM). A versão guarda a versão do fragmentador que a
-- dividiu: com o mesmo hash, a fonte dividida pelo fragmentador antigo volta a indexar (sem isso o job pula).
-- Colunas sem reescrita (nula; default constante). O índice é CONCURRENTLY (a tabela é grande e recebe escrita na
-- indexação), por isso sem transação; cada comando pode rodar de novo se o anterior parar no lock_timeout do Aplicar.

-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE trechos_conhecimento ADD COLUMN IF NOT EXISTS tarefa_id text;
ALTER TABLE versoes_conhecimento ADD COLUMN IF NOT EXISTS fragmentador smallint NOT NULL DEFAULT 1;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_trechos_conhecimento_tenant_id_tarefa_id
    ON trechos_conhecimento (tenant_id, tarefa_id) WHERE tarefa_id IS NOT NULL;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_trechos_conhecimento_tenant_id_tarefa_id;
ALTER TABLE versoes_conhecimento DROP COLUMN IF EXISTS fragmentador;
ALTER TABLE trechos_conhecimento DROP COLUMN IF EXISTS tarefa_id;
