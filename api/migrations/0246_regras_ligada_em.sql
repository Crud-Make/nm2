-- Spec 018 (automações), item 5. Dono: automacao. ligada_em: desde quando a regra está ligada; o "sem resposta" só olha
-- conversa cuja última mensagem veio depois disso, então ligar a regra não cobra as conversas antigas de uma vez. As que
-- já existem contam a partir desta migration. now() é estável: o ALTER não reescreve a tabela.

-- +goose Up
ALTER TABLE regras_automacao ADD COLUMN ligada_em timestamptz NOT NULL DEFAULT now();

-- +goose Down
ALTER TABLE regras_automacao DROP COLUMN ligada_em;
