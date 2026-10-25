# 015 — Caixa de entrada: lead ou cliente, e conversa parada

- **Status:** aprovada pelo Thiago em 24/10/2026 ("aprovado pode criar")

## Definição do dono

- **A ideia:** o radar do nm-connect não ganha tela própria; vai para a caixa de entrada. Thiago (24/10/2026): "essa
  parte não era melhor na caixa de entrada, tipo uma separação de lead e cliente?"; "ok validado vamos criar".
- **Quem usa:** quem supervisiona a caixa do escritório.
- **Por quê:** cliente esquecido sem resposta e lead que esfriou somem no meio das conversas (`rules/produto.md`:
  zero trabalho manual de follow-up).
- **O que a pessoa vê:** na caixa, o filtro lead/cliente e um selo "parada há 2 dias" nas conversas que esfriaram.
- **Retomada automática da conversa parada:** A DEFINIR. Padrão proposto: o agente retoma sozinho, mas só depois
  que o agente de IA existir (fase 2).

Estudo de origem: `docs/produto/estudos/radar.md`.

## Problema

No nm-connect, o negócio parado só aparecia numa tela à parte, a "Radar" (`app/app/radar/page.tsx:1-34`). Para ver,
alguém tinha de abrir mais um lugar. Aqui a caixa é o único lugar de supervisão (spec 003).

## Comportamento esperado

### Lead ou cliente

Padrão proposto: a regra é determinística e sai do que o sistema já sabe. Nada é classificado à mão nem pela IA.
O nm-connect não tinha lead/cliente na caixa. "Cliente" lá era fato do sistema, nunca etiqueta à mão: nascia do
primeiro agendamento que conta (migration 0262, `lib/leads/nascimento-do-lead.ts:299-325`) e nunca da IA.
Aqui o gatilho é o processo vinculado (Thiago, 24/10/2026, escolheu "Tem processo" em vez de reunião).

1. **Cliente.** **Dado** um contato com processo vinculado (`processos.contato_id`, spec 004), **então** a conversa
   dele é de **cliente**.
2. **Lead.** **Dado** um contato sem processo, **então** a conversa é de **lead**. Isso vale para quem veio da
   captação (spec 011) e para quem escreveu sozinho.
3. **Vira cliente sozinho.** **Quando** um processo é vinculado ao contato, **então** a conversa passa a cliente na
   próxima leitura da lista. Ninguém mexe.
4. **Filtro.** A caixa ganha o filtro auxiliar "Leads / Clientes / Todos", ao lado dos da spec 012. Os contadores das
   abas respeitam o filtro, como manda a spec 012, item 7.
5. A linha da conversa mostra "Cliente" quando é cliente. Lead fica sem selo, porque lead é o normal da caixa.

### Conversa parada

Regra do nm-connect: `lib/leads/risk-radar.ts:70-108`. A janela é única até existir funil; no nm-connect ela era por
etapa, em `risk-radar.ts:15-44`.

6. **Relógio do silêncio.** O tempo parado conta a partir da **última mensagem real** da conversa, entrada ou saída.
   Reação, mensagem que falhou e nota interna não contam. Origem: nm-connect migration 0079, que usa lista positiva
   para que um registro do sistema nunca zere o relógio.
7. **Faixas.** Menos de 24 h: em dia, sem selo. De 24 h a 72 h: **em risco**, selo amarelo. Mais de 72 h:
   **crítica**, selo vermelho. O crítico é sempre 3 vezes a janela (`risk-radar.ts:15-44`).
8. **Quem deve a resposta.** O selo diz de quem é a vez:
   - última mensagem do cliente: "Sem resposta há 2 dias", porque a vez é do escritório;
   - última mensagem do escritório: "Cliente parado há 2 dias".
9. **Reunião protege.** **Dado** uma reunião `marcada` ligada à conversa (spec 006), **quando** o fim da reunião
   ainda não passou, **então** a conversa não esfria. **Quando** a reunião passou há mais de 24 h sem nenhuma
   mensagem depois, **então** a conversa fica crítica com o selo "Reunião sem retorno". Origem:
   `lib/agenda/protecao-followup.ts:26-114`.
10. **Filtro "Paradas".** É um filtro auxiliar (spec 012) que vale em qualquer aba. Mostra só as conversas em risco ou críticas: crítica primeiro e, dentro da faixa, a mais
    fria primeiro (`risk-radar.ts:93-108`). Combina com o filtro lead/cliente.
11. **Calculado na leitura.** A faixa sai da consulta da lista. Sem job e sem tabela de estado: o selo nunca fica
    desatualizado e não há relógio de servidor para divergir. O job do nm-connect (`risk-watcher`) existia para
    registrar "esfriou" e abrir a retomada; isso fica para a fase 2.
12. **Conversa vazia.** Conversa sem mensagem real nunca aparece como parada.

## Fora do escopo

- **Retomada automática pelo agente** e a linha "esfriou/reativou" no histórico: dependem do agente de IA (fase 2).
  O nm-connect exigia aceite humano (`app/api/v1/leads/[id]/reactivation/route.ts:42-209`); aqui o padrão proposto é
  o agente retomar sozinho.
- Janela por etapa do funil: o funil (feature 6) ainda não existe.
- Proposta vencida, demanda sem próximo passo e tela própria de radar.
- Classificação de lead/cliente pela IA: a regra do processo vinculado resolve sem IA.

## Dados

Nenhuma tabela nova. Índices se o EXPLAIN pedir:

- `mensagens (tenant_id, conversa_id, criada_em DESC)` só com as mensagens reais, para a última mensagem real;
- `processos (tenant_id, contato_id)`, que já existe (0021).

Janela de 24 h como constante no módulo `conversa`; vira configuração por tenant quando o Thiago pedir.

## API

`GET /v1/conversas` (spec 003) ganha os parâmetros:

- `tipo=lead|cliente`;
- `parada=true`, que muda a ordem para a do item 10, mantendo o cursor.

Cada item da lista ganha:

- `tipoContato` (`lead` ou `cliente`);
- `parada`, com os campos `faixa` (`em_risco` ou `critica`), `desde`, `vez` (`escritorio` ou `cliente`) e
  `motivo` (`silencio` ou `reuniao_sem_retorno`). O campo é nulo quando a conversa está em dia.

O `contarConversas` respeita os mesmos filtros. `x-agente`: os mesmos parâmetros entram na ferramenta
`listar_conversas`, para o agente da fase 2 achar as paradas.

## Riscos

| Risco | Efeito | Saída |
|---|---|---|
| Consulta da lista fica lenta com o cálculo | caixa lenta | p95 da spec 003; índice da última mensagem real; EXPLAIN no PR |
| Contato com processo de outro tenant | vazamento | toda junção filtra `tenant_id` (FK composta) |
| Janela de 24 h errada para advocacia | selo demais ou de menos | constante única, fácil de trocar |

## Valor e medição

- **Loop de valor:** conversa esfriou → selo e filtro "Paradas" → alguém responde ou assume → o selo some.
- **Hipótese:** com o selo na caixa, menos conversas de cliente ficam mais de 72 h sem resposta do escritório, porque
  a demora passa a aparecer onde a equipe já olha.
- **Métrica principal:** conversas críticas com a vez do escritório, por tenant e por dia.
- **Métricas de proteção:** p95 da lista; quantas conversas ficam com selo. Se forem quase todas, a janela está errada.
- **Eventos:** `caixa.filtro_paradas.usado`, `caixa.filtro_tipo.usado`, sem dado pessoal.
- **Linha de base:** primeira medição.
- **Comparar em:** 14 dias de uso → manter, ajustar a janela ou remover.

## Como medir

Contagem diária, por consulta, das conversas críticas com a vez do escritório, comparada antes e depois.
