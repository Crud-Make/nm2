-- Spec 094 (Fase 2, item 4) e decisão 034. Dono: historico. Cada decisão do admin sobre um registro sanitizado
-- (liberar ou manter restrito), com motivo; não muda mais (gatilhos abaixo, a função é a da 0231). A última decisão
-- de cada registro é a do maior em. usuario_id sem FK para usuarios, como a 0232: o Down desta família não apaga
-- (decisão 034), e a FK travaria o Down de usuarios.

-- +goose Up
CREATE TABLE IF NOT EXISTS revisoes_registros_historicos (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    id            uuid        NOT NULL DEFAULT uuidv7(),
    fotografia_id uuid        NOT NULL,
    id_externo    text        NOT NULL,
    decisao       text        NOT NULL CHECK (decisao IN ('liberar', 'manter_restrito')),
    motivo        text        NOT NULL CHECK (char_length(motivo) BETWEEN 5 AND 500),
    usuario_id    uuid        NOT NULL,
    em            timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, fotografia_id, id_externo)
        REFERENCES registros_historicos_clickup (tenant_id, fotografia_id, id_externo)
);
CREATE INDEX IF NOT EXISTS idx_revisoes_registros_historicos_registro
    ON revisoes_registros_historicos (tenant_id, fotografia_id, id_externo, em DESC);

DROP TRIGGER IF EXISTS revisoes_registros_historicos_imutavel ON revisoes_registros_historicos;
CREATE TRIGGER revisoes_registros_historicos_imutavel BEFORE UPDATE OR DELETE ON revisoes_registros_historicos
    FOR EACH ROW EXECUTE FUNCTION recusar_alteracao_historica();
DROP TRIGGER IF EXISTS revisoes_registros_historicos_sem_truncate ON revisoes_registros_historicos;
CREATE TRIGGER revisoes_registros_historicos_sem_truncate BEFORE TRUNCATE ON revisoes_registros_historicos
    FOR EACH STATEMENT EXECUTE FUNCTION recusar_alteracao_historica();

-- +goose Down
-- Decisão 034: o Down não apaga as revisões (são a trilha de quem liberou o quê); só tira a versão de
-- goose_db_version, e o Up seguinte reaplica sem erro (IF NOT EXISTS). Desfazer é migration nova mais a chave desligada.
SELECT 1;
