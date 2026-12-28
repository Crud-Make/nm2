-- Spec 102. Dono: tarefa. Importar do ClickUp por espaço e incremental.
-- espaco_ids: os espaços do ClickUp escolhidos; vazio = todos. sincronizada_ate: o começo da última rodada concluída sem
-- falha que impeça, de onde a próxima pede ao ClickUp só o que mudou; nulo = relê tudo.
-- importacoes_mapa: o CHECK de tipo ganha espaco_membro (quem o importador pôs no espaço, para só tirar esses), NOT VALID
-- e validado em seguida; tudo na mesma transação do goose, então o lock dura até o fim (medido: ~0,1 s com 200 mil linhas).
-- A rodada que já estava no meio não anotou se teve falha: impede o marco, e a próxima relê tudo.
-- previa e confirmada_em: toda rodada começa contando o que entra, o que fica de fora e o que espera decisão, para em
-- aguardando e só grava tarefa depois que a pessoa confirma.
-- importacoes_bloqueios: o que a rodada não importou e por quê. Sem nome do item: quem vê a tela pode não ter acesso a ele.
-- importacoes_bases: o resumo, campo a campo, do que veio do ClickUp e do que ficou no NM na última gravação da tarefa;
-- a diferença nos dois lados é o conflito. importacoes_conflitos: um aberto por tarefa.
-- clickup_conexoes: o token pessoal cadastrado pelo administrador, cifrado com plataforma/cifra (tenant como dado associado).
-- Só acrescenta: a versão antiga da API segue funcionando com ela aplicada (decisão 030). Como voltar: docs/operacao-migration-0245.md.

-- +goose Up
ALTER TABLE importacoes
    ADD COLUMN espaco_ids       text[]      NOT NULL DEFAULT '{}' CHECK (cardinality(espaco_ids) <= 100),
    ADD COLUMN sincronizada_ate timestamptz,
    ADD COLUMN previa           jsonb       CHECK (jsonb_typeof(previa) = 'object'),
    ADD COLUMN confirmada_em    timestamptz,
    DROP CONSTRAINT importacoes_estado_check,
    ADD CONSTRAINT importacoes_estado_check
        CHECK (estado IN ('na_fila', 'rodando', 'aguardando', 'concluida', 'falhou'));
UPDATE importacoes SET cursor = cursor || '{"impede": true}'
WHERE estado <> 'concluida' AND jsonb_typeof(cursor) = 'object';

ALTER TABLE importacoes_mapa
    DROP CONSTRAINT importacoes_mapa_tipo_check,
    ADD CONSTRAINT importacoes_mapa_tipo_check
        CHECK (tipo IN ('espaco', 'pasta', 'lista', 'status', 'campo', 'opcao', 'tag', 'tarefa', 'checklist',
                        'item_checklist', 'comentario', 'anexo', 'tipo_tarefa', 'tempo', 'meta_pasta', 'meta',
                        'meta_alvo', 'doc', 'pagina_doc', 'espaco_membro'))
        NOT VALID;
ALTER TABLE importacoes_mapa VALIDATE CONSTRAINT importacoes_mapa_tipo_check;

CREATE TABLE importacoes_bloqueios (
    tenant_id      uuid        NOT NULL REFERENCES tenants (id),
    importacao_id  uuid        NOT NULL,
    tipo           text        NOT NULL CHECK (tipo IN ('espaco', 'pasta', 'lista', 'tarefa', 'anexo', 'doc')),
    id_externo     text        NOT NULL CHECK (id_externo <> ''),
    motivo         text        NOT NULL CHECK (motivo IN ('privado', 'gestor_sem_acesso', 'nao_verificado', 'ficou_privado', 'anexo_grande')),
    espaco_externo text        NOT NULL,
    lista_externa  text,
    tarefas        integer     NOT NULL DEFAULT 0 CHECK (tarefas >= 0),
    criado_em      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, importacao_id, tipo, id_externo),
    FOREIGN KEY (tenant_id, importacao_id) REFERENCES importacoes (tenant_id, id) ON DELETE CASCADE
);

CREATE TABLE importacoes_bases (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    fonte         text        NOT NULL CHECK (fonte IN ('clickup')),
    id_externo    text        NOT NULL CHECK (id_externo <> ''),
    origem        jsonb       NOT NULL CHECK (jsonb_typeof(origem) = 'object'),
    nm            jsonb       NOT NULL CHECK (jsonb_typeof(nm) = 'object'),
    atualizada_em timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, fonte, id_externo)
);

-- tarefa_id sem FK, como o mapa: a tarefa pode ter sido apagada no NM, e isso também é conflito.
CREATE TABLE importacoes_conflitos (
    tenant_id     uuid        NOT NULL REFERENCES tenants (id),
    id            uuid        NOT NULL DEFAULT uuidv7(),
    importacao_id uuid        NOT NULL,
    fonte         text        NOT NULL CHECK (fonte IN ('clickup')),
    id_externo    text        NOT NULL CHECK (id_externo <> ''),
    tarefa_id     uuid        NOT NULL,
    campos        jsonb       NOT NULL CHECK (jsonb_typeof(campos) = 'array'),
    origem        jsonb       NOT NULL CHECK (jsonb_typeof(origem) = 'object'),
    detectado_em  timestamptz NOT NULL DEFAULT now(),
    resolvido_em  timestamptz,
    resolvido_por uuid,
    PRIMARY KEY (tenant_id, id),
    FOREIGN KEY (tenant_id, importacao_id) REFERENCES importacoes (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, resolvido_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (resolvido_por)
);
CREATE UNIQUE INDEX uq_importacoes_conflitos_aberto ON importacoes_conflitos (tenant_id, fonte, id_externo)
    WHERE resolvido_em IS NULL;

CREATE TABLE clickup_conexoes (
    tenant_id      uuid        PRIMARY KEY REFERENCES tenants (id),
    token_cifrado  bytea       NOT NULL,
    token_final    text        NOT NULL CHECK (char_length(token_final) = 4),
    cadastrada_por uuid,
    cadastrada_em  timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, cadastrada_por) REFERENCES usuarios (tenant_id, id) ON DELETE SET NULL (cadastrada_por)
);

-- +goose Down
-- Perde: o token cadastrado, as prévias, os bloqueios e os conflitos. As tarefas importadas ficam. A que esperava
-- confirmação vira falhou, para caber no CHECK antigo.
DROP TABLE clickup_conexoes;
DROP TABLE importacoes_conflitos;
DROP TABLE importacoes_bases;
DROP TABLE importacoes_bloqueios;
UPDATE importacoes SET estado = 'falhou', motivo = 'falha' WHERE estado = 'aguardando';
DELETE FROM importacoes_mapa WHERE tipo = 'espaco_membro';
ALTER TABLE importacoes_mapa
    DROP CONSTRAINT importacoes_mapa_tipo_check,
    ADD CONSTRAINT importacoes_mapa_tipo_check
        CHECK (tipo IN ('espaco', 'pasta', 'lista', 'status', 'campo', 'opcao', 'tag', 'tarefa', 'checklist',
                        'item_checklist', 'comentario', 'anexo', 'tipo_tarefa', 'tempo', 'meta_pasta', 'meta',
                        'meta_alvo', 'doc', 'pagina_doc'));
ALTER TABLE importacoes
    DROP CONSTRAINT importacoes_estado_check,
    ADD CONSTRAINT importacoes_estado_check CHECK (estado IN ('na_fila', 'rodando', 'concluida', 'falhou')),
    DROP COLUMN previa,
    DROP COLUMN confirmada_em,
    DROP COLUMN espaco_ids,
    DROP COLUMN sincronizada_ate;
