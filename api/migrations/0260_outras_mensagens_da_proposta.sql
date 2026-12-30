-- Spec 116, item 28. Dono: conhecimento. Avaliações diferentes com a mesma resposta certa são uma proposta só; as respostas do Caco que a segunda
-- e as seguintes corrigiram ficam aqui, para a memória de cada uma sair junto com a regra.

-- +goose Up
ALTER TABLE conhecimentos_propostos ADD COLUMN outras_mensagens uuid[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE conhecimentos_propostos DROP COLUMN outras_mensagens;
