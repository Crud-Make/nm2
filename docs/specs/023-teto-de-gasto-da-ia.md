# 023 — Teto de gasto da IA por escritório

- **Status:** aprovada pelo Thiago em 25/10/2026 ("aprovado as specs 023 e 024")

## Definição do dono

- **Quem usa:** a plataforma (o Thiago) define o teto; o admin do escritório vê quanto do mês já foi usado e recebe o aviso.
- **Por quê:** "a stack do agent do nm connect tem varias funcoes pra configura os agentes como podemos melhorar"
  (Thiago, 25/10/2026), escolhendo "Teto de gasto" no estudo `docs/produto/estudos/agentes.md` (parte 3, itens 62-63).
- **A ideia:** a IA vem incluída na assinatura (decisão 010), então o custo é da plataforma: cada escritório tem um teto
  mensal; perto dele, aviso; no teto, o atendimento automático para e a conversa passa à equipe, sem ninguém ficar sem resposta.
- **Quem define o teto:** "A plataforma (você)" (Thiago, 25/10/2026): o NM define, com um padrão para todos; o admin do
  escritório só vê o uso e o aviso.
- **O que a pessoa vê:** na tela "Agente", "Uso do atendimento automático neste mês: 63%"; aviso na Central aos 80% e no teto.
  Nenhum valor em dinheiro aparece para o escritório (Thiago, 25/10, na spec 024: o custo fica com a plataforma).

## Problema

Hoje (specs 018 e 019) cada turno grava tokens e custo, mas nada limita: um escritório com rajada de mensagens, um
cliente em loop ou instruções que fazem o agente chamar ferramentas demais gastam sem teto, e a conta é da plataforma.
No nm-connect, dois campos nunca ligados (tela × cobrança) faziam o dono achar que estava protegido (`lib/agent-engine/edge/llm/orcamento.ts:1-16`).

## Comportamento esperado

Padrão proposto a partir do nm-connect (só a regra; caminhos relativos ao `Crud-Make/nm-connect`).

**Quanto foi gasto**

1. **Dado** um turno do Atendimento, o fechamento do Operador ou um teste da tela "Agente", **quando** termina uma
   chamada ao modelo (inclusive a que falhou), **então** o custo dela soma no gasto do escritório no mês (fuso de São Paulo).
2. **Dado** a virada do mês, **então** o gasto recomeça do zero sozinho; nada é apagado (o histórico é `turnos_agente`).

**Teto**

3. **Dado** nenhum teto próprio do escritório, **então** vale o padrão da plataforma (`IA_TETO_MENSAL_DOLARES`, padrão
   proposto: US$ 50); `0` é sem limite, como lá (`orcamento.ts:~131`).
4. **Dado** que o Thiago quer outro teto para um escritório, **quando** roda `nm teto-ia <tenant> <dolares>` no servidor,
   **então** o teto próprio vale a partir do próximo turno; `nm teto-ia <tenant> padrao` volta ao padrão. Sem tela.

**Aviso e bloqueio**

5. **Dado** o gasto do mês cruzando 80% do teto, **então** sai **um** aviso na Central (spec 013) para o admin, por mês:
   "O atendimento automático usou 80% do limite deste mês" (`orcamento.ts:217-271`, aviso no limiar).
6. **Dado** o gasto do mês no teto ou acima, **quando** chega mensagem nova, **então** o turno termina sem chamar o modelo:
   o cliente recebe o aviso de passagem (spec 018, cenário 17) e a conversa passa à equipe com o motivo
   "O limite mensal do atendimento automático acabou" (`orcamento.ts:93,111-122`); sai aviso crítico na Central, um por mês.
7. **Dado** um turno que começou abaixo do teto, **então** ele termina (vetos inclusive); o bloqueio vale do próximo turno.
   Nunca se corta uma resposta no meio nem se pula veto por falta de saldo (lá, os vetos ficavam isentos: `orcamento.ts:56-60`).
8. **Dado** o teto estourado, **quando** o admin usa "Testar" na tela "Agente", **então** `409` "O limite do mês acabou";
   o fechamento do Operador também para (o resumo da ficha espera o próximo mês ou um teto maior).
9. **Dado** um teto maior ou a virada do mês, **então** as conversas que já passaram **não** voltam sozinhas: o texto do
   aviso diz isso e cada uma volta pelo "Devolver" (spec 003); lá o texto antigo prometia retorno e mentia (`orcamento.ts:100-110`).

**Falhas**

10. Custo desconhecido (modelo sem preço na tabela): soma zero e loga aviso, como hoje; nunca bloqueia por isso.
11. Falha ao ler o gasto antes do turno: o turno segue (falha aberta, como lá, `orcamento.ts:24-28`) e loga erro;
    o próximo turno confere de novo.
12. Dois turnos ao mesmo tempo cruzando 80% ou 100%: o aviso sai uma vez só (update condicional).

## Fora do escopo

- ~~MinutoNM (spec 019) e embedding da base (spec 022)~~: estavam fora; hoje os dois somam no mesmo teto (066: "toda
  chamada de IA soma no gasto e respeita o teto"; o embedding soma em `api/cmd/nm/conhecimento.go`).
- Modo "só avisar" e carência de 72 h antes de bloquear (`orcamento.ts:41,131`): existiam porque lá o escritório definia
  o teto; aqui quem define é a plataforma.
- Tela da plataforma para ver o gasto de todos os escritórios: o Thiago consulta pelo comando ou pelo banco por enquanto.
- Mostrar dinheiro ao escritório.

## Dados

Módulo `agente` (dono), migration nova. Padrão proposto:

- `consumo_ia` (`tenant_id`, `mes date` = primeiro dia do mês em São Paulo, `centavos numeric NOT NULL DEFAULT 0`,
  `avisou_80 bool`, `avisou_teto bool`), `PRIMARY KEY (tenant_id, mes)`. Soma por `INSERT ... ON CONFLICT DO UPDATE SET
  centavos = centavos + EXCLUDED.centavos` (nunca ler e depois gravar, decisão 003); devolve o total para conferir o 80%.
- `tetos_ia` (`tenant_id` PK, `teto_centavos numeric NOT NULL CHECK (>= 0)`): só o escritório com teto próprio tem linha.
- Os avisos de 80% e do teto: `UPDATE consumo_ia SET avisou_80 = true WHERE ... AND NOT avisou_80 RETURNING` — só quem
  virou o flag manda o aviso (cenário 12).
- O fechamento do Operador passa a somar o custo (hoje só vai ao log, `api/internal/agente/operador.go:106`).

## API

- `GET /v1/agentes/uso-do-mes` → `{ percentual (0-100+), bloqueado bool, mes }`; `x-papel: atendente`; `x-agente: nao`
  (o agente não se reconfigura); sem valor em dinheiro.
- `POST /v1/agentes/{papel}/testar` (spec 018): ganha o `409` do cenário 8.
- Comando `nm teto-ia` (CLI no servidor, sem rota HTTP).
- Env: `IA_TETO_MENSAL_DOLARES` (padrão 50; `0` desliga).

## Riscos

- **Teto baixo demais** corta o atendimento de um escritório ativo: o aviso de 80% chega antes; o Thiago sobe pelo comando.
- **Falha aberta** (cenário 11) deixa passar gasto se o banco falhar na leitura: o mesmo banco grava o turno, então
  falha longa já derruba o turno de qualquer jeito.
- **Volta atrás:** `IA_TETO_MENSAL_DOLARES=0` desliga o teto de todos sem deploy de código.

## Valor e medição

- **Loop de valor:** o escritório usa o agente → perto do teto, o admin é avisado → no teto, a equipe assume sem cliente
  sem resposta → o Thiago ajusta o teto ou o plano.
- **Hipótese:** com o teto, nenhum escritório gasta acima do combinado e nenhum cliente fica sem resposta no bloqueio.
- **Métrica principal:** escritórios que passaram do teto no mês (meta: 0 acima de 100%, fora a margem do turno em curso).
- **Métricas de proteção:** conversas passadas por "limite acabou" por mês; turnos com custo desconhecido.
- **Eventos:** `agente.uso.80.v1` e `agente.uso.teto.v1` (tenant, mês; sem valor).
- **Linha de base:** primeira medição (hoje não há teto).
- **Comparar em:** 30 dias com o agente ligado no escritório piloto.

## Como medir

`consumo_ia` por escritório e mês contra o teto; `turnos_agente` com motivo "limite" por mês.
