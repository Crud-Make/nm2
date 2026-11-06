-- Dono: módulo minutas (spec 056-F e 056-G; decisão 024). Tipos de lote (análise em lote e mala direta), a planilha da mala
-- direta em arquivos_minuta, as respostas das colunas e a primeira exportação da minuta, e os índices do painel de uso.
-- As tabelas já têm linhas: default constante e coluna nula (o ADD COLUMN não reescreve), CHECK e FK nascem NOT VALID num
-- só ALTER (lock curto, sem varrer), cada VALIDATE roda na própria transação só com SHARE UPDATE EXCLUSIVE e os índices são
-- CONCURRENTLY. Cada comando pode rodar de novo se o anterior parar no lock_timeout do Aplicar.
-- A planilha é de quem enviou (como o estilo e a revisão): sai da unicidade por contato e ganha a sua, por quem enviou. O
-- índice novo nasce antes de o velho sair, então a unicidade nunca fica de fora.
-- exportada_em: backfill pelos eventos minuta.exportada.v1 ainda guardados (chave "<minutaId>:v<versao>"), o mais antigo.
-- Down: os CHECK antigos voltam NOT VALID e sem VALIDATE; as planilhas e os lotes dos tipos novos são apagados.

-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE arquivos_minuta
    ADD COLUMN IF NOT EXISTS planilha jsonb,
    DROP CONSTRAINT IF EXISTS arquivos_minuta_tipo_check,
    DROP CONSTRAINT IF EXISTS arquivos_minuta_planilha_check,
    ADD CONSTRAINT arquivos_minuta_tipo_check
        CHECK (tipo IN ('modelo', 'processo', 'timbrado', 'estilo', 'revisao', 'biblioteca', 'planilha')) NOT VALID,
    -- {colunas: [...], linhas: [[...]]}, só na planilha.
    ADD CONSTRAINT arquivos_minuta_planilha_check
        CHECK ((planilha IS NOT NULL) = (tipo = 'planilha') AND (planilha IS NULL OR jsonb_typeof(planilha) = 'object')) NOT VALID;
ALTER TABLE arquivos_minuta VALIDATE CONSTRAINT arquivos_minuta_tipo_check;
ALTER TABLE arquivos_minuta VALIDATE CONSTRAINT arquivos_minuta_planilha_check;
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS uq_arquivos_minuta_conteudo_novo
    ON arquivos_minuta (tenant_id, contato_id, tipo, sha256) NULLS NOT DISTINCT
    WHERE tipo NOT IN ('estilo', 'revisao', 'biblioteca', 'planilha');
DROP INDEX CONCURRENTLY IF EXISTS uq_arquivos_minuta_conteudo;
ALTER INDEX IF EXISTS uq_arquivos_minuta_conteudo_novo RENAME TO uq_arquivos_minuta_conteudo;
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS uq_arquivos_minuta_planilha
    ON arquivos_minuta (tenant_id, criado_por, sha256) WHERE tipo = 'planilha';

-- minuta: com molde, sem colunas; analise: 2 a 50 contatos e 1 a 10 colunas; mala_direta: sem contato, com a planilha, as
-- colunas dela e as linhas calculadas ao criar.
ALTER TABLE lotes_minuta
    ADD COLUMN IF NOT EXISTS tipo text NOT NULL DEFAULT 'minuta',
    ADD COLUMN IF NOT EXISTS colunas text[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS planilha_id uuid,
    ADD COLUMN IF NOT EXISTS linhas jsonb,
    DROP CONSTRAINT IF EXISTS lotes_minuta_tipo_check,
    DROP CONSTRAINT IF EXISTS lotes_minuta_contato_ids_check,
    DROP CONSTRAINT IF EXISTS lotes_minuta_colunas_check,
    DROP CONSTRAINT IF EXISTS lotes_minuta_mala_direta_check,
    DROP CONSTRAINT IF EXISTS lotes_minuta_planilha_fk,
    ADD CONSTRAINT lotes_minuta_tipo_check CHECK (tipo IN ('minuta', 'analise', 'mala_direta')) NOT VALID,
    ADD CONSTRAINT lotes_minuta_contato_ids_check CHECK (CASE WHEN tipo = 'mala_direta' THEN cardinality(contato_ids) = 0
        ELSE cardinality(contato_ids) BETWEEN 2 AND 50 END) NOT VALID,
    ADD CONSTRAINT lotes_minuta_colunas_check CHECK (CASE tipo WHEN 'minuta' THEN cardinality(colunas) = 0
        WHEN 'analise' THEN cardinality(colunas) BETWEEN 1 AND 10 ELSE cardinality(colunas) BETWEEN 1 AND 50 END) NOT VALID,
    ADD CONSTRAINT lotes_minuta_mala_direta_check CHECK ((planilha_id IS NOT NULL) = (tipo = 'mala_direta')
        AND (linhas IS NOT NULL) = (tipo = 'mala_direta') AND (linhas IS NULL OR jsonb_typeof(linhas) = 'array')) NOT VALID,
    ADD CONSTRAINT lotes_minuta_planilha_fk FOREIGN KEY (tenant_id, planilha_id) REFERENCES arquivos_minuta (tenant_id, id)
        NOT VALID;
ALTER TABLE lotes_minuta VALIDATE CONSTRAINT lotes_minuta_tipo_check;
ALTER TABLE lotes_minuta VALIDATE CONSTRAINT lotes_minuta_contato_ids_check;
ALTER TABLE lotes_minuta VALIDATE CONSTRAINT lotes_minuta_colunas_check;
ALTER TABLE lotes_minuta VALIDATE CONSTRAINT lotes_minuta_mala_direta_check;
ALTER TABLE lotes_minuta VALIDATE CONSTRAINT lotes_minuta_planilha_fk;
CREATE INDEX CONCURRENTLY IF NOT EXISTS ix_lotes_minuta_planilha ON lotes_minuta (tenant_id, planilha_id)
    WHERE planilha_id IS NOT NULL;

ALTER TABLE minutas
    ADD COLUMN IF NOT EXISTS valores_colunas jsonb,
    ADD COLUMN IF NOT EXISTS exportada_em timestamptz,
    DROP CONSTRAINT IF EXISTS minutas_valores_colunas_check,
    ADD CONSTRAINT minutas_valores_colunas_check CHECK (jsonb_typeof(valores_colunas) = 'object') NOT VALID;
ALTER TABLE minutas VALIDATE CONSTRAINT minutas_valores_colunas_check;
UPDATE minutas m SET exportada_em = e.primeira
FROM (
    SELECT tenant_id, split_part(chave, ':', 1)::uuid AS minuta_id, min(criado_em) AS primeira
    FROM eventos
    WHERE nome = 'minuta.exportada.v1'
      AND chave ~ '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}:v[0-9]+$'
    GROUP BY 1, 2
) e
WHERE m.tenant_id = e.tenant_id AND m.id = e.minuta_id AND m.exportada_em IS NULL;

-- Painel: por pessoa no mês (minutas e revisões), as exportadas do mês e o custo das conversas do mês.
CREATE INDEX CONCURRENTLY IF NOT EXISTS ix_minutas_criada_por ON minutas (tenant_id, criada_por, criada_em);
CREATE INDEX CONCURRENTLY IF NOT EXISTS ix_minutas_exportada ON minutas (tenant_id, exportada_em)
    WHERE exportada_em IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS ix_mensagens_conversa_minuta_criada
    ON mensagens_conversa_minuta (tenant_id, criada_em);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS ix_mensagens_conversa_minuta_criada;
DROP INDEX CONCURRENTLY IF EXISTS ix_minutas_exportada;
DROP INDEX CONCURRENTLY IF EXISTS ix_minutas_criada_por;
ALTER TABLE minutas
    DROP CONSTRAINT IF EXISTS minutas_valores_colunas_check,
    DROP COLUMN IF EXISTS exportada_em,
    DROP COLUMN IF EXISTS valores_colunas;
UPDATE minutas SET lote_id = NULL
WHERE lote_id IN (SELECT id FROM lotes_minuta WHERE tipo <> 'minuta');
DELETE FROM lotes_minuta WHERE tipo <> 'minuta';
DROP INDEX CONCURRENTLY IF EXISTS ix_lotes_minuta_planilha;
ALTER TABLE lotes_minuta
    DROP CONSTRAINT IF EXISTS lotes_minuta_planilha_fk,
    DROP CONSTRAINT IF EXISTS lotes_minuta_mala_direta_check,
    DROP CONSTRAINT IF EXISTS lotes_minuta_colunas_check,
    DROP CONSTRAINT IF EXISTS lotes_minuta_contato_ids_check,
    DROP CONSTRAINT IF EXISTS lotes_minuta_tipo_check,
    DROP COLUMN IF EXISTS linhas,
    DROP COLUMN IF EXISTS planilha_id,
    DROP COLUMN IF EXISTS colunas,
    DROP COLUMN IF EXISTS tipo,
    ADD CONSTRAINT lotes_minuta_contato_ids_check CHECK (cardinality(contato_ids) BETWEEN 2 AND 50) NOT VALID;
DELETE FROM arquivos_minuta WHERE tipo = 'planilha';
DROP INDEX CONCURRENTLY IF EXISTS uq_arquivos_minuta_planilha;
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS uq_arquivos_minuta_conteudo_velho
    ON arquivos_minuta (tenant_id, contato_id, tipo, sha256) NULLS NOT DISTINCT
    WHERE tipo NOT IN ('estilo', 'revisao', 'biblioteca');
DROP INDEX CONCURRENTLY IF EXISTS uq_arquivos_minuta_conteudo;
ALTER INDEX IF EXISTS uq_arquivos_minuta_conteudo_velho RENAME TO uq_arquivos_minuta_conteudo;
ALTER TABLE arquivos_minuta
    DROP CONSTRAINT IF EXISTS arquivos_minuta_planilha_check,
    DROP CONSTRAINT IF EXISTS arquivos_minuta_tipo_check,
    DROP COLUMN IF EXISTS planilha,
    ADD CONSTRAINT arquivos_minuta_tipo_check
        CHECK (tipo IN ('modelo', 'processo', 'timbrado', 'estilo', 'revisao', 'biblioteca')) NOT VALID;
