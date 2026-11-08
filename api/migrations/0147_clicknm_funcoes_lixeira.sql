-- Spec 055-A2 ("contrato e dados fixados"). Dono: tarefa. Arquivar e lixeira de espaço, pasta e lista; funções
-- ligáveis por nó; templates de estrutura.
-- arquivado_em e apagado_em entram nulos sem default (sem reescrever a tabela, sql-altertable.md:308). Apagar em
-- cascata grava o mesmo apagado_em no nó e no que estava dentro: o Restaurar devolve junto quem tem esse mesmo valor.
-- O índice parcial de apagado_em serve ao job tarefa.purgar_lixeira e à tela da lixeira; o de campos entra também,
-- porque o job purga os campos apagados da 055-C.
-- funcoes_ligadas tem um dono só (espaço, pasta ou lista), como status_tarefa; a ausência de linha herda do nó acima
-- (resolvido no Go). O UNIQUE trata os donos nulos como iguais (NULLS NOT DISTINCT, indexes-unique.md:15): sem isso o
-- ON CONFLICT do PUT nunca acharia a linha e duplicaria a chave. Ele também atende o cascade e a leitura pelo espaço
-- (prefixo tenant_id, espaco_id); pasta e lista ganham índice próprio.
-- modelos_estrutura: nome único sem diferenciar maiúscula por escritório (repetido = 23505, 422 no Go);
-- chave_idempotencia (decisão 003): o POST repetido com a mesma Idempotency-Key devolve o template já salvo.

-- +goose Up
ALTER TABLE espacos ADD COLUMN arquivado_em timestamptz, ADD COLUMN apagado_em timestamptz;
ALTER TABLE pastas ADD COLUMN arquivado_em timestamptz, ADD COLUMN apagado_em timestamptz;
ALTER TABLE listas ADD COLUMN arquivado_em timestamptz, ADD COLUMN apagado_em timestamptz;
CREATE INDEX idx_espacos_apagado ON espacos (tenant_id, apagado_em) WHERE apagado_em IS NOT NULL;
CREATE INDEX idx_pastas_apagado ON pastas (tenant_id, apagado_em) WHERE apagado_em IS NOT NULL;
CREATE INDEX idx_listas_apagado ON listas (tenant_id, apagado_em) WHERE apagado_em IS NOT NULL;
CREATE INDEX idx_campos_apagado ON campos (tenant_id, apagado_em) WHERE apagado_em IS NOT NULL;

CREATE TABLE funcoes_ligadas (
    tenant_id uuid        NOT NULL REFERENCES tenants (id),
    id        uuid        NOT NULL DEFAULT uuidv7(),
    espaco_id uuid,
    pasta_id  uuid,
    lista_id  uuid,
    chave     text        NOT NULL CHECK (chave IN ('prioridade', 'tags', 'multiplos_responsaveis',
                                                    'subtarefas_aninhadas', 'tempo', 'estimativa', 'pontos_sprint',
                                                    'sprints', 'tempo_em_status', 'aviso_incompleta',
                                                    'aviso_dependencia', 'reagendar_dependentes')),
    ligada    boolean     NOT NULL,
    criado_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    CHECK (num_nonnulls(espaco_id, pasta_id, lista_id) = 1),
    UNIQUE NULLS NOT DISTINCT (tenant_id, espaco_id, pasta_id, lista_id, chave),
    FOREIGN KEY (tenant_id, espaco_id) REFERENCES espacos (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, pasta_id) REFERENCES pastas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, lista_id) REFERENCES listas (tenant_id, id) ON DELETE CASCADE
);
-- As funções do nó e o cascade de cada dono (o do espaço é o prefixo do UNIQUE).
CREATE INDEX idx_funcoes_ligadas_pasta ON funcoes_ligadas (tenant_id, pasta_id) WHERE pasta_id IS NOT NULL;
CREATE INDEX idx_funcoes_ligadas_lista ON funcoes_ligadas (tenant_id, lista_id) WHERE lista_id IS NOT NULL;

CREATE TABLE modelos_estrutura (
    tenant_id          uuid        NOT NULL REFERENCES tenants (id),
    id                 uuid        NOT NULL DEFAULT uuidv7(),
    nome               text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 60),
    tipo               text        NOT NULL CHECK (tipo IN ('espaco', 'pasta', 'lista')),
    estrutura          jsonb       NOT NULL CHECK (jsonb_typeof(estrutura) = 'object'),
    criado_por         uuid,
    chave_idempotencia uuid,
    criado_em          timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, criado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (criado_por)
);
CREATE UNIQUE INDEX uq_modelos_estrutura_nome ON modelos_estrutura (tenant_id, lower(nome));
CREATE UNIQUE INDEX idx_modelos_estrutura_chave_idempotencia ON modelos_estrutura (tenant_id, chave_idempotencia)
    WHERE chave_idempotencia IS NOT NULL;

-- +goose Down
DROP TABLE modelos_estrutura;
DROP TABLE funcoes_ligadas;
DROP INDEX idx_campos_apagado;
ALTER TABLE listas DROP COLUMN apagado_em, DROP COLUMN arquivado_em;
ALTER TABLE pastas DROP COLUMN apagado_em, DROP COLUMN arquivado_em;
ALTER TABLE espacos DROP COLUMN apagado_em, DROP COLUMN arquivado_em;
