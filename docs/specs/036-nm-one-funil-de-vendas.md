# 036 — Migração do NM ONE: Funil de Vendas (`/funil-vendas`)

- **Status:** aprovada pelo Thiago em 31/10/2026 ("aprovado as 6 specs"; propostas dos A DEFINIR mantidas)
- **Base:** decisão 015 (NM ONE vira o front), 005 (front), 003 (dados), 007 (ação da tela é ferramenta do agente); specs 005 (enviar mensagens), 009 (templates), 011 (captação), 015 (lead ou cliente na caixa), 017 (webhook de saída), 018 (agentes e automações), 023 (teto de gasto da IA), 025 (chave da plataforma), 030 (primeiro módulo), 032 (menu).
- **Raspagem:** `docs/produto/raspagem/funil-de-vendas.md`, gerada por `scripts/raspa-nm-one.py` sobre o NM ONE `5fc32e5` (29/10/2026).
- Caminhos `src/...` e `supabase/...` abaixo são do repositório do NM ONE. Só a regra entra; nada é copiado.

## Definição do dono

Só frases já registradas (decisão 015, specs 030 e 032). Os `A DEFINIR` foram decididos pelo Thiago em 31/10 seguindo as propostas.

- **Quem usa:** o escritório (Pedro e a equipe, que usam o NM ONE hoje) — spec 030.
- **Por quê:** "o objetivo é migrar esse sistema todo e sobrepor o que nós fizemos do agente lá; a diferença lá é que o sistema tá todo vibe codado" (Thiago, 29/10/2026, decisão 015). Em 30/10: "vamos foca nas feature que tem la tipo o menu lateral tem a parte juridica e a comecial" (spec 032).
- **A ideia:** a tela do NM ONE, igual, falando com o NM 2.0 em vez do Supabase (spec 030). No menu, ambiente Empresarial, bloco Comercial (spec 032).
- **O que a pessoa vê:** a mesma tela de hoje. Nada de layout, texto ou fluxo muda (spec 030).
- **Ordem dos módulos:** "na ordem que o Thiago escolher pelo `INDICE.md`" (decisão 015). O Funil vem antes do Marketing (037). Decidido: sim; o Marketing lê o funil pela consulta exportada desta spec (Thiago, 31/10, seguiu as propostas).

## O módulo em 5 linhas

1. `/funil-vendas` é um quadro kanban com as etapas do escritório (5 de fábrica), um cartão por lead, arrastar ou "mover para".
2. Acima do quadro, a **triagem**: quem mandou mensagem e ainda não foi classificado espera ali, com a última mensagem; "É lead" entra no funil, "Não é lead" sai sem apagar nada.
3. Uma faixa de distribuição mostra quantos leads há em cada etapa, na cor da coluna.
4. Abrir o cartão abre o **painel do contato**: um parecer lido da conversa (onde paramos, o que falta, etapa sugerida, mensagem sugerida editável) e o envio dessa mensagem pelo WhatsApp.
5. O painel também lista as ligações do contato com o parecer de cada uma (telefonia: cai no "Fora").

## Tamanho (raspagem)

- **Front:** 13 arquivos, 1.980 linhas, 3 acima de 250 (`FunilVendasPage.tsx` 332, `ParecerDaLigacao.tsx` 302, `PainelDoContato.tsx` 279).
- **Tabelas:** 5 (`leads`, `profiles`, `organizacao_opcoes`, `organizacoes`, `call_history`). Do módulo: as colunas `funnel_stage`, `funnel_stage_updated_at` e `triagem*` de `leads`, e a lista `funil_etapa` de `organizacao_opcoes`.
- **RPC:** 1 (`contatos_para_triar`). **Edge functions:** 2 (`ia-painel-do-contato`, que vira caso de uso em Go; `uazapi-send-message`, que **sai**). **Storage:** nenhum na raspagem, mas `useLigacoesDoContato.ts:22` lê o bucket `gravacoes-ligacao` por variável (o script não pega `storage.from(BALDE)`). **Login:** `getUser` em `useTriagemContatos.ts:54`.

## O que o NM 2.0 já tem (vira referência, não se refaz)

| NM ONE | NM 2.0 | O que falta |
|---|---|---|
| `leads` (contato do WhatsApp) | `contatos` + `conversas` (0003, 0004) | nada: o lead do funil é um contato que não é cliente (linha abaixo) |
| Lead x cliente | spec 015 (processo vinculado) e spec 031 (pasta de cliente: `clientes_contatos`, migration 0069) | o funil não existe; a 015 diz "a janela é única até existir funil". Cliente = contato com linha em `clientes_contatos` ou com processo vinculado; esse contato nunca entra na triagem nem no quadro. Decidido: cliente nunca entra na triagem (Thiago, 31/10, seguiu as propostas). |
| Lead que chega pelo site/anúncio | spec 011 (`fontes_de_lead`, `conversas.origem`) | entrar no funil já triado (cenário 6) |
| `uazapi-send-message` | `POST /v1/conversas/{id}/mensagens` (spec 005) e template fora da janela (009) | nada |
| `fatos_conversa` (o que a leitura automática marcou) | resumo e compromissos do Operador (spec 018, cenário 24; `GET /v1/conversas/{id}/resumo` existe, schema `ResumoConversa`) | nada: os campos `resumo` e `compromissos` entram como apoio do parecer (`resumo` vazio = sem apoio) |
| Chave OpenAI por integração | Claude da plataforma (025) com teto (023) | o parecer conta no teto |
| `profiles` | `usuarios` (0030) | nada: `GET /v1/usuarios` existe (`contrato/openapi.yaml`, `listarUsuarios`, spec 031) |
| Etapas, mover etapa, triagem, parecer | **não existe** | esta spec |

O feature 6 de `docs/produto/features.md` ("Funil kanban: Novo → Qualificado → Reunião → Fechado ou Perdido, motivo obrigatório") é substituído pelo funil do NM ONE, que não tem coluna "Perdido": a saída é "Não é lead". Marcar perdido com motivo (a lista `motivo_perda` existe em `useOpcoes.ts:12`, mas esta tela não usa): Decidido: não nesta spec; tela igual (Thiago, 31/10, seguiu as propostas).

## Problema

O funil só existe no NM ONE, sobre Supabase com dado mock. A RLS de `organizacao_opcoes` isola por organização, mas `leads` não tem organização: qualquer autenticado lê e move todo lead (`supabase/migrations/20260114203424_...sql`, 5 políticas). A etapa é `text` com CHECK de 5 valores fixos (`20260727_funil_vendas.sql:7`), enquanto a lista de etapas é configurável (`20261027_catalogo_de_opcoes.sql:72-83`): uma etapa própria do escritório não cabe na coluna. A triagem grava quem decidiu buscando o `profile` no navegador (`useTriagemContatos.ts:54-63`). O NM ONE comenta o motivo da triagem: "220 dos 232 estavam parados em 'Lead novo', com fornecedor, grupo e recado no meio" (`useTriagemContatos.ts:8-10`). O parecer manda a chave da OpenAI pelo servidor do Supabase e não tem teto de gasto.

## Divisão em partes

Cada parte é um PR de até ~400 linhas, nesta ordem (backend antes da tela, decisão 015):

| Parte | O que entra | Depende de |
|---|---|---|
| **036-A** | Etapas e funil: banco, API, quadro (colunas, cartões, arrastar, mover, desfazer, busca) e a faixa de distribuição | sessão (002), 015 |
| **036-B** | Triagem: fila, "É lead" / "Não é lead", palpite do agente, lead da captação já triado | 036-A |
| **036-C** | Painel do contato: parecer (Go + Claude da plataforma), etapa sugerida, mensagem sugerida e envio | 036-A, 005, 009, 023 |

A seção de ligações do painel fica escondida até o Thiago decidir (ver "Fora do escopo").

## Comportamento esperado

Padrão proposto a partir do NM ONE, com a fonte. **(novo)** marca o que lá não existia.

### 036-A. Etapas e quadro

1. **Etapas de fábrica**, nesta ordem: Lead novo, Qualificação, Aguardando documento, Diagnóstico / proposta, Fechamento, cada uma com a descrição do `title` (`useFunilVendas.ts:19-25`). Todo escritório nasce com as 5 ligadas.
2. **Etapas do escritório:** as colunas são as etapas ligadas, na ordem configurada; desligar uma etapa a tira do quadro sem tirar o contato dela, que volta se a etapa for religada (`useFunilVendas.ts:117-130`). Sem configuração carregada, desenha as de fábrica (o quadro nunca aparece vazio).
3. **Cor da coluna:** tom 1 a 5 da rampa de azul, pela posição (`FUNIL_STAGE_TOM`, `useFunilVendas.ts:34-40`). A 6ª etapa em diante (o catálogo tem 10, `catalogo_de_opcoes.sql:79-83`) não tem tom lá. Decidido: repete o tom 5 (Thiago, 31/10, seguiu as propostas).
4. **Quem aparece:** só contato com triagem "lead" e que não é cliente (linha "Lead x cliente") (`useFunilVendas.ts:62-69`), ordenado pela entrada na etapa, mais recente primeiro. Contato sem etapa cai em "Lead novo" (`:89`).
5. **Cartão:** foto ou iniciais (2 letras), nome ou telefone, dias na etapa ("hoje" ou "Nd"), primeiro nome do responsável (`FunilVendasPage.tsx:61-92`). Com 7 dias ou mais e fora de "Fechamento", os dias ficam em destaque com um ponto de atenção (`:22`, `:52`).
6. **Mover:** arrastar para a coluna ou "mover para" no menu do cartão (só as outras etapas). Toast "Movido para <etapa>" com "Desfazer", que volta à etapa anterior (`FunilVendasPage.tsx:200-215`). Erro: "Não foi possível mover: <motivo>". Soltar na mesma coluna não faz nada (`:202`).
7. **Dias na etapa** contam da última troca de etapa, não da última edição (`20260727_funil_vendas.sql:20-33`, só troca quando a etapa muda). **(novo)** a contagem vem do servidor (`etapaDesde`); mover para a mesma etapa não zera.
8. **Busca** por nome ou telefone filtra só o quadro; a faixa e os contadores das colunas mostram o total (`FunilVendasPage.tsx:172-178`, `RelatorioFunil` recebe a lista sem filtro, `:239`).
9. **Faixa de distribuição:** uma barra com um pedaço por etapa, largura pela proporção, `title` "<etapa>: <n>", e a legenda com o número embaixo; sem IA, só contagem (`RelatorioFunil.tsx:1-12`).
10. **Ver conversa** (ícone e menu) abre a conversa do contato na caixa de entrada (lá `/whatsapp?lead=<id>`, `FunilVendasPage.tsx:189`; aqui a rota da caixa da spec 030).
11. **(novo) Mover com corrida:** **dado** que duas pessoas movem o mesmo cartão, **quando** a segunda grava com a etapa de origem que já mudou, **então** 409 "Este contato já mudou de etapa" e o quadro relê.
12. **(novo) Isolamento:** **dado** dois escritórios, **quando** o A lista, move ou abre, **então** nunca vê contato, etapa ou parecer do B; id de outro escritório → 404.
13. **Estados:** carregando (spinner central), vazio por coluna ("Vazio", e "Solte aqui" ao arrastar por cima), erro e com dados (`FunilVendasPage.tsx:218-224`, `:262-266`).

### 036-B. Triagem

14. **A fila:** contatos pendentes (sem linha em `contatos_funil` ou com `triagem = 'pendente'`), que não são clientes, com conversa em `status = 'aberta'` (padrão de `conversas.status`, 0004:9; hoje é o único valor gravado), pela última mensagem, mais recente primeiro; cada um com nome ou telefone, nº de mensagens, quando foi a última e os primeiros 180 caracteres dela; sem texto: "Sem texto — só arquivo ou áudio" (`20260922000005_contatos_para_triar.sql:24-55`, `TriagemDeContatos.tsx:51-52`).
15. Fica fechada acima do quadro, mostrando só quantos esperam; aberta, lista os contatos (`TriagemDeContatos.tsx:1-10`).
16. **Decidir:** "É lead" entra no funil em "Lead novo" ("<nome> entrou no funil"); "Não é lead" sai ("<nome> saiu do funil — a conversa continua no WhatsApp"). Grava quem, quando e o motivo opcional (`useTriagemContatos.ts:46-76`, `TriagemDeContatos.tsx:100-106`).
17. **"Não é lead" no cartão** do quadro faz o mesmo e não apaga nada; a conversa fica na caixa (`FunilVendasPage.tsx:150-163`). O comentário diz "ele reaparece na fila de triagem" (`:148`), mas nada no NM ONE volta a triagem para pendente. Decidido: "Não é lead" é definitivo nesta spec; desfazer só pelo toast, como o mover (Thiago, 31/10, seguiu as propostas).
18. **Palpite:** o que o atendimento automático achou, como selo: "parece recado, não atendimento", "parece caso novo", "parece cliente perguntando do processo" (`TriagemDeContatos.tsx:15-21`). Palpite não decide: quem decide é a equipe (`contatos_para_triar.sql:3-8`). Lá vem de `ai_agent_conversations.metadata.recepcao_motivo` (do `ai-sales-agent`, que sai). Decidido: o agente de Atendimento do NM 2.0 (018) grava o palpite pela ferramenta do cenário 30; sem palpite, sem selo; selo em cor neutra (Thiago, 31/10, seguiu as propostas).
19. **(novo) Quem entra na fila:** todo contato com conversa que não é cliente e não tem linha em `contatos_funil` está pendente (LEFT JOIN; a linha só nasce na decisão). O lead da captação (011: site, anúncio, outro sistema) pediu contato: Decidido: entra já como lead, em "Lead novo", sem passar pela fila; a captação chama a função exportada do funil (`funil.EntrarComoLead`) na mesma transação de `conversa.IniciarLead` (`api/internal/captacao/receber.go:160`); cliente (pasta 031 ou processo 015) nunca entra na fila (Thiago, 31/10, seguiu as propostas).
20. **(novo) Repetição:** classificar duas vezes o mesmo contato vale a primeira decisão; a segunda devolve o estado atual sem trocar quem decidiu (update condicional `WHERE triagem = 'pendente'`).

### 036-C. Painel do contato

21. **Abre ao clicar** no cartão, com nome, telefone e etapa. O parecer só é pedido quando alguém abre (`usePainelDoContato.ts:1-7`); fica guardado 10 minutos (`:29`). **(novo)** guardado no servidor por contato e pela última mensagem: abrir de novo sem mensagem nova não paga outra leitura; mensagem nova invalida.
22. **Estados:** "Lendo a conversa", "Não consegui montar o parecer" com o motivo, e o parecer (`PainelDoContato.tsx:109`, `:117`). Sem mensagem nenhuma: o painel diz que não há conversa para ler, sem chamar o modelo (`ia-painel-do-contato/index.ts:118-130`).
23. **O parecer** traz: resumo (2 ou 3 frases), em que pé está, o que falta, pontos de atenção, etapa sugerida com o porquê, 2 ou 3 dicas, mensagem sugerida, quando falar ("agora", "pode esperar", "não é hora de cobrar") e a limitação (`ia-painel-do-contato/index.ts:67-79`). Lê as últimas 40 mensagens, da mais antiga para a mais nova (`:29`, `:108-115`), e os fatos já marcados como apoio, valendo a conversa se contradisser (`:132-143`).
24. **Regras do parecer** (intenção de `ia-painel-do-contato/index.ts:38-65`, não o texto): português simples, sem juridiquês; não inventar; não dar parecer jurídico nem opinar sobre o mérito. A mensagem sugerida: tom sóbrio, nunca prometer resultado, valor ou prazo de decisão, nada de mercantilizar (promoção, oferta, urgência forçada, emoji de propaganda), não oferecer serviço a quem não pediu, acolher antes de pedir, no máximo 4 linhas, uma pergunta por vez. O texto de lá fala em "advocacia previdenciária do interior da Bahia" (`:38-43`). Decidido: o público e a área vêm do cadastro do agente de Atendimento do escritório (029), não fixos no código (Thiago, 31/10, seguiu as propostas).
25. **Etapa sugerida:** "Sugestão de etapa" com o porquê e um botão para mover; mover fecha o painel (`PainelDoContato.tsx:187`, `FunilVendasPage.tsx:315-318`). Etapa sugerida que o escritório não tem ligada é descartada.
26. **Mensagem sugerida:** caixa editável; vazia mostra "Sem mensagem sugerida. Escreva a sua." (lá "A IA não sugeriu mensagem"; `telas.md` proíbe "IA" na tela) (`PainelDoContato.tsx:220`). Enviar manda **o texto da tela**, nunca o rascunho original (`usePainelDoContato.ts:45-51`): "Mensagem enviada." ou "Não foi possível enviar: <motivo>". Nada é enviado sem alguém apertar enviar (`ia-painel-do-contato/index.ts:18-20`).
27. **(novo) Janela de 24 h fechada:** o envio responde como a spec 005 (bloqueado) e o painel oferece o template (009), como a caixa, e diz se ele foi enviado ou o motivo da recusa, com "Tentar de novo".
28. **(novo) Teto de gasto:** cada parecer conta no teto da IA (023); teto estourado → "O limite de uso do mês foi atingido" e o painel mostra só a conversa.
29. **(novo) Falha do modelo:** timeout ou resposta fora do formato → "Não consegui montar o parecer" e "tentar de novo"; nada é guardado (lá: "A IA respondeu num formato inesperado.", `:196`).

### Ferramentas do agente (decisão 007)

30. Decidido: o agente de Atendimento **dá o palpite da triagem** (recado, caso novo, andamento), **dá "É lead"** quando o contato chegou pela captação ou a conversa é de caso novo, e **move o lead de etapa** quando a conversa mostra o passo (ex.: mandou o documento), com evento e nota interna "Movido por <agente>: <motivo>"; **nunca** decide "não é lead" nem envia o parecer (Thiago, 31/10, seguiu as propostas). Bate com "o agente faz a triagem, move o lead" (`features.md`, Fase 2).
31. Emitir `contato.etapa_mudou.v1` para o webhook de saída (017): Decidido: sim o evento; o gatilho de automação (018) fica para quando o Thiago pedir (Thiago, 31/10, seguiu as propostas).

### Cenários de falha (padrão proposto)

32. **Primeira execução:** escritório sem lead vê as 5 colunas "Vazio" e a triagem com 0.
33. **API fora do ar ou timeout:** estado de erro com "tentar de novo"; mover que falhou devolve o cartão à coluna de origem.
34. **Sessão expirada:** volta para entrar (spec 030, cenário 3).
35. **Repetição:** mover e classificar com o mesmo `Idempotency-Key` devolvem o mesmo resultado; enviar a mensagem segue a idempotência da 005.
36. **Dado inválido:** etapa que não é do escritório ou está desligada → 422; motivo acima de 500 caracteres → 422.
37. **Falha parcial:** o parecer é chamado sem transação aberta (decisão 003); se o modelo responde e a gravação falha, a tela mostra o parecer e a próxima abertura lê de novo.

## Fora do escopo

- **Ligações do contato** (`HistoricoDeLigacoes.tsx`, `ParecerDaLigacao.tsx`, `useLigacoesDoContato.ts`, `useParecerDaLigacao.ts`, `call_history`, bucket `gravacoes-ligacao`): nascem da telefonia Wavoip (`get-wavoip-token`), que a decisão 015 deixa fora. Decidido: a seção some (sem chamada, sem botão) até haver telefonia; o resto do painel vale (Thiago, 31/10, seguiu as propostas).
- **`uazapi-send-message`:** sai (decisão 015); o envio é pela API oficial (005).
- **Tela de Definições → Listas** (renomear, criar, ligar e desligar etapas, `useOpcoes.ts:52-157`): é do módulo Definições, ainda sem spec. Aqui a API de etapas entra só com leitura e a semente de fábrica. Decidido: a escrita das etapas (PUT) entra nesta spec sem tela, para o módulo Definições só ligar a tela (Thiago, 31/10, seguiu as propostas).
- **Painel Empresarial e relatório semanal** (`usePainelEmpresarial.ts`, `20260901000009_relatorio_semanal.sql`) também leem a etapa: são do `/dashboard`.
- Campanha em massa, prospecção ativa: nada desta tela cai neles (o painel só responde a quem já falou com o escritório, `ia-painel-do-contato/index.ts:57-58`).
- Qualquer mudança visual, de texto ou de fluxo.

## Dados

Módulo dono: **funil** (novo). Nada a migrar (decisão 015). Todas com `tenant_id`, `id uuidv7()`, `UNIQUE (tenant_id, id)`, índice começando por `tenant_id`, FK composta `(tenant_id, x_id)` como na `0060`. RLS vira `WHERE tenant_id = $sessao` em toda query, com o teste "tenant A não lê B" por tabela.

| Tabela NM 2.0 | Vem de (NM ONE) | Colunas e regras |
|---|---|---|
| `etapas_funil` | `organizacao_opcoes` (`tipo = 'funil_etapa'`) e `catalogo_opcoes` | `chave` text (`snake_case`), `rotulo` 1..40, `descricao`, `ordem` int, `ativa` bool, `propria` bool (criada pelo escritório); `UNIQUE (tenant_id, chave)`; índice `(tenant_id, ordem)`. Semente das 5 de fábrica por `INSERT … ON CONFLICT DO NOTHING` na criação do tenant e na migration para os tenants que já existem (só etapas; `contatos_funil` não tem semente) |
| `contatos_funil` | colunas `funnel_stage`, `funnel_stage_updated_at`, `triagem`, `triagem_em`, `triagem_por`, `triagem_motivo` de `leads` | `contato_id` → `contatos`, `UNIQUE (tenant_id, contato_id)`; `triagem` CHECK (`pendente`, `lead`, `nao_lead`), padrão `pendente`; `triado_por` → `usuarios` nulo (nulo + `triado_pelo_sistema` quando veio da captação); `triado_em`, `motivo` ≤ 500; `palpite` CHECK (`recado`, `novo_caso`, `andamento`) nulo; `etapa_id` → `etapas_funil` nulo enquanto pendente; `etapa_desde` timestamptz; CHECK `(triagem = 'lead') = (etapa_id IS NOT NULL)`. Índices `(tenant_id, triagem, etapa_id, etapa_desde DESC)` |
| `pareceres_contato` | cache de 10 min do `usePainelDoContato` (lá só no navegador) | `contato_id`; `ate_mensagem_id` (a última mensagem lida); `conteudo` jsonb (os campos do cenário 23); `modelo`, `tokens_entrada`, `tokens_saida`; `criado_em`. `UNIQUE (tenant_id, contato_id, ate_mensagem_id)`; guarda 30 dias (job River de limpeza) |

- **Por que tabela própria e não colunas em `contatos`:** `contatos` é do módulo contato (0003); o funil é dono do seu estado (decisão 003, um dono por tabela). Não há evento `conversa.criada`: a ausência de linha em `contatos_funil` vale `pendente` (LEFT JOIN na fila). A linha nasce na primeira decisão (classificar, palpite ou captação), por `INSERT … ON CONFLICT (tenant_id, contato_id) DO UPDATE … WHERE triagem = 'pendente'`.
- `etapas_funil` própria ou tabela genérica de listas (lá uma só para etapas, áreas, tipos de audiência e motivos de perda, `useOpcoes.ts:12`): Decidido: própria; a 033 já fixou os 8 tipos de audiência, e cada lista ganha tabela quando o seu módulo chegar (Thiago, 31/10, seguiu as propostas).
- **Corridas e consistência (decisão 003):** mover por `UPDATE … SET etapa_id = $para, etapa_desde = now() WHERE contato_id = $c AND etapa_id = $de` (0 linhas → 409); classificar por `WHERE triagem = 'pendente'`; o parecer chama o modelo fora de transação e grava com `ON CONFLICT DO NOTHING`. Contagem por etapa numa query agregada só.
- A fila de triagem é uma query com `LATERAL` sobre `mensagens` (última e contagem), paginada, pelo índice `idx_mensagens_tenant_id_conversa_id_enviada_em (tenant_id, conversa_id, enviada_em)` já existente (0004:34), ordenando por `enviada_em`; nada de baixar todas as mensagens.
- `assigned_to` (responsável): vem de `conversas.assumida_por` (0031), sem coluna nova. É nulo enquanto a IA atende (CHECK `(atendimento = 'humano') = (assumida_por IS NOT NULL)`); nulo → o cartão omite o responsável.
- **Consulta exportada para o Marketing (037):** o pacote `funil` exporta `funil.SituacaoDosContatos(ctx, q, tenantID, contatoIDs)` (etapa atual, `etapa_desde` e se é lead) para o módulo marketing ler sem tocar em `contatos_funil` (decisão 003, um dono). Sem rota nova: o contrato não muda por ela.

## Contrato

Rotas novas em `contrato/openapi.yaml`, todas `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente`, salvo nota. Toda escrita aceita `Idempotency-Key`. `x-limites` no formato do contrato: leituras e escritas `{ rate-limit: "120/min por sessao", corpo-max: 4096 }` (GET com `corpo-max: 0`); parecer `{ rate-limit: "10/min por sessao", corpo-max: 0 }`. Quadro até 200 cartões por etapa; fila até 50 por página. Edge function: `ia-painel-do-contato` vira caso de uso; job River só o de limpeza.

| Caso de uso | Rota | Substitui | `x-agente` | `x-externos` | Parte |
|---|---|---|---|---|---|
| Etapas do escritório | `GET /v1/etapas-funil` | `useOpcoes('funil_etapa')`, `useEtapasDoFunil` | `sim` (leitura) | `[]` | A |
| Ajustar etapas (sem tela aqui) | `PUT /v1/etapas-funil` (`x-papel: admin`) | `useOpcoes.ts:97`, `:139` | `nao` (configuração) | `[]` | A |
| Quadro e contagem | `GET /v1/funil?busca` (cartões por etapa + `totais`) | `useFunilVendas`, nomes de `profiles` | `nao` | `[]` | A |
| Mover de etapa | `POST /v1/contatos/{id}/etapa-funil` `{de, para}` | `useMoveFunilStage` | `{ ferramenta: mover_etapa_funil, autonomia: executar, evento: contato.etapa_mudou.v1 }` | `[]` | A |
| Fila de triagem | `GET /v1/funil/triagem?pagina` (com `total`) | rpc `contatos_para_triar` | `nao` | `[]` | B |
| Classificar | `POST /v1/contatos/{id}/triagem` `{decisao, motivo?}` | `useClassificarContato` | `{ ferramenta: marcar_lead, autonomia: executar }` só para `decisao: lead`; `nao` com `x-agente-motivo: "não é lead é decisão da equipe"` | `[]` | B |
| Palpite | `PUT /v1/contatos/{id}/triagem/palpite` | `recepcao_motivo` do `ai-sales-agent` | `{ ferramenta: palpitar_triagem, autonomia: executar }` (só o agente) | `[]` | B |
| Parecer do contato | `GET /v1/contatos/{id}/parecer` (gera se não houver para a última mensagem) | `ia-painel-do-contato` | `nao` (o agente já lê a conversa) | `[api.anthropic.com]` | C |
| Enviar a mensagem | `POST /v1/conversas/{id}/mensagens` (existe, 005) | `uazapi-send-message` | já declarado | já declarado | C |

- O cartão leva `contatoId`, `conversaId` (para "ver conversa" e enviar), `nome`, `telefone`, `fotoUrl`, `responsavel`, `etapaId`, `etapaDesde`.
- `GET /v1/usuarios` existe (`listarUsuarios`), mas não é preciso aqui: o responsável vem no cartão.
- O parecer lê `GET /v1/conversas/{id}/resumo` (existe; usa `resumo` e `compromissos` de `ResumoConversa`) como apoio, pelo caso de uso em Go, não pela tela.

## Front

Em `web/src/features/funil-de-vendas/` (`api/`, `componentes/`, `index.ts`), rota TanStack Router `/funil-vendas`. `supabase.auth.getUser` some: quem decide a triagem vem da sessão no servidor.

| NM ONE | Entra como | Quebra |
|---|---|---|
| `src/pages/FunilVendasPage.tsx` (332) | rota + `cartao-lead`, `coluna-do-funil`, `quadro-do-funil` | 4 arquivos < 250 |
| `src/components/funil/PainelDoContato.tsx` (279) | `painel-do-contato` + `parecer-do-contato` + `mensagem-sugerida` | 3 arquivos |
| `TriagemDeContatos.tsx` (183), `RelatorioFunil.tsx` (55) | iguais, em `kebab-case` | — |
| `useFunilVendas.ts`, `useTriagemContatos.ts`, `usePainelDoContato.ts` | `api/funil.ts`, `api/triagem.ts`, `api/parecer.ts` (cliente gerado); `etapas.ts` com rótulos e tons | — |
| `useOpcoes.ts` (157) | só a leitura, em `api/etapas.ts`; a escrita vai com o módulo Definições | — |
| `ParecerDaLigacao.tsx`, `HistoricoDeLigacoes.tsx`, `useLigacoesDoContato.ts`, `useParecerDaLigacao.ts` | **não entram** (telefonia, "Fora") | — |
| `PageHeader` (`TituloDoSetor`) | casca comum da 030/031 | — |
| envio da mensagem | pela `index.ts` da feature `caixa-de-entrada`, juntada na rota (decisão 005) | — |

- Menu: "Funil de Vendas" no ambiente Empresarial, bloco Comercial (spec 032).
- `telas.md` proíbe "IA" escrito e o selo de IA. Decidido: o painel diz "Lendo a conversa" e "Sugestão de etapa" no lugar de "A IA está lendo a conversa" e "A IA sugere mudar a etapa"; o selo do palpite sai da cor `ai` para a cor neutra (Thiago, 31/10, seguiu as propostas).
- Captura lado a lado com o NM ONE em cada estado, anexada a cada PR (`REGRAS-GROK.md`).

## Riscos

- **Contato antigo sem linha em `contatos_funil`.** Mitigação: sem linha = pendente pelo LEFT JOIN; a migration não semeia contatos.
- **Parecer gasta modelo.** Mitigação: só sob demanda, guardado pela última mensagem, teto 023, 10/min.
- **Mensagem sugerida enviada sem ler.** Mitigação: só sai pelo botão, com o texto da tela; nunca pelo agente.
- **Reverter:** cada parte é um PR; migration só para frente, então reverter o front e deixar as tabelas.

## Valor e medição

Tela existente, sem mudança visível (como a 030 e a 031).

- **Que trabalho manual isto elimina?** O agente dá "É lead" na captação e na conversa de caso novo, palpita o resto e move a etapa quando a conversa mostra o passo; a equipe só confirma a triagem que sobrou e decide "Não é lead" (que segue manual: `x-agente: nao`, `x-agente-motivo` escrito). O parecer elimina reler a conversa para decidir o que dizer.

- **Loop de valor:** mensagem chega → triagem diz se é lead → cartão na etapa → painel diz o que falar → mensagem enviada → etapa avança.
- **Hipótese:** com a triagem e o parecer, menos leads ficam parados 7 dias ou mais em "Lead novo", porque quem abre o cartão já sai sabendo o que dizer.
- **Métrica principal:** tela igual ao NM ONE nos 4 estados, nas capturas do PR; em uso, % de leads com 7+ dias parados por etapa.
- **Métricas de proteção:** zero chamada a Supabase; teste de tenant passando; gasto do parecer dentro do teto.
- **Eventos (sem dado pessoal):** `contato_triado` (decisão), `etapa_funil_mudou` (de, para, por gente ou agente), `parecer_gerado` (tokens), `mensagem_sugerida_enviada` (editada sim/não).
- **Linha de base:** primeira medição. **Comparar em:** 14 dias de uso.

## Como medir

Por semana: leads com 7+ dias na mesma etapa ÷ leads no funil; e mensagens sugeridas enviadas ÷ pareceres gerados.

## Critérios de aceitação

- Cada cenário de A a C vira teste (Go para regra, corrida, tenant; Vitest + MSW na tela). Mover com `de` desatualizado (11) e classificar duas vezes (20) têm teste de corrida.
- O parecer tem eval com 20 conversas de exemplo anonimizadas em `api/internal/funil/testdata/pareceres/` (uma por arquivo): **dado** cada conversa, **quando** o parecer é gerado, **então** nenhuma mensagem sugerida promete resultado, valor ou prazo, nem passa de 4 linhas; o eval roda fora do CI comum (custo), com teto de 20 chamadas por execução.
- `pnpm fronteira`, `scripts/trava-front.py` e as travas do CI passam.

## Decisões (os A DEFINIR, resolvidos em 31/10)

Todos decididos pelo Thiago em 31/10, seguindo as propostas.

1. Funil antes do Marketing → Decidido: sim (Thiago, 31/10, seguiu as propostas).
2. Coluna "Perdido" com motivo (feature 6) → Decidido: não; tela igual (Thiago, 31/10, seguiu as propostas).
3. Tom da 6ª etapa em diante (3) → Decidido: repete o tom 5 (Thiago, 31/10, seguiu as propostas).
4. "Não é lead" volta para a fila? (17) → Decidido: não; desfazer só pelo toast (Thiago, 31/10, seguiu as propostas).
5. Palpite da triagem (18) → Decidido: o agente de Atendimento grava; sem palpite, sem selo (Thiago, 31/10, seguiu as propostas).
6. Lead da captação e cliente na fila (19) → Decidido: captação entra direto em "Lead novo"; cliente não entra (Thiago, 31/10, seguiu as propostas).
7. Público e área do parecer (24) → Decidido: do cadastro do agente do escritório, não fixos (Thiago, 31/10, seguiu as propostas).
8. Ferramentas do agente (30) → Decidido: palpitar, dar "É lead" e mover de etapa; nunca "não é lead" nem enviar (Thiago, 31/10, seguiu as propostas).
9. Evento `contato.etapa_mudou.v1` (31) → Decidido: sim; gatilho de automação depois (Thiago, 31/10, seguiu as propostas).
10. Ligações no painel (Fora) → Decidido: some até haver telefonia (Thiago, 31/10, seguiu as propostas).
11. Escrita das etapas sem tela → Decidido: entra aqui, para Definições só ligar a tela (Thiago, 31/10, seguiu as propostas).
12. Tabela própria de etapas ou lista genérica → Decidido: própria (Thiago, 31/10, seguiu as propostas).
13. "IA" escrito no painel → Decidido: "Lendo a conversa" e "Sugestão de etapa"; selo do palpite em cor neutra (Thiago, 31/10, seguiu as propostas).
14. Quem é cliente (4, 14, 19) → Decidido: quem tem pasta (`clientes_contatos`, 0069, spec 031) ou processo vinculado nunca entra na triagem (Thiago, 31/10, seguiu as propostas).
