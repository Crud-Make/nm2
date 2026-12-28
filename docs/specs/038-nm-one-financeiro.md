# 038 — Migração do NM ONE: Financeiro (`/financeiro`) e Recebimentos (`/recebimentos`)

- **Status:** aprovada pelo Thiago em 31/10/2026 ("aprovado as 6 specs"; propostas dos A DEFINIR mantidas)
- **Base:** decisão 015 (NM ONE vira o front; financeiro e recebimentos saem do "Fora"), decisão 005 (front),
  decisão 003 (dados), decisão 010 (provedor de IA), specs 002 (sessão), 005 e 009 (envio e templates do WhatsApp),
  decisão 008 (mídia), 023 (teto de gasto da IA), 008 (opt-out), 028 (follow-up), 031 (`clientes`; a pasta tem aba
  Financeiro), 032 (menu: Empresarial, bloco Gestão).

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
- **Recebimentos entra nesta spec?** Decidido: sim, como a parte 038-E (mesmo dono: dinheiro que o escritório espera
  receber), com a rota fora do menu como no NM ONE (Thiago, 31/10, seguiu as propostas).
- **Decisões de 31/10:** o Thiago mandou seguir as propostas de todos os A DEFINIR (resumo no fim).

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
| **038-D** | Comprovantes: job que lê as imagens, "a confirmar", confirmar e descartar; cobrança pelo WhatsApp oficial | 038-A, 038-C, mensagens (003), mídia (decisão 008, spec 005, migration `0033_envio_e_midias.sql`), envio e templates (005, 009), opt-out (008), follow-up (028) |
| **038-E** | `/recebimentos`: benefícios administrativos e RPV/precatório | `clientes` (031-A), `processos` (026) |

## Comportamento esperado

Valores sempre em **centavos inteiros** (`bigint` no banco; no OpenAPI `type: integer, format: int64`; campo
terminado em `Centavos`); a tela formata em R$. "Hoje" e "dia do pagamento" são o dia em `America/Sao_Paulo`, calculados
no Go (Decidido, A DEFINIR 3).

### 038-A. Honorários e parcelas

1. **Criar honorário.** **Dado** um contato, **quando** a pessoa grava descrição, valor, forma (`avista`, `parcelado`,
   `exito`), quantidade de parcelas, primeiro vencimento e observação, **então** honorário e parcelas nascem numa
   transação só (`NovoHonorarioDialog.tsx`, `useFinanceiro.ts:153-200`).
2. **Divisão.** **Dado** 100000 centavos em 3 parcelas, **quando** o honorário é criado, **então** as parcelas são
   33333, 33333, 33334: iguais em centavos, a sobra inteira na última, soma exata (`useFinanceiro.ts:175-189`). Teste
   de tabela `TestDivideParcelas`.
3. **Dado** forma `avista`, **quando** cria, **então** nasce 1 parcela; **dado** `exito`, **então** nenhuma parcela, "o
   valor só existe se ganhar" (`useFinanceiro.ts:171`).
4. **Vencimentos.** **Dado** primeiro vencimento 31/01/2027 e 3 parcelas, **quando** cria, **então** os vencimentos são
   31/01, 28/02 e 31/03 (mensais, `useFinanceiro.ts:177-180`). **(novo)** dia que não existe no mês cai no último dia,
   em vez de pular para março como o `setMonth` de lá. Teste `TestVencimentoNoFimDoMes` (inclui 29/02 em ano bissexto).
5. **Listar.** **Dado** honorários do escritório, **quando** a pessoa abre `/financeiro` ou busca, **então** vê os mais
   novos primeiro, com nome e telefone do cliente e parcelas em ordem, filtrados por cliente ou descrição
   (`FinanceiroPage.tsx:182-188`).
6. **Vencida.** **Dado** parcela `aberta` com vencimento antes de hoje, **quando** é lida, **então** vem `vencida: true`;
   é calculado, nunca gravado (`useFinanceiro.ts:55-62`).
7. **Baixa manual e desfazer.** **Dado** parcela aberta, **quando** uma pessoa dá baixa ("pagou sem mandar comprovante")
   ou desfaz (`useFinanceiro.ts:205-220`), **então** **(novo)** grava quem baixou, e o honorário vira `quitado` quando não
   sobra parcela aberta (a mesma regra da RPC); desfazer volta a `ativo`.
8. **Cancelar.** **Dado** honorário ou parcela não paga, **quando** um admin cancela (`POST /v1/honorarios/{id}/cancelar`
   ou `POST /v1/parcelas/{id}/cancelar`), **então** a situação vira `cancelado`/`cancelada`, nada é apagado e sai das
   contas do painel; parcela paga → `409`; não admin → `403`. Decidido: botão só para admin, sem apagar (Thiago, 31/10,
   seguiu as propostas). Os estados existiam no NM ONE sem a ação.
9. **Contato do honorário.** **Dado** a pessoa abrindo `NovoHonorarioDialog`, **quando** escolhe o cliente, **então** a
   lista vem de `contatos` do NM 2.0, até 500 por nome (`useFinanceiro.ts:222-235`): "é pela conversa que o comprovante
   chega depois" (`NovoHonorarioDialog.tsx:16-22`).

### 038-B. Painel

10. **Quatro números.** **Dado** parcelas no período, **quando** o painel é pedido, **então** vem: recebido (pagas com
    `pago_em` no período); próximos 7 dias (abertas com vencimento de hoje a hoje+6); atrasado (soma e nº de
    clientes); falta para a meta (`ResumoFinanceiro.tsx:85-110`).
11. **Dado** parcela cancelada ou de honorário cancelado, **quando** o painel soma, **então** ela fica fora
    (`financeiroContas.ts:18-27`); **recebido** conta pela data do pagamento e **previsto** pela do vencimento, pago ou
    não (`:29-39`).
12. **Variação.** **Dado** recebido 150000 no período e 100000 no anterior, **quando** o painel é pedido, **então**
    `variacaoPercentual` = 50; **dado** anterior ≤ 0, **então** vem nulo e a tela não mostra
    (`financeiroContas.ts:41-44`). Arredondamento: inteiro mais próximo, meio para longe do zero (33,5 → 34;
    −33,5 → −34). Teste de tabela `TestVariacaoPercentual` (inclui 1/3 → 33 e 2/3 → 67).
13. **Períodos.** **Dado** `periodo=mensal`, **então** mês civil; **dado** `semanal`, **então** segunda a domingo
    (`financeiroPeriodos.ts:20-36`).
14. **Agenda.** **Dado** parcelas no mês, **quando** a agenda é mostrada, **então** cada dia traz o dinheiro em aberto
    (mais azul, mais dinheiro), borda vermelha se atrasada, verde se quitado; **quando** clica no dia, **então** lista
    os clientes com a cobrança pronta (`AgendaDePagamentos.tsx:19-26`).
15. **Dado** a semana corrente, **quando** a pessoa abre recebíveis, **então** vê a tabela e baixa o PDF
    (`RecebiveisDaSemana.tsx`, `src/lib/recebiveisPdf.ts`); a biblioteca do PDF é pendência (ver Front).
16. **Dado** os últimos períodos, **quando** o painel é pedido, **então** vem a série entrou × previsto × meta
    (`GraficoDesempenho.tsx:16-22`).
17. **Dado** qualquer número do painel, **quando** cartão, gráfico e meta são mostrados, **então** os três vêm da mesma
    rota do Go e nunca divergem (regra de `financeiroContas.ts:1-6`, agora no servidor).

### 038-C. Meta, tarefas e PIX

18. **Meta.** **Dado** um admin, **quando** grava meta com período (`mensal`/`semanal`), início e valor alvo > 0,
    **então** fica uma por período e início (`useFinanceiroPainel.ts:132`); **dado** não admin, **então** `403`
    (políticas de `20260914_financeiro_painel.sql`).
19. **Dado** meta com tarefas já marcadas, **quando** o admin salva a lista como ficou na tela, **então** numa transação
    a tarefa que já existia é atualizada, não recriada ("assim quem já marcou 'feito' não perde a marca",
    `useFinanceiroPainel.ts:103-109`), e a que saiu da lista é apagada.
20. **Marcar tarefa.** **Dado** tarefa com responsável, **quando** o responsável ou um admin marca, **então** só
    `concluida` muda (regra do gatilho `meta_tarefa_so_conclusao`); `concluida_em` guarda a primeira vez e zera ao
    desmarcar; **quando** outro colaborador marca, **então** `403` "só o responsável ou o administrador marca esta
    tarefa" (`useFinanceiroPainel.ts:189`). **Dado** tarefa com `responsavel_id` nulo (sem dono, ou a pessoa saiu),
    **então** só admin marca; colaborador → o mesmo `403`.
21. **Falta por dia útil.** **Dado** faltam 420000 centavos e 9 dias úteis (seg–sex de hoje ao fim do período,
    contando hoje), **quando** o painel é pedido, **então** `faltaPorDiaUtilCentavos` = 46667 ("cerca de R$ 470" na
    tela) (`MetaDoPeriodo.tsx:18-24`, `financeiroPeriodos.ts:68-74`). Divisão inteira arredondada para cima ao
    centavo (nunca promete menos do que falta); 0 dia útil → nulo. Teste de tabela `TestFaltaPorDiaUtil`. Decidido:
    feriado não conta como dia diferente, igual ao NM ONE (Thiago, 31/10, seguiu as propostas).
22. **PIX e modelo.** **Dado** um admin, **quando** grava nome do escritório, tipo e chave PIX, favorecido, banco e
    texto, **então** fica um registro por escritório; texto igual ao padrão grava nulo, "se o padrão melhorar, o
    escritório ganha junto" (`DadosDoPixDialog.tsx:59`); não admin → `403`. A chave PIX de recebimento é dado público
    do escritório (vai no texto da cobrança), não segredo: texto puro, sem `plataforma/cifra`.

### 038-D. Comprovantes e cobrança

23. **Ler imagens (job).** **Dado** imagens recebidas ainda não lidas, **quando** o job roda de hora em hora (`20260901000000_agendar_leituras.sql:76-80`, `7 * * * *`, até 40 por
    vez, teto 120), **então** as que têm arquivo, mais novas primeiro, vão ao modelo da decisão 010
    (`ia-ler-comprovantes/index.ts`). A instrução (regra, não texto literal): dizer se é comprovante (PIX, TED, DOC,
    boleto pago, transferência); só preencher campo legível, nunca chutar valor ou data; valor da transferência, não
    saldo nem taxa; confiança alta/média/baixa; ano da mensagem quando a imagem só tem dia e mês (`:29-47`).
24. **A IA nunca dá baixa.** **Dado** uma imagem lida, **quando** o job grava, **então** o lido entra como "a confirmar", um por mensagem (idempotente pela mensagem)
    (`ia-ler-comprovantes/index.ts:20-24`).
25. **Sugestão de parcela.** **Dado** um comprovante `novo`, **quando** a lista é pedida, **então** a sugestão é
    recalculada na hora (o comprovante costuma chegar antes do honorário ser
    cadastrado, `PagamentosAConfirmar.tsx:51-66`): parcela aberta do mesmo contato com valor **igual em centavos**;
    senão a mais antiga em aberto; sem parcela, "Confirmar registra como recebimento avulso". O motivo vem junto.
26. **Confirmar.** **Dado** comprovante `novo`, **quando** uma pessoa confirma (`20260901000006_confirmar_pagamento.sql`),
    **então**: só com sessão; já decidido → `409` "Este pagamento já
    foi decidido."; parcela escolhida ou a sugerida; baixa com `pago_em` do comprovante (ou agora) e quem decidiu;
    honorário sem parcela aberta vira `quitado`. Tudo numa transação. **(novo)** parcela que já não está aberta →
    `409`, em vez de confirmar sem baixar nada.
    **Valor diferente não dá baixa sem escolha** (28/12/2026): comprovante com valor diferente do da parcela, ou
    ilegível → `409` com `duvidas: [valor_diferente]` e os dois valores; nada muda. A pessoa repete com
    `ciente: [valor_diferente]`, escolhe outra `parcelaId` ou manda `avulso: true` (que vale mesmo com parcela em
    aberto; junto com `parcelaId` é `400`). Testes `TestComprovante_ValorDiferenteExigeEscolha` e
    `TestComprovante_AvulsoComParcelaAberta`.
    **O dia da baixa é o do comprovante em São Paulo** (decisão 3), na parcela e no recebimento avulso, inclusive na
    virada do mês. Teste `TestComprovante_BaixaNoDiaDeSaoPaulo`.
26a. **Um comprovante vale uma vez** (28/12/2026). **Dado** um comprovante já confirmado, **quando** chega outro que pode
    ser do mesmo pagamento, **então** ele nunca baixa sozinho, e confirmar (sugerida, escolhida ou avulso) dá `409`
    com `duvidas: [pagamento_repetido]` e qual parcela o outro baixou; a lista já traz isso em `repetido`. Pode ser o
    mesmo pagamento: a **mesma imagem** (`midias.sha256`), de qualquer cliente; ou o **mesmo cliente ou pagador**, com
    valor e data iguais. Campo ilegível não desfaz a dúvida, mas comprovante que chegou antes do dia do pagamento é de
    outro. Dois pagamentos de verdade do mesmo valor e dia: a pessoa confirma com `ciente: [pagamento_repetido]`.
    Confirmações do escritório entram uma por vez, então duas ao mesmo tempo baixam uma parcela só. Testes
    `TestComprovante_PagamentoRepetidoAvisa`, `TestComprovante_CriterioDoRepetido`,
    `TestComprovante_DuasConfirmacoesJuntas` e `TestLerComprovantes_RepetidoNaoBaixaSozinho`.
27. **Descartar.** **Dado** comprovante `novo`, **quando** uma pessoa descarta ("não era daquilo, ou não era
    comprovante"), **então** vira `descartado`; já decidido → `409`.
28. **Cobrar pelo WhatsApp.** **Dado** parcela aberta, **quando** a pessoa abre a cobrança, **então** o texto já vem montado e **editável**; "nada sai sem alguém apertar Enviar"
    (`CobrarPeloWhatsApp.tsx:18-24`). Marcadores `{nome}` (primeiro nome), `{parcela}` ("2 de 5" ou "única"),
    `{valor}`, `{vencimento}`, `{situacao}` ("vence hoje", "vence amanhã (15/09)", "vence em 20/09", "venceu em 10/09
    e segue em aberto"), `{escritorio}`, `{pix_tipo}`, `{pix_chave}`, `{favorecido}`, `{banco}`; linha com marcador
    sem dado sai inteira; "Olá, !" vira "Olá!" (`cobrancaFinanceiro.ts:23-111`); **quando** aperta Enviar, **então**
    grava `cobrado_em`.
29. **Envio pela Meta oficial** (spec 005), não pela UAZAPI. **Dado** janela de 24 h aberta, **então** sai o texto
    livre; **dado** janela fechada, **então** sai o template "lembrete de pagamento" aprovado (spec 009). Decidido
    (Thiago, 31/10, seguiu as propostas). **Dependência:** o template não existe na conta; criá-lo na Meta exige o ok
    do Thiago (`documentacao-e-mcps.md`). **Dado** janela fechada e template ausente ou não aprovado, **quando** cobra,
    **então** `422` "O modelo de lembrete de pagamento ainda não foi aprovado pela Meta." e nada é enviado.
29a. **Opt-out.** **Dado** contato com `contatos.bloqueado_em` preenchido (spec 008, migration
    `0041_opt_out_em_contatos.sql`), **quando** alguém (pessoa, agente ou follow-up) cobra, **então** `422` "Este
    contato pediu para não receber mensagens." e nada é enviado; `cobrado_em` não muda. Teste
    `TestCobrarContatoBloqueado`.
29b. **Cobrança automática da vencida.** **Dado** parcela vencida e em aberto, **quando** o follow-up da spec 028 roda,
    **então** cobra sozinho pelo template "lembrete de pagamento", respeitando o opt-out (29a) e sem o template não
    envia (29). Decidido (Thiago, 31/10, seguiu as propostas). Baixa nunca é automática.

### 038-E. Recebimentos (`/recebimentos`)

30. **Tipos.** **Dado** um recebimento novo, **quando** é gravado, **então** o tipo é `administrativo` (benefício do INSS: nº e tipo do benefício, deferimento, data prevista, valor mensal,
    atrasados) e `judicial` (RPV ou precatório: processo, tribunal, vara, expedição, migração para RPV, prazo esperado
    em dias, padrão 60, valor, banco) (`20260730_recebimentos_previdenciarios.sql`, `NewRecebimentoModal.tsx`).
31. **Dado** recebimento sem cliente, **quando** grava, **então** `422`; processo (026) e responsável são opcionais.
32. **Dado** recebimento `aguardando`, **quando** a pessoa muda o status, **então** vai a `pago` ou `cancelado`; de
    `pago`/`cancelado` não volta (`useRecebimentos.ts:145-155`) → `409`.
33. **Dado** a lista, **quando** é lida, **então** `valorAguardandoCentavos` = atrasados (administrativo) ou valor
    (judicial) (`useRecebimentos.ts:63-66`).
34. **Prazo.** **Dado** administrativo, **então** pela data prevista; **dado** judicial, **então** prazo esperado − dias
    desde a migração para RPV; **dado** sem a data, **então** "sem previsão" (`useRecebimentos.ts:81-92`). Calculado,
    nunca gravado.
35. **Dado** a tela de recebimentos, **quando** mostra o resumo, **então** é cálculo direto, não IA, apesar do cartão
    violeta, e o texto diz isso (`RecebimentosPage.tsx:155-165`); próximos 30 dias = previsão de liberação.
36. **Dado** o menu, **quando** é montado, **então** `/recebimentos` não tem item, mas a rota responde, como no NM ONE
    ("por decisão do escritório", `src/App.tsx:141`, `AppSidebar.tsx:61-63`; spec 032). Lê e grava qualquer da equipe
    (`x-papel: atendente`), como no NM ONE, que só exige a área Jurídica.

### Cenários de falha (padrão proposto)

37. **Primeira execução:** escritório sem honorário, meta ou PIX → estados vazios do NM ONE; cobrança sem PIX
    cadastrado avisa e o texto sai sem as linhas do PIX (`cobrancaFinanceiro.ts:76-78`).
38. **Modelo de IA fora do ar ou timeout.** **Dado** o provedor falhando, **quando** o job roda, **então** a imagem
    fica não lida e entra na próxima rodada; **dado** 3 rodadas seguidas com falha, **então** um aviso na Central
    (spec 013), um só até voltar a funcionar. Teste `TestLerComprovantesTresFalhasAvisa` (2 falhas não avisam; 3
    avisam; a 4ª não duplica; um sucesso zera a conta). **Dado** o teto de gasto (023) atingido, **então** o job para e
    avisa.
39. **WhatsApp fora do ar ou janela fechada:** `502`/`422` com o motivo; `cobrado_em` não muda.
40. **Repetição:** toda escrita aceita `Idempotency-Key`; confirmar e descartar são condicionais (`WHERE situacao =
    'novo'`); o job grava com `ON CONFLICT (tenant_id, mensagem_id) DO NOTHING`.
41. **Dado inválido:** valor ≤ 0, parcelas < 1 ou > 120, vencimento ausente, meta ≤ 0 → `422` em pt-BR.
42. **Falha parcial:** criar honorário, salvar meta e confirmar pagamento são uma transação; nada fica pela metade.
43. **Tenant:** tenant A não lê nem baixa nada de B (teste em cada rota).

## Fora do escopo

- **UAZAPI** (`uazapi-send-message`): sai (decisão 015). A cobrança vai pelo envio oficial (005).
- **Gateway de pagamento, boleto, PIX dinâmico ou conciliação bancária:** o NM ONE não tem. Decidido: fora; spec
  própria se o escritório quiser (Thiago, 31/10, seguiu as propostas).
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
| `honorarios` | `honorarios` | contato_id → `contatos` (a pasta sai por join em `clientes_contatos`, `UNIQUE (tenant_id, contato_id)`, migration 0069; não se grava `cliente_id`), descricao, valor_total_centavos (`> 0`), forma (CHECK 3), situacao (`ativo`/`quitado`/`cancelado`), observacao, criado_por → `usuarios`, criado_em. Índices `(tenant_id, criado_em DESC)`, `(tenant_id, contato_id)` |
| `parcelas_honorario` | `honorario_parcelas` | honorario_id (CASCADE), numero, valor_centavos (`> 0`), vencimento `date`, situacao (`aberta`/`paga`/`cancelada`), pago_em, baixado_por, cobrado_em. UNIQUE `(tenant_id, honorario_id, numero)`; `(tenant_id, vencimento) WHERE situacao = 'aberta'`; `(tenant_id, pago_em) WHERE situacao = 'paga'` |
| `comprovantes` | `pagamentos_a_confirmar` | contato_id, mensagem_id → `mensagens` (UNIQUE `(tenant_id, mensagem_id)`), valor_centavos (nulo se ilegível), pago_em `date`, banco, pagador, midia_id → `midias`, parcela_id (SET NULL), motivo, confianca (CHECK 3), situacao (`novo`/`confirmado`/`descartado`), decidido_por, decidido_em, recebido_em. `(tenant_id, recebido_em DESC) WHERE situacao = 'novo'` |
| `leituras_comprovante` | `lead_messages.imagem_analisada` | mensagem_id → `mensagens`, PK `(tenant_id, mensagem_id)`, lida_em, resultado (`comprovante`/`nao_comprovante`/`falha`). Tabela do financeiro: `mensagens` é do módulo conversa e não ganha coluna; o job acha as não lidas por `LEFT JOIN leituras_comprovante ... WHERE l.mensagem_id IS NULL`, pelo índice que já existe em `mensagens` |
| `config_financeiro` | `financeiro_config` (linha única) | PK `tenant_id`; escritorio_nome, pix_tipo, pix_chave, pix_favorecido, pix_banco, modelo_cobranca (nulo = padrão), atualizado_por, atualizado_em |
| `metas_financeiras` | `financeiro_metas` | periodo (CHECK 2), inicio `date`, valor_alvo_centavos (`> 0`), observacao, criado_por, criado_em. UNIQUE `(tenant_id, periodo, inicio)` |
| `tarefas_meta` | `financeiro_meta_tarefas` | meta_id (CASCADE), responsavel_id → `usuarios` (SET NULL), descricao, valor_esperado_centavos (`>= 0` ou nulo), concluida, concluida_em, ordem. `(tenant_id, meta_id, ordem)` |
| `recebimentos` | `recebimentos_previdenciarios` | tipo, tipo_pagamento, cliente_id (RESTRICT), processo_id (SET NULL), numero_beneficio, tipo_beneficio, data_deferimento, data_prevista_pagamento, valor_mensal_centavos, valor_atrasados_centavos, numero_processo, tribunal, vara, data_expedicao, data_migracao_rpv, prazo_esperado_dias (padrão 60, `> 0`), valor_centavos, banco_responsavel, situacao_atual, status (CHECK 3), responsavel_id, observacoes, criado_por, criado_em, atualizado_em. `(tenant_id, status, data_prevista_pagamento)`, `(tenant_id, cliente_id)` |

- **Corridas:** confirmar e descartar por `UPDATE ... WHERE situacao = 'novo' RETURNING` (sem linha → `409`); baixa por
  `UPDATE ... WHERE situacao = 'aberta'`; meta por `ON CONFLICT (tenant_id, periodo, inicio) DO UPDATE`; o job grava
  `leituras_comprovante` com `ON CONFLICT DO NOTHING` na mesma transação do comprovante (um job por escritório no
  River, sem dois lendo a mesma mensagem).
- **Mensagens:** o financeiro só lê `mensagens` e `midias` pelo que o módulo conversa expõe; nada escreve nelas.
- **Painel:** uma query agregada por período (`SUM ... FILTER`), sem query dentro de `for`.
- `profiles` → `usuarios` (0030); `leads` → `contatos`; nomes vêm num join.

## Contrato

Rotas novas em `contrato/openapi.yaml`, todas `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente` salvo
nota (confirmado: `/v1/recebimentos` também `atendente`, cenário 36). Toda escrita aceita `Idempotency-Key`. Dinheiro
em `type: integer, format: int64` (centavos). **Toda rota declara `x-agente`** (decisão 007); `nao` vem sempre com
`x-agente-motivo`. Dinheiro só se move por pessoa: baixar, desfazer, cancelar, confirmar e descartar são `nao`.

| Caso de uso | Rota | `x-agente` (motivo quando `nao`) | Substitui | Parte |
|---|---|---|---|---|
| Listar honorários com parcelas | `GET /v1/honorarios?busca&cliente&contato` | `sim`: o agente responde ao cliente o que está em aberto (só do contato da conversa) | `useHonorarios` | A |
| Criar honorário | `POST /v1/honorarios` | `nao`: contrato de honorário é combinado por pessoa | `useCriarHonorario` (2 escritas) | A |
| Cancelar honorário / parcela | `POST /v1/honorarios/{id}/cancelar`, `POST /v1/parcelas/{id}/cancelar` (`x-papel: admin`) | `nao`: dinheiro só se move por pessoa | — (cenário 8) | A |
| Baixar / desfazer parcela | `POST /v1/parcelas/{id}/baixar`, `POST /v1/parcelas/{id}/reabrir` | `nao`: dinheiro só se move por pessoa | `useBaixarParcela` | A |
| Painel do período | `GET /v1/financeiro/painel?periodo&inicio` (números, agenda por dia, série do gráfico, meta) | `sim`: responde "quanto entrou este mês?" à equipe | `financeiroContas.ts`, `ResumoFinanceiro`, `GraficoDesempenho` | B |
| Recebíveis da semana | `GET /v1/parcelas?vence_de&vence_ate&situacao` | `sim`: consulta das parcelas (o follow-up da 028 acha as vencidas por aqui) | `RecebiveisDaSemana` | B |
| Metas | `GET /v1/metas-financeiras?periodo` | `sim`: leitura | `useMetas` | C |
| Salvar / apagar meta | `PUT /v1/metas-financeiras` (meta + tarefas), `DELETE /v1/metas-financeiras/{id}` (`x-papel: admin`) | `nao`: meta é decisão do dono | `useSalvarMeta`, `useExcluirMeta` | C |
| Marcar tarefa | `PATCH /v1/tarefas-meta/{id}` (`concluida`) | `nao`: a tarefa é de uma pessoa da equipe | `useMarcarTarefa` | C |
| PIX e modelo | `GET /v1/financeiro/config` | `nao`: o agente recebe o texto pronto da cobrança, não lê a configuração | `useConfigFinanceiro` | C |
| Gravar PIX e modelo | `PUT /v1/financeiro/config` (`x-papel: admin`) | `nao`: configuração do escritório | `useSalvarConfigFinanceiro` | C |
| Comprovantes a confirmar | `GET /v1/comprovantes?situacao=novo` (com sugestão viva e motivo) | `sim`: leitura | `usePagamentosAConfirmar` | D |
| Imagem do comprovante | `GET /v1/comprovantes/{id}/imagem` | `nao`: imagem com dado bancário só para pessoa na tela | — | D |
| Registrar comprovante | o job `ler-comprovantes` (não é rota) | ferramenta interna do agente (decisão 007) | `ia-ler-comprovantes` | D |
| Confirmar / descartar | `POST /v1/comprovantes/{id}/confirmar` (`parcelaId`, `avulso` e `ciente` opcionais), `POST /v1/comprovantes/{id}/descartar` | `nao`: dinheiro só se move por pessoa | RPC `confirmar_pagamento`, `descartar_pagamento` | D |
| Prévia da cobrança | `GET /v1/parcelas/{id}/cobranca` (texto montado) | `sim`: leitura | `montarCobranca` | D |
| Cobrar | `POST /v1/parcelas/{id}/cobrar` (`texto`) | `nao`: cobrança manual é da pessoa; a automática é o follow-up da 028 (cenário 29b) | `useEnviarCobranca` | D |
| Recebimentos | `GET /v1/recebimentos?tipo&status` | `nao`: dado interno do escritório; entra com o agente interno (PR #277) | `useRecebimentos` | E |
| Gravar recebimento | `POST /v1/recebimentos`, `PATCH /v1/recebimentos/{id}` (status) | `nao`: lançamento e baixa de valor são de pessoa | `useCreateRecebimento`, `useUpdateRecebimentoStatus` | E |

- **Ferramentas do agente:** Decidido: consultar parcelas do próprio cliente e registrar comprovante sim; baixar e
  cobrar à mão não (Thiago, 31/10, seguiu as propostas). A cobrança da vencida é o follow-up da 028, por template.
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
| `lib/financeiroPeriodos.ts`, `lib/cobrancaFinanceiro.ts` (formatação e marcadores para a prévia), `lib/recebiveisPdf.ts` | `lib/` da feature; PDF e gráfico ver pendência abaixo | — |
| hooks `useFinanceiro`, `useFinanceiroPainel`, `useRecebimentos` | `api/` com o cliente gerado | — |
| `useClientes`, `NewClienteModal`, `ClienteCombobox` (031), `useUserRole`, `useAuth` | **não entram**: a rota junta a feature `controladoria` pela `index.ts`; papel e sessão vêm da 002 | — |
| `AiSummaryCard`, `PageHeader`, `FaixaDeNumeros`, `BotaoIcone` | casca comum, já trazida pela 030/032 ou entra em `componentes/` comum | — |

**Pendência antes do código (038-B):** o PDF (`jspdf` no NM ONE) e o gráfico são **dependência nova** no `web/`;
pela regra 7 do `AGENTS.md`, exigem decisão escrita em `docs/decisoes/` (o que resolve, por que o que já existe não
serve) antes de a 038-B começar. Sem a decisão, a 038-B não abre.

## Riscos

- **Dinheiro errado na baixa.** Valor lido de imagem confirmado sem olhar. Mitigação: a IA nunca baixa (24); a
  miniatura fica ao lado do valor (`PagamentosAConfirmar.tsx:31-38`); comparação em centavos exatos.
- **Comprovante de um escritório visto por outro** (imagem com CPF, banco). Mitigação: imagem só pela rota com tenant;
  nenhum link público; teste de tenant.
- **Imagem com CPF e dados bancários vai à Anthropic** (provedor da decisão 010) para ser lida. Afeta o cliente do
  escritório. Mitigação: só imagens recebidas, só o necessário, sem guardar a resposta bruta; log sem dado pessoal
  (`seguranca.md`); o teto da 023 limita o volume. Precisa constar no aviso de privacidade do escritório.
- **Cobrança que vira spam ou viola a Meta.** Mitigação: manual só com clique; a automática só pelo follow-up da 028,
  por template aprovado; opt-out (008) bloqueia sempre.
- **Custo da IA:** imagem por imagem a cada hora. Mitigação: teto da 023 e limite de 40 por rodada.
- **Reverter:** cada parte é um PR; migration só para frente; reverter o front e deixar as tabelas.

## Agente integrado

- **Status:** aprovada pelo Thiago em 04/11/2026.
- **Tipo (038-E, recebimentos):** sem agente até existir o agente interno.
- **Por quê:** a lista de recebimentos traz valores, benefícios e RPV/precatórios de todos os clientes do escritório.
  O único agente que existe é o Turno do atendimento, que só age sobre o contato da conversa (decisão do Thiago de
  03/11, PR #277). Dar a ele `consultar_recebimentos` exporia dado de outros clientes a quem está no WhatsApp.
- **Ferramentas:** nenhuma nesta parte. `GET /v1/recebimentos` fica com `x-agente: nao` e o motivo no contrato;
  `POST` e `PATCH` seguem `nao` (lançamento e baixa de valor são de pessoa).
- **O que o agente não pode fazer:** ler, lançar ou baixar recebimento.
- **Quando entra:** na spec do agente interno do escritório, que ganha `consultar_recebimentos` (leitura, autonomia
  executar) com o teste de isolamento de tenant.
- **Teste que prova:** a cadeia de ferramentas do Turno não tem `consultar_recebimentos` (`ferramentas.go`), e o
  inventário confere `x-agente: nao` com motivo na rota.

## Valor e medição

Tela existente, sem mudança visível (como a 030).

- **Trabalho manual que some:** ler cada comprovante que chega no WhatsApp e procurar a parcela (a IA lê e sugere);
  lembrar de cobrar a parcela vencida (o follow-up da 028 cobra por template); fazer as contas do painel.
- **Trabalho manual que fica, com motivo:** confirmar a baixa (dinheiro só se move por pessoa, risco de valor lido
  errado); cadastrar honorário (combinado com o cliente fora do sistema); definir meta (decisão do dono); cobrança
  com texto editado à mão (opcional; a automática cobre o caso comum).
- **Loop de valor:** cliente paga e manda o comprovante → aparece "a confirmar" com a parcela sugerida → um clique dá
  a baixa → o atrasado e a meta mudam na hora.
- **Hipótese:** com a leitura do comprovante e a baixa num clique, o escritório baixa no dia em que recebe, sem
  conferir extrato à mão.
- **Métrica principal:** mediana do tempo entre o comprovante chegar (`recebido_em`) e a baixa (`decidido_em`), por
  escritório; e tela igual ao NM ONE nos 4 estados, nas capturas do PR.
- **Métricas de proteção:** zero baixa sem pessoa; zero cobrança a contato com opt-out; zero chamada a Supabase ou UAZAPI; teste de tenant passando.
- **Eventos:** `honorario_criado` (forma, nº de parcelas), `parcela_baixada` (origem: manual ou comprovante),
  `comprovante_confirmado` (sugestão aceita sim/não, confiança), `cobranca_enviada`; sem nome, valor ou telefone.
- **Linha de base:** primeira medição. **Comparar em:** 30 dias de uso (um fechamento de mês).

## Como medir

Mediana de `decidido_em − recebido_em` dos comprovantes confirmados; % de sugestões aceitas sem trocar a parcela; atrasado no fim do mês.

## Critérios de aceitação

- Cada cenário de A a E vira teste (Go para regra, dinheiro e tenant; Vitest + MSW na tela). Nomeados:
  `TestDivideParcelas` (2), `TestVencimentoNoFimDoMes` (4), `TestVariacaoPercentual` (12), `TestFaltaPorDiaUtil` (21),
  `TestCobrarContatoBloqueado` (29a), `TestCobrarSemTemplate422` (29), `TestLerComprovantesTresFalhasAvisa` (38),
  e o de tenant de cada rota (43).
- Toda rota da 038 com `x-agente` e, quando `nao`, `x-agente-motivo` (o teste de inventário cobra).
- `pnpm fronteira`, `scripts/trava-front.py` e as travas do CI passam; nenhum `number` com fração para dinheiro.
- Captura lado a lado com o NM ONE em cada estado, anexada a cada PR.

## Decisões (antes A DEFINIR)

Decidido: o Thiago mandou seguir as propostas de todos (Thiago, 31/10, seguiu as propostas).

1. `/recebimentos` dentro da 038 → Decidido: sim, parte E, fora do menu como no NM ONE (Thiago, 31/10, seguiu as propostas).
2. Dinheiro → Decidido: centavos inteiros (`bigint`; OpenAPI `integer` `int64`), nunca float (Thiago, 31/10, seguiu as propostas).
3. Fuso do "hoje" → Decidido: `America/Sao_Paulo` fixo até haver escritório em outro fuso (Thiago, 31/10, seguiu as propostas).
4. Quem vê o Financeiro → Decidido: todos da equipe leem; meta, PIX e cancelar só admin (Thiago, 31/10, seguiu as propostas).
5. Cancelar honorário ou parcela → Decidido: botão só para admin, sem apagar, rotas `.../cancelar` (Thiago, 31/10, seguiu as propostas).
6. Feriado no "por dia útil" → Decidido: não conta feriado, igual ao NM ONE (Thiago, 31/10, seguiu as propostas).
7. Cobrança fora da janela de 24 h → Decidido: template "lembrete de pagamento" aprovado na Meta (spec 009); a vencida
   é cobrada sozinha pelo follow-up da 028 por esse template (Thiago, 31/10, seguiu as propostas). Criar o template
   na Meta ainda depende do ok do Thiago; sem ele, `422` e nada sai.
8. Gateway de pagamento → Decidido: fora; spec própria se quiser (Thiago, 31/10, seguiu as propostas).
9. Ferramentas do agente → Decidido: consultar parcelas do próprio cliente e registrar comprovante sim; baixar e cobrar
   à mão não (Thiago, 31/10, seguiu as propostas).

O antigo item 10 (provedor da leitura) saiu: já está decidido pela decisão 010.

## Pendências antes do código

- Decisão escrita para a dependência de PDF e de gráfico no `web/` (038-B; regra 7 do `AGENTS.md`).
- Template "lembrete de pagamento" criado e aprovado na Meta, com o ok do Thiago (038-D).
