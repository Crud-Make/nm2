# 037 — Migração do NM ONE: Marketing e Vendas (`/marketing`)

- **Status:** aprovada pelo Thiago em 31/10/2026 ("aprovado as 6 specs"; propostas dos A DEFINIR mantidas)
- **Base:** decisão 015 (NM ONE vira o front), 005 (front), 003 (dados), 007 (ação da tela é ferramenta do agente); specs 006 (agenda e reuniões), 011 (captação, `conversas.origem`), 015 (lead ou cliente), 018 e 029 (agentes), 023 (teto da IA), 025 (chave da plataforma), 028 (follow-up), 030, 032 (menu), 036 (funil: dono da etapa; **esta spec só segue depois da 036 aprovada pelo Thiago**), 031 (pasta de cliente).
- **Raspagem:** `docs/produto/raspagem/marketing.md`, gerada por `scripts/raspa-nm-one.py` sobre o NM ONE `5fc32e5` (29/10/2026).
- Caminhos `src/...` e `supabase/...` abaixo são do repositório do NM ONE. Só a regra entra; nada é copiado, nem prompt.

## Definição do dono

Só frases já registradas (decisão 015, specs 030 e 032). Os `A DEFINIR` foram decididos pelo Thiago em 31/10 seguindo as propostas.

- **Quem usa:** o escritório (Pedro e a equipe, que usam o NM ONE hoje) — spec 030.
- **Por quê:** "o objetivo é migrar esse sistema todo e sobrepor o que nós fizemos do agente lá; a diferença lá é que o sistema tá todo vibe codado" (Thiago, 29/10/2026, decisão 015). Em 30/10: "vamos foca nas feature que tem la tipo o menu lateral tem a parte juridica e a comecial" (spec 032).
- **A ideia:** a tela do NM ONE, igual, falando com o NM 2.0 em vez do Supabase (spec 030). No menu, ambiente Empresarial, bloco Comercial (spec 032).
- **O que a pessoa vê:** a mesma tela de hoje (spec 030).

## O módulo em 5 linhas

1. `/marketing` tem um seletor de período (30, 90, 180 dias, 1 ano) e 3 abas: **De onde vêm**, **Indicações**, **Conteúdo**.
2. "De onde vêm" agrupa os contatos do período por origem (indicação, link rastreável, campanha, chegou direto), com quantos fecharam (têm pasta de cliente, spec 031), e avisa quantos chegaram "sem que se saiba por onde".
3. "Indicações" registra quem indicou quem (contato do sistema ou nome livre) e mostra o ranking de quem mais indica; é registro interno, ninguém é avisado.
4. "Conteúdo" acompanha cada publicação de ideia a publicado, e só passa a publicado com a conferência registrada (quem e quando), sem campo de preço ou oferta (Código de Ética da OAB).
5. Clicar num indicador abre a **ficha do lead** de 7 abas herdada do CRM de vendas (dossiê, Instagram, jornada, análise, reuniões, tarefas): é dela que vem a maior parte dos arquivos da raspagem e 7 das 8 edge functions.

## Tamanho (raspagem)

- **Front:** 36 arquivos, 8.848 linhas, 13 acima de 250. Do módulo mesmo: `MarketingPage.tsx` (289), `PainelConteudo.tsx` (312), `RegistrarIndicacao.tsx` (212), `useMarketing.ts` (244), ~1.060 linhas. O resto é a ficha do lead e o que ela puxa: `LeadDetailModal.tsx` 1.011, `CallContext.tsx` 794, `LeadTimeline.tsx` 576, `SalesDossierTab.tsx` 558, `useAISalesAgent.ts` 533 e outros.
- **Tabelas:** 23; do módulo, 2 (`indicacoes`, `conteudos_marketing`). As outras 21 são da ficha (leads, mensagens, histórico, pós-venda, Instagram, reuniões, tarefas, agente de vendas, telefonia, coach, playbooks, vendedores).
- **RPC:** 4; do módulo, 2 (`origem_dos_contatos`, `quem_mais_indica`). **Edge functions:** 8, nenhuma da parte do marketing (ver "Ficha do lead"). **Login:** `getUser` em 5 lugares para gravar o autor, mais o `useAuth` inteiro.

## O que o NM 2.0 já tem (vira referência, não se refaz)

| NM ONE | NM 2.0 | O que falta |
|---|---|---|
| `leads.utm_*`, `utm_links` (link rastreável) | `fontes_de_lead` + `conversas.origem` (spec 011, 0043, 0044) | ler a origem na conta do cenário 3; o gerador de link (`/utm-generator`) é outro módulo |
| "fecharam" = `funnel_stage = 'fechamento'` | pasta de cliente (`clientes_contatos`, 0069, spec 031) | nada: "fechou" = o contato tem pasta de cliente |
| contato do WhatsApp para escolher indicador | `GET /v1/contatos?busca` (existe; `busca` obrigatória, 2 a 80 caracteres, até 10 contatos) | a escolha vira busca (cenário 6) |
| `ai-sales-agent`, `ai_sales_agents`, `ai_agent_*`, `sales_pipeline_stages`, cadências | agentes (018, 029), atendimentos (024), follow-up (028), trocar agente e ligar/desligar na conversa | nada: **sai** (decisão 015) |
| `lead_meetings` | `reunioes` (spec 006) | nada para listar |
| `profiles`, `user_roles` | `usuarios` (0030), papéis admin/atendente (002) | nada |
| `analyze-lead` (saúde, risco, próxima ação) | parecer do contato da 036 (cenário 23) | nada: a 036 substitui |
| Indicações, conteúdo, origem | **não existe** | esta spec |

## Problema

O marketing só existe no NM ONE, sobre Supabase com dado mock. As políticas de `indicacoes` e `conteudos_marketing` são `USING (true)` para qualquer autenticado (`supabase/migrations/20260901000007_marketing.sql:180-196`) e as duas rpc são `SECURITY DEFINER` sem filtro de organização (`:103-175`): um escritório veria a rede de indicação do outro. A conferência grava `situacao = 'publicado'` e o autor pelo navegador (`useMarketing.ts:200-222`): quem chama a API sem a tela publica sem conferência. A ficha do lead puxa um CRM de vendas B2B que o próprio NM ONE descreve como inadequado ("respondia em português de Angola, falava em Kwanzas", `supabase/functions/ia-parecer-ligacao/index.ts:14-17`) e entrega a chave do Soniox ao navegador (`supabase/functions/get-soniox-token/index.ts:16-25`).

## Divisão em partes

Cada parte é um PR de até ~400 linhas, nesta ordem (backend antes da tela):

| Parte | O que entra | Depende de |
|---|---|---|
| **037-A** | Origem e indicações: banco, API, cabeçalho com período, abas "De onde vêm" e "Indicações", registrar indicação | 036-A (etapa), 011 |
| **037-B** | Conteúdo: banco, API, aba "Conteúdo" (anotar, avançar, conferir, arquivar) | sessão (002) |
| **037-C** | Clique no indicador abre o painel do contato da 036 (decisão 6) | 036-C |

## Comportamento esperado

Padrão proposto a partir do NM ONE, com a fonte. **(novo)** marca o que lá não existia.

### 037-A. Origem e indicações

1. **Período:** "Últimos 30 dias", "Últimos 90 dias" (padrão), "Últimos 6 meses", "Último ano" (`MarketingPage.tsx:38`, `:76-79`). Vale para "De onde vêm"; o ranking usa sempre 1 ano (`:42`). O ranking segue o seletor? Decidido: não; tela igual (Thiago, 31/10, seguiu as propostas).
2. **Origem de cada contato** do período, nesta prioridade (`marketing.sql:116-131`): tem indicação → **Indicação** (detalhe: nome do indicador); veio por link rastreável → **Link rastreável** (nome da campanha ou da fonte); sem origem ou mandou mensagem no número → **Chegou direto** ("mandou mensagem no número"); qualquer outra → **Campanha**.
3. **No NM 2.0** (padrão proposto): indicação pela tabela `indicacoes`; **Link rastreável** quando a conversa tem `origem` preenchida: `conversas.origem` guarda o **nome** da fonte (`back/internal/captacao/receber.go:160`, `conversa.IniciarLead(..., r.fonte.Nome)`), e o grupo agrupa por esse nome, que vai no detalhe; **Chegou direto** quando `origem` é nula. Contato com várias conversas: vale a origem da conversa mais antiga. Decidido: agrupar pelo nome da fonte; vale a conversa mais antiga (Thiago, 31/10, seguiu as propostas). "Campanha": Decidido: a conversa que chega por anúncio de clique para o WhatsApp da Meta, quando o NM 2.0 gravar esse dado; até lá o grupo não aparece (só aparece grupo com contatos, `MarketingPage.tsx:51-56`) (Thiago, 31/10, seguiu as propostas).
4. **Por grupo:** contatos, quantos fecharam (têm pasta de cliente, spec 031) e quantos estão parados em "Lead novo" (pela consulta exportada da 036, `funil.SituacaoDosContatos`) (`marketing.sql:132-134`), com o detalhe embaixo, ordenado por contatos.
5. **Ponto cego:** havendo "Chegou direto", o aviso "<n> de <total> pessoas chegaram sem que se saiba por onde souberam do escritório." e as duas saídas (registrar a indicação, usar um link em cada publicação) (`MarketingPage.tsx:155-178`).
6. **Registrar indicação:** quem foi indicado (contato, obrigatório); quem indicou: um contato **ou** um nome livre. Contato se escolhe por busca (`GET /v1/contatos?busca`, a partir de 2 caracteres, até 10 resultados; lá carregava 500 de uma vez); com menos de 2 caracteres a lista não aparece (médico, sindicato, vizinho, `RegistrarIndicacao.tsx:18-25`); tipo de indicador: Cliente do escritório (padrão), Familiar de cliente, Outro profissional, Sindicato ou associação, Outro (`useMarketing.ts` `TIPO_DE_INDICADOR`); observação opcional.
7. **Uma indicação por contato:** **dado** um contato já indicado, **quando** alguém registra outra indicação para ele, **então** 409 "Este contato já tem indicação registrada" (`marketing.sql:43`). **Dado** um registro sem contato e sem nome de indicador, **quando** enviado, **então** 422 "Diga quem indicou" (`:39-40`). **(novo)** **Dado** indicador igual ao indicado, **quando** enviado, **então** 422.
8. **Ranking "Quem indica o escritório":** **dado** indicações no último ano, **quando** a aba abre, **então** lista por indicador (contato ou nome) e tipo, quantas, quantas fecharam (pasta de cliente) e a última, do maior para o menor (`marketing.sql:146-173`). Vazio: "Nenhuma indicação registrada ainda." (`MarketingPage.tsx:195`).
9. **Registro interno:** o texto "Este registro é interno. Ninguém é avisado, nada é enviado…" fica (`MarketingPage.tsx:245-250`). **(novo)** registrar indicação não dispara mensagem, evento de webhook nem automação.
10. **(novo) Isolamento:** **dado** dois escritórios, **quando** o A lê origem, ranking ou conteúdo, **então** só conta os seus; id de outro escritório → 404; contato de outro escritório na indicação → 422 (FK composta).

### 037-B. Conteúdo

11. **Anotar:** título obrigatório ("Dê um nome ao conteúdo."), tema, canal (Instagram padrão, Facebook, YouTube, TikTok, Site, WhatsApp, Outro), formato (Post padrão, Reels, Story, Vídeo, Artigo, Carrossel, Outro), roteiro; nasce como Ideia; "Conteúdo anotado" (`PainelConteudo.tsx:45-53`, `marketing.sql:57-90`).
12. **Situações:** Ideia → Em produção → Aguardando conferência → Publicado; e Arquivado. Transições permitidas (qualquer outra → 422):

| De | Para | Rota |
|---|---|---|
| `ideia` | `em_producao`, `arquivado` | `PATCH` |
| `em_producao` | `ideia`, `aguardando_revisao`, `arquivado` | `PATCH` |
| `aguardando_revisao` | `em_producao`, `arquivado` | `PATCH` |
| `aguardando_revisao` | `publicado` | só `POST …/conferir` |
| `publicado` | `arquivado` | `PATCH` |
| `arquivado` | `ideia` | `PATCH` |

 Toast "Movido para <situação>" (`PainelConteudo.tsx:207-210`). Em "Aguardando conferência": "Esperando alguém conferir antes de ir ao ar" (`:270-273`).
13. **Conferir:** registra quem conferiu, quando e a observação, e passa a Publicado: "Conferência registrada" (`useMarketing.ts:200-222`, `PainelConteudo.tsx:183-187`). O sistema não julga a norma; só guarda o registro (`marketing.sql:78-85`). Publicado mostra "Conferido em <data>" e o link, se houver.
14. **(novo) Sem atalho:** **dado** um conteúdo em qualquer situação, **quando** alguém tenta pôr em Publicado pelo `PATCH` ou conferir fora de "Aguardando conferência", **então** 422; Publicado só pela rota de conferir, e o servidor grava o autor da sessão. O teste percorre a tabela de transições do cenário 12 inteira (um caso por par, permitido e negado).
15. **(novo)** não existe campo de preço, oferta, promoção nem resultado (`marketing.sql:3-11`); o contrato não aceita campo desconhecido. O cartão "Por que não existe campo de preço aqui" fica (`MarketingPage.tsx:259-276`).
16. **Quem confere:** lá qualquer pessoa da equipe. Decidido: qualquer usuário menos quem criou o conteúdo (quatro olhos), com 422 "Peça a outra pessoa do escritório para conferir"; o admin pode conferir o próprio conteúdo (escritório de um usuário só), com observação obrigatória registrada. A regra fica no código (caso de uso de conferir), porque o papel admin não está na tabela; o banco garante só o CHECK de publicado conferido (Thiago, 31/10, seguiu as propostas).
17. `utm_link_id` liga o conteúdo ao link rastreável ("este conteúdo trouxe 7 pessoas", `marketing.sql:74-76`), mas a tela não usa. Decidido: entra como `fonte_nome` opcional (texto, sem tela), ligado pelo nome como `conversas.origem`; nada de `fonte_de_lead_id` (Thiago, 31/10, seguiu as propostas).

### Cenários de falha (padrão proposto)

18. **Estados por aba:** cada aba (De onde vêm, Indicações, Conteúdo) tem carregando, vazio, erro ("tentar de novo") e com dados, cada um com teste Vitest + MSW. Primeira execução: sem contatos, "De onde vêm" mostra o vazio; sem indicação, o texto do cenário 8; sem conteúdo, o vazio do painel de conteúdo.
19. **API fora do ar ou timeout:** estado de erro com "tentar de novo"; o formulário aberto mantém o que foi digitado.
20. **Sessão expirada:** volta para entrar (spec 030, cenário 3).
21. **Repetição:** registrar indicação e anotar conteúdo com o mesmo `Idempotency-Key` devolvem o mesmo registro; conferir duas vezes mantém a primeira conferência (`WHERE situacao = 'aguardando_revisao'`).
22. **Dado inválido:** canal, formato, situação ou tipo de indicador fora da lista → 422 com o campo; link que não é `http(s)` → 422.

### Ferramentas do agente (decisão 007)

23. Decidido: o agente registra a indicação; conteúdo e conferência só a equipe (Thiago, 31/10, seguiu as propostas). Como fica: o agente de Atendimento **registra a indicação** quando o cliente conta quem indicou ("foi a Dona Maria que me passou o número"), com indicador por nome livre e nota interna na conversa; é o "ninguém digita o que o cliente já disse" (`rules/produto.md`) e fecha o ponto cego do cenário 5. Conteúdo e conferência: só a equipe (`x-agente: nao`, a conferência é responsabilidade de pessoa).

## Ficha do lead (o que o clique no indicador abre)

A ficha `LeadDetailModal` tem 7 abas (`LeadDetailModal.tsx:350-377`). Cada uma, com o que o NM 2.0 já faz e a proposta. A 036 registra que o próprio NM ONE trocou esta ficha pelo parecer no funil: "Antes abria uma ficha de sete abas herdada do CRM de vendas — dossiê, Instagram, jornada — e a pessoa saía dali sabendo tudo menos o que dizer" (`FunilVendasPage.tsx:306-312`).

| Aba / peça | Edge function e tabelas | Regra e intenção (sem prompt) | No NM 2.0 | Decisão |
|---|---|---|---|---|
| Dados, status de venda, pós-venda | `leads`, `lead_status_history`, `post_sale_stages`; status "Novo Lead"… "Fechou ✅ / Perdeu ❌" (`src/lib/constants.ts:3-18`) | funil antigo de 7 status, paralelo ao da 036 | contato + etapa da 036 + lead/cliente (015) | não entra; a etapa é a da 036 |
| Análise | `analyze-lead` (`supabase/functions/analyze-lead/index.ts:26-39`): saúde 0-100, sentimento, risco, pontos fortes, próxima ação, pelas 10 últimas mensagens | ler a conversa e propor a próxima ação | parecer da 036 (cenário 23) | não entra; a 036 cobre |
| Dossiê de vendas e BANT | `generate-sales-dossier` (`index.ts:68-111`): perfil DISC, persona, perguntas SPIN, script de abertura, técnicas de fechamento, "gatilhos de urgência"; `SalesScoreBANT.tsx` (orçamento, autoridade) | técnica de venda B2B | — | **não entra**: "gatilho de urgência" e técnica de fechamento contrariam a regra que o NM ONE escreve no parecer (sem urgência forçada, sem mercantilizar, `ia-painel-do-contato/index.ts:52-62`) |
| Instagram | `enrich-instagram`: raspa perfil, posts e stories por RapidAPI (`index.ts:66-203`) e descreve as imagens com modelo | enriquecer o lead com o perfil público | Instagram só pela API oficial (canal da conversa) | **não entra** (Fora): raspagem por API não oficial de perfil de terceiro. Decidido (Thiago, 31/10, seguiu as propostas). |
| Jornada (linha do tempo) | `LeadTimeline.tsx` (mensagens, status, ligações, reuniões) | tudo do lead numa linha | conversa (caixa) + reuniões (006) | não entra (decisão 6) |
| Reuniões e transcrição | `lead_meetings`, `MeetingTranscriptionModal`, Soniox em tempo real pelo microfone (`useMeetingTranscription.ts:4`, `:167`); `get-soniox-token` devolve a chave crua ao navegador (`index.ts:16-25`) | gravar e transcrever reunião | `reunioes` (006); transcrição de áudio é Fase 2 em `features.md` | listar reuniões pela 006; transcrição com spec própria (decisão 9); a chave nunca vai ao navegador |
| Tarefas | `lead_tasks`, `NewTaskModal`, `LeadTasksPanel` | tarefas do lead | — (módulo Tarefas sem spec) | desligado até o módulo Tarefas |
| Agente de vendas (selo e cadência) | `ai-sales-agent` (2.685 linhas), `AIAgentBadge`, `useAISalesAgent`, rpc `get_ai_agent_status_for_lead` | agente que responde, segue cadência e agenda | agentes 018/029, follow-up 028, agenda 006 | **sai** (decisão 015); o estado do agente vem da conversa |
| Ligar, coach, parecer da ligação | `CallContext` (Wavoip), `call_history`, `wavoip_devices`, `sales-coach-analyze` (coach em tempo real), `analyze-sales-call`, `ia-parecer-ligacao` (Whisper + parecer: prometido, documentos, prazos), `sales_playbooks` | atender por telefone com roteiro e parecer | — | **Fora** (telefonia Wavoip, decisão 015); pergunta ao Thiago |
| Vendedores | `useSellers` (`user_roles`, `whatsapp_instances` da UAZAPI) | escolher vendedor | `usuarios` | não entra (equipe é a spec 040) |

## Fora do escopo

- **Telefonia** (Wavoip, `CallContext`, `call_history`, coach, `analyze-sales-call`, `ia-parecer-ligacao`, playbooks): decisão 015. A regra do `ia-parecer-ligacao` (o que foi prometido, documentos pendentes, prazos citados, "a IA propõe, nada vira tarefa sozinho", `index.ts:23-27`) vale para áudio recebido no WhatsApp: Decidido: sim, como spec própria depois da transcrição de áudio (Thiago, 31/10, seguiu as propostas).
- **`ai-sales-agent` e as tabelas `ai_*`, `sales_pipeline_stages`, cadências:** saem (decisão 015). A cadência (`ai_agent_cadence_enrollments`) é follow-up em sequência para lead já em conversa; o NM 2.0 já faz pela 028. Se for usada para disparar a lista, é campanha em massa (Fora).
- **Raspagem do Instagram por RapidAPI** (`enrich-instagram`): API não oficial; perto de prospecção ativa. Decidido: não entra (Thiago, 31/10, seguiu as propostas).
- **Gerador de link rastreável** (`/utm-generator`, `utm_links`): outro módulo (`INDICE.md`).
- **Campanha em massa e prospecção ativa:** nada da parte do marketing cai neles; "Campanha" aqui é só rótulo de origem.
- Qualquer mudança visual, de texto ou de fluxo nas 3 abas.

## Dados

Módulo dono: **marketing** (novo). Nada a migrar (decisão 015). Todas com `tenant_id`, `id uuidv7()`, `UNIQUE (tenant_id, id)`, índice começando por `tenant_id`, FK composta `(tenant_id, x_id)`. As rpc `SECURITY DEFINER` viram queries com `WHERE tenant_id = $sessao`, com o teste "tenant A não lê B".

| Tabela NM 2.0 | Vem de (NM ONE) | Colunas e regras |
|---|---|---|
| `indicacoes` | `indicacoes` | `indicado_contato_id` NOT NULL → `contatos` ON DELETE CASCADE, `UNIQUE (tenant_id, indicado_contato_id)`; `indicador_contato_id` nulo → `contatos` ON DELETE SET NULL; `indicador_nome` 1..120 nulo; CHECK um dos dois; CHECK `indicador_contato_id <> indicado_contato_id`; `tipo_indicador` CHECK (`cliente`, `familiar`, `profissional`, `sindicato`, `outro`), padrão `cliente`; `observacao` ≤ 500; `registrado_por` → `usuarios` nulo (nulo = agente, com `registrado_pelo_agente`); `registrado_em`. Índices `(tenant_id, indicador_contato_id)`, `(tenant_id, registrado_em DESC)` |
| `conteudos_marketing` | `conteudos_marketing` | `titulo` 1..200 NOT NULL; `tema`; `canal` CHECK 7, padrão `instagram`; `formato` CHECK 7, padrão `post`; `situacao` CHECK (`ideia`, `em_producao`, `aguardando_revisao`, `publicado`, `arquivado`), padrão `ideia`; `publicado_em` date; `link`; `roteiro`; `fonte_nome` text nulo (nome da fonte, como `conversas.origem`); `conferido_por` → `usuarios`, `conferido_em`, `observacao_conferencia`; CHECK `situacao <> 'publicado' OR (conferido_em IS NOT NULL AND conferido_por IS NOT NULL)`; `conferido_por <> criado_por` salvo admin fica no código (cenário 16); `criado_por`, `criado_em`, `atualizado_em`. Índice `(tenant_id, situacao, criado_em DESC)` |

- **Origem e ranking** são consultas, não tabelas: uma query agregada cada, sobre `contatos`, `conversas.origem` (nome da fonte, conversa mais antiga do contato), `indicacoes` e `clientes_contatos` (031, "fechou"). A etapa ("parados em Lead novo") vem da função exportada da 036, `funil.SituacaoDosContatos`, nunca da tabela `contatos_funil` (decisão 003, um dono).
- `situacao` guarda `aguardando_revisao` como lá; a tela mostra "Aguardando conferência".
- **Corridas (decisão 003):** indicação por `INSERT … ON CONFLICT (tenant_id, indicado_contato_id) DO NOTHING` (0 linhas → 409); conferir por `UPDATE … WHERE situacao = 'aguardando_revisao'`.

## Contrato

Rotas novas em `contrato/openapi.yaml`, todas `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente`, `x-externos: []`. Toda escrita aceita `Idempotency-Key`. `x-limites` no formato do contrato: `{ rate-limit: "120/min por sessao", corpo-max: 4096 }` nas escritas e `corpo-max: 0` nos GET; listas até 50 por página. Edge function: nenhuma. Job River: nenhum.

| Caso de uso | Rota | Substitui | `x-agente` | Parte |
|---|---|---|---|---|
| Origem dos contatos | `GET /v1/marketing/origem?dias=30\|90\|180\|365` | rpc `origem_dos_contatos` | `nao` (relatório da equipe) | A |
| Ranking de indicadores | `GET /v1/marketing/indicadores?dias=365` | rpc `quem_mais_indica` | `nao` | A |
| Indicações | `GET /v1/indicacoes`, `POST /v1/indicacoes` | `useIndicacoes`, `useRegistrarIndicacao` | `POST`: `{ ferramenta: registrar_indicacao, autonomia: executar, evento: indicacao.registrada.v1 }` (evento só interno, cenário 9) | A |
| Contatos para escolher | `GET /v1/contatos?busca` (existe; `busca` 2..80 obrigatória, até 10) | `useContatos` (500 de uma vez) | já declarado | A |
| Conteúdos | `GET /v1/conteudos-marketing`, `POST`, `PATCH /v1/conteudos-marketing/{id}` (sem `publicado`) | `useConteudos`, `useSalvarConteudo` | `nao` | B |
| Conferir | `POST /v1/conteudos-marketing/{id}/conferir` `{observacao?}` | `useConferirConteudo` | `nao` (responsabilidade de pessoa) | B |

## Front

Em `web/src/features/marketing/` (`api/`, `componentes/`, `index.ts`), rota TanStack Router `/marketing`. `supabase.auth.getUser` e o `useAuth` somem: o autor vem da sessão no servidor.

| NM ONE | Entra como | Quebra |
|---|---|---|
| `src/pages/MarketingPage.tsx` (289) | rota + `aba-origem`, `aba-indicacoes`, `aviso-ponto-cego` | 4 arquivos < 250 |
| `components/marketing/PainelConteudo.tsx` (312) | `painel-conteudo` + `cartao-conteudo` + `conferir-conteudo` | 3 arquivos |
| `RegistrarIndicacao.tsx` (212) | igual, em `kebab-case` | — |
| `useMarketing.ts` (244) | `api/origem.ts`, `api/indicacoes.ts`, `api/conteudos.ts`, `rotulos.ts` | 4 arquivos |
| `LeadDetailModal` e os 28 arquivos que ele puxa | **não entram** nesta spec (ver "Ficha do lead" e decisão 6) | — |
| `PageHeader`, `use-toast` | casca comum da 030/031 | — |

- Menu: "Marketing e Vendas" no ambiente Empresarial, bloco Comercial (spec 032).
- Captura lado a lado com o NM ONE em cada estado, anexada a cada PR (`REGRAS-GROK.md`).

## Riscos

- **Depende da 036 aprovada.** Sem ela, "parados em Lead novo" não tem de onde vir ("fecharam" vem da pasta de cliente, 031, já na main). Mitigação: esta spec só é aprovada depois da 036; 037-A só depois da 036-A mesclada; 037-B não depende e pode ir antes.
- **A origem muda de significado** (UTM lá, `conversas.origem` aqui): os números não batem com o NM ONE, mas lá só há mock.
- **Ficha do lead fora:** o clique no indicador abre o painel do contato da 036 (decisão 6).
- **Reverter:** cada parte é um PR; migration só para frente.

## Valor e medição

- **Trabalho manual que elimina:** o agente registra a indicação que o cliente conta na conversa (cenário 23); ninguém digita.
- **Loop de valor:** contato chega → origem registrada (fonte ou indicação) → ranking mostra quem traz cliente → escritório cuida dessa rede.
- **Hipótese:** com o agente registrando a indicação, o "chegou direto" cai, porque a origem que o cliente diz deixa de se perder.
- **Métrica principal:** % de contatos do período em "Chegou direto".
- **Métricas de proteção:** zero conteúdo publicado sem conferência; teste de tenant passando; zero mensagem enviada por indicação.
- **Eventos (sem dado pessoal):** `indicacao_registrada` (por gente ou agente, tipo), `conteudo_conferido` (canal, formato, dias entre aguardando e conferido).
- **Parte B (conteúdo):** métrica: % de conteúdos publicados com conferência registrada (meta 100%) e dias médios em "Aguardando conferência"; teste: o cenário 14 percorre a tabela de transições e o CHECK de publicado conferido barra o INSERT/UPDATE direto no banco.
- **Linha de base:** primeira medição. **Comparar em:** 30 dias de uso.

## Como medir

Por mês: contatos "Chegou direto" ÷ contatos do período; indicações registradas pelo agente ÷ total de indicações.

## Critérios de aceitação

- Cada cenário de A e B vira teste (Go para regra, corrida e tenant; Vitest + MSW na tela). A regra de origem (2-3) tem teste de tabela, um caso por grupo, mais **dado** um contato com duas conversas de fontes diferentes, **quando** a origem é calculada, **então** vale a mais antiga.
- **Dado** o criador do conteúdo sem papel admin, **quando** confere o próprio, **então** 422; **dado** o admin, **quando** confere o próprio com observação, **então** Publicado e a observação gravada.
- **Dado** cada aba, **quando** a API demora, falha ou volta vazia, **então** aparece o estado carregando, erro ou vazio (cenário 18).
- `pnpm fronteira`, `scripts/trava-front.py` e as travas do CI passam.

## Decisões (os A DEFINIR, resolvidos em 31/10)

Todos decididos pelo Thiago em 31/10, seguindo as propostas.

1. Ranking segue o seletor de período (1) → Decidido: não; tela igual (Thiago, 31/10, seguiu as propostas).
2. O que é "Campanha" no NM 2.0 (3) → Decidido: anúncio de clique para o WhatsApp, quando o dado existir; até lá não aparece (Thiago, 31/10, seguiu as propostas).
3. Quem confere o conteúdo (16) → Decidido: qualquer um menos quem criou; o admin pode conferir o próprio com observação registrada (Thiago, 31/10, seguiu as propostas).
4. Origem e conteúdo ligado à fonte (3, 17) → Decidido: agrupar pelo nome da fonte (`conversas.origem`), vale a conversa mais antiga; conteúdo liga por `fonte_nome`, sem `fonte_de_lead_id` (Thiago, 31/10, seguiu as propostas).
5. Agente registra a indicação (23) → Decidido: sim; conteúdo e conferência só a equipe (Thiago, 31/10, seguiu as propostas).
6. O clique no indicador → Decidido: abre o painel do contato da 036; a ficha de 7 abas não entra (Thiago, 31/10, seguiu as propostas).
7. Dossiê e BANT → Decidido: não entram (Thiago, 31/10, seguiu as propostas).
8. Raspagem do Instagram (Fora) → Decidido: não entra (Thiago, 31/10, seguiu as propostas).
9. Transcrição de reunião (Soniox) → Decidido: spec própria; a chave nunca no navegador (Thiago, 31/10, seguiu as propostas).
10. Telefonia e o parecer de ligação (Fora) → Decidido: fora; a regra do parecer vale depois para áudio do WhatsApp (Thiago, 31/10, seguiu as propostas).
11. "Fecharam" → Decidido: ter pasta de cliente (spec 031) (Thiago, 31/10, seguiu as propostas).
