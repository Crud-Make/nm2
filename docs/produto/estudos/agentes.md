# Estudo: agentes de IA no nm-connect (25/10/2026)

Pedido do Thiago (25/10): "vamos entender o fluxo dos agentes que é o coração do sistema, vamos começar por agentes".
Caminhos relativos ao `Crud-Make/nm-connect`. Motor vivo: `lib/agent-engine/*`; o `workers/ai-response-worker.ts` é
legado morto (`lib/ai/agents/no-ar.ts:36`). Fonte: `consultor-nm-connect` e `consultor-meta`, só leitura.

## Recomendadas (o Thiago escolhe)

1. **Motor do turno** — mensagem chega → agrupa a rajada → vetos baratos → um turno por contato → uma resposta por mensagem → envio idempotente.
2. **Passagem ao humano sem modelo** — pedido de pessoa e opt-out provável detectados antes da IA; avisa o cliente e só depois cala. É a parte C da spec 003.
3. **Vetos antes de enviar (versão advocacia)** — bloqueado, janela de 24 h, promessa de resultado/prazo/honorário, termo interno, fato sem fonte.
4. **Fala separada de operação** — quem fala com o cliente não mexe no CRM; ao fim do turno, o operador preenche ficha, etapa e resumo.
5. **Base de conhecimento do escritório** — a IA consulta (áreas, documentos, honorários de tabela) em vez de inventar.

## O fluxo no nm-connect, em 7 passos

| Passo | O que acontece | Onde |
|---|---|---|
| 1. Entrada | Webhook grava; opt-out inequívoco bloqueia; canal ativo pede um turno | `lib/channels/pos-entrada.ts:135,288,464` |
| 2. Filtro barato | Descarta antes de gastar: org parada, canal desligado, grupo, sem agente publicado, mensagem que não é a última, conversa com humano ou silenciada | `lib/agent-engine/edge/crm/drain.ts:245-423`, `lib/ai/elegibilidade/gate.ts:127` |
| 3. Agrupar | Rajada de 8 s vira um turno; espera áudio virar texto (teto 120 s) | `debounce.ts:76-96`, `drain.ts:470-519` |
| 4. Antes do modelo | Pedido de pessoa e suspeita de opt-out: avisa, cala, passa | `inbound-turn.ts:2573-2670`, `human-handoff.ts:70-90` |
| 5. Turno | Prompt em camadas + histórico (20 msgs / 8000 tokens) + ficha + resumo; o modelo chama ferramentas (até 10 passos) | `inbound-turn.ts:1954,2453,337`, `playbook.ts:1-40` |
| 6. Enviar | Só por `send_message`, atrás de 13 vetos; até 3 bolhas; idempotente por `(job_id, seq)` | `before-send.ts:966-1246`, `edge/crm/send-message.ts:14-26` |
| 7. Fechar | Grava resumo/compromissos; enfileira o operador (ficha, etapa) pelo sistema, nunca pelo modelo | `inbound-turn.ts:5140-5260` |

Falhas: retry 5× com backoff; estouro vira aviso crítico na Central (`queue.ts:307-345`); sem credencial = erro, nunca silêncio (`env.ts:50-58`).

## Todas as funções

| # | Função | Onde | O que faz | Para o escritório | Melhor no NM 2.0 | Reciclar |
|---|---|---|---|---|---|---|
| 1 | Despacho e filtro barato | `pos-entrada.ts:464`, `drain.ts:245-423` | Mensagem pede turno; descarta o que não deve gastar | Cliente respondido sem ninguém olhar | River no lugar do `event_log` do Supabase; os vetos viram consultas do servidor | sim (motor) |
| 2 | Agrupar mensagens seguidas | `debounce.ts:76-96`, `drain.ts:519` | 3 mensagens em 8 s = 1 resposta | Cliente que escreve picado não recebe 3 respostas | Job em hold não aceita carona (7 h de silêncio lá, `debounce.ts:21-34`) | sim (motor) |
| 3 | Esperar mídia virar texto | `drain.ts:470-500` | Áudio transcrito antes de responder | Áudio é o normal do cliente de advocacia | Depende da transcrição (fase 2); sem teste lá | depois da transcrição |
| 4 | Uma resposta por mensagem; descartar resposta velha | `turno-ja-respondido.ts:66,100-163` | Não responde duas vezes; refaz se o cliente escreveu de novo | Evita resposta fora de contexto | Igual; teto de 120 s para não calar | sim (motor) |
| 5 | Envio idempotente | `send-ledger.ts`, `edge/crm/send-message.ts:14-26` | Retry não duplica mensagem | Nada de mensagem repetida ao cliente | Já temos `chave_idempotencia` (migration 0034) | sim (motor) |
| 6 | Passagem por pedido de pessoa | `human-handoff.ts:88`, `inbound-turn.ts:2597` | "Quero falar com o advogado" → avisa e passa | Cliente que pede pessoa nunca fica com robô | Grava `atendimento = aguardando_humano` + motivo (spec 003); cartão da 010 | sim (parte C da 003) |
| 7 | Aviso ao cliente na passagem | `escalacao/aviso-ao-lead.ts:50-170` | 3 variantes por motivo; não promete prazo sem equipe | Cliente sabe que alguém vem | Avisar **antes** de calar (ordem obrigatória, `inbound-turn.ts:2573`) | sim (com a 6) |
| 8 | Ferramenta "passar ao humano" | `inbound-turn.ts:337`, `request_human_handoff` | O modelo passa em assunto sensível | Caso jurídico novo vai para o advogado | É a rota `atribuir`/passar já com `x-agente` (decisão 007) | sim (com a 6) |
| 9 | Opt-out antes do modelo | `opt-out/deteccao.ts:506-524` | Bloqueia ou pausa e pede confirmação | Respeita LGPD | Já é a spec 008 | já na 008 |
| 10 | Hostilidade < 0,3 passa | `workers/ai-sentiment-worker.ts:266,566` | Cliente irritado vai para pessoa | Cliente bravo não discute com robô | Medir hostilidade com o atendimento, não o assunto (processo perdido não é raiva); sem teste lá | depois do motor |
| 11 | Silêncio quando a equipe responde | `escalacao/atendimento-manual.ts:207` | Pessoa respondeu pelo celular → IA cala 60 min | IA não fala por cima do advogado | Na API oficial a equipe responde pela caixa (já vira `humano`); eco do celular só com coexistência | não agora: a caixa já cobre |
| 12 | Comandos `#on`/`#off` | `comando-de-canal.ts:1-45` | Liga/desliga a IA pelo celular | — | Depende de responder pelo celular | não: WAHA/celular |
| 13 | Devolver à IA (3 travas) | `retomada.ts:90`, `devolucao-automatica.ts` | Devolver solta tudo; prazo opcional | Conversa volta ao automático | Já é o "Devolver" da spec 003 (item 27); uma trava só (`atendimento`) | já na 003 |
| 14 | Vetos antes de enviar | `before-send.ts:966-980` | 13 gates com traço por tentativa | Nada de promessa jurídica errada | Versão advocacia: bloqueado, janela 24 h, promessa (resultado, prazo, honorário fora da tabela), termo interno, fato sem fonte; veto volta ao modelo como correção | sim (recomendada 3) |
| 15 | Janela de 24 h | `messaging-window.ts:50` | Fora dela só template | Evita erro 131047 da Meta | Derivada de `ultima_entrada`, nunca guardada (spec 005 já bloqueia) | já na 005 |
| 16 | Pacing, warm-up, spinning | `pacing/engine.ts`, `spinning/engine.ts` | Anti-ban de número | — | Desenho para número não oficial (`capabilities.ts:25-60`: `banRisk` false na Cloud API) | não: WAHA |
| 17 | Atraso humano | `atraso-humano.ts:128` | Espera 1,2-7,5 s antes de enviar | — | Usar o "digitando" oficial da Meta (some em 25 s) | sim, barato (só o digitando) |
| 18 | Turno mudo | `turno-mudo.ts:21-42` | Texto fora de `send_message` pede correção | Cliente não fica sem resposta | Igual | sim (motor) |
| 19 | Fala × operação | `docs/doctrine/separacao-fala-e-operacao.md:6-8` | Quem fala não mexe no CRM | 30% → 0% de vazamento de termo interno (medido lá) | Operador usa as rotas com `x-agente`, nunca envia | sim (recomendada 4) |
| 20 | Resumo, ficha e etapa pela IA | `lead_checkpoints`, `lead-state.ts`, `stage-classifier.ts:148` | Fim do turno grava resumo, compromissos, etapa | Ninguém digita o que o cliente disse (`rules/produto.md`) | Etapa do funil depende da feature 6; lead/cliente já é regra da 015 | sim (com a 19) |
| 21 | Compactação do histórico | `compaction.ts:234` | Conversa longa vira resumo + cauda | Caso longo não estoura o modelo | Igual; só teste indireto lá | sim (motor) |
| 22 | Base de conhecimento | `search-knowledge.ts:42`, `workers/rag-indexer.ts` | IA busca no material (top 5, ≥ 0,40) | Responde área de atuação e documentos sem inventar | pgvector (já na stack); ferramenta some sem material | sim (recomendada 5) |
| 23 | Prompt em camadas | `playbook.ts:1-40` | Plataforma + escritório + campanha, versionados | Cada escritório com sua voz | Camada do nicho em `nicho/advocacia/` | sim (motor) |
| 24 | Horário de atendimento | `janela-de-atendimento.ts:130`, `aviso-fora-do-horario.ts:205` | Fora do horário adia ou avisa | A DEFINIR: IA responde 24 h ou só no expediente? | Lá a tela tinha o campo e ninguém lia | A DEFINIR |
| 25 | Casos humanos | `human-cases.ts:168` | IA pergunta ao humano e retoma | "Vou confirmar com o advogado" sem largar o cliente | Depende do motor e da passagem | depois do motor |
| 26 | Follow-up pelo agente | `schedule-followup.ts:77` | IA agenda o próprio retorno | Zero trabalho manual de follow-up | Feature própria (fase 2); bugs B2/B3 abertos lá | depois do motor |
| 27 | Modo assistido (rascunho) | `reply-drafts.ts:28` | IA sugere, humano aprova | Escritório que ainda não confia | É a autonomia `sugerir` da decisão 007 | depois do motor |
| 28 | Teto de gasto | `orcamento.ts:1-60` | Estourou → passa ao humano | Custo previsível | Igual, nasce desligado | depois do motor |
| 29 | Custo por chamada | `llm_calls`, `custo-da-chamada.ts` | Tokens e centavos por turno | Saber quanto custa cada atendimento | Desde o dia 1 (telemetria, não tela) | sim, barato (com o motor) |
| 30 | Multiagente e roteador | `resolve-turn-agent.ts:464` | Intenção escolhe o agente | — | Um agente por escritório basta agora | não agora |
| 31 | Vários provedores (BYOK) | `edge/llm/run-model-call.ts:701`, `providers.ts:1-60` | 5 provedores, chave por org | — | Provedor é peça nova: decisão escrita (AGENTS.md, regra 7) | A DEFINIR (decisão) |
| 32 | Resposta em áudio | `lib/messaging/voz/` | Áudio responde com áudio | — | — | não agora |
| 33 | Skills, memória da org | `skills.ts:247`, `org-memory.ts` | Playbooks situacionais | — | Parcial lá | não agora |
| 34 | Apresentação como assistente virtual | `before-send.ts:760`, `guardrails/disclosure/template.ts:1-12` | 1ª mensagem se apresenta como robô (opt-in) | A DEFINIR | Instagram exige aviso onde a lei manda (`docs/referencia/meta/instagram/politica-mensagens.md:24-39`) | A DEFINIR |
| 35 | Evolução e judge, Jev | `flywheel/live.ts`, `ai-sentiment-worker.ts:7-13` | Melhoria automática; serviço externo | — | Rascunho lá; Jev é terceiro | não |

## O que o NM 2.0 já tem

`conversas.atendimento` (`ia | aguardando_humano | humano`) e `mensagens.autor` (migration 0031); "Precisa de você" e
"Devolver" (spec 003); cartão da passagem (010); a IA chama o lead por template (011); opt-out antes da IA (008);
janela de 24 h no envio (005); `x-agente` no contrato (decisão 007). **Não existe o módulo `agente`.**

## O que a Meta diz (consultor-meta)

- A regra de 15/01/2026 proíbe IA de uso geral **como produto**; agente que atende clientes do escritório é uso incidental (leitura do texto, a Meta decide). https://www.whatsapp.com/legal/business-solution-terms/
- Dados do WhatsApp não podem treinar modelo (mesma fonte): vale para o provedor de LLM escolhido.
- Resposta dentro da janela voltou a ser cobrada em 01/10/2026; 1.000 grátis por mês por número. https://developers.facebook.com/documentation/business-messaging/whatsapp/pricing
- Instagram: a etiqueta de 7 dias (Human Agent) é só para resposta manual; a IA não pode usá-la (`docs/referencia/meta/instagram/politica-mensagens.md:14-16`).
- "Digitando" oficial: some ao responder ou em 25 s. https://developers.facebook.com/documentation/business-messaging/whatsapp/typing-indicators

## Corrigido no mapa

O mapa dizia "4 gatilhos (… incerteza, assunto crítico)". No motor vivo, incerteza e etapa `requires_human` não
existem (`tests/unit/gates-fixos-so-no-legado.test.ts:1-25`).

## Pegadinhas que custaram bug lá

- Controle na tela sem leitor no código: horário, `confidence_threshold` (`janela-de-atendimento.ts:1-30`).
- Silêncio que "não gruda" (02/09/2026), causa nunca achada (`docs/handoffs/HANDOFF-silencio-retomada-humana-nao-gruda.md`).
- Ninguém provou o ciclo completo com WhatsApp real (`HANDOFF-harness-evolution.md:12`).
- `inbound-turn.ts` tem 5.716 linhas; aqui o limite é 250: o motor nasce em casos de uso.

---

# Parte 2: criação de agentes e papéis (25/10/2026)

Thiago (25/10): "essa parte é a criação de agentes de IA, confere?"; "como é um sistema agêntico, então teremos
agents para diferentes partes do sistema". Fonte: `consultor-nm-connect`, commit 7279c7a. Não lido: upload da base
de conhecimento, telas de skills, memória e evolução.

## Recomendadas (o Thiago escolhe)

1. **Papéis prontos do sistema, escritório só ajusta** — lá, 22 pontos usam modelo e quase todos são fixos no código (`lib/ai/pontos/registro.ts:1-70`); a tela só cria o Conversador, o roteador e os fluxos de follow-up.
2. **Tela "Agente" com versões** — instruções em rascunho, publicar troca a versão de uma vez, a publicada não se edita, reverter clona (`fn_publish_ai_agent_version`, `0592:32-180`; `0051:13-47`).
3. **Publicar só se pode atender** — sem rascunho, sem chave válida ou número fora do ar, o botão diz o primeiro motivo (`bloqueio-de-publicacao.ts:99-125`).
4. **Testar antes de publicar** — o motor real em modo prévia: não envia nem toca contato (`test/route.ts:25-26`), mas gasta token e avisa.
5. **Pausar e modo assistido** — pausar grava só a pausa e a versão segue publicada (`operation.ts:36-45`); assistido = autonomia `sugerir` da decisão 007.

## Papéis de agente no nm-connect

| Papel | Gatilho | Fala com o cliente? | Criado por | No NM 2.0 |
|---|---|---|---|---|
| Conversador | mensagem chega (`drain.ts:1-12`) | sim, só por `send_message` (`inbound-turn.ts:343-345`) | tela | Atendimento (spec 018) |
| Operador | fila depois do resumo, pelo sistema (`inbound-turn.ts:5195-5225`) | não (`operator-turn.ts:5-8`) | seção da mesma tela (`AgentForm.tsx:815-841`) | Operador (spec 018) |
| Roteador de intenção | dentro do turno (`resolve-turn-agent.ts:1-45`) | não | tela | depois: um agente por escritório basta agora |
| Follow-up | relógio ou resposta (`followup-turn.ts:95`) | sim | tela (fluxos, `graph-schema.ts:462-526`) | feature própria, depois do motor |
| Caso humano | humano responde ao caso (`case-reply-turn.ts:1-18`) | sim | fixo | depois do motor |
| Sentimento | mensagem chega (`ai-sentiment-worker.ts:1-20`) | não | fixo, limiar na tela | depois do motor |
| Classificador de etapa | dentro do turno (`stage-classifier.ts:1-30`) | não | fixo | com o funil (feature 6) |
| Barreiras (promessa, fato, manipulação) | antes de enviar (`lista-de-conferencia.ts:148-232`) | não | fixo | vetos da spec 018 |
| Memória (resumo, compactação) | dentro do turno (`compaction.ts:1-28`) | não | fixo | spec 018 |
| Mídia (transcrição, visão) | `media.derive_requested` | não | fixo | fase 2 (transcrição) |
| 1ª mensagem do lead | automação (`abordagem-de-formulario.ts:1-30`) | escreve, não envia | instrução na automação | spec 011 usa template; IA depois |
| Rascunho assistido | `draft-reply.ts:1-8` | só após aprovação | fixo | autonomia `sugerir` |
| Flywheel (julgar e aprender) | cron (`main.ts:374-382`) | não | fixo, aplicar exige admin | não agora |
| Voz, campanha, propostas, legado | — | — | — | não: fora do produto |

Como se falavam: fila (`queue.ts:19-27`), evento (`event_log`) e chamada direta no turno. No NM 2.0: River e os
eventos da decisão 001; as ferramentas são as rotas com `x-agente` (decisão 007).

## Funções da tela de criação

| # | Função | Onde | Para o escritório | Melhor no NM 2.0 | Reciclar |
|---|---|---|---|---|---|
| 1 | Instruções (prompt) 10-20.000 caracteres | `AgentForm.tsx:1162-1210`, `validation.ts:114` | O agente fala como o escritório | Mesma régua no cliente e no servidor (bug lá, `AgentForm.tsx:482-489`) | sim |
| 2 | Versões: rascunho, publicar, histórico, reverter | `_actions.ts:110-711`, `0051:13-47` | Mudar sem quebrar o que atende | Publicar numa transação; reverter = clonar e publicar | sim |
| 3 | Bloqueio de publicação | `bloqueio-de-publicacao.ts:99-125`, `0592:70-156` | Nada de agente "no ar" que não responde | Status do canal Meta (007) no lugar do `WORKING` do WAHA | sim |
| 4 | Painel de teste | `TestPanel.tsx`, `sandbox.ts:5-47` | Ver a resposta antes de ligar | Mostrar tokens e custo de verdade (lá ficavam zerados, `test/route.ts:205-210`) | sim |
| 5 | Pausar | `operation.ts:36-45`, `pause/route.ts` | Desligar na hora | Já é o `ligado` da 018 | sim |
| 6 | Modo assistido | `AgentOperation.tsx:34-50`, `0227:47-67` | Escritório que ainda não confia | Autonomia `sugerir` (decisão 007) | depois do motor |
| 7 | Passar para pessoa: palavras e chave jurídica | `AgentForm.tsx:1302-1352` | O escritório decide o que é assunto de advogado | Lista do nicho advocacia pronta, escritório acrescenta | sim, barato |
| 8 | Freios: passos, tokens, custo, histórico, rajada | `AgentForm.tsx:1049-1130`, `validation.ts:168-209` | — | Valores fixos da spec 018, sem tela | não: padrão no servidor |
| 9 | Provedor, modelo, chave | `AgentForm.tsx:901-960` | — | Claude decidido (Thiago, 25/10); sem chave por escritório | não |
| 10 | Escolher ferramentas (até 27) | `ToolPicker.tsx`, `selecao-por-pacote.ts:83` | — | Ferramentas vêm do papel e da autonomia no contrato | não: o contrato decide |
| 11 | Ligar ao número | `AgentForm.tsx:972-1045` | — | Um agente por escritório atende todos os canais | não agora |
| 12 | Materiais e funis | `BasesDoAgente.tsx`, `FunisDoAgente.tsx` | Responder com o material do escritório | Com a base de conhecimento e o funil | depois |
| 13 | Horário (gatilho) | `TriggerEditor.tsx:59-276` | — | 24 h (Thiago, 25/10) | não |
| 14 | `ignore_groups`, `keyword_regex`, `concurrency`, `events` | `TriggerEditor.tsx`, `validation.ts:28-54` | — | **Controles sem leitor no código** (`cron/agent-dispatcher/route.ts:2-9`) | não: decorativo |
| 15 | Limiar de sentimento | `LimiarDeSentimento.tsx:36-115` | Relato do problema não vira "irritado" | Com o papel sentimento | depois |
| 16 | Duplicar, arquivar, vários agentes, roteador | `duplicate.ts:72-116`, `routers/` | — | Um agente por escritório | não agora |
| 17 | Comandos `#on/#off` | `ComandosDoCelular.tsx:29-84` | — | WAHA | não |
| 18 | Propostas do flywheel | `apply-proposal.ts:159-163` | — | Rascunho lá | não |
| 19 | Onboarding com agente pronto | `createDefaultAgent.ts:40-220` | Escritório atende no 1º dia | Instruções do nicho advocacia em `nicho/advocacia/` | sim |

Permissão lá: só admin cria, edita e publica; manager vê (`_actions.ts:48-57`, `[id]/page.tsx:57-72`).
Auditoria lá era `void` (falha silenciosa): aqui, evento versionado na mesma transação (decisão 006).

# Parte 3: o que falta na configuração dos agentes (25/10/2026)

Thiago (25/10): "a stack do agent do nm connect tem varias funcoes pra configura os agentes como podemos melhorar".
Ponto de partida: no NM 2.0 já estão na main os papéis prontos, versões, publicar só se pode atender, testar antes e
palavras do escritório (spec 018 partes 1 e 2, PRs #111 e #121); aprovadas e não feitas: agentes por área (020) e
consulta à equipe (021, o "caso humano" do item 25). Fonte: `consultor-nm-connect`, commit 7279c7a; caminhos relativos ao nm-connect.

## Recomendadas (o Thiago escolhe)

1. **Base de conhecimento do escritório** (itens 36-50): o agente responde com o material do escritório (áreas de atuação, documentos para cada caso, tabela de honorários) em vez de passar ao advogado. Já é a spec 022 com a decisão 012 (embedding OpenAI), aprovadas em 25/10 e em implementação noutra sessão.
2. **Ver por que o agente disse aquilo** (itens 73-75): lista dos turnos com o traço (ferramentas, vetos, custo) e a diferença entre versões; o `turnos_agente` já grava tudo, falta a tela de supervisão.
3. **Teto de gasto por escritório** (itens 62-63): avisar e depois bloquear, com carência; estourou, a conversa passa à equipe com o motivo; os vetos não param por falta de saldo.
4. **Modo assistido com prazo** (itens 58-61): o agente escreve, a equipe aprova e envia; lá o rascunho não tinha prazo e a janela de 24 h fechava calada (item 60): aqui o prazo nasce da janela.
5. **Tirar o travessão longo antes de enviar** (item 70): troca "—" por vírgula no servidor, sem botão; é a assinatura mais comum de texto de IA.

## Corrigido nas partes 1 e 2

- Item 24 (horário): o motor vivo lê o horário (`lib/agent-engine/agent/janela-de-atendimento.ts:1-40`, `inbound-turn.ts:2240-2290`); o controle sem leitor era o do dispatcher legado. No NM 2.0 segue 24 h (Thiago, 25/10).
- Item 14: certo; os controles sem leitor só são lidos no legado (`lib/ai/dispatcher/triggers.ts`) e a tela ainda os mostra (`TriggerEditor.tsx:137-181`).
- Item 18 (propostas): o ciclo juiz, destilador e aplicar roda por padrão a cada 6 h (item 55); só julga uma dimensão.
- `confidence_threshold` saiu do schema (`lib/ai/guardrails-schema.ts:122-128`); segue como chave morta no banco (migration `0097:18-22`).

Não existe lá (grep em `lib`, `app`, `components`, `workers`): mensagem de boas-vindas do agente, exemplos de conversa,
variáveis no prompt, persona ou idioma por agente, transferência por área, tela de métricas por agente.

## Funções que faltavam

| # | Função | Onde | O que faz | Para o escritório | Melhor no NM 2.0 | Reciclar |
|---|---|---|---|---|---|---|
| 36 | Tipos de material | `lib/ai/rag/tipos-de-fonte.ts:56-87` | FAQ, documento, conversas, catálogo | Perguntas frequentes e documentos do escritório | Só FAQ e documento; catálogo não é de advocacia | sim (recomendada 1) |
| 37 | Upload de arquivo | `knowledge/sources/upload/route.ts:45,111-179`, `rag/ingest/documento.ts:39` | PDF, MD, TXT, CSV até 20 MB; recusa o ilegível na hora | Subir o material sem ajuda | Reaproveitar a extração e o OCR do MinutoNM (spec 019); lá não havia OCR | sim (com a 1) |
| 38 | Texto colado (FAQ) | `sources/route.ts:~235-300`, `rag/ingest/faq.ts:1-45` | Pares pergunta e resposta | Escrever as respostas que o advogado repete | Igual | sim (com a 1) |
| 39 | Limite do CSV | `rag/extractors/csv.ts:38,59-62` | Até 2.000 linhas | — | Só se houver CSV; tabela de honorários cabe em FAQ | depois |
| 40 | Cortar em trechos | `rag/chunker.ts:28-84` | 1500 caracteres, sobreposição 200 | — | Juntar parágrafos curtos e não quebrar "R$ 1.500,00" (2 bugs abertos lá, `chunker.ts:44-47,67-80`); com teste | sim (com a 1) |
| 41 | Indexação com versão | `workers/rag-indexer.ts:330-490,560-680` | Versão nova só ativa se todos os trechos gravaram | Material novo nunca derruba o que funciona | Job do River na transação do material (decisão 003) | sim (com a 1) |
| 42 | Pular o que não mudou | `rag-indexer.ts:384-406` | Hash + modelo de embedding | Não gasta à toa | Igual | sim (com a 1) |
| 43 | Sem chave de embedding é estado | `rag-indexer.ts:20-31,150-180` | Material fica "sem credencial", aviso na Central, tenta em 1 h | Ninguém acha que o agente leu o que não leu | Aviso da 013; **embedding exige provedor que não é o Claude**: decisão nova | sim (decisão antes) |
| 44 | Escolher provedor de embedding | `knowledge/provedor/route.ts:1-170` | OpenAI ou Google por organização | — | Um provedor só, escolhido na decisão | não: decisão fixa |
| 45 | Busca como ferramenta | `inbound-turn.ts:438-449,3411-3449`, `search-knowledge.ts:42-180` | O modelo busca antes de responder; sem material a ferramenta some | Resposta com fonte, sem inventar | Ferramenta `buscar_material` com `x-agente`; erro vira instrução ao modelo | sim (com a 1) |
| 46 | Limiar e top-K | `guardrails-schema.ts:120-121`, migration `0097:3-12` | 5 trechos, corte 0,40 (medido em OpenAI pt-BR) | — | Padrão no servidor, remedir com o modelo escolhido | sim (sem tela) |
| 47 | Registro das buscas | `search-knowledge.ts:121-150`, migration `0086` | Acertos, nota e limiar por busca | Saber se falta material ou o corte está apertado | Entra no traço do turno (recomendada 2) | sim (com a 1) |
| 48 | Atendente pergunta ao acervo | `knowledge/busca/route.ts:40-215`, `AcervoSearch.tsx` | Mesma busca da IA, na caixa | Advogado acha o material sem procurar pasta | Mesma rota da ferramenta; limite por minuto | depois da 1 |
| 49 | Materiais por agente | `BasesDoAgente.tsx:55-200`, `validation.ts:263` | Cada versão marca o que lê | Área trabalhista não lê o material da família | Com a 020: cada área marca o seu | depois da 020 |
| 50 | Tela "o que o agente sabe" | `sources/_client.tsx:79-143`, `KnowledgeSourceCard.tsx:125-227` | Estado, trechos, por que não entrou, ver o que leu | Conferir sem abrir banco | Igual | sim (com a 1) |
| 51 | Conversas anteriores no acervo | `rag/ingest/conversations.ts:1-50`, `cron/kb-conversations-batch/route.ts` | Conversa resolvida vira material, anonimizada | A DEFINIR: sigilo profissional | Só com decisão do Thiago | A DEFINIR |
| 52 | Skills por palavra-chave | `agent/skills.ts:35-330` | Procedimento entra no prompt quando a palavra aparece | — | As áreas da 020 já separam as instruções; lá "dia" casava em "media" (`skills.ts:247-263`) | não agora |
| 53 | Telas e pacotes de skills | `ai/skills/_client.tsx:56-293`, `lib/ai/skills/package.ts:30-190` | Catálogo, `.zip`, histórico | — | Marketplace e pacote | não |
| 54 | Memória da organização | `agent/org-memory.ts:1-66`, `lib/mcp/tools/evolucao.ts:161-215` | Documento e aprendizados em todo turno | — | Sem teto e o Operador grava sem aprovação (envenenamento): se vier, nasce pendente e com teto | depois |
| 55 | Evolução (juiz e destilador) | `flywheel/live.ts:25-262`, `agent-engine/env.ts:263-266` | Julga turnos a cada 6 h e propõe regra | — | Liga sozinho e manda conversa do cliente ao modelo sem o dono pedir | não |
| 56 | Aplicar proposta | `lib/ai/apply-proposal.ts:1-175` | Proposta vira versão nova | — | Depende da 55; bullets acumulam sem limite | não |
| 57 | Painel de evolução | `ai/evolution/_client.tsx:419-547` | Observabilidade | — | A recomendada 2 cobre | não |
| 58 | Modo assistido | `AgentOperation.tsx:34-50`, `inbound-turn.ts:2163-2208`, `reply-drafts.ts:28-127` | Turno gera rascunho e para; opt-out e pedido de pessoa rodam antes | Escritório que ainda não confia | Autonomia `sugerir` (decisão 007); detecções antes do rascunho (bug #1648 lá) | sim (recomendada 4) |
| 59 | Aprovar rascunho na conversa | `ReplyReviewPanel.tsx:36-185`, migration `0227:107-130` | Editar, aprovar e enviar ou rejeitar; obsoleto se o contexto mudou | Revisar em um clique | Envio aprovado passa pelos vetos; obsoleto por revisão | sim (com a 4) |
| 60 | Prazo do rascunho | `0227:47-88` | **Não existe**: a janela de 24 h fecha calada | Cliente sem resposta | Prazo derivado da janela, aviso na Central antes de fechar | sim (com a 4) |
| 61 | Pausar × assistido | `AgentOperation.tsx:42-57`, `inbound-turn.ts:2208` | Pausado e assistido ainda gera rascunho (ambíguo) | — | Desligado não gera nada | sim (com a 4) |
| 62 | Teto de gasto em degraus | `edge/llm/orcamento.ts:41-271`, `ai/budget/route.ts:50-190` | Desligado → avisar → bloquear, carência de 72 h, aviso aos 80 % | Custo previsível (a IA vem na assinatura, decisão 010) | Igual; vetos isentos; só admin | sim (recomendada 3) |
| 63 | Bloqueio do teto | `orcamento.ts:93-122` | Conversa passa à equipe com o motivo; subir o teto não devolve as paradas | Ninguém fica sem resposta calado | Igual, com o texto honesto | sim (com a 3) |
| 64 | Limiar de sentimento | `LimiarDeSentimento.tsx:20-110`, `ai-sentiment-worker.ts:266-590` | Hostilidade com o atendimento passa à pessoa | Cliente bravo não discute com robô | Lá a config fora da versão invalidava o atendimento em curso: aqui, dentro da versão | depois do item 10 |
| 65 | Horário de atendimento | `janela-de-atendimento.ts:1-60` | Fora do horário adia o turno | — | 24 h (Thiago, 25/10) | não |
| 66 | Aviso fora do horário | `aviso-fora-do-horario.ts:1-102` | Uma vez por contato por período fechado | A DEFINIR: avisar que o advogado responde no próximo dia útil? | Só dentro da janela de 24 h | A DEFINIR |
| 67 | Janela do follow-up | `FollowupWindowEditor.tsx`, `followup-turn.ts:515-545` | Envio proativo só no horário | — | Com o follow-up pelo agente | depois |
| 68 | Resposta em áudio | `RespostaEmAudio.tsx`, `inbound-turn.ts:2955-2990` | Áudio responde com áudio | — | — | não agora |
| 69 | Várias mensagens curtas | `AgentForm.tsx:1207-1255` | Bolhas de 80-4000 caracteres | — | Freio fixo (até 3 mensagens, spec 018) | não: padrão no servidor |
| 70 | Trocar travessão por vírgula | `guardrails/ajustes-de-estilo-da-org.ts` | "—" vira "," antes de enviar | Mensagem sem cara de robô | Sempre ligado, no servidor, sem tela | sim, barato (recomendada 5) |
| 71 | Painel de segurança | `PainelDeSeguranca.tsx:1-170`, `guardrails/lista-de-conferencia.ts:85-232` | Liga e desliga as conferências por modelo | — | Vetos fixos da spec 018; nenhum botão desliga veto | não |
| 72 | Painel do Operador | `PainelDoOperador.tsx`, `validation.ts:215-233` | Liga, escolhe modelo e mostra "organizou X de Y" | Ver se a ficha está sendo preenchida | A métrica entra na recomendada 2; modelo e ferramentas fixos | sim (só a métrica) |
| 73 | Aba Capacidades | `lib/ai/agents/uso-de-capacidades.ts:30-120` | Uso e falha de cada ferramenta | Ver ferramenta que só falha | Com a recomendada 2 | sim (com a 2) |
| 74 | Execuções e diff de versões | `RunsTable.tsx`, `RunDetailDrawer.tsx`, `VersionDiff.tsx` | Traço de cada execução e diferença entre versões | "Por que o agente disse isso?" | Lê `turnos_agente` e `versoes_agente`, que já existem | sim (recomendada 2) |
| 75 | Uso e custo | `ai/usage/_client.tsx:79-161` | Custo por turno, % que passou à pessoa | Custo por conversa (métrica da spec 018) | Com a 2 | sim (com a 2) |
| 76 | Prioridade entre agentes | `AgentForm.tsx:851-890` | Ordem quando dois podem atender | — | A 020 roteia por área | não |
| 77 | Recuperação do legado | `LegacyRecovery.tsx`, migration `0227:170-198` | Migração de agente antigo | — | Legado de lá | não |

## Pegadinhas para não repetir

- Embedding medido com um modelo não vale para outro: o 0,40 é do OpenAI em FAQ pt-BR (`0097:3-12`).
- Memória e aprendizados sem teto entram em todo turno (`org-memory.ts:55-66`); entrada vinda do agente sem aprovação.
- Config salva fora da versão invalidava rascunho e turno em curso (`0227:10-11`, `operation.ts:36-45`).
- Catálogo provavelmente substitui o produto anterior a cada sincronização (`version.ts:146-191`): inferido, não provado.
