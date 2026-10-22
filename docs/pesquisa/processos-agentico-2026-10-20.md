# CRM War Room: Processos (20/10/2026)

> Foco: a feature **Processos** do NM Connect, desenhada como **arquitetura agêntica modular e interligada**.
> O raio-X vem do grafo do projeto (estado em 20/10/2026). As afirmações de mercado e da Meta trazem link e data. O que não tem link está marcado como **hipótese**.

## 1. Resumo em 5 linhas

1. Nenhum concorrente junta as três coisas: **andamento aprovado pelo advogado**, **entregue pelo WhatsApp oficial do próprio escritório** e **com conferência de quem pergunta** (telefone + CPF). Easyjur e Chat Jurídico respondem no WhatsApp, mas miram escritório pequeno e não mostram aprovação. Legal One, Themis e CPJ monitoram bem, mas não falam com o cliente.
2. A fonte grátis e oficial das intimações é a **API do DJEN (Comunica)**: consulta por OAB, texto integral, D+0/D+1, sem login. Ela substitui a ideia de ler o Hotmail.
3. A arquitetura certa é um **pipeline de poucos agentes pequenos, ligados por eventos**, com o **andamento como máquina de estados no banco**. Enxame de agentes custa cerca de 15× mais tokens e acumula erro.
4. O advogado continua no fluxo, mas reduzido a **um toque de aprovação**. Isso é exigência da OAB (Rec. CFOAB 001/2024) e é o que nos diferencia, não um gargalo.
5. Custo da Meta desprezível no começo: 1.000 respostas grátis por número/mês, R$ 0,035 por resposta ou aviso de utilidade depois disso. O custo real é o do LLM, que já tem teto mensal.

## 2. Taxa de autonomia

Ciclo de um andamento: chega do tribunal → alguém lê → traduz → aprova → avisa o cliente → responde quando o cliente pergunta.

| Etapa | Hoje | Depois do top 5 |
|---|---|---|
| Captar a movimentação | humano (nada ligado) | **agente** (Monitor DJEN) |
| Ler e rascunhar em linguagem simples | humano | **agente** (Redator) |
| Conferir afirmações e linguagem jurídica | humano | **agente** (Supervisor) |
| Aprovar | humano | humano, **1 toque** (obrigatório) |
| Avisar o cliente | humano | **agente** (Notificador) |
| Responder quando o cliente pergunta | código pronto (#19, #20, #22), **base não aplicada** | **agente** (Atendente) |

- **Autonomia hoje:** ~0% em produção. Nada roda ponta a ponta: a base de processos não foi aplicada em lugar nenhum.
- **Meta depois do top 5:** 5 de 6 etapas sem humano. A sexta, a aprovação, fica em cerca de 10 segundos por andamento.

## 3. Arquitetura: Processos modular e interligado

### Máquina de estados do andamento (fonte da verdade, no banco)

```
recebido ──(Redator ok)──> rascunhado ──(Supervisor ok)──> em_revisao
   │                           │                               ├─(advogado aprova)─> aprovado ─(Notificador)─> notificado
   │(irrelevante p/ cliente)   │(confiança baixa / falha)      └─(advogado edita/recusa)─> rascunhado
   v                           v
arquivado                   excecao ──(humano resolve)──> rascunhado | arquivado
qualquer estado ──(kill switch / teto de gasto)──> pausado
```

- A transição é validada no banco: uma função SQL e um CHECK definem quais transições são permitidas. O LLM só **propõe** uma transição da lista permitida para o estado atual.
- `aprovado` grava quem aprovou, quando e o **hash do texto**. Se o texto mudar depois da aprovação, o envio é bloqueado.

### Agentes (cada um é um módulo com objetivo, tools tipadas, métrica e interruptor próprios)

| Agente | Gatilho (evento) | Emite | Tools | Métrica |
|---|---|---|---|---|
| **Monitor** (quase sem LLM) | cron diário por OAB do escritório | `movimentacao.recebida` | `djen_buscar_comunicacoes`, `upsert_movimentacao` (idempotente por `hash` do DJEN) | latência de detecção; duplicatas = 0 |
| **Redator** | `movimentacao.recebida` | `rascunho.criado` | só leitura: processo, movimentação | % aprovado sem edição |
| **Supervisor** | `rascunho.criado` | `rascunho.verificado` / `rascunho.excecao` | `get_evidencias`; regras da trava jurídica | afirmação sem fonte = 0 |
| **Notificador** | `andamento.aprovado` | `notificacao.enviada` | `send_template` (utility), via `before_send` | entrega; opt-out respeitado |
| **Atendente** (o agente de WhatsApp que já existe) | mensagem do cliente | `consulta.respondida` / `consulta.escalada` | `crm_confirm_customer_identity`, `crm_query_external_data` (escopo da sessão) | grounding; escalonamento correto |
| **Analista** (fora do caminho crítico) | todos os eventos | relatório ao dono | leitura agregada | custo por andamento entregue |

### Regras de interligação (o que torna o desenho robusto)

- **Eventos no `event_log` que já existe**, com contrato tipado: `{id, type, version, organization_id, processo_id, andamento_id, causation_id, correlation_id, idempotency_key, payload}`. Cada consumidor registra `(consumer, event_id)` como processado.
- **Outbox:** estado e evento gravados no mesmo commit. Um **sweeper** manda para `excecao` todo andamento parado além do prazo, o que evita eventos órfãos. Nenhum agente reage a evento que ele mesmo emitiu, o que evita loops.
- **Trifecta letal quebrada:** o Monitor e o Redator leem texto não confiável (intimação, que pode ter instrução maliciosa) e **não têm tool de envio**. O Notificador e o Atendente enviam, mas **só a partir de dado estruturado e aprovado**.
- **Grounding:** o Redator devolve `{texto, afirmacoes:[{frase, evidencia_id}]}`, e código determinístico confere que cada evidência existe e é do mesmo processo e organização. O Atendente segue a regra do Dr. Pablo (20/10/2026): **só fala o que está no banco**; o resto vai para humano.
- **Sistema vivo:** cada agente entra no catálogo de tools, no mapa `docs/architecture/*.architecture.json` com ≥2 arestas, respeita setor e papel e passa pelas travas (DoD 13 e camada NM).

## 4. Top 5 features

| # | Feature | Impacto | Frequência | Urgência | Autonomia | Esforço⁻¹ | Risco⁻¹ | Demo | Classe |
|---|---|---|---|---|---|---|---|---|---|
| 1 | Atendente de processos no WhatsApp | 9 | 10 | 10 | 9 | 7 | 7 | 10 | **S** |
| 2 | Monitor DJEN | 9 | 10 | 8 | 10 | 8 | 8 | 8 | **S** |
| 3 | Redator + Supervisor | 8 | 10 | 7 | 8 | 6 | 6 | 9 | **A** |
| 4 | Aprovação de 1 toque | 8 | 10 | 8 | 7 | 8 | 9 | 8 | **A** |
| 5 | Aviso proativo | 8 | 8 | 6 | 9 | 7 | 7 | 9 | **A** |

### F1. Atendente de processos no WhatsApp (consulta segura)

- **Dor:** o cliente liga a cada movimentação, até por ato ordinatório ([Jus.com.br](https://jus.com.br/artigos/74949/a-advocacia-e-andamento-processual)). Há vagas de estagiário só para isso ([BNE BH](https://www.bne.com.br/vaga-de-emprego-na-area-administrativo-em-belo-horizonte-mg/estagiario/5939501), [BNE GO](https://www.bne.com.br/vaga-de-emprego-na-area-administrativo-em-aguas-lindas-de-goias-go/estagiario/5854994)).
- **Trabalho eliminado:** **hipótese:** 20 a 40 h/semana num escritório grande, cerca de 1 estagiário por 800 processos.
- **O que existe:** schema da base (#19, #20), trava do CPF (#22) e a tool `crm_query_external_data`.
- **O que falta:**
  - aplicar a base num Supabase separado, com dados fictícios;
  - 9º dígito no filtro de telefone (E2);
  - **BSUID**: a Meta já manda `wa_id` vazio para quem adota username, e hoje o NM Connect descarta essas mensagens em silêncio ([BSUID](https://developers.facebook.com/documentation/business-messaging/whatsapp/business-scoped-user-ids), 15/09/2026);
  - persona humanizada;
  - grounding "só o banco";
  - resposta em áudio (em construção na branch `nm/resposta-em-audio`).
- **Eval:** cliente certo + CPF certo recebe só o próprio andamento aprovado. Outro número ou 3 CPFs errados não recebem nenhum dado e a conversa vai para humano. Vazamento entre clientes = 0 com pass^k.
- **Esforço:** 4–5 dias.
- **Arquivos:** `infra/nm-processos/*`, `lib/channels/meta/webhook.ts:294`, `lib/mcp/tools/dados-externos.ts`, persona do agente.
- **Demo (30 s):** "Qual o andamento do meu processo?" → a IA pede os 3 dígitos → responde com o andamento aprovado, em áudio se o cliente mandou áudio.

### F2. Monitor DJEN (Captador de movimentações)

- **Dor:**
  - controladoria lendo andamento e mantendo planilha ([Infojobs](https://www.infojobs.com.br/vaga-de-assistente-controladoria-juridica-em-paraiba__11681442.aspx));
  - prazo correndo pela publicação no DJEN desde 16/05/2025 ([Jus.com.br](https://jus.com.br/artigos/113893/nova-contagem-de-prazos-o-que-muda-com-o-djen-e-o-domicilio-judicial-eletronico));
  - concorrente que não notificou e fez perder prazo ([Reclame Aqui ADVBOX](https://www.reclameaqui.com.br/adv-box/falha-na-notificacao-de-processos-e-descaso-do-suporte-da-advbox-geram-prejuizo-e-exigencia-de-cancelamento-e-devolucao-de-valores_QY1KT461uv-yn5tx/)).
- **Trabalho eliminado:** **hipótese:** 10 a 20 h/semana de triagem, mais a pessoa da planilha.
- **Como:**
  - um job diário chama `GET comunicaapi.pje.jus.br/api/v1/comunicacao` por `numeroOab`+`ufOab`;
  - a deduplicação usa o `hash`, que também é a chave natural;
  - o que for reconhecido vira `recebido`, ligado ao processo pelo número CNJ; o resto vai para "a conferir";
  - respeitar o limite por IP (`x-ratelimit-limit: 20`; depois de um 429, esperar 1 min).

  Fontes: [spec v1.0.4](https://comunicaapi.pje.jus.br/swagger/djen.yml), atualizada em 04/03/2026, e teste real feito em 20/10/2026.
- **Guardrails:** o texto do DJEN é não confiável e não vai para nenhum agente que tenha tool de envio.
- **Eval:** 30 dias de DJEN real de uma OAB do escritório, com 0 duplicata e 0 perda contra conferência manual.
- **Esforço:** 3 dias. Ligar à base de processos (`escritorio.movimentacoes`) e ao `event_log`.
- **Demo:** "esta intimação saiu hoje de manhã no DJEN; ninguém digitou nada".

### F3. Redator + Supervisor (rascunho com evidência)

- **Dor:** traduzir juridiquês leva tempo. O concorrente que faz isso limita a cota a 5–40 traduções/mês e entrega por e-mail ([Aurum preços](https://www.aurum.com.br/astrea/planos-e-precos/)).
- **Como:**
  - o Redator produz texto + afirmações com `evidencia_id`;
  - o Supervisor usa outro prompt ou modelo e aplica a trava jurídica (parecer, promessa de êxito, valor, prazo fatal): só fato vindo da movimentação passa;
  - confiança baixa leva a `excecao`.
- **Eval:** casos de ouro por tipo de movimentação. Mede afirmação sem fonte = 0 e % de rascunhos aprovados sem edição.
- **Esforço:** 4 dias.
- **Arquivos:** novo módulo em `lib/` + `lib/agent-engine/guardrails/` (molde de `afirmacao-clinica.ts`).

### F4. Aprovação de 1 toque

- **Dor:** se aprovar dá trabalho, ninguém aprova e o cliente fica sem notícia. Isso vira reclamação e caso no Tribunal de Ética (TED) da OAB ([Reclame Aqui](https://www.reclameaqui.com.br/almeida-e-ferreira-almeida-sociedade-de-advogados/falta-de-transparencia-e-descaso-do-escritorio-de-advocacia-com-andamento-do-processo-e-informacoes_bbA6f9ey8DhRbIwz/)).
- **Como:**
  - o rascunho chega ao **WhatsApp do advogado** responsável, reaproveitando o "Aviso no WhatsApp" (`/app/ai/cases/avisos`) que já existe, com botões "Aprovar" e "Editar";
  - o mesmo item aparece na ficha do cliente;
  - a aprovação grava o hash.
- **Eval:** sem aprovação gravada, nenhum envio ao cliente (catraca de teste).
- **Esforço:** 3 dias.

### F5. Aviso proativo ("seu processo teve uma atualização")

- **Como:**
  - template **utility**, 100% sem conteúdo promocional, com botão quick reply **"Ver andamento"**. O toque abre a janela de 24 h, e aí o Atendente (F1) responde depois do CPF. Assim o andamento não vai dentro do template, o que preserva o sigilo;
  - opt-in gravado no contrato de honorários (data, canal, texto, categoria);
  - custo de R$ 0,035 por aviso.

  Fontes: [categorização](https://developers.facebook.com/documentation/business-messaging/whatsapp/templates/template-categorization), 15/09/2026; [preços](https://developers.facebook.com/documentation/business-messaging/whatsapp/pricing), 30/09/2026.
- **Armadilha:** misturar o aviso com oferta faz a Meta reclassificar o template como marketing (R$ 0,32 por mensagem) e pode render punição.
- **Esforço:** 2 dias + aprovação do template pela Meta.

## 5. Arma de demo: o Loop de Ouro jurídico (1 minuto)

1. A intimação de um processo de teste aparece no DJEN, e o Monitor pega a publicação sozinho.
2. O celular do advogado recebe: "Novo andamento do processo do João. Rascunho: *…*. [Aprovar] [Editar]". Toque em **Aprovar**.
3. O celular do "cliente" recebe o aviso utility e toca em **Ver andamento**.
4. A IA pede os 3 últimos dígitos do CPF. O cliente responde **por áudio**.
5. A IA responde **em áudio**, só com o texto aprovado.
6. Abrir a trilha do andamento: recebido → rascunhado → verificado → aprovado (quem e quando) → notificado → consultado. Cada passo mostra o custo.
7. Fechamento: *"ninguém copiou nada do tribunal, e o advogado gastou um toque."*

**Pré-requisitos:**
- número de teste ligado (passos 1–7 da integração Meta);
- template utility aprovado;
- base aplicada com dados fictícios;
- processo de demonstração com publicação no DJEN.

**Hipótese:** usar um processo do próprio escritório, sem dado de terceiros.

## 6. Checklist de fundações (antes de qualquer demo)

| Fundação | Estado | Ação |
|---|---|---|
| Fila/eventos (`event_log` + workers) | presente | contrato tipado dos eventos de Processos |
| Máquina de estados do andamento | **ausente** | tabela de estados + função de transição + CHECK |
| Auditoria (`llm_calls`, `before_send_traces`, `api_audit_log`) | presente | ligar `correlation_id` do andamento |
| Trava do CPF | presente (#22), **sem prova contra banco real** | aplicar a base e testar pela tela |
| Trava jurídica | **ausente** | F3 |
| Grounding "só o banco" | parcial (a conferência de fato existe, mas é fail-open) | fail-closed no Atendente de processos |
| Evals | **ausente** | roteiro adversarial + casos de ouro |
| Teto de gasto | presente (mensal por organização, `/app/ai/usage`) | definir o valor; **hipótese:** orçamento por cliente depois |
| Kill switch | parcial (módulos ligam e desligam, ex. `banco_externo`) | interruptor por agente de Processos |
| BSUID | **ausente** (mensagem descartada) | antes da demo |
| Explorador de dados aberto a `viewer` | risco de sigilo | restringir a manager/admin |
| Perfil da empresa na Meta incompleto | bloqueia número real | completar no portfólio |
| Acessos do ex-integrante ao portfólio Meta | **a revisar** | conferir em business.facebook.com |

## 7. Fila de exceção (o que ainda vai para humano)

| Item | Por quê | Plano para reduzir |
|---|---|---|
| Aprovar andamento | exigência da OAB | 1 toque no WhatsApp; nunca zero |
| Pergunta sem resposta no banco | regra do Dr. Pablo | medir as perguntas mais comuns e virar campo aprovado no banco |
| CPF errado 3× | segurança | handoff já implementado (#22) |
| Quem não é cliente | fora do escopo de Processos | triagem por outro agente (fora deste relatório) |
| Movimentação "a conferir" | o parser não reconheceu | melhorar o parser a partir dos casos reais |
| Rascunho com confiança baixa | trava jurídica | ajustar o prompt e os casos de ouro com o que o advogado editou |

## 8. Descartados

- **Ler o Hotmail pela API Graph / e-mail de aviso:** só repete o DJEN, exige OAuth e verificação da Microsoft e quebra fácil.
- **DataJud como alerta:** cerca de 2 semanas de atraso (medido em 20/10/2026). Os termos vedam uso comercial (cláusulas 3.3 e 3.8, [termo](https://datajud-wiki.cnj.jus.br/api-publica/termo-uso)). Fica, no máximo, para enriquecimento, e só depois de parecer.
- **Raspagem de e-SAJ, eproc e Projudi:** não é oficial e quebra quando o site muda. Se for preciso, usar agregador com webhook (Judit tem preço público: R$ 1,50 a 0,45 por processo por mês, [judit.io/precos](https://judit.io/precos)).
- **Enxame de agentes / agente por etapa com LLM próprio sem necessidade:** cerca de 15× tokens ([Anthropic, 13/06/2025](https://www.anthropic.com/engineering/multi-agent-research-system)) e erro composto ([MAST, arXiv 2503.13657](https://arxiv.org/abs/2503.13657)).
- **IA que nega ser IA quando perguntada:** a política da Meta proíbe enganar ([policy](https://whatsappbusiness.com/policy/), 23/09/2026). Também foi recusada por nós. Fica a persona humanizada que não se anuncia como robô.
- **Andamento dentro do próprio template:** expõe dado antes da conferência de identidade. O botão "Ver andamento" resolve.
- **Conversions API:** não tem relação com Processos. Só faz sentido com anúncio Click-to-WhatsApp.
- **"Zero humano" na aprovação:** contraria a Rec. CFOAB 001/2024.

## 9. Fontes (acessadas em 20/10/2026)

- Meta:
  - [Business Messaging Policy](https://whatsappbusiness.com/policy/) (23/09/2026)
  - [Pricing](https://developers.facebook.com/documentation/business-messaging/whatsapp/pricing) (30/09/2026) + rate cards BRL/USD de 01/10/2026
  - [AI Providers](https://developers.facebook.com/documentation/business-messaging/whatsapp/pricing/ai-providers) (15/10/2026)
  - [Meta Terms for WhatsApp Business Platform](https://www.facebook.com/legal/Meta-Terms-for-WhatsApp-Business-Platform) (23/09/2026)
  - [Template categorization](https://developers.facebook.com/documentation/business-messaging/whatsapp/templates/template-categorization) (15/09/2026)
  - [Template components](https://developers.facebook.com/documentation/business-messaging/whatsapp/templates/components) (24/06/2026)
  - [Opt-in](https://developers.facebook.com/documentation/business-messaging/whatsapp/getting-opt-in)
  - [Messaging limits](https://developers.facebook.com/documentation/business-messaging/whatsapp/messaging-limits) (21/05/2026)
  - [BSUID](https://developers.facebook.com/documentation/business-messaging/whatsapp/business-scoped-user-ids) (15/09/2026)
- Judiciário:
  - [DJEN/Comunica API spec](https://comunicaapi.pje.jus.br/swagger/djen.yml) (v1.0.4, 04/03/2026)
  - [Res. CNJ 455/2022](https://atos.cnj.jus.br/atos/detalhar/4509)
  - [DataJud: acesso](https://datajud-wiki.cnj.jus.br/api-publica/acesso), [endpoints](https://datajud-wiki.cnj.jus.br/api-publica/endpoints), [termo de uso](https://datajud-wiki.cnj.jus.br/api-publica/termo-uso)
  - [AASP API de Intimações](https://www.aasp.org.br/produtos-servicos/api-de-intimacoes/)
  - [Judit preços](https://judit.io/precos)
  - [Escavador API v2](https://api.escavador.com/v2/docs/)
- Mercado:
  - [Chat Jurídico](https://calculojuridico.com.br/integracao-calculo-juridico-chat-juridico/)
  - [Astrea IA](https://www.aurum.com.br/astrea/inteligencia-artificial/) e [preços](https://www.aurum.com.br/astrea/planos-e-precos/)
  - [Projuris autoatendimento](https://www.projuris.com.br/blog/autoatendimento-via-whatsapp/)
  - [ADVBOX preços](https://advbox.com.br/blog/valor-da-advbox/)
  - [Easyjur Talk](https://easyjur.com/easyjur-talk-atendimento-ao-cliente/)
  - [Legal One](https://www.thomsonreuters.com.br/content/dam/openweb/documents/pdf/Brazil/white-paper/Booklet%20Legal%20One%20-%20Final.pdf)
  - Reclame Aqui: [ADVBOX](https://www.reclameaqui.com.br/adv-box/falha-na-notificacao-de-processos-e-descaso-do-suporte-da-advbox-geram-prejuizo-e-exigencia-de-cancelamento-e-devolucao-de-valores_QY1KT461uv-yn5tx/), [Astrea](https://www.reclameaqui.com.br/aurum/problema-recorrente-com-busca-automatica-e-mau-atendimento-do-suporte-no-sistema-astrea_1l6EbM90qWvaBxQ8/)
  - Vagas: [BNE](https://www.bne.com.br/vaga-de-emprego-na-area-administrativo-em-belo-horizonte-mg/estagiario/5939501), [Infojobs](https://www.infojobs.com.br/vaga-de-assistente-controladoria-juridica-em-paraiba__11681442.aspx)
- Engenharia:
  - [Anthropic: multi-agent research](https://www.anthropic.com/engineering/multi-agent-research-system) (13/06/2025)
  - [Anthropic: evals para agentes](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents) (09/01/2026)
  - [MAST](https://arxiv.org/abs/2503.13657) (2025)
  - [Padrões contra prompt injection](https://arxiv.org/abs/2506.08837) (2025)
  - [OpenAI: guia prático de agentes](https://cdn.openai.com/business-guides-and-resources/a-practical-guide-to-building-agents.pdf)
  - [Microsoft: padrões de orquestração](https://learn.microsoft.com/azure/architecture/ai-ml/guide/ai-agent-design-patterns)
