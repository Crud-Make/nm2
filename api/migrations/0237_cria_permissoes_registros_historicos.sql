-- Spec 094 ("Permissões" e "Dados") e decisão 034. Dono: historico. Uma linha de permissão por registro histórico,
-- com quatro dimensões (espaço, área, cliente, direção); cada uma identificada, liberada pelo admin ou não identificada
-- (padrão, e restrita: só admin vê). Registro sem linha aqui também é restrito. A versão sobe a cada validação em lote
-- e entra no cursor da consulta. FK composta com tenant: usuarios tem UNIQUE (tenant_id, id). espaco_id e cliente_id
-- ficam sem FK: o Down desta família não apaga (decisão 034), e uma FK para espacos (0125) ou clientes (0069)
-- travaria o Down delas. O predicado já é restritivo: espaço de outro tenant ou apagado nunca está entre os visíveis.

-- +goose Up
CREATE TABLE IF NOT EXISTS permissoes_registros_historicos (
    tenant_id        uuid        NOT NULL REFERENCES tenants (id),
    fotografia_id    uuid        NOT NULL,
    id_externo       text        NOT NULL,
    espaco_estado    text        NOT NULL DEFAULT 'nao_identificada'
        CHECK (espaco_estado IN ('identificada', 'liberada_admin', 'nao_identificada')),
    espaco_id        uuid,
    area_estado      text        NOT NULL DEFAULT 'nao_identificada'
        CHECK (area_estado IN ('identificada', 'liberada_admin', 'nao_identificada')),
    areas            text[]      NOT NULL DEFAULT '{}',
    cliente_estado   text        NOT NULL DEFAULT 'nao_identificada'
        CHECK (cliente_estado IN ('identificada', 'liberada_admin', 'nao_identificada')),
    cliente_id       uuid,
    direcao_estado   text        NOT NULL DEFAULT 'nao_identificada'
        CHECK (direcao_estado IN ('identificada', 'liberada_admin', 'nao_identificada')),
    restrita_direcao boolean     NOT NULL DEFAULT false,
    a_revisar        boolean     NOT NULL DEFAULT false,
    validada_por     uuid,
    validada_em      timestamptz,
    PRIMARY KEY (tenant_id, fotografia_id, id_externo),
    FOREIGN KEY (tenant_id, fotografia_id, id_externo)
        REFERENCES registros_historicos_clickup (tenant_id, fotografia_id, id_externo),
    FOREIGN KEY (tenant_id, validada_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (validada_por)
);

CREATE TABLE IF NOT EXISTS versoes_permissoes_historicas (
    tenant_id uuid   NOT NULL PRIMARY KEY REFERENCES tenants (id),
    versao    bigint NOT NULL DEFAULT 0 CHECK (versao >= 0)
);

-- +goose Down
-- Decisão 034: o Down não apaga permissões nem a versão (são a trilha do que cada um podia ver); só tira a versão de
-- goose_db_version, e o Up seguinte reaplica sem erro (IF NOT EXISTS). Desfazer é migration nova mais a chave desligada.
SELECT 1;
