-- Spec 055-I ("painéis, contrato e dados fixados", corte I1). Dono: tarefa. O painel é uma visualização presa ao nó,
-- como Lista e Quadro (mesmas regras de privada/protegida/fixada/padrão da 055-D); os cards ficam na config, validada
-- no Go, e os dados de cada card são montados em Go (decisão 025). O CHECK do tipo é o que a 0137 criou inline: NOT
-- VALID e validado em seguida, no padrão da 0141 (a migration roda numa transação só; tabela pequena).
-- paineis_resumos guarda o resumo de IA do painel: é cache, um por painel (PK), e gerar de novo substitui (upsert
-- condicional, que também segura o limite de 1 a cada 5 min). Some com o painel (cascade); quem gerou vira nulo se o
-- usuário for apagado. O índice (tenant_id, inicio) em tempo_lancamentos serve o card tempo, que filtra o período
-- pela coluna crua (o da 0139 começa pelo usuário).

-- +goose Up
ALTER TABLE visualizacoes
    DROP CONSTRAINT visualizacoes_tipo_check,
    ADD CONSTRAINT visualizacoes_tipo_check CHECK (tipo IN ('lista', 'quadro', 'painel')) NOT VALID;
ALTER TABLE visualizacoes VALIDATE CONSTRAINT visualizacoes_tipo_check;

CREATE TABLE paineis_resumos (
    tenant_id       uuid        NOT NULL REFERENCES tenants (id),
    visualizacao_id uuid        NOT NULL,
    texto           text        NOT NULL CHECK (char_length(btrim(texto)) BETWEEN 1 AND 4000),
    gerado_em       timestamptz NOT NULL DEFAULT now(),
    gerado_por      uuid,
    PRIMARY KEY (tenant_id, visualizacao_id),
    FOREIGN KEY (tenant_id, visualizacao_id) REFERENCES visualizacoes (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, gerado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (gerado_por)
);
-- O SET NULL ao apagar o usuário.
CREATE INDEX idx_paineis_resumos_gerado_por ON paineis_resumos (tenant_id, gerado_por) WHERE gerado_por IS NOT NULL;
CREATE INDEX idx_tempo_lancamentos_inicio ON tempo_lancamentos (tenant_id, inicio);

-- +goose Down
DROP INDEX idx_tempo_lancamentos_inicio;
DROP TABLE paineis_resumos;
-- Os painéis não cabem no CHECK antigo.
DELETE FROM visualizacoes WHERE tipo = 'painel';
ALTER TABLE visualizacoes
    DROP CONSTRAINT visualizacoes_tipo_check,
    ADD CONSTRAINT visualizacoes_tipo_check CHECK (tipo IN ('lista', 'quadro'));
