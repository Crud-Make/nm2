-- Spec 036-A ("Dados"). Dono: funil. Etapas do escritório e o estado do contato no funil (contatos não ganha coluna).
-- Sem linha em contatos_funil = triagem pendente; a linha nasce na primeira decisão (036-B). A semente das etapas
-- vale para os tenants que já existem; os novos recebem as de fábrica na primeira leitura do funil.

-- +goose Up
CREATE TABLE etapas_funil (
    tenant_id uuid        NOT NULL REFERENCES tenants (id),
    id        uuid        NOT NULL DEFAULT uuidv7(),
    chave     text        NOT NULL CHECK (chave ~ '^[a-z][a-z0-9_]{0,39}$'),
    rotulo    text        NOT NULL CHECK (char_length(btrim(rotulo)) BETWEEN 1 AND 40),
    descricao text        NOT NULL DEFAULT '' CHECK (char_length(descricao) <= 200),
    ordem     integer     NOT NULL CHECK (ordem >= 0),
    ativa     boolean     NOT NULL DEFAULT true,
    propria   boolean     NOT NULL DEFAULT false,
    criada_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, chave)
);
CREATE INDEX idx_etapas_funil_ordem ON etapas_funil (tenant_id, ordem);

CREATE TABLE contatos_funil (
    tenant_id           uuid        NOT NULL REFERENCES tenants (id),
    id                  uuid        NOT NULL DEFAULT uuidv7(),
    contato_id          uuid        NOT NULL,
    triagem             text        NOT NULL DEFAULT 'pendente' CHECK (triagem IN ('pendente', 'lead', 'nao_lead')),
    triado_por          uuid,
    triado_pelo_sistema boolean     NOT NULL DEFAULT false,
    triado_em           timestamptz,
    motivo              text        CHECK (char_length(motivo) <= 500),
    palpite             text        CHECK (palpite IN ('recado', 'novo_caso', 'andamento')),
    etapa_id            uuid,
    etapa_desde         timestamptz,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, contato_id),
    CHECK ((triagem = 'lead') = (etapa_id IS NOT NULL)),
    CHECK ((etapa_id IS NULL) = (etapa_desde IS NULL)),
    FOREIGN KEY (tenant_id, contato_id) REFERENCES contatos (tenant_id, id),
    FOREIGN KEY (tenant_id, triado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (triado_por),
    FOREIGN KEY (tenant_id, etapa_id) REFERENCES etapas_funil (tenant_id, id)
);
CREATE INDEX idx_contatos_funil_quadro ON contatos_funil (tenant_id, triagem, etapa_id, etapa_desde DESC);

-- As 5 de fábrica (spec 036, item 1; textos do NM ONE useFunilVendas.ts:9-15). Uma fonte só: a migration e o
-- módulo funil (escritório novo) chamam a mesma função; repetir não faz nada.
-- +goose StatementBegin
CREATE FUNCTION semear_etapas_funil(p_tenant uuid) RETURNS void LANGUAGE sql AS $$
    INSERT INTO etapas_funil (tenant_id, chave, rotulo, descricao, ordem)
    SELECT p_tenant, e.chave, e.rotulo, e.descricao, e.ordem
    FROM (VALUES
        ('lead_novo', 'Lead novo', 'Possíveis clientes que entraram em contato', 0),
        ('qualificacao', 'Qualificação', 'A IA fez as perguntas e coletou os dados iniciais', 1),
        ('aguardando_documento', 'Aguardando documento', 'Documento pedido, em espera', 2),
        ('diagnostico_proposta', 'Diagnóstico / proposta', 'Proposta ou diagnóstico já enviado', 3),
        ('fechamento', 'Fechamento', 'Contrato fechado', 4)
    ) AS e (chave, rotulo, descricao, ordem)
    ON CONFLICT (tenant_id, chave) DO NOTHING
$$;
-- +goose StatementEnd

SELECT semear_etapas_funil(id) FROM tenants;

-- +goose Down
DROP FUNCTION semear_etapas_funil(uuid);
DROP TABLE contatos_funil;
DROP TABLE etapas_funil;
