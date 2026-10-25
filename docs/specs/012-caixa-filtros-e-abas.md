# 012 — Caixa de entrada: abas e filtros

- **Status:** aprovada pelo Thiago em 24/10/2026 ("sim")

## Definição do dono

Respostas do Thiago em 24/10/2026, com as palavras dele. O que ele não definiu fica `A DEFINIR`.

- **Quem usa:** "atendente e dono".
- **Por quê:** "achar rápido o que é meu".
- **A ideia:** a lista que ele mandou: "Abas: Fila, Minhas, Todas, Fechadas, Arquivadas, Automático; busca por nome,
  telefone ou última mensagem; só não lidas e só grupos; filtro por número WhatsApp e por setor; etiquetas com modo
  E ou OU; limpar filtros auxiliares". Origem: "do nm-connect".
- **Abas:** Fila, Minhas, Automático e Todas. A Fila substitui "Precisa de você".
- **Fechadas e Arquivadas:** "deixar para depois".
- **Só grupos:** "pode tirar o só grupos".
- **Setor:** junto com a IA da triagem (fase 2), não agora.
- **Etiquetas:** etiqueta na conversa + filtro E/OU.
- **Número:** uma conversa por número.
- **O que a pessoa vê:** A DEFINIR (padrão proposto abaixo, em "Tela").

## Já aprovado em outra spec (não repete aqui)

Busca por nome, telefone e prévia (010, item 7); só não lidas (003, critério 5); contadores das abas (010, item 8);
"Limpar filtros" no estado vazio (010, item 9); filtros na URL (003, critério 4).

## Comportamento esperado

Regras do nm-connect como padrão proposto (consultor-nm-connect, em `/tmp/nm-connect`).

**Abas** (nm-connect `components/inbox/InboxLayout.tsx:85-123`, `components/inbox/InboxFilters.tsx:52-67`)
1. A barra mostra, nesta ordem: Fila, Minhas, Automático, Todas. Abrir a caixa sem `?aba` cai na Fila.
2. **Fila:** conversas com `atendimento = aguardando_humano`; quem espera há mais tempo (`aguardando_desde`) primeiro,
   desempate por `id`. O cliente que insiste não desce na fila (`aguardando_desde` é a primeira mensagem sem resposta;
   nm-connect issue #990).
3. **Minhas:** conversas com `assumida_por` = quem está logado; última mensagem mais recente primeiro.
4. **Automático:** conversas com `atendimento = ia`; última mensagem mais recente primeiro. O rótulo é "Automático",
   nunca "IA".
5. **Todas:** sem filtro de atendimento; última mensagem mais recente primeiro.
6. `?aba=` inválido responde `400` e a tela volta para a Fila com aviso (mesma regra do critério 6 da 003).
7. O número de cada aba conta exatamente a lista dela com os mesmos filtros auxiliares ligados, menos a busca
   (nm-connect `app/api/v1/conversations/counts/route.ts:46-49`, `:125-137`).

**Etiquetas** (nm-connect `lib/inbox/marcador-da-conversa.ts:73-199`)
8. Na conversa aberta, o atendente põe e tira etiquetas; a mesma ação é ferramenta do agente de IA (`x-agente`), que
   vai preenchê-las pela conversa quando existir.
9. Etiqueta: 1 a 40 caracteres, sem espaço nas pontas, até 20 por conversa; repetida (ignorando maiúsculas) entra uma
   vez só, mantendo a primeira grafia.
10. O seletor do filtro oferece as etiquetas em uso nas conversas do escritório, em ordem alfabética.
11. **Modo E (padrão):** a conversa tem todas as etiquetas escolhidas. **Modo OU:** tem pelo menos uma. Com uma
    etiqueta só, o modo não aparece. Até 20 etiquetas no filtro; mais que isso ou modo inválido: `400`.
12. Etiqueta de outro escritório nunca aparece no seletor; pôr etiqueta em conversa de outro tenant: `404`.

**Número WhatsApp** (nm-connect `conversations.channel_session_id`, `components/inbox/InboxFilters.tsx:241-250`)
13. Cada número do escritório tem a sua conversa com o cliente: o mesmo cliente escrevendo para dois números são duas
    conversas, e a resposta sai pelo número da conversa.
14. O filtro "Número" só aparece com 2 ou mais números de WhatsApp conectados; o rótulo é o número como a pessoa lê
    (`numero_exibido`, migration 0040). Com o filtro ligado, o Instagram some da lista.
15. Número desconectado com o filtro ligado: o seletor mostra "Número removido" para a pessoa desligar o filtro.

**Limpar filtros auxiliares** (nm-connect `lib/inbox/filtros-ativos.ts:12-30`)
16. Auxiliar é tudo menos a aba: busca, canal, só não lidas, número e etiquetas. Com algum ligado, a barra mostra
    "Limpar filtros"; clicar desliga todos e mantém a aba. O campo de busca também esvazia (nm-connect
    `tests/unit/limpar-filtros-limpa-o-campo.test.tsx`).
17. Todos os filtros ficam na URL e sobrevivem a recarregar e a copiar o link (003, critério 4).

**Falhas**
18. Primeira execução: escritório sem nenhuma etiqueta em uso mostra o seletor vazio com "Nenhuma etiqueta ainda".
19. Combinação sem resultado: "Nenhuma conversa com esses filtros" e "Limpar filtros" (010, item 9).

## Tela (padrão proposto, o Thiago muda se quiser)

Barra de abas no topo da lista com o número de cada uma; abaixo, a busca e uma linha de filtros (canal, só não lidas,
número, etiquetas), com "Limpar filtros" no fim da linha quando algum está ligado. As etiquetas da conversa aparecem
no cabeçalho do chat, com "+ Etiqueta".

## Fora do escopo

- Abas Fechadas e Arquivadas (Thiago, 24/10: "deixar para depois").
- Filtro "só grupos" (Thiago, 24/10: "pode tirar o só grupos"). A Groups API da Meta só serve a grupos de até 8
  pessoas criados pela empresa, exige conta comercial oficial e cobra por participante
  (https://developers.facebook.com/documentation/business-messaging/whatsapp/groups; `docs/referencia/meta/whatsapp/webhook-status.md:113`).
- Setor (Thiago, 24/10: junto com a IA da triagem). No nm-connect quem punha o setor era a IA, pela intenção
  (`lib/agent-engine/agent/setor-da-intencao.ts:2-28`).
- Etiqueta do contato e vocabulário padrão do escritório (feature 5).
- A IA preenchendo etiquetas (fase 2); aqui só a ferramenta existe.

## Dados

- `conversas.etiquetas text[] NOT NULL DEFAULT '{}'` (dono: `conversa`), índice GIN em `etiquetas`. Busca com
  `@>` (modo E) e `&&` (modo OU), sempre com `tenant_id`.
- `conversas.canal_whatsapp_id uuid REFERENCES canais_whatsapp` (nulo no Instagram); o `UNIQUE (tenant_id,
  contato_id, canal)` passa a incluir o número. Conversas que já existem recebem o número do canal que entregou a
  última mensagem delas (`webhooks_whatsapp.canal_id`); a migration nova só acrescenta, sem editar as antigas.
- Índices das abas: `(tenant_id, assumida_por, ultima_mensagem_em DESC, id DESC)` para Minhas e parcial
  `WHERE atendimento = 'ia'` para Automático, se o EXPLAIN pedir.

## API

- `listarConversas` e `contarConversas`: `aba` vira `fila | minhas | automatico | todas` (sai `precisa`); ganham
  `numero` (uuid), `etiquetas` (até 20) e `modoEtiquetas` (`e | ou`, padrão `e`).
- `definirEtiquetas` (`PUT /conversas/{id}/etiquetas`, lista inteira, idempotente, `x-agente`).
- `listarEtiquetasEmUso` (`GET /etiquetas`).

## Riscos

- Mudar o `UNIQUE` da conversa toca o webhook (001): mensagem nova precisa achar a conversa pelo número certo.
  Afetado: todo escritório. Volta atrás: a migration Down recoloca o `UNIQUE` antigo enquanto houver um número por
  escritório.
- Trocar `precisa` por `fila` quebra link salvo com `?aba=precisa`: a tela trata como Fila.

## Valor e medição

- **Loop de valor:** abrir a caixa → ver só o que é meu (Fila/Minhas) → responder → a conversa sai da Fila.
- **Hipótese:** com Fila e Minhas separadas, o atendente acha a conversa dele sem rolar a lista, e o tempo entre a IA
  passar a conversa e alguém assumir cai.
- **Métrica principal:** tempo mediano de `aguardando_desde` até a primeira mensagem enviada por um atendente (não há
  coluna com a hora em que a conversa foi assumida; criar uma só se essa medida não bastar).
- **Métricas de proteção:** conversas na Fila há mais de 1 h; erro na listagem.
- **Eventos (sem dado pessoal):** `caixa.aba_aberta` (aba), `caixa.filtro_aplicado` (tipo do filtro, nunca o valor),
  `caixa.filtros_limpos`.
- **Linha de base:** primeira medição.
- **Comparar em:** 7 dias de uso → manter, ajustar ou remover.

## Como medir

A métrica principal por escritório, no relatório básico (feature 12) ou numa query de leitura até ele existir.
