-- Spec 096 ("Dados"). Dono: tarefa. A importação do ClickUp liga as tarefas à pasta do cliente (fase vinculos) e traz
-- os Docs (fase docs). indexar_no_caco: a cópia do histórico e dos anexos para a memória do Caco, desligada por padrão
-- (sigilo, spec 096 item 7). importacoes_mapa: o CHECK de tipo ganha doc e pagina_doc, NOT VALID e validado em
-- seguida, sem o lock exclusivo durante a varredura (sql-altertable.md:162 e :180), como na 0144. A fase vive no
-- cursor (jsonb) sem CHECK, então não muda.

-- +goose Up
ALTER TABLE importacoes ADD COLUMN indexar_no_caco boolean NOT NULL DEFAULT false;

ALTER TABLE importacoes_mapa
    DROP CONSTRAINT importacoes_mapa_tipo_check,
    ADD CONSTRAINT importacoes_mapa_tipo_check
        CHECK (tipo IN ('espaco', 'pasta', 'lista', 'status', 'campo', 'opcao', 'tag', 'tarefa', 'checklist',
                        'item_checklist', 'comentario', 'anexo', 'tipo_tarefa', 'tempo', 'meta_pasta', 'meta',
                        'meta_alvo', 'doc', 'pagina_doc'))
        NOT VALID;
ALTER TABLE importacoes_mapa VALIDATE CONSTRAINT importacoes_mapa_tipo_check;

-- +goose Down
-- O mapa dos Docs sai junto, para o CHECK antigo caber.
DELETE FROM importacoes_mapa WHERE tipo IN ('doc', 'pagina_doc');
ALTER TABLE importacoes_mapa
    DROP CONSTRAINT importacoes_mapa_tipo_check,
    ADD CONSTRAINT importacoes_mapa_tipo_check
        CHECK (tipo IN ('espaco', 'pasta', 'lista', 'status', 'campo', 'opcao', 'tag', 'tarefa', 'checklist',
                        'item_checklist', 'comentario', 'anexo', 'tipo_tarefa', 'tempo', 'meta_pasta', 'meta',
                        'meta_alvo'));
ALTER TABLE importacoes DROP COLUMN indexar_no_caco;
