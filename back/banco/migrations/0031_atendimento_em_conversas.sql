-- Dono: módulo conversa (spec 003, "IA ou humano"). Colunas novas e vazias: o ALTER não reescreve a tabela.
-- Quem assumiu e quem enviou são do mesmo tenant da conversa: a FK composta garante.

-- +goose Up
ALTER TABLE conversas
    ADD COLUMN atendimento      text NOT NULL DEFAULT 'ia' CHECK (atendimento IN ('ia', 'aguardando_humano', 'humano')),
    ADD COLUMN motivo           text,
    ADD COLUMN aguardando_desde timestamptz,
    ADD COLUMN assumida_por     uuid,
    ADD FOREIGN KEY (tenant_id, assumida_por) REFERENCES usuarios (tenant_id, id),
    ADD CHECK ((atendimento = 'humano') = (assumida_por IS NOT NULL)),
    ADD CHECK (atendimento <> 'aguardando_humano' OR aguardando_desde IS NOT NULL);

ALTER TABLE mensagens
    ADD COLUMN autor       text CHECK (autor IN ('cliente', 'ia', 'humano')),
    ADD COLUMN enviada_por uuid,
    ADD FOREIGN KEY (tenant_id, enviada_por) REFERENCES usuarios (tenant_id, id),
    ADD CHECK (enviada_por IS NULL OR autor = 'humano');

-- Enviada antes desta migration fica sem autor: ninguém sabe se foi a IA ou alguém pelo celular.
UPDATE mensagens SET autor = 'cliente' WHERE direcao = 'entrada';
