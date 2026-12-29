-- Spec 108: cada memória do Caco tem um dono só (a pessoa, o escritório ou um cliente), a decisão nova aponta a que
-- substituiu e a busca por palavra acha a antiga. Dono: orquestrador (Caco).
-- As memórias já gravadas não mudam de dono: nenhuma tem cliente.

-- +goose Up
ALTER TABLE caco_memorias
    ADD COLUMN substituida_por uuid,
    ADD CONSTRAINT caco_memorias_tenant_id_substituida_por_fkey
        FOREIGN KEY (tenant_id, substituida_por) REFERENCES caco_memorias (tenant_id, id) ON DELETE SET NULL (substituida_por),
    ADD CONSTRAINT caco_memorias_dono_unico CHECK (usuario_id IS NULL OR cliente_id IS NULL);

-- Apagar o cliente apaga a memória dele: com SET NULL ela ficaria sem dono, que é a do escritório inteiro.
ALTER TABLE caco_memorias
    DROP CONSTRAINT caco_memorias_tenant_id_cliente_id_fkey,
    ADD CONSTRAINT caco_memorias_tenant_id_cliente_id_fkey
        FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id) ON DELETE CASCADE;

-- Mesma expressão da 0222; tabela pequena, sem CONCURRENTLY.
CREATE INDEX idx_caco_memorias_busca ON caco_memorias USING gin (
    to_tsvector('portuguese', translate(lower(texto), 'áàâãäéèêëíìîïóòôõöúùûüç', 'aaaaaeeeeiiiiooooouuuuc')))
    WHERE esquecida_em IS NULL;

-- De que cliente a pergunta falava (pasta aberta ou nome citado): o job da memória e a avaliação da resposta usam o mesmo.
ALTER TABLE pedidos_agente_interno
    ADD COLUMN cliente_id uuid,
    ADD CONSTRAINT pedidos_agente_interno_tenant_id_cliente_id_fkey
        FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id) ON DELETE SET NULL (cliente_id);

-- +goose Down
ALTER TABLE pedidos_agente_interno DROP COLUMN cliente_id;
DROP INDEX idx_caco_memorias_busca;
ALTER TABLE caco_memorias
    DROP CONSTRAINT caco_memorias_tenant_id_cliente_id_fkey,
    ADD CONSTRAINT caco_memorias_tenant_id_cliente_id_fkey
        FOREIGN KEY (tenant_id, cliente_id) REFERENCES clientes (tenant_id, id) ON DELETE SET NULL (cliente_id),
    DROP CONSTRAINT caco_memorias_dono_unico,
    DROP COLUMN substituida_por;
