-- Spec 031-C ("Dados"). Dono: controladoria. Modelos de barema, os itens de cada modelo e o barema de cada pasta.
-- Atribuir modelo copia os itens (retrato, cenário 26); o UNIQUE de itens_barema impede duplicar (cenário 27).
-- Os 6 modelos iniciais (cenário 25, `20260802_controladoria.sql:121-159` do NM ONE) vêm de semear_modelos_barema,
-- chamada uma vez por escritório: a marca em barema_semeado faz o escritório que apagou modelos não os ver voltar.

-- +goose Up
CREATE TABLE modelos_barema (
    id           uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id    uuid        NOT NULL REFERENCES tenants (id),
    nome         text        NOT NULL CHECK (btrim(nome) <> ''),
    area         text        CHECK (area IN ('civel', 'criminal', 'trabalhista', 'previdenciario',
                                             'administrativo', 'consultoria_juridica')),
    tipo_demanda text,
    base         boolean     NOT NULL DEFAULT false,
    criado_em    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id)
);
CREATE INDEX idx_modelos_barema_tenant_id_nome ON modelos_barema (tenant_id, nome, id);
CREATE UNIQUE INDEX idx_modelos_barema_tenant_id_base ON modelos_barema (tenant_id) WHERE base;

CREATE TABLE itens_modelo_barema (
    id        uuid    PRIMARY KEY DEFAULT uuidv7(),
    tenant_id uuid    NOT NULL REFERENCES tenants (id),
    modelo_id uuid    NOT NULL,
    rotulo    text    NOT NULL CHECK (btrim(rotulo) <> ''),
    ordem     integer NOT NULL,
    UNIQUE (tenant_id, modelo_id, ordem),
    FOREIGN KEY (tenant_id, modelo_id) REFERENCES modelos_barema (tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE itens_barema (
    id             uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    cliente_id     uuid        NOT NULL,
    modelo_id      uuid,
    modelo_nome    text        NOT NULL,
    rotulo         text        NOT NULL,
    ordem          integer     NOT NULL,
    status         text        NOT NULL DEFAULT 'pendente' CHECK (status IN ('pendente', 'recebido')),
    anexo_id       uuid, -- a chave estrangeira para anexos_cliente chega com a 031-D
    atualizado_por uuid,
    criado_em      timestamptz NOT NULL DEFAULT now(),
    atualizado_em  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, cliente_id, modelo_id, ordem),
    FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id),
    FOREIGN KEY (tenant_id, modelo_id) REFERENCES modelos_barema (tenant_id, id) ON DELETE SET NULL (modelo_id),
    FOREIGN KEY (tenant_id, atualizado_por) REFERENCES usuarios (tenant_id, id)
);
CREATE INDEX idx_itens_barema_tenant_id_cliente_id ON itens_barema (tenant_id, cliente_id, ordem);

CREATE TABLE barema_semeado (
    tenant_id uuid        PRIMARY KEY REFERENCES tenants (id),
    criado_em timestamptz NOT NULL DEFAULT now()
);

-- +goose StatementBegin
CREATE FUNCTION semear_modelos_barema(p_tenant uuid) RETURNS void LANGUAGE sql AS $$
    WITH marca AS (
        INSERT INTO barema_semeado (tenant_id) VALUES (p_tenant) ON CONFLICT DO NOTHING RETURNING tenant_id
    ), modelos AS (
        INSERT INTO modelos_barema (tenant_id, nome, area, tipo_demanda, base)
        SELECT marca.tenant_id, v.nome, v.area, v.tipo, v.base FROM marca CROSS JOIN (VALUES
            ('Documentação Básica', NULL, NULL, true),
            ('Salário-Maternidade Rural', 'previdenciario', 'Salário-Maternidade Rural', false),
            ('Auxílio por Incapacidade', 'previdenciario', 'Auxílio por Incapacidade', false),
            ('BPC/LOAS', 'previdenciario', 'BPC/LOAS', false),
            ('Aposentadoria', 'previdenciario', 'Aposentadoria', false),
            ('Ação de Alimentos', 'civel', 'Ação de Alimentos', false)
        ) AS v (nome, area, tipo, base)
        RETURNING id, nome
    )
    INSERT INTO itens_modelo_barema (tenant_id, modelo_id, rotulo, ordem)
    SELECT p_tenant, modelos.id, i.rotulo, i.ordem FROM modelos JOIN (VALUES
        ('Documentação Básica', 'Documento de identificação — frente', 1),
        ('Documentação Básica', 'Documento de identificação — verso', 2),
        ('Documentação Básica', 'CPF', 3),
        ('Documentação Básica', 'Comprovante de residência', 4),
        ('Salário-Maternidade Rural', 'Certidão de nascimento', 1),
        ('Salário-Maternidade Rural', 'CNIS', 2),
        ('Salário-Maternidade Rural', 'Documentos rurais', 3),
        ('Salário-Maternidade Rural', 'Declarações', 4),
        ('Salário-Maternidade Rural', 'Autodeclaração', 5),
        ('Auxílio por Incapacidade', 'Laudos médicos', 1),
        ('Auxílio por Incapacidade', 'Exames', 2),
        ('Auxílio por Incapacidade', 'CNIS', 3),
        ('Auxílio por Incapacidade', 'Receitas', 4),
        ('Auxílio por Incapacidade', 'CAT (quando houver)', 5),
        ('BPC/LOAS', 'CadÚnico', 1),
        ('BPC/LOAS', 'Laudos', 2),
        ('BPC/LOAS', 'Grupo familiar', 3),
        ('BPC/LOAS', 'Comprovantes de renda', 4),
        ('Aposentadoria', 'CNIS', 1),
        ('Aposentadoria', 'Documentos de atividade', 2),
        ('Aposentadoria', 'Certidões', 3),
        ('Ação de Alimentos', 'Certidão de nascimento', 1),
        ('Ação de Alimentos', 'Comprovantes de despesas', 2),
        ('Ação de Alimentos', 'Documentos financeiros', 3),
        ('Ação de Alimentos', 'Endereço das partes', 4)
    ) AS i (modelo, rotulo, ordem) ON i.modelo = modelos.nome;
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION semear_modelos_barema(uuid);
DROP TABLE barema_semeado;
DROP TABLE itens_barema;
DROP TABLE itens_modelo_barema;
DROP TABLE modelos_barema;
