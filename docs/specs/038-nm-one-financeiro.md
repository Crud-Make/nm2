# 038 — Migração do NM ONE: Financeiro (`/financeiro`) e Recebimentos (`/recebimentos`)

- **Status:** rascunho
- **Base:** decisão 015 (NM ONE vira o front; financeiro e recebimentos saem do "Fora"), decisão 005 (front),
  decisão 003 (dados), decisão 010 (provedor de IA), specs 002 (sessão), 005 e 009 (envio e templates do WhatsApp),
  023 (teto de gasto da IA), 031 (`clientes`; a pasta tem aba Financeiro), 032 (menu: Empresarial, bloco Gestão).

Raspagem: `docs/produto/raspagem/financeiro.md` (NM ONE `5fc32e5`, 29/10/2026), com as duas rotas. Todo
`arquivo:linha` sem pasta é do clone do NM ONE. Regra, não código: nada do NM ONE é copiado.

## Definição do dono

Só o que já está registrado na spec 030, na 032 e na decisão 015.

- **Quem usa:** o escritório (Pedro e a equipe, que usam o NM ONE hoje) (spec 030).
- **Por quê:** "o sistema de pedro vai ser a release final, só tá faltando o zap e o agente lá pra rodar de verdade"
  (Thiago, 29/10); "o objetivo é migrar esse sistema todo" (decisão 015), "inclusive financeiro e recebimentos, que
  saem do 'Fora' de `docs/produto/features.md`" (decisão 015, Consequências).
- **A ideia:** a tela do NM ONE, igual, falando com o NM 2.0 em vez do Supabase (spec 030).
- **O que a pessoa vê:** "o sistema tem que ficar igualzinho, lembre de só mexer nos fundos" (Thiago, 29/10, spec 032).
  No menu: Empresarial, bloco Gestão, item Financeiro (spec 032).
- **Recebimentos entra nesta spec?** A DEFINIR. Proposta: sim, como a parte 038-E (mesmo dono: dinheiro que o
  escritório espera receber), com a rota fora do menu como no NM ONE.

## O módulo em 5 linhas

1. `/financeiro` responde "como está o caixa": recebido no mês, o que vence nos próximos 7 dias, o atrasado e quanto falta para a meta.
2. Honorários por cliente (à vista, parcelado ou êxito), com parcelas; baixa manual ou pela confirmação de um comprovante.
3. A IA lê as imagens que chegam no WhatsApp, separa os comprovantes e **propõe** a parcela; só uma pessoa dá a baixa.
4. Meta do mês ou da semana, dividida em tarefas da equipe; agenda de pagamentos, recebíveis da semana em PDF, gráfico entrou × previsto × meta (a distância é a inadimplência).
5. Cobrança pelo WhatsApp com o PIX do escritório num texto editável; `/recebimentos` acompanha benefícios do INSS e RPV/precatório até pagar.

## Tamanho (raspagem)

- **Front:** 32 arquivos, 5.194 linhas, 5 acima de 250 (`PagamentosAConfirmar` 326, `RecebimentosPage` 306,
  `AgendaDePagamentos` 282, `FinanceiroPage` 280, `DefinirMetaDialog` 265). A conta do pedido (24 + 14 arquivos,
  3.918 + 1.889 linhas) separa por página; a raspagem junta sem repetir.
- **Tabelas:** 11; do módulo, 7 (`honorarios`, `honorario_parcelas`, `pagamentos_a_confirmar`, `financeiro_config`,
  `financeiro_metas`, `financeiro_meta_tarefas`, `recebimentos_previdenciarios`). O resto é de outro módulo (`leads`,
  `profiles`, `clientes`, `cliente_anexos`, estas duas por `NewClienteModal` no `/recebimentos`).
- **RPC:** 2 (`confirmar_pagamento`, `descartar_pagamento`). **Edge functions:** 1 chamada pela tela,
  `uazapi-send-message` (**sai**), e 1 por cron, `ia-ler-comprovantes` (fica, vira job). **Storage:** 1
  (`cliente-anexos`, da 031). **Tempo real:** nenhum.
- **Pagamento externo:** nenhum. O NM ONE não chama gateway, boleto nem API de PIX; o "PIX" é a chave do escritório
  escrita no texto da cobrança (`src/lib/cobrancaFinanceiro.ts:44-51`). A IA usa a OpenAI `gpt-4o-mini`
  (`supabase/functions/ia-ler-comprovantes/index.ts:27`).

## Problema

O financeiro só existe no NM ONE, sobre Supabase com dado mock. Lá:

- **Sem isolamento:** honorários, parcelas e comprovantes têm política `USING (true)` para qualquer autenticado,
  inclusive apagar (`supabase/migrations/20260901000005_financeiro.sql`, bloco `DO $$` das políticas); recebimentos
  também (`20260730_recebimentos_previdenciarios.sql`). `financeiro_config` é uma linha só (`id boolean ... CHECK
  (id)`, `20260914_financeiro_painel.sql`): não cabe dois escritórios.
- **Dinheiro em `numeric` e `float` no navegador:** a divisão em parcelas arredonda em ponto flutuante
  (`src/hooks/useFinanceiro.ts:175`), e "bate o valor" usa tolerância de 1 centavo (`ia-ler-comprovantes/index.ts`,
  busca da parcela; `src/components/financeiro/PagamentosAConfirmar.tsx:63`).
- **Escrita em vários passos do navegador:** criar honorário grava o honorário e depois as parcelas
  (`useFinanceiro.ts:153-200`); salvar meta apaga, atualiza e insere tarefa por tarefa (`useFinanceiroPainel.ts:110-168`).
  Falha no meio deixa honorário sem parcela ou meta pela metade.
- **Baixa manual não quita o honorário nem diz quem baixou** (`useFinanceiro.ts:205-220`); só a RPC faz isso.
- **Todas as contas do painel rodam no navegador** sobre a lista inteira de honorários (`src/lib/financeiroContas.ts`).
  O agente do NM 2.0 não consegue responder "quanto entrou este mês?".

## Divisão em partes

Cada parte é um PR de ~400 linhas, nesta ordem (backend antes da tela, decisão 015):

| Parte | O que entra | Depende de |
|---|---|---|
| **038-A** | Honorários e parcelas: banco, API (criar, listar, baixar, desfazer, cancelar) e a lista "E os contratos?" com `NovoHonorarioDialog` | sessão (002), `contatos`, `clientes` (031-A) |
| **038-B** | Painel: os 4 números, agenda de pagamentos, recebíveis da semana com PDF, gráfico de desempenho | 038-A |
| **038-C** | Meta do período e tarefas da equipe; dados do PIX e modelo da cobrança | 038-A |
| **038-D** | Comprovantes: job que lê as imagens, "a confirmar", confirmar e descartar; cobrança pelo WhatsApp oficial | 038-A, 038-C, mensagens e mídia (003, 033), envio (005, 009) |
| **038-E** | `/recebimentos`: benefícios administrativos e RPV/precatório | `clientes` (031-A), `processos` (026) |

## Comportamento esperado

Valores sempre em **centavos inteiros** (`bigint` no banco, `integer` no JSON, campo terminado em `Centavos`); a tela
formata em R$. "Hoje" e "dia do pagamento" são o dia em `America/Sao_Paulo` (A DEFINIR 3), calculados no Go.

### 038-A. Honorários e parcelas

1. **Criar honorário.** **Dado** um contato, **quando** a pessoa grava descrição, valor, forma (`avista`, `parcelado`,
   `exito`), quantidade de parcelas, primeiro vencimento e observação, **então** honorário e parcelas nascem numa
   transação só (`NovoHonorarioDialog.tsx`, `useFinanceiro.ts:153-200`).
2. **Divisão.** Valor dividido em parcelas iguais em centavos; a sobra vai inteira na última; a soma bate exatamente
   (`useFinanceiro.ts:175-189`). Ex.: 100000 em 3 → 33333, 33333, 33334.
3. **À vista** = 1 parcela; **êxito** = nenhuma parcela, "o valor só existe se ganhar" (`useFinanceiro.ts:171`).
4. **Vencimentos** mensais a partir do primeiro (`useFinanceiro.ts:177-180`). **(novo)** dia que não existe no mês cai
   no último dia (31/01 → 28/02), em vez de pular para março como faz o `setMonth` de lá.
5. **Listar** honorários do escritório, mais novos primeiro, com nome e telefone do cliente e parcelas em ordem;
   busca por cliente ou descrição (`FinanceiroPage.tsx:182-188`).
6. **Vencida é calculado, nunca gravado:** parcela `aberta` com vencimento antes de hoje (`useFinanceiro.ts:55-62`).
7. **Baixa manual** ("pagou sem mandar comprovante") e **desfazer** (`useFinanceiro.ts:205-220`). **(novo)** grava
   quem baixou, e o honorário vira `quitado` quando não sobra parcela aberta (a mesma regra da RPC); desfazer volta a
   `ativo`.
8. **Cancelar honorário ou parcela:** os estados existem lá (`cancelado`, `cancelada`) mas a tela não tem a ação.
   A DEFINIR 5.
9. **Contato do honorário** vem da lista do WhatsApp, "é pela conversa que o comprovante chega depois"
   (`NovoHonorarioDialog.tsx:16-22`); a lista vem do NM 2.0 (`contatos`), até 500 por nome (`useFinanceiro.ts:222-235`).

### 038-B. Painel

10. **Quatro números** (`ResumoFinanceiro.tsx:85-110`): recebido no mês (parcelas pagas com `pago_em` no período);
    próximos 7 dias (abertas com vencimento de hoje a hoje+6); atrasado (soma e nº de clientes); falta para a meta.
11. **Só entra na conta** parcela não cancelada de honorário não cancelado (`financeiroContas.ts:18-27`).
    **Recebido** é pela data do pagamento; **previsto** pela data do vencimento, pago ou não (`:29-39`).
12. **Variação** contra o período anterior em %; sem base (anterior ≤ 0), não mostra (`financeiroContas.ts:41-44`).
13. **Períodos:** mensal (mês civil) ou semanal (segunda a domingo) (`financeiroPeriodos.ts:20-36`).
14. **Agenda de pagamentos:** cada dia mostra o dinheiro em aberto (mais azul, mais dinheiro), borda vermelha se
    atrasada, verde se quitado; clicar mostra os clientes com a cobrança pronta (`AgendaDePagamentos.tsx:19-26`).
15. **Recebíveis da semana** em tabela e PDF (`RecebiveisDaSemana.tsx`, `src/lib/recebiveisPdf.ts`).
16. **Gráfico:** entrou × previsto × meta por período (`GraficoDesempenho.tsx:16-22`).
17. **As contas saem do Go**, numa rota só, para cartão, gráfico e meta nunca divergirem (a regra de
    `financeiroContas.ts:1-6`, agora no servidor).

### 038-C. Meta, tarefas e PIX

18. **Meta** por período (`mensal`/`semanal`) e início; uma por período e início (`useFinanceiroPainel.ts:132`);
    valor alvo > 0. **Só admin** cria, altera e apaga (políticas de `20260914_financeiro_painel.sql`).
19. **Salvar meta grava a lista de tarefas como ficou na tela,** numa transação: tarefa que já existia é atualizada,
    não recriada, "assim quem já marcou 'feito' não perde a marca" (`useFinanceiroPainel.ts:103-109`); a que saiu da
    lista é apagada.
20. **Marcar tarefa:** o responsável ou o admin; colaborador só muda `concluida`, o resto fica (gatilho
    `meta_tarefa_so_conclusao`); `concluida_em` guarda a primeira vez que concluiu e zera ao desmarcar. Outro
    colaborador → `403` "só o responsável ou o administrador marca esta tarefa" (`useFinanceiroPainel.ts:189`).
21. **Falta por dia útil:** "faltam R$ 4.200, cerca de R$ 470 por dia útil", dias úteis seg–sex de hoje ao fim do
    período, contando hoje (`MetaDoPeriodo.tsx:18-24`, `financeiroPeriodos.ts:68-74`). Feriado não conta: A DEFINIR 6.
22. **Dados do PIX e modelo da cobrança** (nome do escritório, tipo e chave PIX, favorecido, banco, texto): só admin
    grava; texto igual ao padrão não é gravado, "se o padrão melhorar, o escritório ganha junto"
    (`DadosDoPixDialog.tsx:59`). Um registro por escritório.

### 038-D. Comprovantes e cobrança

23. **Ler imagens (job).** De hora em hora (`20260901000000_agendar_leituras.sql:76-80`, `7 * * * *`, até 40 por
    vez, teto 120), as imagens **recebidas** ainda não olhadas, com arquivo, mais novas primeiro, vão ao modelo
    (`ia-ler-comprovantes/index.ts`). A instrução (regra, não texto literal): dizer se é comprovante (PIX, TED, DOC,
    boleto pago, transferência); só preencher campo legível, nunca chutar valor ou data; valor da transferência, não
    saldo nem taxa; confiança alta/média/baixa; ano da mensagem quando a imagem só tem dia e mês (`:29-47`).
24. **A IA nunca dá baixa.** O lido entra como "a confirmar", um por mensagem (idempotente pela mensagem)
    (`ia-ler-comprovantes/index.ts:20-24`).
25. **Sugestão de parcela**, recalculada na hora de mostrar (o comprovante costuma chegar antes do honorário ser
    cadastrado, `PagamentosAConfirmar.tsx:51-66`): parcela aberta do mesmo contato com valor **igual em centavos**;
    senão a mais antiga em aberto; sem parcela, "Confirmar registra como recebimento avulso". O motivo vem junto.
26. **Confirmar** (`20260901000006_confirmar_pagamento.sql`): só com sessão; já decidido → `409` "Este pagamento já
    foi decidido."; parcela escolhida ou a sugerida; baixa com `pago_em` do comprovante (ou agora) e quem decidiu;
    honorário sem parcela aberta vira `quitado`. Tudo numa transação. **(novo)** parcela que já não está aberta →
    `409`, em vez de confirmar sem baixar nada.
27. **Descartar:** "não era daquilo, ou não era comprovante"; só o que está `novo`.
28. **Cobrar pelo WhatsApp:** o texto já vem montado e **editável**; "nada sai sem alguém apertar Enviar"
    (`CobrarPeloWhatsApp.tsx:18-24`). Marcadores `{nome}` (primeiro nome), `{parcela}` ("2 de 5" ou "única"),
    `{valor}`, `{vencimento}`, `{situacao}` ("vence hoje", "vence amanhã (15/09)", "vence em 20/09", "venceu em 10/09
    e segue em aberto"), `{escritorio}`, `{pix_tipo}`, `{pix_chave}`, `{favorecido}`, `{banco}`; linha com marcador
    sem dado sai inteira; "Olá, !" vira "Olá!" (`cobrancaFinanceiro.ts:23-111`). Enviado, grava `cobrado_em`.
29. **Envio pela Meta oficial** (spec 005), não pela UAZAPI. Fora da janela de 24 h só sai template aprovado
    (spec 009): A DEFINIR 7.

### 038-E. Recebimentos (`/recebimentos`)

30. **Tipos:** `administrativo` (benefício do INSS: nº e tipo do benefício, deferimento, data prevista, valor mensal,
    atrasados) e `judicial` (RPV ou precatório: processo, tribunal, vara, expedição, migração para RPV, prazo esperado
    em dias, padrão 60, valor, banco) (`20260730_recebimentos_previdenciarios.sql`, `NewRecebimentoModal.tsx`).
31. **Cliente obrigatório** (`clientes` da 031); processo opcional (026); responsável da equipe opcional.
32. **Status** `aguardando` → `pago` ou `cancelado` (`useRecebimentos.ts:145-155`).
33. **Valor aguardando:** administrativo = atrasados; judicial = valor (`useRecebimentos.ts:63-66`).
34. **Prazo:** administrativo pela data prevista; judicial = prazo esperado − dias desde a migração para RPV; sem a
    data, "sem previsão" (`useRecebimentos.ts:81-92`). Calculado, nunca gravado.
35. **Resumo do período** é cálculo direto, não IA, apesar do cartão violeta; o texto da tela diz isso
    (`RecebimentosPage.tsx:155-165`). Próximos 30 dias = previsão de liberação.
36. **No NM ONE `/recebimentos` exige a área Jurídica e está fora do menu** "por decisão do escritório"
    (`src/App.tsx:141`, `AppSidebar.tsx:61-63`). Fica igual: rota viva, sem item no menu (spec 032).

### Cenários de falha (padrão proposto)

37. **Primeira execução:** escritório sem honorário, meta ou PIX → estados vazios do NM ONE; cobrança sem PIX
    cadastrado avisa e o texto sai sem as linhas do PIX (`cobrancaFinanceiro.ts:76-78`).
38. **Modelo de IA fora do ar ou timeout:** a imagem fica não olhada e entra na próxima rodada; 3 falhas seguidas →
    aviso na Central (spec 013). Teto de gasto (023) atingido → o job para e avisa.
39. **WhatsApp fora do ar ou janela fechada:** `502`/`422` com o motivo; `cobrado_em` não muda.
40. **Repetição:** toda escrita aceita `Idempotency-Key`; confirmar e descartar são condicionais (`WHERE situacao =
    'novo'`); o job grava com `ON CONFLICT (tenant_id, mensagem_id) DO NOTHING`.
41. **Dado inválido:** valor ≤ 0, parcelas < 1 ou > 120, vencimento ausente, meta ≤ 0 → `422` em pt-BR.
42. **Falha parcial:** criar honorário, salvar meta e confirmar pagamento são uma transação; nada fica pela metade.
43. **Tenant:** tenant A não lê nem baixa nada de B (teste em cada rota).

## Fora do escopo

- **UAZAPI** (`uazapi-send-message`): sai (decisão 015). A cobrança vai pelo envio oficial (005).
- **Gateway de pagamento, boleto, PIX dinâmico ou conciliação bancária:** o NM ONE não tem. Se o escritório quiser
  cobrar com QR code ou boleto, **A DEFINIR 8** (provedor), em spec própria.
- **Nota fiscal, despesas, contas a pagar, repasse ao cliente:** o NM ONE não tem.
- **Meu Painel do Empresarial**, que reusa `MetaDoPeriodo` aberto na semana (`MetaDoPeriodo.tsx:46-51`): módulo
  próprio; a peça entra aqui e ele importa pela `index.ts`.
- **Aba Financeiro da pasta do cliente** (031-E): fica vazia até 038-A; depois lista os honorários dos contatos do
  cliente pela API desta spec.

## Dados

Módulo dono: **financeiro** (novo). Nada a migrar: o NM ONE só tem dado mock (decisão 015). Todas com `tenant_id`,
`id uuidv7()`, índice começando por `tenant_id`, chave estrangeira composta `(tenant_id, id)` como na `0060`, e
dinheiro em `bigint` `*_centavos` com `CHECK`. RLS vira `WHERE tenant_id = $sessao` em toda query.

| Tabela NM 2.0 | Vem de (NM ONE) | Colunas e índices |
|---|---|---|
| `honorarios` | `honorarios` | contato_id → `contatos`, cliente_id → `clientes` (SET NULL), descricao, valor_total_centavos (`> 0`), forma (CHECK 3), situacao (`ativo`/`quitado`/`cancelado`), observacao, criado_por → `usuarios`, criado_em. Índices `(tenant_id, criado_em DESC)`, `(tenant_id, contato_id)`, `(tenant_id, cliente_id)` |
| `parcelas_honorario` | `honorario_parcelas` | honorario_id (CASCADE), numero, valor_centavos (`> 0`), vencimento `date`, situacao (`aberta`/`paga`/`cancelada`), pago_em, baixado_por, cobrado_em. UNIQUE `(tenant_id, honorario_id, numero)`; `(tenant_id, vencimento) WHERE situacao = 'aberta'`; `(tenant_id, pago_em) WHERE situacao = 'paga'` |
| `comprovantes` | `pagamentos_a_confirmar` | contato_id, mensagem_id → `mensagens` (UNIQUE `(tenant_id, mensagem_id)`), valor_centavos (nulo se ilegível), pago_em `date`, banco, pagador, midia_id → `midias`, parcela_id (SET NULL), motivo, confianca (CHECK 3), situacao (`novo`/`confirmado`/`descartado`), decidido_por, decidido_em, recebido_em. `(tenant_id, recebido_em DESC) WHERE situacao = 'novo'` |
| `mensagens.imagem_lida_em` | `lead_messages.imagem_analisada` | `timestamptz` nulo; índice parcial `(tenant_id, criada_em DESC) WHERE imagem_lida_em IS NULL AND tipo = 'imagem' AND direcao = 'entrada'` |
| `config_financeiro` | `financeiro_config` (linha única) | PK `tenant_id`; escritorio_nome, pix_tipo, pix_chave, pix_favorecido, pix_banco, modelo_cobranca (nulo = padrão), atualizado_por, atualizado_em |
| `metas_financeiras` | `financeiro_metas` | periodo (CHECK 2), inicio `date`, valor_alvo_centavos (`> 0`), observacao, criado_por, criado_em. UNIQUE `(tenant_id, periodo, inicio)` |
| `tarefas_meta` | `financeiro_meta_tarefas` | meta_id (CASCADE), responsavel_id → `usuarios` (SET NULL), descricao, valor_esperado_centavos (`>= 0` ou nulo), concluida, concluida_em, ordem. `(tenant_id, meta_id, ordem)` |
| `recebimentos` | `recebimentos_previdenciarios` | tipo, tipo_pagamento, cliente_id (RESTRICT), processo_id (SET NULL), numero_beneficio, tipo_beneficio, data_deferimento, data_prevista_pagamento, valor_mensal_centavos, valor_atrasados_centavos, numero_processo, tribunal, vara, data_expedicao, data_migracao_rpv, prazo_esperado_dias (padrão 60, `> 0`), valor_centavos, banco_responsavel, situacao_atual, status (CHECK 3), responsavel_id, observacoes, criado_por, criado_em, atualizado_em. `(tenant_id, status, data_prevista_pagamento)`, `(tenant_id, cliente_id)` |

- **Corridas:** confirmar e descartar por `UPDATE ... WHERE situacao = 'novo' RETURNING` (sem linha → `409`); baixa por
  `UPDATE ... WHERE situacao = 'aberta'`; meta por `ON CONFLICT (tenant_id, periodo, inicio) DO UPDATE`; o job pega
  imagens com `FOR UPDATE SKIP LOCKED` e marca `imagem_lida_em` na mesma transação do comprovante.
- **Painel:** uma query agregada por período (`SUM ... FILTER`), sem query dentro de `for`.
- `profiles` → `usuarios` (0030); `leads` → `contatos`; nomes vêm num join.

## Contrato

Rotas novas em `contrato/openapi.yaml`, todas `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente` salvo
nota. Toda escrita aceita `Idempotency-Key`. `x-agente` vira ferramenta do agente (decisão 007). Dinheiro em
`integer` (centavos).

| Caso de uso | Rota | Substitui | Parte |
|---|---|---|---|
| Listar honorários com parcelas | `GET /v1/honorarios?busca&cliente&contato` | `useHonorarios` | A |
| Criar honorário | `POST /v1/honorarios` | `useCriarHonorario` (2 escritas) | A |
| Cancelar honorário | `POST /v1/honorarios/{id}/cancelar` (`x-papel: admin`) | — (A DEFINIR 5) | A |
| Baixar / desfazer parcela | `POST /v1/parcelas/{id}/baixar`, `POST /v1/parcelas/{id}/reabrir` | `useBaixarParcela` | A |
| Painel do período | `GET /v1/financeiro/painel?periodo&inicio` (números, agenda por dia, série do gráfico, meta) | `financeiroContas.ts`, `ResumoFinanceiro`, `GraficoDesempenho` | B |
| Recebíveis da semana | `GET /v1/parcelas?vence_de&vence_ate&situacao` | `RecebiveisDaSemana` | B |
| Metas | `GET /v1/metas-financeiras?periodo`, `PUT /v1/metas-financeiras` (meta + tarefas, `x-papel: admin`), `DELETE /v1/metas-financeiras/{id}` (`admin`) | `useMetas`, `useSalvarMeta`, `useExcluirMeta` | C |
| Marcar tarefa | `PATCH /v1/tarefas-meta/{id}` (`concluida`) | `useMarcarTarefa` | C |
| PIX e modelo | `GET /v1/financeiro/config`, `PUT /v1/financeiro/config` (`x-papel: admin`) | `useConfigFinanceiro`, `useSalvarConfigFinanceiro` | C |
| Comprovantes a confirmar | `GET /v1/comprovantes?situacao=novo` (com sugestão viva e motivo), `GET /v1/comprovantes/{id}/imagem` | `usePagamentosAConfirmar` | D |
| Confirmar / descartar | `POST /v1/comprovantes/{id}/confirmar` (`parcelaId` opcional), `POST /v1/comprovantes/{id}/descartar` | RPC `confirmar_pagamento`, `descartar_pagamento` | D |
| Prévia e envio da cobrança | `GET /v1/parcelas/{id}/cobranca` (texto montado), `POST /v1/parcelas/{id}/cobrar` (`texto`) | `montarCobranca`, `useEnviarCobranca` | D |
| Recebimentos | `GET /v1/recebimentos?tipo&status`, `POST /v1/recebimentos`, `PATCH /v1/recebimentos/{id}` (status) | `useRecebimentos`, `useCreateRecebimento`, `useUpdateRecebimentoStatus` | E |

- **Ferramentas do agente:** A DEFINIR 9.
- **Job River** `ler-comprovantes`: de hora em hora por escritório, até 40 imagens, pelo provedor da decisão 010
  (não a OpenAI), custo gravado no registro da 023. Substitui o `pg_cron` + `ia-ler-comprovantes`.
- `x-limites`: lista até 50 por página; corpo 16 KB; cobrar 30/min por sessão; PDF gerado no navegador (como lá).
- `x-externos`: `POST /v1/parcelas/{id}/cobrar` → Meta (Graph API, spec 005). Nenhum gateway de pagamento.

## Front

Em `web/src/features/financeiro/` (`api/`, `componentes/`, `index.ts`) e `web/src/features/recebimentos/`; rotas
TanStack Router `/financeiro` e `/recebimentos`. `supabase.auth.getUser` (4 chamadas, para gravar quem fez) some:
quem grava vem da sessão no servidor. As contas de `financeiroContas.ts` saem do front (vêm do painel).

| NM ONE | Entra como | Quebra |
|---|---|---|
| `src/pages/FinanceiroPage.tsx` (280) | rota + `cabecalho-financeiro`, `lista-de-honorarios` | 2 < 250 |
| `components/financeiro/PagamentosAConfirmar.tsx` (326) | `comprovantes-a-confirmar`, `linha-do-comprovante`, `imagem-ampliada` | 3 |
| `components/financeiro/AgendaDePagamentos.tsx` (282) | `agenda-de-pagamentos`, `dia-da-agenda`, `clientes-do-dia` | 3 |
| `components/financeiro/DefinirMetaDialog.tsx` (265) | `definir-meta`, `lista-de-tarefas-da-meta` | 2 |
| `src/pages/RecebimentosPage.tsx` (306) | rota + `resumo-dos-recebimentos`, `tabela-de-recebimentos`, `grafico-de-recebimentos` | 4 |
| `NovoHonorarioDialog`, `MetaDoPeriodo`, `DadosDoPixDialog`, `GraficoDesempenho`, `ResumoFinanceiro`, `RecebiveisDaSemana`, `CobrarPeloWhatsApp`, `PecasDoPainel`, `NewRecebimentoModal` (< 250) | iguais, em `kebab-case` | — |
| `lib/financeiroPeriodos.ts`, `lib/cobrancaFinanceiro.ts` (formatação e marcadores para a prévia), `lib/recebiveisPdf.ts` | `lib/` da feature; `jspdf` já é dependência? conferir na 005 | — |
| hooks `useFinanceiro`, `useFinanceiroPainel`, `useRecebimentos` | `api/` com o cliente gerado | — |
| `useClientes`, `NewClienteModal`, `ClienteCombobox` (031), `useUserRole`, `useAuth` | **não entram**: a rota junta a feature `controladoria` pela `index.ts`; papel e sessão vêm da 002 | — |
| `AiSummaryCard`, `PageHeader`, `FaixaDeNumeros`, `BotaoIcone` | casca comum, já trazida pela 030/032 ou entra em `componentes/` comum | — |

## Riscos

- **Dinheiro errado na baixa.** Valor lido de imagem confirmado sem olhar. Mitigação: a IA nunca baixa (24); a
  miniatura fica ao lado do valor (`PagamentosAConfirmar.tsx:31-38`); comparação em centavos exatos.
- **Comprovante de um escritório visto por outro** (imagem com CPF, banco). Mitigação: imagem só pela rota com tenant;
  nenhum link público; teste de tenant.
- **Cobrança que vira spam ou viola a Meta.** Mitigação: só com clique; fora de 24 h só template (A DEFINIR 7).
- **Custo da IA:** imagem por imagem a cada hora. Mitigação: teto da 023 e limite de 40 por rodada.
- **Reverter:** cada parte é um PR; migration só para frente; reverter o front e deixar as tabelas.

## Valor e medição

Tela existente, sem mudança visível (como a 030).

- **Loop de valor:** cliente paga e manda o comprovante → aparece "a confirmar" com a parcela sugerida → um clique dá
  a baixa → o atrasado e a meta mudam na hora.
- **Hipótese:** com a leitura do comprovante e a baixa num clique, o escritório baixa no dia em que recebe, sem
  conferir extrato à mão.
- **Métrica principal:** tela igual ao NM ONE nos 4 estados, nas capturas do PR.
- **Métricas de proteção:** zero baixa sem pessoa; zero chamada a Supabase ou UAZAPI; teste de tenant passando.
- **Eventos:** `honorario_criado` (forma, nº de parcelas), `parcela_baixada` (origem: manual ou comprovante),
  `comprovante_confirmado` (sugestão aceita sim/não, confiança), `cobranca_enviada`; sem nome, valor ou telefone.
- **Linha de base:** primeira medição. **Comparar em:** 30 dias de uso (um fechamento de mês).

## Como medir

Tempo entre o comprovante chegar e a baixa; % de sugestões aceitas sem trocar a parcela; atrasado no fim do mês.

## Critérios de aceitação

- Cada cenário de A a E vira teste (Go para regra, dinheiro e tenant, com teste de tabela da divisão em parcelas e da
  sugestão; Vitest + MSW na tela).
- `pnpm fronteira`, `scripts/trava-front.py` e as travas do CI passam; nenhum `number` com fração para dinheiro.
- Captura lado a lado com o NM ONE em cada estado, anexada a cada PR.

## A DEFINIR (resumo para o Thiago)

1. `/recebimentos` dentro da 038 → **proposta:** sim, parte E, fora do menu como no NM ONE.
2. Dinheiro → **proposta:** centavos inteiros (`bigint`/`integer`), nunca float.
3. Fuso do "hoje" → **proposta:** `America/Sao_Paulo` fixo até haver escritório em outro fuso.
4. Quem vê o Financeiro → **proposta:** todos da equipe leem; meta, PIX e cancelar só admin (como no NM ONE).
5. Cancelar honorário ou parcela (estado existe, ação não) → **proposta:** botão só para admin, sem apagar.
6. Feriado no "por dia útil" → **proposta:** não conta feriado (igual ao NM ONE).
7. Cobrança fora da janela de 24 h → **proposta:** template "lembrete de pagamento" aprovado na Meta (spec 009).
8. Gateway de pagamento (boleto, PIX dinâmico) → **proposta:** fora; o NM ONE não tem; spec própria se quiser.
9. Ferramentas do agente → **proposta:** consultar parcelas do próprio cliente e registrar comprovante sim; baixar e
   cobrar não.
10. Provedor da leitura de comprovante → **proposta:** o da decisão 010 (Claude, modelo leve), não a OpenAI.
