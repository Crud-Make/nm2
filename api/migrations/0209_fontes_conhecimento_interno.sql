-- Trava fixa: material interno do escritório (Drive, ClickUp, e-mail, anexo do Caco, pasta de cliente, Controladoria)
-- nunca chega ao atendimento externo. Só nasce externo o que é ensinado na tela do agente (FAQ, texto, arquivo).
-- +goose Up
ALTER TABLE fontes_conhecimento ADD COLUMN interno boolean NOT NULL DEFAULT true;

-- Externo: FAQ, ou material sem pasta de cliente, fora das importações (Drive, ClickUp, e-mail) e já ligado a agente.
UPDATE fontes_conhecimento f SET interno = false
WHERE f.tipo = 'faq'
   OR (f.cliente_id IS NULL AND f.processo_id IS NULL
       AND f.nome NOT LIKE 'Drive · %' AND f.nome NOT LIKE 'ClickUp %' AND f.nome NOT LIKE 'E-mail %'
       AND EXISTS (SELECT 1 FROM fontes_agente fa WHERE fa.tenant_id = f.tenant_id AND fa.fonte_id = f.id));

DELETE FROM fontes_agente fa USING fontes_conhecimento f
WHERE f.tenant_id = fa.tenant_id AND f.id = fa.fonte_id AND f.interno;

-- +goose Down
ALTER TABLE fontes_conhecimento DROP COLUMN interno;
