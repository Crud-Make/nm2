-- Spec 102. Dono: tarefa. Importar do ClickUp por espaço e incremental.
-- espaco_ids: os espaços do ClickUp escolhidos; vazio = todos. sincronizada_ate: o começo da última rodada concluída sem
-- falha que impeça, de onde a próxima pede ao ClickUp só o que mudou; nulo = relê tudo.
-- importacoes_mapa: o CHECK de tipo ganha espaco_membro (quem o importador pôs no espaço, para só tirar esses), NOT VALID
-- e validado em seguida, sem o lock exclusivo durante a varredura (sql-altertable.md:162 e :180), como na 0144.
-- A rodada que já estava no meio não anotou se teve falha: impede o marco, e a próxima relê tudo.

-- +goose Up
ALTER TABLE importacoes
    ADD COLUMN espaco_ids       text[]      NOT NULL DEFAULT '{}' CHECK (cardinality(espaco_ids) <= 100),
    ADD COLUMN sincronizada_ate timestamptz;
UPDATE importacoes SET cursor = cursor || '{"impede": true}'
WHERE estado <> 'concluida' AND jsonb_typeof(cursor) = 'object';

ALTER TABLE importacoes_mapa
    DROP CONSTRAINT importacoes_mapa_tipo_check,
    ADD CONSTRAINT importacoes_mapa_tipo_check
        CHECK (tipo IN ('espaco', 'pasta', 'lista', 'status', 'campo', 'opcao', 'tag', 'tarefa', 'checklist',
                        'item_checklist', 'comentario', 'anexo', 'tipo_tarefa', 'tempo', 'meta_pasta', 'meta',
                        'meta_alvo', 'espaco_membro'))
        NOT VALID;
ALTER TABLE importacoes_mapa VALIDATE CONSTRAINT importacoes_mapa_tipo_check;

-- +goose Down
DELETE FROM importacoes_mapa WHERE tipo = 'espaco_membro';
ALTER TABLE importacoes_mapa
    DROP CONSTRAINT importacoes_mapa_tipo_check,
    ADD CONSTRAINT importacoes_mapa_tipo_check
        CHECK (tipo IN ('espaco', 'pasta', 'lista', 'status', 'campo', 'opcao', 'tag', 'tarefa', 'checklist',
                        'item_checklist', 'comentario', 'anexo', 'tipo_tarefa', 'tempo', 'meta_pasta', 'meta',
                        'meta_alvo'));
ALTER TABLE importacoes
    DROP COLUMN espaco_ids,
    DROP COLUMN sincronizada_ate;
