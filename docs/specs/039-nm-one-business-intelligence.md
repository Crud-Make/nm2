# 039 — NM ONE: Business Intelligence (`/business-intelligence`)

- **Status:** aprovada pelo Thiago em 31/10/2026 ("aprovado as 6 specs"; propostas dos A DEFINIR mantidas)

Raspagem: `docs/produto/raspagem/business-intelligence.md` (NM ONE `5fc32e5`, 29/10/2026). Todo `arquivo:linha` sem pasta
é do clone do NM ONE. Regra, não código: nada do NM ONE é copiado, nem prompt.

## Definição do dono

Só o que já está registrado na spec 030, na 032 e na decisão 015.

- **Quem usa:** o escritório (Pedro e a equipe, que usam o NM ONE hoje) (spec 030).
- **Por quê:** "o objetivo é migrar esse sistema todo" (decisão 015); "o sistema tem que ficar igualzinho, lembre de só
  mexer nos fundos" (Thiago, 29/10, spec 032).
- **A ideia:** a tela do NM ONE, igual, falando com o NM 2.0 em vez do Supabase (spec 030). No menu, ambiente
  Empresarial, bloco "Gestão" (spec 032).
- **O que a pessoa vê:** a mesma tela de hoje. Nada de layout, texto ou fluxo muda (spec 030).

## Tamanho

- **Front:** 37 arquivos, 9.180 linhas, 13 acima de 250. **Do módulo são 5** (`BusinessIntelligencePage.tsx` 416,
  `PainelPosVenda.tsx` 510, `RegistrarContatoPosVenda.tsx` 133, `useRelatorioSemanal.ts` 124, `usePosVenda.ts` 206). As
  outras 32 vêm todas por um import só: a ficha do contato (`LeadDetailModal.tsx` 1.011, `BusinessIntelligencePage.tsx:16`),
  que puxa ligação, agente de vendas, dossiê, tarefas e transcrição. A ficha é de outro módulo (Fora do escopo).
- **Tabelas:** 23; o BI lê ou escreve 3 diretamente (`pos_venda_contatos`, `clientes`, e as que as RPC leem). As outras 20
  são da ficha.
- **RPC:** 5; do BI, 3 (`relatorio_semanal`, `semanas_com_movimento`, `pos_venda_painel`). `find_lead_by_phone` e
  `get_ai_agent_status_for_lead` são da ficha.
- **Edge functions:** 9; do BI, 1 (`bi-leitura-semanal`). Mais uma que a raspagem não alcança porque roda por cron:
  `ia-ler-conversas`, que produz os "fatos" que o BI conta (`20260901000000_agendar_leituras.sql:67-70`).

## O que o NM 2.0 já cobre

- **Movimento do WhatsApp:** `contatos`, `conversas` e `mensagens` (`direcao` `entrada`/`saida`,
  `0004_cria_conversas_e_mensagens.sql:25`) respondem contatos novos, recebidas, enviadas, conversas movimentadas e "sem
  resposta". `leads` vira `contatos`; `lead_messages` vira `mensagens`.
- **Clientes e data de nascimento:** spec 031 (`clientes.nascimento`, `PATCH /v1/clientes/{id}`, `clientes_contatos`).
- **IA:** provedor (decisão 010), chave (spec 025), teto de gasto (spec 023).
- **Situação do processo:** já existe, `processos.situacao` (`ativo`, `suspenso`, `arquivado`,
  `0060_processos_prazos_e_cpf.sql:15`). Processo ativo = `situacao = 'ativo'`; chega ao cliente por `clientes_contatos`
  (`0069_cria_clientes.sql`: "a pasta chega aos processos por clientes_contatos").
- **Não cobre:** etapa do funil (036), recebimentos previdenciários (038) e os fatos da conversa. As specs 036 (branch
  `spec/nm-one-comercial`), 038 e 040 (branch `spec/nm-one-gestao`) **ainda são rascunho em branches**, fora da main.

## Problema

Os números do BI estão em três funções SQL `SECURITY DEFINER` sem tenant (`20260901000009_relatorio_semanal.sql`,
`20260901000008_pos_venda.sql`): no NM 2.0 viram queries do Go com tenant e teste. A leitura raspada mostrou três defeitos
que mudam o número na tela:

1. **Pós-venda filtra status que não existem mais.** `pos_venda_base` exclui `aguardando_documentos`, `…_producao_juridica`,
   `…_protocolo`, `…_assinatura` (`pos_venda.sql:128-132`) e usa `finalizado` (`:267`), mas a migration
   `20260923_status_da_demanda.sql:16-37` trocou esses valores pelos 6 de hoje. Resultado: pasta em montagem aparece na
   Pós-venda e "pasta encerrada" nunca entra.
2. **"Reclamaram" não olha se foi resolvido**, embora o comentário diga que sim (`relatorio_semanal.sql:111-118`).
3. **Semana em UTC:** `date_trunc('week', …)` no fuso do banco (`:23`) e `segundaDaSemana` com `toISOString`
   (`useRelatorioSemanal.ts:68-74`): domingo depois das 21 h vira a semana seguinte.

## Comportamento esperado

### Aba "A semana" (`BusinessIntelligencePage.tsx:150-385`)

1. **Dado** a pessoa logada, **quando** abre a tela, **então** vê as abas "A semana" (padrão) e "Pós-venda" (`:399-412`);
   a Pós-venda carrega à parte, sem esperar a semana (`:143-149`).
2. **Seletor de semana:** as 26 últimas semanas com mensagem, mais a atual se faltar (`relatorio_semanal.sql:151-163`,
   página `:172-176`); semana de segunda a domingo em `America/Sao_Paulo`.
3. **Movimento:** contatos novos, mensagens recebidas, respostas do escritório, conversas movimentadas, cada um com a
   semana anterior (`relatorio_semanal.sql:39-62`). Variação % arredondada; com anterior zero, 0% se atual for zero,
   senão sem seta (`useRelatorioSemanal.ts:120-124`). "Conversas movimentadas" e os neutros não têm cor (`página:44-50`).
4. **Respostas comparáveis:** lá existe `respostas_confiaveis_desde`, porque a UAZAPI não guardou o histórico enviado
   (`20260901000001_cobertura_respostas.sql:17-22`). No NM 2.0 o registro é completo desde o primeiro dia. Proposta: o
   campo volta sempre nulo e o aviso nunca aparece; a tela fica igual.
5. **Funil:** contratos fechados (entraram em `fechamento` na semana, com a anterior), em andamento (fora de
   `fechamento`) e parados na 1ª etapa (`lead_novo`) (`relatorio_semanal.sql:67-80`). **Depende da 036.**
6. **Fatos anotados pela IA:** total e contagem por tipo da semana, com os 10 rótulos da tela
   (`useRelatorioSemanal.ts:55-66`). **Depende dos fatos** (item 12).
7. **Precisa de alguém** (`relatorio_semanal.sql:94-141`):
   - *Ficaram sem resposta:* última mensagem recebida na semana (por `mensagens.enviada_em`, `0004`) sem saída depois.
     **Decidido:** qualquer saída conta, de `mensagens.autor` `ia` ou `humano` (`0031_atendimento_em_conversas.sql:15`);
     o cliente foi respondido (Thiago, 31/10, seguiu as propostas).
   - *Perguntaram do processo:* fato `duvida_andamento` na semana.
   - *Prometeram pagar e a data passou:* fato `pagamento_prometido` ainda `novo`, de mais de 7 dias e até 60 antes da semana.
   - *Reclamaram:* fato `reclamacao` nos 30 dias antes da semana. Lá entra mesmo resolvido (defeito 2). **Decidido:** só
     `novo` (Thiago, 31/10, seguiu as propostas).
   - **Como o fato sai de `novo` sem clique** (ninguém confirma à mão, `rules/produto.md`): a próxima mensagem de saída
     ao contato resolve a `reclamacao`; pagamento recebido (038) resolve o `pagamento_prometido`; senão o fato expira
     em 30 dias. Sair de `novo` grava `situacao` e `aplicado_em` pelo job, sem usuário.
   - *Contatos novos* (item 3) contam WhatsApp **e Instagram** (Thiago, 31/10, seguiu as propostas).
   Cada bloco mostra 4 e "Ver os outros N" (`página:86-133`); clicar abre o contato (item 14).
8. **Ler a semana:** só sob clique, porque cada leitura custa (`useRelatorioSemanal.ts:100-106`); trocar de semana apaga a
   leitura (`página:182-197`). Falhou a IA, os números ficam e aparece o erro (`bi-leitura-semanal/index.ts:126-134`).
9. **Regras da leitura** (intenção, fonte `supabase/functions/bi-leitura-semanal/index.ts:11-45`, `:76-110`): a IA não
   conta nada, só recebe as contagens prontas (nunca nomes de cliente); devolve título de 6 a 10 palavras, 2 a 4 frases e
   um destaque ou nulo; não inventa número, não dá conselho jurídico, não elogia à toa, não repete a tabela, trata número
   estranho como possível falha de registro e não compara o que vier marcado como não comparável. O público é o dono do
   escritório, sem pressa para técnica. A tela marca o bloco "escrito pela IA sobre os números abaixo" (`página:216-232`).
10. **Provedor da leitura:** lá `gpt-4o-mini`, temperatura 0,3, JSON (`index.ts:23`, `:112-124`). **Decidido:**
    Anthropic (decisão 010), chave da spec 025, gasto no teto da 023, instrução reescrita a partir do item 9 (Thiago,
    31/10, seguiu as propostas).
11. **"Abrir o WhatsApp CRM"** leva à caixa do NM 2.0 (`página:376-381`).

### Fatos da conversa (`ia-ler-conversas`)

12. **Leitura das conversas** (intenção, fonte `supabase/functions/ia-ler-conversas/index.ts:12-41`): a cada 15 min, até
    250 mensagens novas, em lotes de 25, viram fatos de 10 tipos com resumo, confiança e situação `novo`; "nada é ação",
    lá alguém confirma; aqui o fato sai de `novo` sozinho (item 7). Mensagem sem fato devolve lista vazia. Uma mensagem
    dá no máximo um fato por tipo (`20260901000002_fatos_conversa.sql`, índice `idx_fatos_msg_tipo`). **Decidido:** é
    deste módulo, parte 039-B, job do River; outros módulos (ficha do contato) leem pela API (Thiago, 31/10, seguiu as
    propostas).

### Aba "Pós-venda" (`PainelPosVenda.tsx`)

13. **Quem entra:** cliente sem processo ativo e fora da fase de montagem (`pos_venda.sql:100-133`). **Decidido**
    (defeito 1): fora de `falta_documento`, `em_andamento` e `pronto_para_protocolo`; "pasta encerrada" = `concluido`
    (Thiago, 31/10, seguiu as propostas). "Processo ativo" = `processos.situacao = 'ativo'` (`0060:15`), ligado ao
    cliente por `clientes_contatos` (`0069`); já está na main. Pasta arquivada (`clientes.arquivado_em`) não entra
    (Thiago, 31/10, seguiu as propostas).
14. **Janela** 7, 30 (padrão), 60 ou 90 dias (`PainelPosVenda.tsx:299-335`).
15. **Aniversário:** próxima data de nascimento até a janela; 29/02 vira 28/02 em ano comum; mostra dias e idade
    (`pos_venda.sql:143-166`, `:199-223`). Pasta arquivada sai do aniversário (Thiago, 31/10, seguiu as propostas).
16. **Acompanhamento do benefício:** uma vez por semestre (`beneficio:AAAA-S1|S2`), para quem tem benefício deferido não
    cancelado (origem `beneficio`) ou pasta encerrada (origem `pasta_encerrada`), mais antigo contato primeiro; último
    contato = maior entre a última mensagem e o último registro (`:233-272`). **Depende da 038** (recebimentos).
17. **Marco do caso:** aniversário da concessão (1 ano ou mais) até a janela, olhando 7 dias para trás (`:277-315`).
    **Depende da 038.**
18. **Sem data de nascimento:** lista para preencher ali mesmo (`:318-329`, `usePosVenda.ts:136-154`), pelo
    `PATCH /v1/clientes/{id}` da 031.
19. **Registrar contato:** motivo, ocasião, canal (WhatsApp padrão, ligação, presencial, outro) e observação; a ocasião
    some da lista; registrar de novo a mesma ocasião → 409 com a mensagem de "já registrado"
    (`RegistrarContatoPosVenda.tsx:41-70`). Contato registrado não muda (`pos_venda.sql:91-95`).
20. **Mensagem sugerida:** texto fixo por motivo, montado na tela, sem IA, tratamento "você" (`usePosVenda.ts:162-206`). Fica
    no front, igual. A Pós-venda **não envia nada** (`pos_venda.sql:11-13`). **Trabalho manual que fica, com motivo:**
    a pessoa manda a mensagem e registra o contato à mão porque é contato de relacionamento em nome do escritório, e a
    spec 028 (follow-up automático) só cobra conversa aberta pelo cliente dentro da regra dela; o envio automático do
    pós-venda fica para uma spec própria (`rules/produto.md`, "motivo escrito").
21. **Já falamos:** os 20 últimos registros com quem registrou; contatos em 30 dias; clientes na base (`:331-363`).
22. Botões levam à conversa do contato na caixa e à pasta `/controladoria/:id` (`PainelPosVenda.tsx:154`, `:164`).

### Contato da lista

23. **Clicar no nome** abre a ficha do contato (`LeadDetailModal`). A ficha não é deste módulo. **Decidido:** até ela
    chegar, o clique abre a conversa do contato na caixa do NM 2.0 (Thiago, 31/10, seguiu as propostas).

### Cenários de falha

- **Primeira execução:** sem mensagem, a semana atual aparece zerada; sem fato, o texto de vazio de hoje (`página:358-363`).
- **IA fora do ar, chave inválida, teto estourado:** 200 com os números e `erroLeitura` traduzido; o job de fatos tenta de
  novo com espera e não relê o que já leu.
- **Repetição:** registro de contato é UNIQUE `(tenant_id, cliente_id, ocasiao)`; fato é UNIQUE por mensagem e tipo.
- **Dado inválido:** semana que não é segunda ou janela fora de 7/30/60/90 → 422.
- **Módulo ainda não migrado:** o bloco que depende dele vem `null` e a tela mostra "ainda não disponível" em vez de zero.
  **Decidido:** assim, para não mostrar zero falso (Thiago, 31/10, seguiu as propostas).

## Dependências e ordem

| Indicador | NM ONE | NM 2.0 | Situação |
|---|---|---|---|
| Contatos novos, recebidas, respostas, conversas, sem resposta | `leads`, `lead_messages` | `contatos`, `mensagens` | **pronto** |
| Fechados, em andamento, parados na 1ª etapa | `leads.funnel_stage` | — | 036 Funil |
| Fatos, dúvida, pagamento atrasado, reclamaram | `fatos_conversa` | — | 039-B |
| Aniversário, sem nascimento | `clientes.data_nascimento` | `clientes.nascimento` | 031 |
| Quem entra na Pós-venda | `processos.status`, `clientes.status_cliente` | `processos.situacao` (`0060:15`), `clientes_contatos` (`0069`) | **pronto** (031 e 026 na main) |
| Benefício, marco | `recebimentos_previdenciarios` | — | 038 Financeiro (rascunho em branch) |
| Ficha do contato | `LeadDetailModal` | — | módulo da ficha (036 ou WhatsApp) |

**Ordem proposta:** o BI vem por último entre os módulos que ele lê. 039-A (semana, movimento e leitura) pode entrar já;
039-B (fatos) em seguida; o funil depois da 036; a Pós-venda depois da 038 (a única dependência dela que ainda falta;
aniversário e sem nascimento podem vir antes, com o bloco da 038 em `null`).

## Fora do escopo

- **A ficha do contato** (`LeadDetailModal` e as 32 peças que ela traz): ligação (`CallContext`, `wavoip_devices`,
  `call_history`, `get-soniox-token`), agente de vendas (`useAISalesAgent`, `ai_*`, edge `ai-sales-agent`, que **sai**,
  decisão 015), dossiê, Instagram, tarefas do lead e transcrição. Telefonia `wavoip` é fora pela decisão 015.
- **Edge functions da ficha** `analyze-lead`, `analyze-sales-call`, `generate-sales-dossier`, `sales-coach-analyze`,
  `enrich-instagram`: as quatro primeiras têm instrução para o "mercado angolano" em português de Angola
  (`analyze-lead/index.ts:22`, `analyze-sales-call/index.ts:39-42`, `generate-sales-dossier/index.ts:53`,
  `sales-coach-analyze/index.ts:44`), herança do CRM de origem. `ia-parecer-ligacao` já as substituiu na ligação
  (`index.ts:12-19`). **Decidido:** não entram; decidir na spec da ficha (Thiago, 31/10, seguiu as propostas).
- `post_sale_stages` (B2B, vazio, `pos_venda.sql:15-16`) e `ia-ler-comprovantes`.
- Apagar registro de contato: a regra permite (`pos_venda.sql:93-95`), a tela não tem botão.

## Dados

Módulo dono: `bi` (`back/internal/bi/`); lê as tabelas dos outros módulos **pela API interna do módulo dono** ou por query
de leitura declarada (decisão 005, um módulo dono por tabela, decisão 003).

| Tabela NM 2.0 | De onde vem | Colunas e índices |
|---|---|---|
| `pos_venda_contatos` | `pos_venda_contatos` (`pos_venda.sql:40-78`) | `cliente_id` → `clientes`, `motivo` CHECK (4), `ocasiao` text, `canal` CHECK (4), `observacao`, `registrado_por` → `usuarios`, `registrado_em`. UNIQUE `(tenant_id, cliente_id, ocasiao)`; índice `(tenant_id, registrado_em DESC)` |
| `fatos_conversa` (039-B) | `fatos_conversa` (`20260901000002_fatos_conversa.sql`) | `contato_id`, `mensagem_id` → `mensagens`, `tipo` CHECK (10), `resumo`, `dados` jsonb, `confianca` CHECK (3), `situacao` CHECK (`novo`, `aplicado`, `descartado`), `aplicado_em`, `aplicado_por`, `ocorreu_em`. UNIQUE `(tenant_id, mensagem_id, tipo)`; índices `(tenant_id, tipo, ocorreu_em DESC)`, `(tenant_id, contato_id, ocorreu_em DESC)` |
| `bi_mensagens_lidas` (039-B) | `lead_messages.lida_pela_ia` | `mensagem_id` → `mensagens`, `lida_em`. PK `(tenant_id, mensagem_id)`. Tabela do `bi`: **não** é ALTER em `mensagens`, que é do módulo `conversa` |

- Indicadores não são guardados: query na hora, com índice. Ocasião calculada no Go (`aniversario:AAAA`,
  `beneficio:AAAA-S1|S2`, `marco:<recebimento>:<anos>`).
- Tempo da mensagem é sempre `mensagens.enviada_em` (`0004_cria_conversas_e_mensagens.sql:30`, índice
  `(tenant_id, conversa_id, enviada_em)`), nunca `criada_em`: a ordem vale pelo horário da Meta.
- Job de fatos: busca as mensagens de entrada sem linha em `bi_mensagens_lidas` (anti-join pela leitura declarada do
  `conversa`), grava a linha e o fato na mesma transação; chamada à IA fora da transação.

## Contrato

Rotas novas, todas `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente`.

| Caso de uso | Rota | Substitui |
|---|---|---|
| Semanas com movimento | `GET /v1/bi/semanas` | rpc `semanas_com_movimento` |
| Relatório da semana | `GET /v1/bi/semana?inicio=AAAA-MM-DD` | rpc `relatorio_semanal` |
| Ler a semana | `POST /v1/bi/semana/leitura` `{inicio}` | edge `bi-leitura-semanal` |
| Painel da Pós-venda | `GET /v1/bi/pos-venda?janela=30` | rpc `pos_venda_painel` |
| Registrar contato | `POST /v1/bi/pos-venda/contatos` (409 se repetido) | `.from('pos_venda_contatos').insert` |
| Salvar nascimento | `PATCH /v1/clientes/{id}` (031, `x-agente` o da 031) | `.from('clientes').update` |
| Ler conversas | job River `le-conversas` a cada 15 min (não é rota) | edge `ia-ler-conversas` + `pg_cron` |

`x-agente` no formato de `rules/api.md` (`ferramenta`, `autonomia`, `descricao`, `evento`; ou `nao` + `x-agente-motivo`):

| Rota | `x-agente` |
|---|---|
| `GET /v1/bi/semanas` | `ferramenta: bi_semanas`, `autonomia: executar`, `descricao: "semanas com movimento, para escolher qual ler"`, `evento: nenhum` |
| `GET /v1/bi/semana` | `ferramenta: bi_relatorio_semana`, `autonomia: executar`, `descricao: "números da semana e quem precisa de alguém, sem texto de mensagem"`, `evento: nenhum` |
| `POST /v1/bi/semana/leitura` | `nao`; `x-agente-motivo: "cada leitura custa IA e só acontece sob clique do dono"` |
| `GET /v1/bi/pos-venda` | `ferramenta: bi_pos_venda`, `autonomia: executar`, `descricao: "clientes a contatar no pós-venda dentro da janela"`, `evento: nenhum` |
| `POST /v1/bi/pos-venda/contatos` | `ferramenta: bi_registrar_contato`, `autonomia: executar`, `descricao: "registra que o cliente foi contatado numa ocasião do pós-venda"`, `evento: pos_venda.contato_registrado.v1` |

- `x-limites`: leitura da semana 10/min por tenant e teto da 023; `x-externos`: provedor de IA.
- Resposta em `camelCase` com os mesmos campos de `RelatorioSemanal` e `PainelPosVenda` (`useRelatorioSemanal.ts:19-46`,
  `usePosVenda.ts`); bloco de módulo não migrado volta `null`.

## Front

Vai para `web/src/features/business-intelligence/` (decisão 005), depois do backend no Go. Rota `/business-intelligence`.

| NM ONE | Linhas | No NM 2.0 |
|---|---|---|
| `src/pages/BusinessIntelligencePage.tsx` | 416 | quebra em rota com abas, `indicador.tsx`, `pendencia.tsx`, `painel-semana.tsx`, `leitura-da-ia.tsx` |
| `src/components/bi/PainelPosVenda.tsx` | 510 | quebra em painel, `lista-de-ocasioes.tsx`, `sem-nascimento.tsx`, `ja-falamos.tsx` |
| `src/components/bi/RegistrarContatoPosVenda.tsx` | 133 | entra |
| `src/hooks/useRelatorioSemanal.ts`, `usePosVenda.ts` | 330 | `api/` com o cliente gerado; `variacao`, `NOME_DO_FATO`, `mensagemSugerida` e `primeiroNome` vão para `lib/` |
| `LeadDetailModal` e o que ele puxa | 8.000+ | não entra (item 23) |
| `PageHeader`, `useAuth` | 199 | casca comum e sessão por cookie (spec 002) |

- `useNavigate('/whatsapp?lead=')` e `'/controladoria/:id'` viram links do TanStack Router para a caixa e a pasta.
- O roxo do bloco da IA (`border-ai`) é do NM ONE e fica igual (REGRAS-GROK: tela igual).

## Riscos

- **Número muda na migração:** os três defeitos corrigidos mudam a contagem de propósito; cada um tem teste e fica no PR.
- **Indicador lendo tabela de outro módulo:** passa pela leitura declarada do dono; se o dono mudar, quebra o teste do BI.
- **Custo de IA:** o job de fatos roda sempre; teto da 023 e lote de 25. Dado pessoal: a leitura da semana nunca recebe
  nome; o job manda a mensagem ao provedor e não grava o texto em log.
- Volta atrás: rotas novas, só leitura (menos o registro); tirar do menu desliga.

## Valor e medição

- **Trabalho manual que elimina:** lembrar de cabeça quem ficou sem resposta e quem chamar no pós-venda.
- **Loop de valor:** abrir a semana → ver quem precisa de alguém → abrir a conversa → responder → a pendência some.
- **Hipótese:** com as pendências listadas por nome, menos cliente fica sem resposta, porque a lista mostra quem é.
- **Métrica principal:** "ficaram sem resposta" da semana, semana a semana.
- **Métricas de proteção:** leituras da IA com erro; registros de pós-venda por semana (não pode cair a zero).
- **Eventos (sem dado pessoal):** `bi_semana_aberta`, `bi_leitura_pedida` (ok ou erro), `pos_venda_contato_registrado`
  (motivo, canal).
- **Linha de base:** primeira medição. **Comparar em:** 30 dias → manter, ajustar ou remover.

## Como medir

Testes de tabela no Go para cada indicador e ocasião (itens 2–7, 13–21, inclusive 29/02 e a virada de semana às 21 h de
domingo), teste de tenant, e um eval de 20 mensagens reais anonimizadas para o job de fatos. Testes nomeados:

- `TestLeituraSoSobClique` (item 8): `GET /v1/bi/semana` nunca chama a IA; só o `POST …/leitura`.
- `TestLeituraRecebeSoContagens` (item 9): o pedido ao provedor não leva nome nem texto de mensagem.
- `TestLeituraUsaProvedorChaveETeto` (item 10): provedor da 010, chave da 025, gasto somado no teto da 023.
- `TestAbrirWhatsAppLevaACaixa` (item 11, Vitest): o link aponta para a caixa do NM 2.0.
- `TestLeituraIAForaDoAr`, `TestLeituraChaveInvalida`, `TestLeituraTetoEstourado`: 200 com os números e `erroLeitura`.
- `TestBlocoNaoMigradoVemNull`: bloco de módulo ausente volta `null`, nunca zero.
- `TestRegistrarContatoRepetido409`: mesma `(cliente, ocasião)` → 409 e nada gravado de novo.
- `TestSemanaQueNaoESegunda422` e `TestJanelaInvalida422`.
- `TestFatoSaiDeNovoSemClique`: saída resolve a reclamação, pagamento resolve o prometido, 30 dias expira.
- `TestSemRespostaContaIAEHumano`: saída de `autor` `ia` ou `humano` tira da lista.

## Partes da entrega

Cada parte é um PR de até ~400 linhas.

1. **039-A** Semana: movimento, sem resposta, semanas, leitura da IA (já possível).
2. **039-B** Fatos: migration, job `le-conversas`, blocos de fatos da semana.
3. **039-C** Funil da semana (depois da 036).
4. **039-D** Pós-venda: tabela, painel, registro (depois da 038; 031 e `processos.situacao` já na main).
5. **039-E e 039-F** Tela das duas abas, igual ao NM ONE, captura lado a lado.

## A DEFINIR (resumo)

Todos decididos pelo Thiago em 31/10 ("seguiu as propostas"):

1. Resposta do agente conta em "sem resposta" (item 7) → **Decidido:** sim, `autor` `ia` ou `humano` (Thiago, 31/10, seguiu as propostas).
2. "Reclamaram" resolvido (item 7) → **Decidido:** só `novo`; sai de `novo` sem clique (saída, pagamento ou 30 dias) (Thiago, 31/10, seguiu as propostas).
3. Provedor da leitura (item 10) → **Decidido:** Anthropic, chave 025, teto 023 (Thiago, 31/10, seguiu as propostas).
4. Fatos neste módulo (item 12) → **Decidido:** sim, 039-B, job do River (Thiago, 31/10, seguiu as propostas).
5. Quem entra na Pós-venda (item 13) → **Decidido:** fora das 3 fases de montagem; encerrada = `concluido`; pasta arquivada fora (Thiago, 31/10, seguiu as propostas).
6. Clique no nome (item 23) → **Decidido:** abre a conversa na caixa até a ficha chegar (Thiago, 31/10, seguiu as propostas).
7. Bloco de módulo não migrado → **Decidido:** `null` e "ainda não disponível" (Thiago, 31/10, seguiu as propostas).
8. Edge functions angolanas da ficha (Fora) → **Decidido:** não entram; decidir na spec da ficha (Thiago, 31/10, seguiu as propostas).
9. Instagram em contatos novos (item 3) → **Decidido:** entra (Thiago, 31/10, seguiu as propostas).
