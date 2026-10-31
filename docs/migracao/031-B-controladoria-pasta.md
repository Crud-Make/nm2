# 031-B — Controladoria: a pasta do cliente `/controladoria/$id` (tela)

**Estado:** a fazer, **depois da 031-A** (a pasta abre da lista). **Branch:** `feat/nmone-controladoria-pasta`.
Siga o `docs/migracao/README.md` inteiro.

O backend já está na `main` (PR #182). Você faz **só a tela**, em cima da API pronta. Um PR.

## Leia, além do README

1. `docs/specs/031-nm-one-controladoria.md` — aprovada. Parte **031-B**, cenários **15 a 23**, falhas **41, 44 e 46**,
   e a tabela do Front.
2. `contrato/openapi.yaml`: `GET /v1/clientes/{id}` (`verCliente`), `PATCH /v1/clientes/{id}` (`editarCliente`),
   `PUT`/`DELETE /v1/clientes/{id}/contatos/{contatoId}` (`ligarContatoCliente`, `desligarContatoCliente`),
   `GET /v1/contatos?busca` (`buscarContatos`, para escolher o contato) e `GET /v1/usuarios`. Esquemas `PastaCliente`,
   `ContatoDaPasta`, `UrgenciaCliente`. Rode `pnpm -C web gerar:api`.

## A tela original (só ler)

- `~/Documents/pedro/nm-one/src/pages/ClientePastaPage.tsx` (656 linhas): cabeçalho, abas (`:220-230`), Visão 360º
  (`:233-300`) e Dados Pessoais (`:302-378`). Entra quebrado.
- `src/components/controladoria/DemandaDoCliente.tsx` (453), `CabecalhoDaDemanda.tsx`, `PastaCliente.tsx`,
  `StatusDot.tsx`, `LeadCombobox.tsx` e `src/components/shared/FaseDoisCard.tsx`.
- `src/hooks/useClientes.ts:57-91` (campos e urgência) e `:209-216` (trocar status).

## O que fazer

- Na feature `web/src/features/controladoria/` (a mesma da 031-A), rota `/controladoria/$id`; o nome da pasta na lista
  passa a abrir a pasta.
- **Cabeçalho da demanda:** título escrito pela equipe (vazio mostra o nome do cliente em cinza), urgência em 4 níveis
  (Sem pressa, Normal, Alta, Urgente), prazo estimado opcional (cenário 15).
- **Grava ao sair do campo**, sem botão de salvar; nome vazio não grava (cenário 16). Se a gravação falhar, o campo
  mantém o texto e avisa que não salvou (falha 41). 422 mostra o erro perto do campo, em português (falha 44, inclusive
  CPF/CNPJ com dígito errado).
- **Status** pelo ponto de status, na pasta e na lista; trocar redesenha a linha da lista (cenário 17: invalide a
  consulta da lista).
- **Dados pessoais** (cenário 18): nome, CPF/CNPJ, nascimento, telefone, e-mail, RG, estado civil, profissão, endereço,
  CEP, número do contrato, palavras-chave.
- **Ligar ao WhatsApp/Instagram** (cenário 19): no lugar do `LeadCombobox`, um seletor que busca em `GET /v1/contatos`;
  a pasta pode ter vários contatos (lista com "desligar"). Contato já em outra pasta → 409: mostre "Este contato já
  está em outra pasta".
- **Abas** na ordem do NM ONE (cenário 21). Só **Visão 360º** e **Dados Pessoais** têm conteúdo nesta tarefa. Visão
  360º: os cartões "Fase 2" e o "Resumo Inteligente" entram iguais, sem gerar conteúdo (cenário 22).
- Pasta de outro escritório, arquivada ou inexistente (404): tela de "não encontrado", sem dizer qual (cenário 23).

## O que a API ainda **não** tem (não invente)

- **Anexos & Barema** (031-C/D), **Processos** e **WhatsApp** (031-E), **Produção Jurídica**, **Agenda**, **Financeiro**:
  a aba aparece, com estado vazio "ainda não disponível nesta versão". Nada de dado fictício.
- **Conversa da equipe** (`ChatDaPasta`): fora (módulo chat).
- Histórico recente, situação atual e próximos compromissos da Visão 360º vêm das abas da parte E: estado vazio.

## Limites desta tarefa

- Até cerca de 400 linhas alteradas; se não couber, entregue cabeçalho + dados pessoais neste PR e contatos + status
  no próximo.
- Nada em `contrato/`, `api/` ou em outras features. `DemandaDoCliente` (453) entra quebrado em `demanda-do-cliente`,
  `campo-que-grava` e `bloco-de-informacoes` (tabela do Front da spec).

## Pare e pergunte se

- a tela precisar de campo que o contrato não tem;
- a 031-A ainda não estiver na `main` (esta tarefa usa a feature e a lista dela).
