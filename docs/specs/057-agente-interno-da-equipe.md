# 057 — Agente interno da equipe

- **Status:** aprovada pelo Thiago em 08/11/2026 ("vou com a opção b, segue proposta" — opção (b) da seção "Agente
  integrado": o agente interno não é um domínio novo, é o ponto de entrada conversacional roteado pelo Orquestrador
  para os domínios que já existem. As propostas dos `A DEFINIR` ficam como escrito, exceto onde marcado abaixo.)

**Primeira entrega:** liga o agente interno ao chat do NM (041, já existe) e às ferramentas já prometidas por 038,
049, 050 e 055-A1/L1. **Fica para uma segunda parte:** o canal WhatsApp interno (item 67 da 055), que ainda precisa
de uma decisão de infraestrutura própria (ver "Definição do dono").

**Nota de terminologia (antes de ler o resto):** "agente interno" aparece em specs já aprovadas com dois sentidos
diferentes, e esta spec só trata do segundo:

1. Em `docs/specs/051-nm-one-agenda.md:120` ("o agente interno (spec 045) já cria tarefa...") o termo é usado como
   sinônimo de "qualquer agente que não fala com o cliente" — ali é o agente de Tarefas da spec 045, que age **só por
   regra escrita** (`criar_tarefa` com autonomia `executar`, "só por regra escrita", `docs/specs/045-tarefas-e-agentes.md:94`).
   Esse agente já existe, já é usado, e esta spec não muda nada nele.
2. Em `docs/specs/038-nm-one-financeiro.md:348,355`, `docs/specs/049-nm-one-meu-painel.md:148`,
   `docs/specs/050-nm-one-parecer-de-ligacao.md:119` e `docs/specs/055-clicknm.md:361,1550,1552`, "agente interno"
   (ou "agente interno da equipe") é um agente **conversacional** que ainda não existe: alguém da equipe pergunta
   algo ("quanto entrou este mês?", "cria uma tarefa pra Ana") e ele responde ou age, fora do fluxo de uma regra
   automática. **É este segundo agente que esta spec define.**

## Definição do dono

Respostas do Thiago, com as palavras dele. Esta spec nasce de uma lacuna registrada em 6 specs já aprovadas, não de
um pedido direto e único do Thiago sobre o agente em si — por isso quase tudo abaixo é `A DEFINIR`.

- **Quem usa:** a equipe do escritório (não o cliente). Citado em `docs/specs/055-clicknm.md:254` (item 67, "Criar
  pela conversa"): "no chat do NM e no WhatsApp interno, 'cria uma tarefa pra Ana revisar o contrato até sexta'".
- **Por quê:** `A DEFINIR`. O que está registrado é o efeito, não a motivação: cada spec que chegou nesse ponto
  escreveu a lacuna para não travar a entrega (ex.: `docs/specs/038-nm-one-financeiro.md:348`: "sem agente até existir
  o agente interno"; `docs/specs/055-clicknm.md:1550-1552`: "Entram agora só os itens que não dependem do agente
  interno da equipe, que ainda não tem spec... Ficam para a spec do agente interno").
- **A ideia:** decidida em 08/11/2026 — o agente interno é o ponto de entrada conversacional (sem ferramenta própria)
  que passa o pedido da equipe ao Orquestrador, que roteia para o agente do domínio dono da ferramenta (Tarefas,
  Financeiro, Análise). Ver "Agente integrado" para o detalhe.
- **O que a pessoa vê:** primeira entrega só pelo chat do NM, que já existe e está aprovado
  (`docs/specs/041-nm-one-chat.md:3`, "aprovada pelo Thiago em 31/10/2026") — chat interno da equipe (`/chat`), sem
  WebSocket novo, pelo SSE único (decisão 001). O canal "WhatsApp interno" citado em `docs/specs/055-clicknm.md:254`
  fica para uma segunda parte: não tem spec própria, não há registro de que número, conta ou infraestrutura ele
  usaria, e abrir uma conta ou rota nova da Meta é decisão de custo e produto que esta spec não assume sozinha.
  **A DEFINIR com o Thiago quando chegar a vez do WhatsApp interno:** mesma conta da API oficial usada com clientes
  (rota separada por tenant interno) ou conta nova.

## Problema

Seis specs já aprovadas prometeram uma ferramenta de leitura ou ação a um agente que ainda não existe, cada uma
registrando a lacuna no momento em que foi aprovada para não travar a entrega. A dívida cresce a cada parte nova que
entra "sem agente por enquanto" (frase já usada em `docs/migracao/medicao/2026-11-08.md`):

| Spec | O que foi prometido | Fonte |
|---|---|---|
| 038 — Financeiro | `consultar_recebimentos` (leitura, autonomia executar), com teste de isolamento de tenant | `docs/specs/038-nm-one-financeiro.md:348,355-356` |
| 049 — Meu painel | Ler `GET /v1/painel/empresarial` e `/juridico` para responder "quanto entrou?", "tenho prazo fatal?" | `docs/specs/049-nm-one-meu-painel.md:148` |
| 050 — Parecer de ligação | Ler o parecer (`GET /v1/ligacoes/{id}`) e sugerir uma tarefa a partir do que foi prometido na ligação | `docs/specs/050-nm-one-parecer-de-ligacao.md:119` |
| 055 — ClickNM (055-A1) | `listar_listas`, `listar_tarefas_da_lista`, `ver_status_da_lista` hoje `x-agente: nao` só por não existir o agente interno | `docs/specs/055-clicknm.md:359-362` |
| 055 — ClickNM (055-L1) | Triagem que propõe com IA, resumo e relatório, criar tarefa pela conversa | `docs/specs/055-clicknm.md:1550-1556` |
| 045 — Tarefas (limite da regra) | O agente de Tarefas só age por regra escrita; qualquer coisa fora de regra (ex.: "cria uma tarefa pra Ana", que não é um fato do sistema, é um pedido em linguagem natural) fica fora dele | `docs/specs/045-tarefas-e-agentes.md:94` + nota de terminologia acima |

Sem esta spec, cada módulo novo do NM 2.0 continua marcando a leitura relevante como `x-agente: nao` "até existir o
agente interno" — a lista só cresce.

## Comportamento esperado

Um cenário por capacidade já prometida. Cada um cita a spec de origem; nenhum é inventado aqui.

- **Dado** que a pessoa da equipe pergunta "quanto entrou este mês?" pelo chat do NM, **quando** o agente interno
  responde, **então** o número é o mesmo de `GET /v1/painel/empresarial` para o tenant da sessão de quem perguntou
  (`docs/specs/049-nm-one-meu-painel.md:148`).
- **Dado** que a pessoa pergunta "tenho prazo fatal?", **quando** o agente interno responde, **então** a resposta usa
  os mesmos dados de `/v1/painel/juridico`, sem inventar número que o endpoint não trouxe
  (`docs/specs/049-nm-one-meu-painel.md:149`).
- **Dado** que a pessoa pede "cria uma tarefa pra Ana revisar o contrato até sexta" pelo chat do NM ou pelo WhatsApp
  interno, **quando** o agente interno entende o pedido, **então** uma tarefa nasce com os dados ditos (responsável
  Ana, prazo sexta), fonte `agente`, e pede confirmação se faltar algum dado (`docs/specs/055-clicknm.md:254-255`).
- **Dado** que a pessoa pergunta sobre recebimentos ("quanto o cliente X deve?", "tem RPV pendente?"), **quando** o
  agente interno responde, **então** ele só lê os recebimentos do tenant de quem perguntou, nunca lança ou dá baixa
  (`docs/specs/038-nm-one-financeiro.md:355-356`, ferramenta `consultar_recebimentos` só leitura).
- **Dado** que uma ligação foi transcrita e o parecer registrou algo prometido, **quando** a pessoa pede um resumo
  pelo agente interno, **então** ele cita o que está em `o_que_foi_prometido` e pode sugerir (nunca criar sozinho) uma
  tarefa a partir disso (`docs/specs/050-nm-one-parecer-de-ligacao.md:119-122`).
- **Dado** que a pessoa pergunta pelo estado de uma lista do ClickNM ("quantas tarefas atrasadas tem a lista X?"),
  **quando** o agente interno responde, **então** ele usa `listar_listas`/`listar_tarefas_da_lista`/`ver_status_da_lista`
  já existentes no contrato, hoje `x-agente: nao` só por esta spec não existir (`docs/specs/055-clicknm.md:359-362`).
- **Dado** que uma tarefa do ClickNM está sem responsável, **quando** o agente interno propõe a triagem (responsável,
  prioridade, prazo pelo histórico), **então** a proposta aparece para a pessoa aceitar — nunca aplica sozinha, ao
  contrário da triagem por regra escrita (essa já existe e aplica, `docs/specs/045-tarefas-e-agentes.md`)
  (`docs/specs/055-clicknm.md:1550-1552`, item 64 na parte "propõe").

## Fora do escopo

- Mudar o agente de atendimento (Turno): ele continua só com dado da conversa do cliente, sem ferramenta de equipe
  (regra do Thiago de 03/11, citada em `docs/specs/038-nm-one-financeiro.md:349-350`). Esta spec não devolve acesso
  cruzado a ele.
- Mudar o agente de Tarefas por regra escrita (045): continua agindo só por regra, sem IA.
- Especificar o canal "WhatsApp interno" como infraestrutura (número, conta, custo Meta): fica `A DEFINIR` aqui; se
  for preciso, é uma spec ou decisão própria antes desta entrar em código.
- Memória persistente entre conversas do agente interno (decisão 017 já prevê `memorias_agente` para o agente de
  atendimento; se o agente interno também precisar, é extensão a decidir, não parte desta spec).

## Dados

Decidido (08/11/2026, opção b): nenhuma tabela nova nasce só para "existir o agente interno".
- `consultar_recebimentos` nasce e vive no módulo `financeiro` (dono dos dados), como qualquer outra ferramenta `x-agente`.
- `listar_listas`/`listar_tarefas_da_lista`/`ver_status_da_lista` só trocam de `nao` para `sim`/`com-aprovacao` no
  módulo `tarefa`, que já é dono deles.
- A tabela que falta (decisão 017, item 1, "Eventos que outro módulo escuta") é pré-requisito de infraestrutura para
  o Orquestrador rotear por evento, não desta spec; o roteamento desta primeira entrega pode ser por regra escrita
  direta (pergunta → domínio), como a 017 já propõe para o Orquestrador começar ("por regra escrita", `017:38`).

## API

Com o ponto de entrada + Orquestrador decidido, a mudança de contrato é trocar `x-agente: nao` por
`x-agente: sim`/`com-aprovacao` nas rotas que já existem e já têm motivo registrado para o "nao" atual:

| Rota | `x-agente` hoje | Proposto |
|---|---|---|
| `GET /v1/recebimentos` | `nao` (`docs/specs/038-nm-one-financeiro.md:298`) | `consultar_recebimentos`, executar, leitura |
| `GET /v1/clicknm/listas`, `/clicknm/listas/{id}/tarefas`, `/clicknm/listas/{id}/status` | `nao` (`docs/specs/055-clicknm.md:359-362`) | `listar_listas`/`listar_tarefas_da_lista`/`ver_status_da_lista`, executar, leitura |
| `POST /v1/tarefas` (criar pela conversa) | não é o `criar_tarefa` de 045 (esse é só por regra) | ferramenta nova, autonomia `com-aprovacao` quando faltar dado, `executar` quando completo (`docs/specs/055-clicknm.md:255`) |

Primeira entrega: sem rota nova de "chat com o agente interno" — reaproveita a rota do chat da 041 (`/chat`), que já
manda a mensagem da pessoa ao servidor; o Orquestrador entra como o que decide se aquela mensagem é uma pergunta/pedido
para o agente interno ou uma mensagem normal do chat da equipe. Rota nova (`POST /v1/agente-interno/mensagens` ou
similar) só se for necessário quando entrar o WhatsApp interno, numa segunda parte.

## Agente integrado

- **Tipo:** **Multi-Agent Feature** (decidido 08/11/2026): o agente interno é o ponto de entrada que o Orquestrador
  roteia para os agentes de domínio que já existem.

### Arquitetura decidida

A decisão 017 (`docs/decisoes/017-sistema-agentic-integrado.md:37`) já fixa: "Cada agente é um módulo de
`api/internal/agente/<dominio>`... Nenhum agente chama ferramenta fora do domínio dele; para isso pede ao
Orquestrador." Os domínios já nomeados ali são Cliente, Vendas, Tarefas, Processos e Análise (`017:28`).

**Decidido:** o agente interno **não é um domínio que possui ferramentas** — é o ponto de entrada conversacional (chat
do NM nesta primeira entrega) que recebe o pedido da pessoa da equipe e passa ao Orquestrador, que roteia para o
agente do domínio certo (Tarefas, Financeiro quando existir como domínio, Análise para os painéis). Cada ferramenta
continua `x-agente` do módulo dono, exatamente como já é hoje para o agente de atendimento. Isso evita criar um
domínio novo só para "guardar" ferramentas de outros módulos, e mantém a regra da 017 sem excepção.

**Por que isso importa agora, antes de escrever código** — achado do `consultor-nm-connect` (o nm-connect **não tem**
um agente interno de equipe; "não existe no nm-connect", conferido em VISION.md, ARCHITECTURE.md, docs/specs/,
docs/doctrine/, lib/mcp/, lib/ai/, lib/tarefas/), mas tem duas lições adjacentes medidas, relevantes para como este
agente deve ser construído:

1. **Separar de verdade o contexto do agente que fala com o cliente do que fala com a equipe.** O nm-connect mediu
   vazamento de dado interno (UUID, nome de ferramenta, erro cru) para o cliente em **30% dos turnos** quando o mesmo
   contexto de IA falava com o cliente e operava o CRM, contra **0%** quando o prompt só falava — 18 turnos,
   `evidence/ia-360-w4/medicao-vazamento/RELATORIO.md`, citado em `docs/specs/16-spec-tres-papeis-do-agente.md:19-33`
   do nm-connect. A porta de vazamento não é só "a ferramenta aparece" — é o **dado devolvido** atravessar de um
   contexto para o outro (`16-spec-tres-papeis-do-agente.md:43-54`); por isso o nm-connect usa uma camada de projeção
   allowlist-only entre o retorno cru e o que o modelo vê (`:146-164`). Para o NM 2.0: o agente interno precisa ser um
   módulo/contexto **sem nenhuma ferramenta, prompt ou retorno cru compartilhado** com o Turno (reforça a regra já
   escrita em `038:349-350`, "o cliente não usa ferramenta com dado interno da equipe" — e o inverso também vale).
2. **Separar propor de aplicar, com checagem de papel na aplicação.** O nm-connect nunca deixa o modelo gravar direto
   do que ele mesmo gerou: um endpoint devolve a lista de mudanças propostas, a pessoa revisa, e só um segundo
   endpoint (com `requireRole` checado de novo) aplica (`lib/propostas/assistente.ts:44-47`,
   `app/api/v1/proposals/[id]/assistant/apply/route.ts:22-30`, com teste). Padrão a trazer para "criar tarefa pela
   conversa" (cenário acima): propor a tarefa extraída da frase, a pessoa confirma (ou o sistema aplica direto só
   quando não falta dado, como a spec 055 já propõe), nunca gravar no mesmo turno em que o modelo interpretou o pedido.
3. **Não trazer:** o MCP server do nm-connect (`docs/specs/11-spec-mcp-server-internal.md`) expõe o CRM como
   ferramentas MCP para o agente que fala com o **cliente** e, fora do MVP, para um tenant plugar Cursor/Claude
   Desktop com API key — não é um recurso do produto para o funcionário perguntar pelo chat da equipe; não serve de
   base de arquitetura aqui.

### Ferramentas, limites e teste

- **Ferramentas `x-agente`:** as da tabela de "API" acima (`consultar_recebimentos`, `listar_listas`,
  `listar_tarefas_da_lista`, `ver_status_da_lista`, "criar tarefa pela conversa"), todas `executar` para leitura e
  `com-aprovacao` só quando a criação de tarefa estiver com dado faltando — proposta mantida (Thiago, 08/11/2026:
  "segue proposta").
- **O que não pode fazer:** por extensão do que já está escrito nas specs de origem (não dar baixa em recebimento,
  não criar tarefa sem confirmação quando faltar dado, não opinar sobre mérito de processo, não vazar dado de um
  tenant para outro) — mais dois limites propostos nesta spec, por analogia com o que já vale para o Turno
  (`038:349-350`): não editar ficha de cliente (é ação de pessoa, como em qualquer outro módulo) e não mandar
  mensagem ao cliente em nome de ninguém (quem fala com o cliente é só o Turno, pela regra de 03/11). Mantidos como
  proposta; o Thiago muda se quiser um caso específico diferente.
- **Teste que prova:** por extensão dos testes já prometidos em cada spec de origem (isolamento de tenant em
  `consultar_recebimentos`; o JSON da ferramenta igual ao do endpoint em 049; nenhuma tarefa criada sem confirmação
  quando falta dado) + teste novo desta spec: nenhuma ferramenta ou prompt do agente interno aparece na cadeia de
  ferramentas do Turno, e vice-versa (extensão do teste que a 038 já tem para o Turno, `ferramentas.go`).

## Riscos

- **Vazamento entre contexto de cliente e de equipe:** ver achado do nm-connect acima (30% medido quando o contexto é
  compartilhado). Mitigação: módulo e prompt próprios, sem ferramenta nem retorno cru em comum com o Turno.
- **Escopo cruzado entre domínios:** se o agente interno virar um "atalho" que pula o Orquestrador e chama ferramenta
  de outro módulo direto, quebra a regra da 017 e cada domínio perde a dona das próprias ferramentas. Mitigação:
  revisão de arquitetura antes do código (esta seção).
- **Custo:** mais um ponto de entrada de IA, sob o mesmo teto de gasto (023); medir separado do agente de atendimento.
- **Reverter:** se o canal for novo (WhatsApp interno), é reversível por configuração; se for o chat da 041, nenhuma
  tabela nova nasce no padrão proposto, então reverter é desligar o roteamento no Orquestrador.

## Valor e medição

Padrão proposto pela orquestradora; o Thiago muda se quiser.

- **Loop de valor:** pergunta ou pedido da equipe → agente interno → resposta ou proposta → confirmação quando
  necessário → ação refletida no módulo dono (financeiro, tarefas, painel) → contexto preservado.
- **Hipótese:** se a equipe conseguir perguntar e pedir pelo chat em vez de abrir a tela certa e procurar, o tempo até
  a resposta cai e menos tarefa fica "esquecida" sem responsável.
- **Métrica principal:** `A DEFINIR` — proposta: número de perguntas/pedidos respondidos pelo agente interno por
  semana, e quantos viraram ação confirmada (tarefa criada, por exemplo).
- **Métricas de proteção:** taxa de proposta rejeitada ou corrigida pela pessoa (alta = agente errando); nenhum
  vazamento de dado de um tenant para outro (teste de isolamento, não métrica de produção).
- **Eventos (com propósito, sem dado pessoal):** `agente_interno.pergunta.v1`, `agente_interno.proposta_aceita.v1`,
  `agente_interno.proposta_rejeitada.v1` — só ids e tipo da pergunta, nunca o texto literal com dado de cliente.
- **Linha de base:** primeira medição, depois de existir.
- **Comparar em:** 14 dias de uso → manter, ajustar autonomia por ferramenta, ou remover a que não for usada.

## Como medir

Depende da métrica principal ser aprovada; proposta: painel simples com a contagem semanal dos eventos acima, sem
dado pessoal, visível para o Thiago e a equipe.

## Contrato e dados fixados (057-A, orquestradora, 17/11/2026)

**Decisões do Thiago (17/11/2026, "segue com 1a e o cartão"):**
1. A equipe fala com o agente numa **conversa própria "Agente da equipe"** no `/chat`, fixada no topo, uma por pessoa,
   só ela participa. Tudo o que ela escreve ali vai ao agente; grupos e diretas nunca passam pela IA.
2. Criar tarefa pela conversa vira **cartão** na resposta do agente, com o rascunho e os botões **Criar** / **Corrigir**.
   Faltando dado, a pessoa completa no cartão e só o clique grava (permissão conferida de novo). Completa, o agente cria
   direto (origem `agente_interno`) e o cartão mostra a tarefa criada.

**Fica para a 057-B:** triagem do ClickNM que propõe com IA (055 item 64), resumo/relatório com IA, WhatsApp interno.

**Correção da tabela "API" acima** (rotas que não existem no contrato): `listar_listas` é `GET /v1/clicknm/arvore`;
`ver_status_da_lista` é `GET /v1/clicknm/{donoTipo}/{id}/status`. Entram também `ver_painel_empresarial`,
`ver_painel_juridico` (049) e `ver_ligacao` (`GET /v1/ligacoes/{id}`, 050), que a tabela não listava.

### Fluxo (decisão 017, sem peça nova)

1. A pessoa envia pela rota de sempre (`POST /v1/chat/conversas/{id}/mensagens`). Se a conversa é do tipo `agente`, o
   chat publica `chat.pergunta_ao_agente.v1` (ids: conversa, mensagem, usuário) **na mesma transação** (barramento da 017).
2. O Orquestrador assina esse evento (job do River): confere o teto de gasto (spec 023), lê as últimas 10 mensagens da
   conversa pelo `chat`, classifica o domínio com o modelo rápido (`financeiro`, `analise`, `tarefas` ou `nenhum`),
   grava a decisão em `pedidos_agente_interno` e publica `agente_interno.pergunta.v1` (ids + domínio).
   A pergunta de agora vai inteira ao modelo até 40.000 caracteres (umas 15 páginas); acima disso vai o começo e a
   resposta avisa que o resto não foi lido. As falas anteriores seguem cortadas em 1.500.
3. O agente do domínio (`agente/financeiro`, `agente/analise`, `agente/tarefas`) roda o laço de IA **só com as
   ferramentas dele**, com a identidade da pessoa que perguntou (o que ela não vê na tela, o agente não vê).
4. A resposta volta ao chat como mensagem `doAgente` (autor nulo), avisada pelo SSE de sempre (`chat.mensagem`).
   `nenhum` responde que não sabe ajudar com aquilo e diz o que sabe fazer; não chama modelo de conversa.
   Enquanto o Caco escreve, o texto parcial (`chat.mensagem_parcial`) vai só às telas de quem perguntou.
5. Falha (provedor fora, teto, timeout de 60 s): mensagem do agente dizendo que não conseguiu agora; o pedido fica
   `falhou`; o job não repete a resposta (idempotência por `mensagem_id`).

### Ferramentas (contrato, `x-agente`)

| Domínio | Ferramenta | Rota de origem | Autonomia | Chama |
|---|---|---|---|---|
| financeiro | `consultar_recebimentos` | `GET /v1/recebimentos` | executar | `financeiro.ListarRecebimentos` |
| analise | `ver_painel_empresarial` | `GET /v1/painel/empresarial` | executar | `painel.VerEmpresarial` |
| analise | `ver_painel_juridico` | `GET /v1/painel/juridico` | executar | `painel.VerJuridico` |
| tarefas | `listar_listas` | `GET /v1/clicknm/arvore` | executar | `tarefa.Arvore` |
| tarefas | `listar_tarefas_da_lista` | `GET /v1/clicknm/listas/{id}/tarefas` | executar | `tarefa.TarefasDaListaClickNM` |
| tarefas | `ver_status_da_lista` | `GET /v1/clicknm/{donoTipo}/{id}/status` | executar | `tarefa.VerStatus` |
| tarefas | `ver_ligacao` | `GET /v1/ligacoes/{id}` | executar | `ligacao.Servico.Ver` (só sugere tarefa, nunca cria) |
| tarefas | `criar_tarefa_pela_conversa` | `POST /v1/tarefas` | com-aprovacao | completa: cria; faltando: proposta |

Rotas novas: `POST /v1/chat/agente` (abre ou devolve a conversa), `GET /v1/agente-interno/propostas/{id}`,
`POST .../{id}/aceitar` (corpo com o que a pessoa completou) e `POST .../{id}/recusar`. `MensagemChat` ganha `doAgente`
e `propostaId`; `ConversaChat.tipo` ganha `agente`; `Tarefa.origem` ganha `agente_interno`.

### Dados (migration 0150)

- `chat_conversas.tipo` aceita `agente`; uma por pessoa: índice único `(tenant_id, criado_por) WHERE tipo = 'agente'`.
- `chat_mensagens.do_agente boolean NOT NULL DEFAULT false`, `CHECK (NOT do_agente OR autor_id IS NULL)`, e
  `proposta_id uuid` (sem FK cruzada de módulo; o orquestrador é o dono da proposta).
- `tarefas.origem` aceita `agente_interno`.
- `pedidos_agente_interno` (dono: orquestrador): auditoria da 017. `tenant_id, id, usuario_id, conversa_id,
  mensagem_id` (UNIQUE com tenant: idempotência do job), `dominio`, `resultado` (`respondeu`, `propos`, `criou`,
  `fora_do_escopo`, `falhou`), `ferramentas text[]` (só nomes), `custo_centavos`, `criada_em`. **Nunca o texto.**
- `propostas_agente_interno` (dono: orquestrador): `tenant_id, id, pedido_id, usuario_id` (só ele decide),
  `conversa_id, status` (`aberta`, `aceita`, `recusada`, `expirada`), `rascunho jsonb`, `faltando text[]`, `tarefa_id`,
  `criada_em, decidida_em`. Aberta há 7 dias vira `expirada` na limpeza periódica que já existe.

Isto não contraria "nenhuma tabela nova só para existir o agente": as duas tabelas guardam auditoria (017) e a
confirmação humana (Agente integrado, item 2), não ferramentas.

### Eventos

`chat.pergunta_ao_agente.v1` (chat), `agente_interno.pergunta.v1`, `agente_interno.proposta_aceita.v1`,
`agente_interno.proposta_rejeitada.v1` (orquestrador). Só ids, domínio e resultado.

### Testes que provam (além dos de cada rota)

- Nenhuma ferramenta do agente interno está no Turno, e vice-versa (`permitidasNoTurno` continua fechada).
- Cada ferramenta do agente interno bate com o contrato (nome, descrição, autonomia), como `TestFerramentas_BatemComOContrato`.
- Tenant A perguntando nunca recebe dado do B; pessoa sem acesso a uma lista do ClickNM não recebe a lista pelo agente.
- Proposta só aceita pela pessoa que pediu (outro usuário: 404); aceitar duas vezes devolve a mesma tarefa.
- Faltando responsável ou prazo, nenhuma tarefa é criada sem o clique.
