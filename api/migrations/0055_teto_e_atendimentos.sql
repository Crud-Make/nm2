-- Dono: módulo agente (specs 023 e 024, "Dados").
-- consumo_ia soma o gasto do escritório no mês (primeiro dia do mês em São Paulo, quem grava calcula); tetos_ia só tem
-- linha para o escritório com teto próprio, sem linha vale o padrão do env.
-- turnos_agente: as colunas novas são nulas ou têm padrão constante (o ALTER não reescreve a tabela); a FK de uma
-- coluna toda nula não tem o que conferir. O índice novo fica na transação, sem CONCURRENTLY: a tabela é da spec 018,
-- ainda pequena, e o bloqueio de escrita do CREATE INDEX dura o tempo de ler poucas linhas (lock_timeout do Aplicar).

-- +goose Up
CREATE TABLE consumo_ia (
    tenant_id   uuid    NOT NULL REFERENCES tenants (id),
    mes         date    NOT NULL CHECK (extract(day FROM mes) = 1),
    centavos    numeric NOT NULL DEFAULT 0 CHECK (centavos >= 0),
    avisou_80   boolean NOT NULL DEFAULT false,
    avisou_teto boolean NOT NULL DEFAULT false,
    PRIMARY KEY (tenant_id, mes)
);

CREATE TABLE tetos_ia (
    tenant_id     uuid    PRIMARY KEY REFERENCES tenants (id),
    teto_centavos numeric NOT NULL CHECK (teto_centavos >= 0)
);

-- versao_id nulo nos turnos de antes da spec 024. falhas_ferramentas: nomes das ferramentas que devolveram erro ao modelo.
ALTER TABLE turnos_agente
    ADD COLUMN versao_id          uuid,
    ADD COLUMN falhas_ferramentas jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(falhas_ferramentas) = 'array'),
    ADD FOREIGN KEY (tenant_id, versao_id) REFERENCES versoes_agente (tenant_id, id);

-- A lista do escritório, o mais novo primeiro, com o cursor (iniciado_em, id).
CREATE INDEX idx_turnos_agente_tenant_id_iniciado_em_id ON turnos_agente (tenant_id, iniciado_em DESC, id DESC);

-- +goose Down
DROP INDEX idx_turnos_agente_tenant_id_iniciado_em_id;
ALTER TABLE turnos_agente DROP COLUMN falhas_ferramentas, DROP COLUMN versao_id;
DROP TABLE tetos_ia;
DROP TABLE consumo_ia;
