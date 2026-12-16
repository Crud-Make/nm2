# 084 — Prazos e tarefas a partir do documento

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)

## Objetivo
O Caco lê sozinho o documento que entrou na pasta do cliente (origem agente ou importação) e lança prazos, audiências e
providências com data como tarefa do responsável, sem ninguém digitar ("lê a intimação e cria o prazo").

## Comportamento
- Job periódico `caco.prazos_do_documento` (5 min) pega os anexos do último dia com hash e sem a marca `doc:<hash>` em `caco_acoes`.
- Texto por `conhecimento.TextoDe`; o modelo é o mesmo do Caco, com teto de IA (023).
- Item com data certa: tarefa (`criar_tarefa`) com prazo, ligada ao cliente e ao processo do anexo.
- Data incerta: pendência na pasta (`registrar_pendencia`), nunca data inventada.
- Responsável: advogado ativo do cliente (`clientes.advogado_id`), senão o admin ativo mais antigo.
- Cada item é uma `caco_acao` com Desfazer e aviso no chat do responsável; a marca `doc:<hash>` torna a leitura idempotente.

## Agente integrado
Agentic Workflow: o Caco executa; a tela de ações do Caco supervisiona e desfaz.

## Fora desta entrega
- Linha em `prazos` (prazo processual): a tabela exige movimentação; o prazo do documento vira tarefa ligada ao processo.
- Ferramentas de chat `criar_prazo` e `atribuir_responsavel`: ficam para a próxima parte.
