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
