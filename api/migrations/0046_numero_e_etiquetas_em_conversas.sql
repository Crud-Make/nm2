-- Dono: módulo conversa (spec 012). Etiquetas da conversa e uma conversa por número de WhatsApp (nulo no Instagram).
-- Colunas novas com padrão constante: o ALTER não reescreve a tabela. Os índices das abas vêm na 0047 (CONCURRENTLY).

-- +goose Up
ALTER TABLE conversas
    ADD COLUMN etiquetas         text[] NOT NULL DEFAULT '{}',
    ADD COLUMN canal_whatsapp_id uuid REFERENCES canais_whatsapp (id);

-- Conversa que já existe fica com o número que trouxe a última mensagem do cliente (o webhook guarda o canal e o
-- corpo com o wamid). Escritório com um número só, webhook já apagado (30 dias) ou nenhuma entrada: o número padrão,
-- na mesma ordem do CanalDeEnvio (com token primeiro, o mais antigo).
UPDATE conversas c
SET canal_whatsapp_id = COALESCE(
        (SELECT w.canal_id
         FROM (SELECT m.id_externo FROM mensagens m
               WHERE m.tenant_id = c.tenant_id AND m.conversa_id = c.id AND m.direcao = 'entrada'
               ORDER BY m.enviada_em DESC, m.id DESC
               LIMIT 1) ultima
         JOIN webhooks_whatsapp w
           ON w.tenant_id = c.tenant_id AND position(convert_to(ultima.id_externo, 'UTF8') IN w.corpo) > 0
         WHERE (SELECT count(*) FROM canais_whatsapp n WHERE n.tenant_id = c.tenant_id) > 1
         ORDER BY w.recebido_em DESC
         LIMIT 1),
        (SELECT p.id FROM canais_whatsapp p
         WHERE p.tenant_id = c.tenant_id
         ORDER BY (p.token_cifrado IS NOT NULL) DESC, p.criado_em, p.id
         LIMIT 1))
WHERE c.canal = 'whatsapp';

-- O Instagram (número nulo) segue com uma conversa por contato: os nulos contam como iguais.
ALTER TABLE conversas
    DROP CONSTRAINT conversas_tenant_id_contato_id_canal_key,
    ADD CONSTRAINT conversas_tenant_id_contato_id_canal_numero_key
        UNIQUE NULLS NOT DISTINCT (tenant_id, contato_id, canal, canal_whatsapp_id);

-- +goose Down
-- Só volta enquanto cada contato tiver uma conversa por canal (um número por escritório).
ALTER TABLE conversas
    DROP CONSTRAINT conversas_tenant_id_contato_id_canal_numero_key,
    ADD CONSTRAINT conversas_tenant_id_contato_id_canal_key UNIQUE (tenant_id, contato_id, canal);
ALTER TABLE conversas DROP COLUMN canal_whatsapp_id, DROP COLUMN etiquetas;
