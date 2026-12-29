-- Spec 106 ("Dados"). Dono: módulo conhecimento. situacao é a marca da direção; nula, vale a regra automática da view.

-- +goose Up
ALTER TABLE fontes_conhecimento
    ADD COLUMN situacao text CHECK (situacao IN ('oficial', 'historica', 'nao_validada')),
    ADD COLUMN vale_ate date,
    ADD COLUMN situacao_por uuid,
    ADD COLUMN situacao_em timestamptz,
    ADD CONSTRAINT ck_fontes_conhecimento_vale_ate CHECK (vale_ate IS NULL OR situacao IS NOT NULL AND situacao <> 'nao_validada'),
    ADD FOREIGN KEY (tenant_id, situacao_por) REFERENCES usuarios (tenant_id, id);

-- O único lugar da regra: a tela, a busca e a leitura de documento leem daqui, sempre com o filtro de tenant.
-- geral: sem cliente, processo nem tarefa do ClickUp na versão no ar; só essa fonte vai em toda área (spec 103).
CREATE VIEW situacoes_fontes WITH (security_invoker = true) AS
SELECT f.tenant_id, f.id AS fonte_id, f.vale_ate, e.geral,
    (CASE
        WHEN f.situacao = 'oficial' AND f.vale_ate < (now() AT TIME ZONE 'America/Sao_Paulo')::date THEN 'historica'
        WHEN f.situacao IS NOT NULL THEN f.situacao
        -- O que a direção pôs para o Caco: FAQ (as correções entre elas), base CACO-*, canal do Claude e a pasta do Drive.
        WHEN (f.tipo = 'faq' OR f.nome LIKE 'CACO-%'
            OR EXISTS (SELECT 1 FROM bases_canal_conhecimento b WHERE b.tenant_id = f.tenant_id AND b.fonte_id = f.id)
            OR EXISTS (SELECT 1 FROM drive_arquivos d
                WHERE d.tenant_id = f.tenant_id AND d.fonte_id = f.id AND d.caminho ILIKE 'TREINAMENTO CACO/%'))
            AND e.geral THEN 'oficial'
        ELSE 'nao_validada'
    END)::text AS situacao
FROM fontes_conhecimento f
CROSS JOIN LATERAL (SELECT f.cliente_id IS NULL AND f.processo_id IS NULL AND NOT EXISTS (
    SELECT 1 FROM trechos_conhecimento t
    WHERE t.tenant_id = f.tenant_id AND t.versao_id = f.versao_ativa_id AND t.tarefa_id IS NOT NULL) AS geral) e;

-- +goose Down
DROP VIEW situacoes_fontes;
ALTER TABLE fontes_conhecimento DROP COLUMN situacao_em, DROP COLUMN situacao_por, DROP COLUMN vale_ate, DROP COLUMN situacao;
