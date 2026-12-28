# 084 — Prazos e tarefas a partir do documento

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)

## Objetivo
O Caco lê sozinho o documento que entrou na pasta do cliente (origem agente ou importação) e lança prazos, audiências e
providências com data como tarefa do responsável, sem ninguém digitar ("lê a intimação e cria o prazo").

## Comportamento
- Job periódico `caco.prazos_do_documento` (5 min) pega os anexos do último dia com hash e sem a marca `doc:<hash>` em `caco_acoes`.
  O que veio de tarefa ou Doc do ClickUp só entra com a autorização da spec 100, item 7.
- Texto por `conhecimento.TextoDe`; o modelo é o mesmo do Caco, com teto de IA (023).
- Item com data certa: tarefa (`criar_tarefa`) com prazo, ligada ao cliente e ao processo do anexo.
- Data incerta: pendência na pasta (`registrar_pendencia`), nunca data inventada.
- Responsável: advogado ativo do cliente (`clientes.advogado_id`), senão o admin ativo mais antigo.
- Cada item é uma `caco_acao` com Desfazer e aviso no chat do responsável; a marca `doc:<hash>` torna a leitura idempotente.

## Agente integrado
Agentic Workflow: o Caco executa; a tela de ações do Caco supervisiona e desfaz.

## Parte 2
- Ferramentas de chat do Caco (agente de Tarefas): `criar_prazo` (movimentação manual + prazo real pelo CNJ) e
  `atribuir_responsavel` (guarda `caco_acoes.responsavel_anterior`); ambas em Ações do Caco com Desfazer, que apaga
  prazo, tarefa do prazo e movimentação, ou volta o responsável anterior.
- Documento sem texto: marca como lido e avisa o responsável no chat. Sem responsável algum: só log.
- A marca de lido e os itens entram numa transação só: se um item não grava, nada fica e o documento é lido de novo na
  rodada seguinte. Na 3ª falha ele é marcado como lido e o responsável recebe no chat o que foi achado, para lançar à mão.
- Prazo só com data vence no fim do expediente daquele dia, 18 h de Brasília (`tarefa.FimDoDia`, o mesmo dos outros agentes).
