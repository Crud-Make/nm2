-- Spec 048 parte a ("Dados"). Dono: recrutamento. Foto da assinatura do candidato, a análise da IA e a decisão humana.
-- midia_id é o nome do arquivo no disco (decisão 008: <MIDIA_DIR>/<tenant_id>/<midia_id>); não é linha de midias.

-- +goose Up
CREATE TABLE assinaturas_candidato (
    id               uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id        uuid        NOT NULL REFERENCES tenants (id),
    candidato_id     uuid        NOT NULL,
    midia_id         uuid        NOT NULL,
    mime             text        NOT NULL,
    analise          jsonb,
    situacao_analise text        NOT NULL DEFAULT 'pendente'
                                 CHECK (situacao_analise IN ('pendente', 'pronta', 'nao_analisada', 'falhou')),
    decisao          text        NOT NULL DEFAULT 'pendente' CHECK (decisao IN ('pendente', 'aceita', 'recusada')),
    decidido_por     uuid,
    decidido_em      timestamptz,
    criado_em        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, candidato_id),
    CHECK (situacao_analise <> 'pronta' OR analise IS NOT NULL),
    FOREIGN KEY (tenant_id, candidato_id) REFERENCES candidatos (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, decidido_por) REFERENCES usuarios (tenant_id, id)
);

-- +goose Down
DROP TABLE assinaturas_candidato;
