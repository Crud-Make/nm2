# 024 — Atendimentos do agente: por que ele disse isso

- **Status:** aprovada pelo Thiago em 25/10/2026 ("aprovado as specs 023 e 024")

## Definição do dono

- **Quem usa:** o admin e a equipe do escritório, para supervisionar o agente (`rules/produto.md`: a tela supervisiona).
- **Por quê:** "a stack do agent do nm connect tem varias funcoes pra configura os agentes como podemos melhorar"
  (Thiago, 25/10/2026), escolhendo "Por que ele disse isso" no estudo `docs/produto/estudos/agentes.md` (parte 3, itens 72-75).
- **A ideia:** ver cada atendimento do agente — o que o cliente escreveu, o que o agente respondeu, as ferramentas, o que
  foi barrado e com qual versão das instruções — e comparar versões, para ajustar as instruções com base no que aconteceu.
- **Custo:** "Não, só o que fez" (Thiago, 25/10/2026): a tela não mostra tokens nem dinheiro; o custo fica com a plataforma.
- **O que a pessoa vê:** na tela "Agente", aba "Atendimentos": um resumo dos últimos 30 dias e a lista; cada atendimento
  abre o detalhe; no histórico de versões, "Comparar com a anterior".

## Problema

O `turnos_agente` (spec 018) já grava resultado, motivo, vetos e ferramentas de cada turno, mas ninguém do escritório vê:
quando o agente passa demais ao advogado ou é barrado por promessa, o admin só descobre abrindo conversa por conversa e
mexe nas instruções às cegas. No nm-connect isso era "Execuções", "Capacidades" e o diff de versões
(`RunsTable.tsx`, `RunDetailDrawer.tsx`, `VersionDiff.tsx`, `lib/ai/agents/uso-de-capacidades.ts:30-120`).

## Comportamento esperado

Padrão proposto a partir do nm-connect (só a regra; caminhos relativos ao `Crud-Make/nm-connect`).

**Resumo**

1. **Dado** a aba "Atendimentos", **então** o topo mostra os últimos 30 dias: quantos atendimentos, quantos responderam,
   passaram ao advogado, foram filtrados e falharam (em número e %), os vetos mais comuns e as ferramentas mais usadas,
   cada uma com quantas vezes falhou (`uso-de-capacidades.ts:30-120`). Sem dinheiro nem tokens.

**Lista**

2. **Dado** a lista, **então** mostra os atendimentos do escritório, o mais novo primeiro, 50 por página (cursor):
   quando, o nome do contato, o resultado em palavras de produto, o motivo, a versão das instruções e os vetos.
3. **Dado** um filtro por resultado (respondeu, passou ao advogado, filtrado, falhou) ou um clique em "ver atendimentos
   desta conversa" na caixa, **então** a lista mostra só esses.
4. **Dado** atendimento ainda em andamento (sem `terminado_em`), **então** aparece como "em andamento".

**Detalhe**

5. **Dado** um atendimento aberto, **então** mostra, em ordem: as mensagens do cliente que o dispararam (a rajada), as
   mensagens que o agente enviou nesse turno, as ferramentas chamadas, os vetos que barraram cada tentativa (com a frase
   de produto: "prometia resultado", "usou termo interno"...), o resultado e o motivo, e o link "abrir a conversa".
6. **Dado** um atendimento que passou ao advogado, **então** o motivo da passagem aparece em destaque.
7. **Dado** um atendimento de antes desta spec (sem versão gravada), **então** a versão aparece como "não registrada".

**Versões**

8. **Dado** o histórico de versões (spec 018, cenário 30), **quando** a pessoa clica em "Comparar com a anterior",
   **então** vê as linhas tiradas e acrescentadas nas instruções e nas palavras, lado a lado ou uma embaixo da outra no celular.
9. **Dado** um atendimento, **quando** a pessoa clica na versão, **então** abre o texto daquela versão.

**Quem vê**

10. Admin e atendente veem (supervisionar é da equipe); ninguém edita nada nesta aba.
11. O escritório A nunca vê atendimento do B (teste de isolamento).

**Falhas**

12. Conversa apagada ou contato anonimizado (spec 008): o atendimento aparece com "contato removido", sem dado pessoal.
13. Período sem atendimento: o resumo mostra o estado vazio com "o agente ainda não atendeu ninguém nos últimos 30 dias".

## Fora do escopo

- Tokens e custo (Thiago, 25/10).
- "O Operador organizou a ficha em X de Y conversas" (`PainelDoOperador.tsx`): o fechamento não grava registro próprio;
  entra junto com a spec 023, que passa a registrar o custo do fechamento, se o Thiago quiser.
- Exportar, filtro por data livre, busca no texto das mensagens.
- Avaliar a qualidade da resposta por modelo (juiz do nm-connect, `flywheel/live.ts`): estudo, "não".

## Dados

- `turnos_agente` ganha `versao_id uuid` (nulo nos antigos), com FK `(tenant_id, versao_id)` para `versoes_agente`;
  o turno grava a versão que leu ao abrir (dono: módulo agente).
- Índice novo `(tenant_id, iniciado_em DESC)` para a lista do escritório (o de hoje começa por `conversa_id`).
- Mensagens do detalhe: vêm do módulo conversa por função dele (entradas da rajada até o gatilho e saídas da IA entre
  `iniciado_em` e `terminado_em` do turno); o agente não lê a tabela `mensagens` direto.
- Diferença entre versões: calculada na tela a partir do `GET .../versoes` que já existe, sem dependência nova.

## API

- `GET /v1/agentes/atendimentos?resultado=&conversa=&depois=<cursor>` → `{ itens, proximo }`; `x-papel: atendente`;
  `x-agente: nao` (o agente não se audita); limite 120/min.
- `GET /v1/agentes/atendimentos/{id}` → atendimento + mensagens do cliente e do agente; `404` para outro escritório.
- `GET /v1/agentes/atendimentos/resumo` → os números do cenário 1, últimos 30 dias.

## Riscos

- **Dado pessoal na tela:** as mensagens já aparecem na caixa para a mesma equipe; o log continua sem texto.
- **Lista pesada:** cursor e índice por `(tenant_id, iniciado_em)`; o resumo agrega 30 dias de um escritório só.
- **Volta atrás:** a aba some sem tocar no motor; a coluna `versao_id` é nula-compatível.

## Valor e medição

- **Loop de valor:** admin vê que o agente passa demais ou é barrado → abre o atendimento e entende por quê → ajusta as
  instruções, testa e publica → compara a versão nova com a anterior.
- **Hipótese:** vendo o motivo de cada passagem e veto, o admin ajusta as instruções e a % de turnos vetados ou passados
  sem necessidade cai na versão seguinte.
- **Métrica principal:** % de turnos com veto, por versão publicada (versão N × N+1), por escritório.
- **Métricas de proteção:** % que passou ao advogado (não pode subir com a nova versão); respostas duplicadas (0).
- **Eventos:** nenhum novo; a medida sai de `turnos_agente` com `versao_id`.
- **Linha de base:** primeira medição (hoje a versão do turno não é gravada).
- **Comparar em:** 14 dias depois da primeira versão publicada a partir desta tela.

## Como medir

`turnos_agente` agrupado por `versao_id`: % com veto e % passou, antes e depois de cada publicação.
