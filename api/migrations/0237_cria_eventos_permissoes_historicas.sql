-- Spec 094 (Fase 2 complementar, item 2) e decisão 034. Dono: historico. Trilha de cada mudança de permissão de um
-- registro histórico: quem mudou, por qual caminho (validação em lote ou revisão), o retrato antes e depois e a versão
-- das permissões. Gravada na mesma transação da mudança e sem poder ser alterada (gatilhos abaixo, função da 0231).
-- O retrato tem só estados, ids e áreas (formato RetratoPermissaoHistorica): nada de motivo da revisão nem valor de
-- registro. usuario_id sem FK para usuarios, como a 0232 e a 0235: o Down desta família não apaga (decisão 034).

-- +goose Up
CREATE TABLE IF NOT EXISTS eventos_permissoes_historicas (
    tenant_id         uuid        NOT NULL REFERENCES tenants (id),
    id                uuid        NOT NULL DEFAULT uuidv7(),
    fotografia_id     uuid        NOT NULL,
    id_externo        text        NOT NULL,
    origem            text        NOT NULL
        CHECK (origem IN ('validacao_lote', 'revisao_liberar', 'revisao_manter_restrito')),
    antes             jsonb       CHECK (antes IS NULL OR jsonb_typeof(antes) = 'object'),
    depois            jsonb       NOT NULL CHECK (jsonb_typeof(depois) = 'object'),
    versao_permissoes bigint      NOT NULL CHECK (versao_permissoes > 0),
    usuario_id        uuid        NOT NULL,
    criado_em         timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, fotografia_id) REFERENCES fotografias_historicas (tenant_id, id),
    FOREIGN KEY (tenant_id, fotografia_id, id_externo)
        REFERENCES registros_historicos_clickup (tenant_id, fotografia_id, id_externo)
);
-- Listagem do mais novo ao mais antigo (id é uuidv7) por fotografia e por registro.
CREATE INDEX IF NOT EXISTS idx_eventos_permissoes_historicas_fotografia
    ON eventos_permissoes_historicas (tenant_id, fotografia_id, id DESC);
CREATE INDEX IF NOT EXISTS idx_eventos_permissoes_historicas_registro
    ON eventos_permissoes_historicas (tenant_id, fotografia_id, id_externo, id DESC);

DROP TRIGGER IF EXISTS eventos_permissoes_historicas_imutavel ON eventos_permissoes_historicas;
CREATE TRIGGER eventos_permissoes_historicas_imutavel BEFORE UPDATE OR DELETE ON eventos_permissoes_historicas
    FOR EACH ROW EXECUTE FUNCTION recusar_alteracao_historica();
DROP TRIGGER IF EXISTS eventos_permissoes_historicas_sem_truncate ON eventos_permissoes_historicas;
CREATE TRIGGER eventos_permissoes_historicas_sem_truncate BEFORE TRUNCATE ON eventos_permissoes_historicas
    FOR EACH STATEMENT EXECUTE FUNCTION recusar_alteracao_historica();

-- Retrato de uma linha de permissões no formato do contrato: a dimensão só leva o valor quando está identificada
-- (como a listagem das permissões mostra).
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION retrato_permissao_historica(espaco_estado text, espaco_id uuid, area_estado text,
    areas text[], cliente_estado text, cliente_id uuid, direcao_estado text, restrita_direcao boolean,
    a_revisar boolean) RETURNS jsonb LANGUAGE sql IMMUTABLE AS $$
    SELECT jsonb_build_object(
        'espaco', jsonb_strip_nulls(jsonb_build_object('estado', espaco_estado,
            'espacoId', CASE WHEN espaco_estado = 'identificada' THEN espaco_id END)),
        'area', jsonb_strip_nulls(jsonb_build_object('estado', area_estado,
            'areas', CASE WHEN area_estado = 'identificada' THEN to_jsonb(areas) END)),
        'cliente', jsonb_strip_nulls(jsonb_build_object('estado', cliente_estado,
            'clienteId', CASE WHEN cliente_estado = 'identificada' THEN cliente_id END)),
        'direcao', jsonb_strip_nulls(jsonb_build_object('estado', direcao_estado,
            'restritaDirecao', CASE WHEN direcao_estado = 'identificada' THEN restrita_direcao END)),
        'aRevisar', a_revisar)
$$;
-- +goose StatementEnd

-- +goose Down
-- Decisão 034: o Down não apaga os eventos (são a trilha de quem mudou a permissão); só tira a versão de
-- goose_db_version, e o Up seguinte reaplica sem erro (IF NOT EXISTS, OR REPLACE).
SELECT 1;
