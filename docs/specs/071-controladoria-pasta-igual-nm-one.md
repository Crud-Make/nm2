# 071 — Controladoria: a lista de pastas e o lado de dentro da pasta iguais ao NM ONE

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Origem:** NM ONE `5fc32e5` (`src/pages/ControladoriaPage.tsx`, `src/pages/ClientePastaPage.tsx`,
  `src/components/controladoria/*`). Completa a [031](031-nm-one-controladoria.md), que deixou de fora a metade direita
  (chat) e as abas de módulos que ainda não existiam (031:49, :106-107, :121, :188). Esses módulos já existem.

## Definição do dono

- **Quem usa:** a equipe do escritório (advogado, estagiário, atendente).
- **Por quê:** "quero que adicione [...] a controladoria: as pastas, como é dentro de cada uma" (Thiago, 13/12/2026).
- **A ideia:** a lista de pastas e o lado de dentro da pasta ficam como no NM ONE.
- **O que a pessoa vê:** a tela do NM ONE descrita abaixo.

## Problema

A pasta do NM 2.0 é uma coluna só, com as abas direto na tela. Faltam a conversa da equipe, a descrição da demanda, o
responsável, as datas, as informações do cliente e a aba Agenda. Na lista, três números do topo e o chip de documentos
aparecem como "—", embora a API já mande os valores (`numeros-do-topo.tsx:30-32`, `linha-da-pasta.tsx:59-68`).

## Comportamento esperado

### A. Lista de pastas (`/controladoria`)

1. **Dado** o resumo, **então** os 5 números do topo mostram valor e filtram ao clicar: clientes, pastas ativas,
   documentos pendentes (`foco=documentos`), com audiência marcada (`foco=audiencia`), prazos fatais (`foco=prazo`)
   (NM ONE `ControladoriaPage.tsx:400-411`, `:211-219`).
2. **Dado** `foco=documentos`, **então** a lista traz só as pastas com item de barema pendente.
3. **Dado** uma pasta, **então** a linha mostra, na ordem do NM ONE (`:436-534`): trilho de cor da área, bolinha de status,
   nome, ícone de audiência marcada, ícone de prazo fatal, área · CPF · processos, próxima providência, chip de
   documentos ("pendentes/total", "ok" ou "sem barema", `:75-111`), responsáveis, data relativa ("Hoje, 14:32", `:46-54`)
   e menu ⋮. **A linha inteira abre a pasta** (`:446`).
4. **Dado** a visão em grade, **então** a pasta inteira é clicável e mostra os selos de audiência e de prazo e
   "N pendentes" (`PastaCliente.tsx:61-65`, `:119-146`). O desenho continua sem vidro e sem degradê
   (decisão de tela, `linha-da-pasta.tsx:110`).
5. **Dado** o menu ⋮, **então** todos veem "Abrir pasta"; "Apagar pasta" continua só para o admin (`:254-273`).
6. **Dado** o menu da bolinha de status, **então** os 6 status aparecem agrupados pelos 5 títulos de grupo, e a troca
   mostra um aviso com "Desfazer", que volta ao status anterior (`StatusDot.tsx:35-52`, `:94-115`).
7. **Dado** o filtro de área, **então** cada área mostra quantas pastas tem na lista carregada (`:335-337`).
8. **Dado** "Nova Pasta" criada, **então** a tela abre a pasta nova (`NewClientePastaModal.tsx:68`).

### B. Dentro da pasta (`/controladoria/$id`)

9. **Layout dividido** (`ClientePastaPage.tsx:193-650`): à esquerda a demanda; à direita a **conversa da equipe**
   (`ChatDaPasta` de `features/chat`, já pronto), com 40% da largura e a altura toda. Abaixo de 1024px a conversa vira
   o botão flutuante "Conversa", que abre um painel.
10. **Esquerda, a demanda** (`DemandaDoCliente.tsx`), gravando ao sair do campo, sem botão salvar:
    - "← Voltar para a lista de clientes" e o botão **"Mais detalhes"**;
    - avatar com iniciais, **nome do cliente editável** como título, **pílula de status** que troca o status;
    - **"Adicionar descrição (opcional)"** (`descricao`);
    - **Responsável** (seletor de advogado), **Data de cadastro** (`criadoEm`) e **Última movimentação** (`atualizadoEm`);
    - bloco **"Informações do cliente"**: RG, número do processo e sistema (do 1º processo do cliente,
      `GET /v1/processos?cliente=`), CPF, endereço + CEP e **"Tipo de demanda"** editável (`titulo`);
    - bloco **"Anexos"**: "+ Adicionar documento", tabela com nome e data de envio, clicar no nome renomeia, menu ⋮ com
      Abrir, Renomear e Apagar (com confirmação).
    - Urgência e prazo estimado (que o NM 2.0 já tem a mais) ficam ao lado do status.
11. **"Mais detalhes"** abre o painel lateral com as abas, nesta ordem: Visão 360º, Dados Pessoais, Anexos & Barema,
    Produção Jurídica, Processos, Agenda, Financeiro, WhatsApp, MinutoNM.
12. **Visão 360º:** além do que já tem, "N processo(s) · N documento(s) na Produção Jurídica" e "Próxima audiência: tipo
    em data"; "Próximos compromissos" junta **audiências futuras e tarefas com prazo** (`ClientePastaPage.tsx:233-300`).
13. **Dados Pessoais:** ganha **Área jurídica, Advogado responsável e Estagiário responsável** (`:317-337`).
14. **Anexos & Barema:** ganha o botão **"Escanear"**, que abre o scanner de `features/documentos` com a pasta já
    escolhida (`:445`). Sem scanner aceitando pasta inicial, ele ganha esse parâmetro.
15. **Produção Jurídica:** cartão **"Iniciar Produção Jurídica"**, travado até o barema chegar a 100%; abre uma janela
    com tipo, responsável, prioridade, prazo interno e observações, que **cria uma tarefa** (`POST /v1/tarefas` com
    `clienteId`, `IniciarProducaoModal.tsx:20-119`). Abaixo, "Documentos deste cliente na Produção Jurídica"
    (`GET /v1/documentos-producao?clienteId=`), com selo Finalizado ou Rascunho. As minutas que a aba já mostra continuam.
16. **Processos:** lê `GET /v1/processos?cliente=` e cada linha é link para `/processos/$id`.
17. **Agenda:** liga a aba (031:232): audiências futuras (`GET /v1/audiencias?clienteId=&proximas=true`, link para
    `/audiencias/$id`) e tarefas do cliente com prazo e status (`GET /v1/tarefas?clienteId=`).
18. **WhatsApp:** botão "Abrir conversa completa" para a caixa de entrada; sem contato ligado, "Ir para Dados Pessoais".

## Fora do escopo

- Subpastas ou categorias de documentos: não existem no NM ONE (os anexos são lista plana; o que agrupa é o barema).
- Foto do lead e foto dos responsáveis na linha: `Responsavel` não tem foto; continuam as iniciais.
- Vidro e degradê na grade (`rules/telas.md`).
- "Próxima fase" da IA reconhecendo documentos: texto de promessa, sem função.

## Dados

Nenhuma tabela nova. `clientes`, barema, `anexos_cliente`, chat (`chat_conversas.cliente_id`), audiências e tarefas já
existem. A listagem passa a calcular por linha `audienciaMarcada`, `prazoFatal` e devolver `atualizadoEm` (as contas
já existem em `api/internal/controladoria/queries.sql` para o resumo).

## API

- `ClienteDaCarteira` ganha `audienciaMarcada: boolean`, `prazoFatal: boolean`, `atualizadoEm: date-time`.
- `GET /v1/clientes`: `foco` aceita `documentos` (item de barema pendente).
- O resto usa rotas que já existem: `PATCH /v1/clientes/{id}`, `POST /v1/clientes/{id}/chat`, `/v1/processos?cliente=`,
  `/v1/audiencias?clienteId=`, `/v1/tarefas?clienteId=`, `POST /v1/tarefas`, `/v1/documentos-producao?clienteId=`.

## Agente integrado

**Embedded AI Agent** que já existe: a conversa da pasta é o chat interno, onde o `@` chama o agente como no módulo chat
(spec 041). As ações novas usam ferramentas que o agente já tem: trocar status e responsável (`PATCH /v1/clientes/{id}`,
`x-agente` existente) e criar tarefa (`POST /v1/tarefas`). Não pode apagar pasta. Teste: o critério 15 cria a tarefa pela
mesma rota que o agente usa.

## Riscos

- Conversa montada na pasta cria `chat_conversas` na primeira abertura (idempotente pela rota, spec 041).
- Muitas telas mexidas: volta atrás pelo revert do PR.

## Valor e medição

- **Trabalho manual que elimina:** sair da pasta para combinar com a equipe, para ver a agenda do cliente e para criar a
  tarefa da produção.
- **Métrica principal:** pastas com conversa ou tarefa criada a partir da pasta por semana.
- **Linha de base:** primeira medição.
