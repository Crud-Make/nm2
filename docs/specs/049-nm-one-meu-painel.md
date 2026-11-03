# 049 — Migração do NM ONE: Meu Painel (`/dashboard`)

- **Status:** migração do NM ONE — aprovada pelo Thiago em 03/11/2026 ("aprovada as specs")
- **Base:** decisão 015 (NM ONE vira o front), decisão 003 (dados), decisão 005 (front), decisão 007 (integração
  agêntica); specs 032 (menu e área ativa), 036 (funil), 038 (financeiro), 033 (audiências), 042 (processos),
  045 (tarefas), 013 (avisos), 039 (BI), 040 (equipe e papéis).

Todo `arquivo:linha` sem pasta é do clone do NM ONE (só leitura). Regra, não código: nada do NM ONE é copiado.

## O que fica de fora

O NM ONE tinha e **não** entra aqui:

- A agregação no navegador (`src/hooks/usePainelEmpresarial.ts:32-78` puxa 120 dias de `leads` e
  `pagamentos_a_confirmar` e conta no cliente; `src/components/dashboard/PainelEmpresarial.tsx:61-185` soma tudo no
  React). No NM 2.0 o servidor agrega e devolve os números prontos.
- O "resumo do dia" em texto montado no front para o Jurídico (`src/components/dashboard/PainelJuridico.tsx:240-263`)
  continua como frases fixas da saudação; nenhum texto gerado por IA, **nenhum selo "IA"** no painel.
- A política RLS aberta dos lembretes (`supabase/migrations/20260729_lembretes.sql:18-23`: qualquer logado lê, cria e
  altera qualquer lembrete). Aqui a permissão é cobrada no servidor (parte C).
- `MiniAgendaCard.tsx` e `PecasDoMeuPainel.tsx`: ficam para a spec da agenda e do MinutoNM; o painel mostra o link.
- O "degradê da marca" no nome da saudação (`SaudacaoDoPainel.tsx:9`): barrado pelo `unslop-scan` (`rules/telas.md`).

## Definição do dono

- **Quem usa:** toda a equipe do escritório; a tela depende da área ativa (`MeuPainel.tsx:18-28`, `useAreaAtiva.ts:28-68`).
- **Por quê:** "o objetivo é migrar esse sistema todo" (decisão 015); "igualzinho, só mexer nos fundos" (Thiago, 29/10, spec 032).
- **A ideia:** `/dashboard` é a porta: no Empresarial, gestão (caixa, meta, comprovante, contato novo); no Jurídico,
  técnico (audiência, prazo, processo) (`MeuPainel.tsx:6-17`).
- **O que a pessoa vê:** a tela do NM ONE, igual, com os números vindos de um endpoint do NM 2.0.
- **Decisões de 03/11 (Thiago, no pedido):** um endpoint que agrega no servidor; dia em America/Sao_Paulo; variação
  `null` sem base; curva para depois de hoje; nada estimado; sem selo "IA".

## Problema

O NM ONE baixa centenas de linhas para contar no navegador (`usePainelEmpresarial.ts:4-12`) e o "hoje" dependia do
relógio do computador (`src/lib/financeiroPeriodos.ts:10-12`). Números diferentes entre o painel e o Financeiro
apareciam quando a conta era refeita em outro lugar (`src/lib/financeiroContas.ts:4-7`).

## Partes

| Parte | Entrega | Camadas |
|---|---|---|
| **049-A** | Painel Empresarial: 4 cartões, curva até a meta, funil, comprovantes a conferir, próximos 7 dias, saudação | back + front |
| **049-B** | Painel Jurídico: próxima audiência, prazos fatais 48h, processos parados 30d (admin), produtividade (admin) | back + front |
| **049-C** | Lembretes do admin para colaborador | banco + back + front |

## Comportamento esperado

### Regras comuns

- "Hoje", semana e mês em America/Sao_Paulo, no servidor (o NM ONE corrigia isso no front: `financeiroPeriodos.ts:7-20`).
  Semana começa na segunda (`financeiroPeriodos.ts:22-23`).
- Variação: `round((atual - anterior) / anterior * 100)`; `anterior <= 0` → `null` (`financeiroContas.ts:40-44`).
- Parcela vale para conta só se nem ela nem o honorário estão cancelados (`financeiroContas.ts:17-24`); recebido é pela
  data do pagamento no dia de São Paulo (`financeiroContas.ts:14-15, 28-32`). Reusa as consultas do módulo
  `financeiro` (spec 038; `GET /v1/financeiro/painel`, `contrato/openapi.yaml:8794`), sem fórmula nova.
- Nada estimado: sem dado, o número é `0` ou `null` e a tela diz por quê (`PainelEmpresarial.tsx:38-40`).

### 049-A — Empresarial

1. **Dado** o período `mensal` ou `semanal`, **quando** abro o painel, **então** vejo 4 cartões
   (`PainelEmpresarial.tsx:217-273`): "Entrou nesta <palavra>" (recebido + variação + fio), "Comprovantes recebidos"
   (todos do período, conferidos e soma; `usePainelEmpresarial.ts:56-60`), "Contatos novos" (do período, do mês e sem
   triagem) e "Em atraso" (soma e quantas parcelas vencidas, sem variação).
2. **Dado** o período anterior sem nenhum valor, **quando** o painel carrega, **então** `variacao` vem `null` e a tela
   não mostra seta nem porcentagem.
3. **Dado** uma meta do período (spec 038, `metas_financeiras`), **quando** carrego, **então** a curva acumulada por dia
   vem com `acumulado = null` para os dias depois de hoje (`PainelEmpresarial.tsx:167-169`), a linha do período
   anterior vem inteira e a porcentagem da meta é `round(recebido / alvo * 100)`; sem meta, `pctMeta = null` (`:176`).
4. **Dado** contatos no funil, **quando** carrego, **então** vejo a contagem por etapa na ordem das etapas do tenant
   (spec 036 e 036-C, `GET /v1/funil`), com o total em andamento (`PainelEmpresarial.tsx:178-185`).
5. **Dado** comprovantes com situação `novo`, **quando** carrego, **então** vejo a lista "Comprovantes a conferir"
   com o subtítulo "A IA leu, você decide — nada baixa sozinho" (`:436-437`); clicar leva a `/financeiro`.
6. **Dado** parcelas a vencer de hoje até hoje + 7, **quando** carrego, **então** vejo "Entra nos próximos 7 dias"
   agrupado por dia (`:82, 477-480`).
7. **Dado** a hora em São Paulo, **quando** abro, **então** a saudação diz "Bom dia" (< 12h), "Boa tarde" (< 18h) ou
   "Boa noite" (`SaudacaoDoPainel.tsx:18-20`), com o primeiro nome do usuário e nunca o e-mail; sem nome, sem nome
   (`:25-35`). As frases vêm do servidor: % da meta, comprovantes esperando (`PainelEmpresarial.tsx:193-205`).
8. **Dado** um atendente (não admin), **quando** pede o painel Empresarial, **então** recebe os mesmos números do
   escritório (o NM ONE não separava), sem nenhum dado de outro tenant.

### 049-B — Jurídico

9. **Dado** audiências futuras (spec 033), **quando** abro, **então** vejo a próxima com dias que faltam e as de hoje.
10. **Dado** tarefas com prazo em até 48h ou vencido e não concluídas (`src/hooks/useTarefas.ts:44-48`), **quando** abro,
    **então** contam como "prazo fatal"; o não admin vê só as próprias, o admin vê todas (`PainelJuridico.tsx:63`).
11. **Dado** processos sem movimentação há 30 dias ou mais (spec 042), **quando** um admin abre, **então** vê a
    contagem e a lista (`PainelJuridico.tsx:165, 402-415`); **quando** um atendente pede, **então** o campo vem ausente
    (o servidor não calcula nem devolve).
12. **Dado** um admin, **quando** abre a aba Produtividade, **então** vê tarefas concluídas por pessoa e audiências
    realizadas (`:471-519`); um atendente vê só as próprias tarefas.
13. **Dado** avisos abertos (spec 013), **quando** abro, **então** a contagem vem de `GET /v1/avisos/contagem`, sem
    consulta nova.

### 049-C — Lembretes

14. **Dado** um admin, **quando** cria um lembrete para um colaborador ativo do mesmo tenant, **então** ele aparece no
    painel do colaborador (`supabase/migrations/20260729_lembretes.sql:1-3`).
15. **Dado** um atendente, **quando** tenta criar lembrete, **então** recebe `403` (no NM ONE qualquer um criava).
16. **Dado** um lembrete meu, **quando** marco concluído ou reabro, **então** o status muda; **quando** tento mudar o de
    outra pessoa, **então** `404`.
17. **Dado** um `paraUsuarioId` de outro tenant ou inativo, **quando** o admin cria, **então** `422` sem gravar.

## Cenários de falha

- **Primeira execução:** escritório sem honorário, meta ou contato → cartões em `0`, variação `null`, curva vazia com
  o texto do NM ONE ("A curva começa a subir assim que uma parcela for baixada", `PainelEmpresarial.tsx:306`).
- **Banco lento ou fora:** `503` com mensagem genérica; a tela mostra o estado de erro com "Tentar de novo".
- **Sessão expirada:** `401`, volta ao login (spec 002).
- **Dado inválido:** `periodo` fora de `mensal|semanal` → `422`; mensagem de lembrete vazia ou > 500 → `422`.
- **Repetição:** criar lembrete com o mesmo `Idempotency-Key` não duplica.
- **Virada do dia:** às 23h de São Paulo o "hoje" é o de São Paulo (teste com relógio fixo).

## Dados

- **049-A e 049-B:** sem tabela nova. Consultas novas nos donos: `financeiro` (recebido por dia, atraso, 7 dias,
  comprovantes), `funil` (contagem por etapa), `contato` (novos no período), `audiencia`, `processo` (parados 30d),
  `tarefa` (prazo fatal, produtividade). Cada módulo expõe uma função; o módulo `painel` só junta (um dono não lê
  a tabela do outro).
- **049-C — migration `0110_cria_lembretes.sql`** (módulo `painel`): `lembretes` (`id uuid`, `tenant_id`,
  `para_usuario_id` FK `usuarios`, `criado_por` FK `usuarios`, `mensagem text CHECK (length between 1 and 500)`,
  `status text CHECK IN ('pendente','concluido') DEFAULT 'pendente'`, `criado_em`, `concluido_em`). Índice
  `(tenant_id, para_usuario_id, status)`. Toda query com `tenant_id`.

## Contrato

| Rota | `x-papel` | `x-agente` | Notas |
|---|---|---|---|
| `GET /v1/painel/empresarial?periodo=mensal\|semanal` | atendente | sim (leitura) | cartões, fios, curva, funil, a conferir, 7 dias, frases |
| `GET /v1/painel/juridico` | atendente | sim (leitura) | campos de admin (`processosParados`, `produtividadeEquipe`) só para admin |
| `GET /v1/lembretes` | atendente | não | só os meus |
| `POST /v1/lembretes` | admin | não | `Idempotency-Key`; `x-limites`: 500 caracteres |
| `PATCH /v1/lembretes/{id}/status` | atendente | não | só o destinatário |

Valores em centavos (inteiro); `variacao`, `pctMeta` e `acumulado` são `nullable`. `x-tenant` da sessão; `x-externos: nenhum`.

## Front

`web/src/features/painel/`: `MeuPainel` escolhe pela área ativa (spec 032), `PainelEmpresarial`, `PainelJuridico`,
`SaudacaoDoPainel`, `LembretesCard`, `NovoLembreteDialog`, cada arquivo até 250 linhas (o NM ONE tem 533 e 576).
Mesma disposição, rótulos e cores do NM ONE, sem degradê no nome. Estados: carregando, vazio, erro, sem permissão.
Nenhuma conta no front: só formata o que o servidor mandou.

## Agente integrado

- **Tipo:** AI-Powered Feature (leitura).
- **O que faz:** o agente interno lê `GET /v1/painel/empresarial` e `/juridico` para responder "quanto entrou?", "tenho
  prazo fatal?" com os mesmos números da tela (`x-agente: sim`, só leitura).
- **Não pode:** criar lembrete, dar baixa, mudar meta ou inventar número que o endpoint não trouxe.
- **Teste:** chamada da ferramenta pelo agente devolve o mesmo JSON do endpoint para o tenant da sessão; outro tenant → nada.
- Lembretes ficam sem ferramenta do agente: recado do admin é decisão humana (motivo para o Thiago).

## Riscos e impactos

- Número diferente do Financeiro se a conta for duplicada: reusar as funções do módulo `financeiro` (teste compara os
  dois endpoints no mesmo dado).
- Vazamento de campo de admin para atendente: teste de papel por campo.
- Consulta pesada: um endpoint, índices por `tenant_id` e data; meta de p95 < 300 ms com 120 dias de dado.
- Volta atrás: a rota nova só soma; desligar é tirar o item do menu.

## Valor e medição

- **Trabalho manual eliminado:** abrir Financeiro, Funil e Processos para saber como está o dia.
- **Hipótese:** se o painel mostra caixa, prazo e conferência pendente na entrada, comprovante a conferir fica menos
  tempo parado.
- **Métrica principal:** tempo mediano entre o comprovante chegar e ser conferido.
- **Proteção:** p95 do endpoint; erros 5xx.
- **Eventos:** `painel.aberto.v1` (área, período), `painel.cartao_clicado.v1` (qual cartão). Sem dado pessoal.
- **Linha de base:** primeira medição. **Comparar em:** 14 dias de uso.
