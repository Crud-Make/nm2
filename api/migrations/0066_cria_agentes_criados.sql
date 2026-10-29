-- Dono: módulo agente (spec 029, "Dados"); conversas.agente_id é do módulo conversa.
-- Agente criado: papel 'criado', com nome, assunto e exemplos; os papéis do sistema seguem um por escritório.
-- Onde atende: todos_os_numeros (padrão, cenário 7) ou os números de agentes_numeros, mais atende_instagram.
-- agentes é pequena (poucas linhas por tenant): CHECK e índices dela nascem aqui. conversas tem dados: a FK nasce
-- NOT VALID e a 0067 valida e cria o índice sem travar a escrita.

-- +goose Up
ALTER TABLE agentes
    DROP CONSTRAINT agentes_papel_check,
    ADD CONSTRAINT agentes_papel_check
        CHECK (papel IN ('atendimento', 'operador', 'leitor_movimentacoes', 'aviso_cliente', 'criado')),
    DROP CONSTRAINT agentes_tenant_id_papel_key,
    ADD COLUMN nome             text CHECK (char_length(nome) BETWEEN 1 AND 60),
    ADD COLUMN assunto          text CHECK (char_length(assunto) BETWEEN 1 AND 300),
    ADD COLUMN exemplos         text[] CHECK (cardinality(exemplos) BETWEEN 3 AND 10),
    ADD COLUMN arquivado_em     timestamptz,
    ADD COLUMN todos_os_numeros boolean NOT NULL DEFAULT true,
    ADD COLUMN atende_instagram boolean NOT NULL DEFAULT true,
    ADD CONSTRAINT agentes_cadastro_do_criado
        CHECK ((papel = 'criado') = (nome IS NOT NULL AND assunto IS NOT NULL AND exemplos IS NOT NULL)),
    ADD CONSTRAINT agentes_so_criado_arquiva CHECK (arquivado_em IS NULL OR papel = 'criado');
-- Um por escritório só nos papéis do sistema (alvo do ON CONFLICT de GarantirPapeis).
CREATE UNIQUE INDEX uq_agentes_papel_do_sistema ON agentes (tenant_id, papel) WHERE papel <> 'criado';
-- Nome único no escritório entre os criados não arquivados (cenário 1); o 23505 dele vira 409.
CREATE UNIQUE INDEX uq_agentes_nome ON agentes (tenant_id, lower(nome)) WHERE papel = 'criado' AND arquivado_em IS NULL;

-- canais_whatsapp não tem UNIQUE (tenant_id, id): o número referencia só o id e a query confere o tenant.
CREATE TABLE agentes_numeros (
    tenant_id         uuid NOT NULL REFERENCES tenants (id),
    agente_id         uuid NOT NULL,
    canal_whatsapp_id uuid NOT NULL REFERENCES canais_whatsapp (id) ON DELETE CASCADE,
    PRIMARY KEY (tenant_id, agente_id, canal_whatsapp_id),
    FOREIGN KEY (tenant_id, agente_id) REFERENCES agentes (tenant_id, id) ON DELETE CASCADE
);

-- Uma escolha por turno (o job que repete não duplica). agente nulo = nenhum; em 'abaixo' guarda o candidato.
-- Sem o texto do cliente (cenário 14).
CREATE TABLE escolhas_de_agente (
    id          uuid        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    conversa_id uuid        NOT NULL REFERENCES conversas (id),
    turno_id    uuid        NOT NULL REFERENCES turnos_agente (id),
    agente_id   uuid,
    confianca   real        CHECK (confianca BETWEEN 0 AND 1),
    resultado   text        NOT NULL CHECK (resultado IN ('escolheu', 'abaixo', 'nenhum', 'falhou')),
    criada_em   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, turno_id),
    FOREIGN KEY (tenant_id, agente_id) REFERENCES agentes (tenant_id, id),
    CHECK (resultado <> 'escolheu' OR agente_id IS NOT NULL),
    CHECK (resultado NOT IN ('nenhum', 'falhou') OR agente_id IS NULL),
    CHECK ((resultado = 'falhou') = (confianca IS NULL))
);

ALTER TABLE conversas
    ADD COLUMN agente_id uuid,
    ADD CONSTRAINT conversas_agente_fk FOREIGN KEY (tenant_id, agente_id) REFERENCES agentes (tenant_id, id) NOT VALID;

-- +goose Down
ALTER TABLE conversas DROP COLUMN agente_id;
DROP TABLE escolhas_de_agente;
DROP TABLE agentes_numeros;
DROP INDEX uq_agentes_nome;
DROP INDEX uq_agentes_papel_do_sistema;
-- Os criados saem com o que aponta para eles (versões, turnos que leram as versões, telemetria da busca).
UPDATE agentes SET versao_publicada_id = NULL WHERE papel = 'criado';
UPDATE turnos_agente t SET versao_id = NULL
FROM versoes_agente v JOIN agentes a ON a.tenant_id = v.tenant_id AND a.id = v.agente_id
WHERE a.papel = 'criado' AND v.tenant_id = t.tenant_id AND v.id = t.versao_id;
DELETE FROM consultas_conhecimento c USING agentes a
WHERE a.papel = 'criado' AND a.tenant_id = c.tenant_id AND a.id = c.agente_id;
DELETE FROM versoes_agente v USING agentes a
WHERE a.papel = 'criado' AND a.tenant_id = v.tenant_id AND a.id = v.agente_id;
DELETE FROM agentes WHERE papel = 'criado';
ALTER TABLE agentes
    DROP CONSTRAINT agentes_so_criado_arquiva,
    DROP CONSTRAINT agentes_cadastro_do_criado,
    DROP COLUMN atende_instagram,
    DROP COLUMN todos_os_numeros,
    DROP COLUMN arquivado_em,
    DROP COLUMN exemplos,
    DROP COLUMN assunto,
    DROP COLUMN nome,
    ADD CONSTRAINT agentes_tenant_id_papel_key UNIQUE (tenant_id, papel),
    DROP CONSTRAINT agentes_papel_check,
    ADD CONSTRAINT agentes_papel_check
        CHECK (papel IN ('atendimento', 'operador', 'leitor_movimentacoes', 'aviso_cliente'));
