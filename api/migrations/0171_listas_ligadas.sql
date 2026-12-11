-- Listas da plataforma ligadas (PR #442): área do cliente, tipo de audiência e motivo de perda deixam de ter CHECK fixo
-- e passam a ser validados no servidor contra listas_opcoes ativas do tenant. As chaves já gravadas são as padrão.
-- Os motivos de perda semeados pela 0170 tinham as chaves do NM ONE; apagados, voltam na próxima leitura com as da 061.

-- +goose Up
ALTER TABLE clientes DROP CONSTRAINT clientes_area_check;
ALTER TABLE audiencias DROP CONSTRAINT audiencias_tipo_check;
ALTER TABLE contatos_funil DROP CONSTRAINT contatos_funil_motivo_perda_check;
DELETE FROM listas_opcoes WHERE tipo = 'motivo_perda';

-- +goose Down
ALTER TABLE clientes ADD CONSTRAINT clientes_area_check CHECK (area IN ('civel', 'criminal', 'trabalhista',
    'previdenciario', 'administrativo', 'consultoria_juridica')) NOT VALID;
ALTER TABLE audiencias ADD CONSTRAINT audiencias_tipo_check CHECK (tipo IN ('conciliacao', 'mediacao',
    'instrucao_julgamento', 'una', 'inicial', 'justificacao', 'custodia', 'outras')) NOT VALID;
ALTER TABLE contatos_funil ADD CONSTRAINT contatos_funil_motivo_perda_check CHECK (motivo_perda IN ('preco',
    'outro_escritorio', 'sem_dinheiro', 'momento', 'parou_de_responder', 'nao_atendemos', 'desistiu', 'sem_direito',
    'prazo_perdido', 'outro')) NOT VALID;
