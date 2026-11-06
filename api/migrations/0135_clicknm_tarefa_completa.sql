-- Spec 055-B ("contrato e dados fixados"). Dono: tarefa. A tarefa completa do ClickNM: subtarefas, tipos do tenant,
-- vários responsáveis, observadores, tags por espaço, checklists, dependências, relações, comentários com resposta e
-- reação, anexos e histórico. Tudo com tenant_id primeiro e FK composta.
-- tarefas ganha colunas nulas (ou com padrão constante): o ALTER não reescreve a tabela (sql-altertable.md:308). O
-- CHECK de início <= prazo e os CHECKs de tipo e origem entram NOT VALID e são validados em seguida, sem o lock
-- exclusivo durante a varredura (sql-altertable.md:162 e :180).
-- tarefas.responsavel_id continua sendo o primeiro responsável (a 045 usa); a migration copia o de hoje para
-- tarefas_responsaveis. tarefas_observacoes é copiada para tarefas_comentarios com os mesmos ids e fica parada.
-- Comentário-pai, item-pai do checklist e comentário do anexo são da mesma tarefa (ou checklist): FK com a tarefa
-- (ou o checklist) na chave, garantido pelo banco.
-- chave_idempotencia (decisão 003): o POST de comentário ou anexo repetido com a mesma Idempotency-Key na mesma tarefa
-- devolve o já criado; sem chave fica NULL, e NULLs não colidem no UNIQUE.

-- +goose Up
CREATE TABLE tipos_tarefa (
    tenant_id uuid        NOT NULL REFERENCES tenants (id),
    id        uuid        NOT NULL DEFAULT uuidv7(),
    nome      text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 40),
    icone     text        CHECK (char_length(icone) <= 40),
    criado_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id)
);
CREATE UNIQUE INDEX uq_tipos_tarefa_nome ON tipos_tarefa (tenant_id, lower(nome));

ALTER TABLE tarefas
    ADD COLUMN tarefa_pai_id  uuid,
    ADD COLUMN tipo_id        uuid,
    ADD COLUMN descricao_rica jsonb,
    ADD COLUMN prazo_com_hora boolean NOT NULL DEFAULT true,
    ADD COLUMN estimativa_min int     CHECK (estimativa_min BETWEEN 1 AND 100000),
    ADD COLUMN pontos         int     CHECK (pontos BETWEEN 0 AND 1000),
    ADD COLUMN ordem          text    COLLATE "C" CHECK (ordem <> ''),
    ADD COLUMN recorrencia    jsonb,
    ADD COLUMN arquivada_em   timestamptz,
    ADD CONSTRAINT tarefas_pai_fk FOREIGN KEY (tenant_id, tarefa_pai_id) REFERENCES tarefas (tenant_id, id)
        ON DELETE CASCADE,
    ADD CONSTRAINT tarefas_tipo_id_fk FOREIGN KEY (tenant_id, tipo_id) REFERENCES tipos_tarefa (tenant_id, id)
        ON DELETE SET NULL (tipo_id),
    ADD CONSTRAINT tarefas_tipo_id_check CHECK (tipo_id IS NULL OR tipo = 'tarefa'),
    DROP CONSTRAINT tarefas_tipo_check,
    ADD CONSTRAINT tarefas_tipo_check
        CHECK (tipo IN ('tarefa', 'ligacao', 'reuniao', 'compromisso', 'audiencia', 'marco', 'resposta_formulario'))
        NOT VALID,
    DROP CONSTRAINT tarefas_origem_check,
    ADD CONSTRAINT tarefas_origem_check
        CHECK (origem IN ('pessoa', 'agente_tarefas', 'agente_processos', 'orquestrador', 'recorrencia')) NOT VALID,
    ADD CONSTRAINT tarefas_inicio_prazo_check CHECK (inicio IS NULL OR prazo IS NULL OR inicio <= prazo) NOT VALID;
ALTER TABLE tarefas VALIDATE CONSTRAINT tarefas_tipo_check;
ALTER TABLE tarefas VALIDATE CONSTRAINT tarefas_origem_check;
ALTER TABLE tarefas VALIDATE CONSTRAINT tarefas_inicio_prazo_check;
-- Filhas diretas e o cascade ao apagar a pai.
CREATE INDEX idx_tarefas_pai ON tarefas (tenant_id, tarefa_pai_id);
-- Sem este, apagar um tipo (o SET NULL) varreria tarefas.
CREATE INDEX idx_tarefas_tipo_id ON tarefas (tenant_id, tipo_id) WHERE tipo_id IS NOT NULL;
-- Troca o (tenant_id, lista_id, status_id) da 0125: a lista agrupada por status na ordem manual.
DROP INDEX idx_tarefas_lista_status;
CREATE INDEX idx_tarefas_lista_status_ordem ON tarefas (tenant_id, lista_id, status_id, ordem);

CREATE TABLE tarefas_responsaveis (
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    tarefa_id  uuid        NOT NULL,
    usuario_id uuid        NOT NULL,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, tarefa_id, usuario_id),
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX idx_tarefas_responsaveis_usuario ON tarefas_responsaveis (tenant_id, usuario_id);
INSERT INTO tarefas_responsaveis (tenant_id, tarefa_id, usuario_id, criado_em)
SELECT tenant_id, id, responsavel_id, criada_em FROM tarefas WHERE responsavel_id IS NOT NULL;

CREATE TABLE tarefas_observadores (
    tenant_id  uuid        NOT NULL REFERENCES tenants (id),
    tarefa_id  uuid        NOT NULL,
    usuario_id uuid        NOT NULL,
    criado_em  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, tarefa_id, usuario_id),
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX idx_tarefas_observadores_usuario ON tarefas_observadores (tenant_id, usuario_id);

CREATE TABLE tags_tarefa (
    tenant_id uuid        NOT NULL REFERENCES tenants (id),
    id        uuid        NOT NULL DEFAULT uuidv7(),
    espaco_id uuid        NOT NULL,
    nome      text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 40),
    cor       text        NOT NULL DEFAULT '#6b7280' CHECK (cor ~ '^#[0-9a-f]{6}$'),
    criado_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, espaco_id) REFERENCES espacos (tenant_id, id) ON DELETE CASCADE
);
-- Nome único por espaço sem diferenciar maiúscula; cobre também o cascade do espaço.
CREATE UNIQUE INDEX uq_tags_tarefa_nome ON tags_tarefa (tenant_id, espaco_id, lower(nome));

CREATE TABLE tarefas_tags (
    tenant_id uuid NOT NULL REFERENCES tenants (id),
    tarefa_id uuid NOT NULL,
    tag_id    uuid NOT NULL,
    PRIMARY KEY (tenant_id, tarefa_id, tag_id),
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, tag_id) REFERENCES tags_tarefa (tenant_id, id) ON DELETE CASCADE
);
-- O cascade ao apagar a tag.
CREATE INDEX idx_tarefas_tags_tag ON tarefas_tags (tenant_id, tag_id);

CREATE TABLE checklists (
    tenant_id uuid        NOT NULL REFERENCES tenants (id),
    id        uuid        NOT NULL DEFAULT uuidv7(),
    tarefa_id uuid        NOT NULL,
    nome      text        NOT NULL CHECK (char_length(btrim(nome)) BETWEEN 1 AND 200),
    ordem     text        COLLATE "C" NOT NULL CHECK (ordem <> ''),
    criado_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX idx_checklists_tarefa ON checklists (tenant_id, tarefa_id, ordem);

CREATE TABLE checklist_itens (
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    id             uuid        NOT NULL DEFAULT uuidv7(),
    checklist_id   uuid        NOT NULL,
    pai_id         uuid,
    texto          text        NOT NULL CHECK (char_length(btrim(texto)) BETWEEN 1 AND 500),
    responsavel_id uuid,
    feito_em       timestamptz,
    feito_por      uuid,
    ordem          text        COLLATE "C" NOT NULL CHECK (ordem <> ''),
    criado_em      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, checklist_id, id),
    FOREIGN KEY (tenant_id, checklist_id) REFERENCES checklists (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, checklist_id, pai_id) REFERENCES checklist_itens (tenant_id, checklist_id, id)
        ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, responsavel_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (responsavel_id),
    FOREIGN KEY (tenant_id, feito_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (feito_por)
);
-- Itens do checklist na ordem (e o cascade do checklist e do item-pai).
CREATE INDEX idx_checklist_itens_checklist ON checklist_itens (tenant_id, checklist_id, pai_id, ordem);

CREATE TABLE tarefas_dependencias (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    tarefa_id     uuid        NOT NULL,
    espera_por_id uuid        NOT NULL,
    criado_em     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, tarefa_id, espera_por_id),
    CHECK (tarefa_id <> espera_por_id),
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, espera_por_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE
);
-- "Bloqueia" (quem espera por esta) e o cascade do lado espera_por.
CREATE INDEX idx_tarefas_dependencias_espera_por ON tarefas_dependencias (tenant_id, espera_por_id);

CREATE TABLE tarefas_relacoes (
    tenant_id   uuid        NOT NULL REFERENCES tenants (id),
    tarefa_a_id uuid        NOT NULL,
    tarefa_b_id uuid        NOT NULL,
    criado_em   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, tarefa_a_id, tarefa_b_id),
    CHECK (tarefa_a_id < tarefa_b_id),
    FOREIGN KEY (tenant_id, tarefa_a_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, tarefa_b_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE
);
-- O par é guardado uma vez (a < b): a tarefa do lado b se acha por aqui (e o cascade dela).
CREATE INDEX idx_tarefas_relacoes_b ON tarefas_relacoes (tenant_id, tarefa_b_id);

CREATE TABLE tarefas_comentarios (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    id            uuid        NOT NULL DEFAULT uuidv7(),
    tarefa_id     uuid        NOT NULL,
    pai_id        uuid,
    autor_id      uuid,
    texto         text        NOT NULL CHECK (char_length(btrim(texto)) BETWEEN 1 AND 10000),
    mencionados   uuid[]      NOT NULL DEFAULT '{}',
    atribuido_a   uuid,
    resolvido_em  timestamptz,
    resolvido_por uuid,
    editado_em    timestamptz,
    chave_idempotencia uuid,
    criado_em     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, tarefa_id, id),
    UNIQUE (tenant_id, tarefa_id, chave_idempotencia),
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, tarefa_id, pai_id) REFERENCES tarefas_comentarios (tenant_id, tarefa_id, id)
        ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, autor_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (autor_id),
    FOREIGN KEY (tenant_id, atribuido_a) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (atribuido_a),
    FOREIGN KEY (tenant_id, resolvido_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (resolvido_por)
);
CREATE INDEX idx_tarefas_comentarios_tarefa ON tarefas_comentarios (tenant_id, tarefa_id, criado_em);
INSERT INTO tarefas_comentarios (tenant_id, id, tarefa_id, autor_id, texto, criado_em)
SELECT tenant_id, id, tarefa_id, autor_id, texto, criada_em FROM tarefas_observacoes;

-- Os mesmos emojis das reações do chat (0081).
CREATE TABLE tarefas_comentarios_reacoes (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    comentario_id uuid        NOT NULL,
    usuario_id    uuid        NOT NULL,
    emoji         text        NOT NULL CHECK (emoji IN ('👍', '❤️', '😂', '👏', '⚠️', '✅', '👀')),
    criado_em     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, comentario_id, usuario_id, emoji),
    FOREIGN KEY (tenant_id, comentario_id) REFERENCES tarefas_comentarios (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, usuario_id) REFERENCES usuarios (tenant_id, id) ON DELETE CASCADE
);

-- O arquivo fica na mídia (decisão 008), como o anexos_cliente (0116).
CREATE TABLE tarefas_anexos (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    id            uuid        NOT NULL DEFAULT uuidv7(),
    tarefa_id     uuid        NOT NULL,
    comentario_id uuid,
    midia_id      uuid        NOT NULL,
    nome          text        NOT NULL CHECK (btrim(nome) <> ''),
    enviado_por   uuid,
    chave_idempotencia uuid,
    criado_em     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, midia_id),
    UNIQUE (tenant_id, tarefa_id, chave_idempotencia),
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, tarefa_id, comentario_id) REFERENCES tarefas_comentarios (tenant_id, tarefa_id, id)
        ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, midia_id) REFERENCES midias (tenant_id, id),
    FOREIGN KEY (tenant_id, enviado_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (enviado_por)
);
CREATE INDEX idx_tarefas_anexos_tarefa ON tarefas_anexos (tenant_id, tarefa_id, criado_em);

CREATE TABLE tarefas_historico (
    tenant_id uuid        NOT NULL REFERENCES tenants (id),
    id        uuid        NOT NULL DEFAULT uuidv7(),
    tarefa_id uuid        NOT NULL,
    campo     text        NOT NULL CHECK (btrim(campo) <> ''),
    antes     jsonb,
    depois    jsonb,
    autor_id  uuid,
    fonte     text        NOT NULL CHECK (fonte IN ('pessoa', 'agente', 'automacao', 'sistema')),
    em        timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, autor_id) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (autor_id)
);
CREATE INDEX idx_tarefas_historico_tarefa ON tarefas_historico (tenant_id, tarefa_id, em);

-- +goose Down
DROP TABLE tarefas_historico;
DROP TABLE tarefas_anexos;
DROP TABLE tarefas_comentarios_reacoes;
DROP TABLE tarefas_comentarios;
DROP TABLE tarefas_relacoes;
DROP TABLE tarefas_dependencias;
DROP TABLE checklist_itens;
DROP TABLE checklists;
DROP TABLE tarefas_tags;
DROP TABLE tags_tarefa;
DROP TABLE tarefas_observadores;
DROP TABLE tarefas_responsaveis;
DROP INDEX idx_tarefas_lista_status_ordem;
CREATE INDEX idx_tarefas_lista_status ON tarefas (tenant_id, lista_id, status_id);
DROP INDEX idx_tarefas_tipo_id;
DROP INDEX idx_tarefas_pai;
-- Os valores novos voltam para os da 0122 e da 0075, para os CHECKs antigos caberem.
UPDATE tarefas SET tipo = 'tarefa' WHERE tipo IN ('marco', 'resposta_formulario');
UPDATE tarefas SET origem = 'pessoa' WHERE origem = 'recorrencia';
ALTER TABLE tarefas
    DROP CONSTRAINT tarefas_inicio_prazo_check,
    DROP CONSTRAINT tarefas_origem_check,
    ADD CONSTRAINT tarefas_origem_check CHECK (origem IN ('pessoa', 'agente_tarefas', 'agente_processos', 'orquestrador')),
    DROP CONSTRAINT tarefas_tipo_check,
    ADD CONSTRAINT tarefas_tipo_check CHECK (tipo IN ('tarefa', 'ligacao', 'reuniao', 'compromisso', 'audiencia')),
    DROP COLUMN arquivada_em,
    DROP COLUMN recorrencia,
    DROP COLUMN ordem,
    DROP COLUMN pontos,
    DROP COLUMN estimativa_min,
    DROP COLUMN prazo_com_hora,
    DROP COLUMN descricao_rica,
    DROP COLUMN tipo_id,
    DROP COLUMN tarefa_pai_id;
DROP TABLE tipos_tarefa;
