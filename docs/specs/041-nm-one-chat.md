# 041 — NM ONE: Chat da equipe (`/chat`)

- **Status:** rascunho

Raspagem: `docs/produto/raspagem/chat.md` (NM ONE `5fc32e5`, 29/10/2026). Todo `arquivo:linha` sem pasta é do clone do
NM ONE. Regra, não código: nada do NM ONE é copiado. É o chat **interno da equipe** (`src/components/chat/`), não o
WhatsApp: nenhuma mensagem sai para cliente.

## Definição do dono

Só o que já está registrado na spec 030, na 032 e na decisão 015.

- **Quem usa:** o escritório (Pedro e a equipe, que usam o NM ONE hoje) (spec 030).
- **Por quê:** "o objetivo é migrar esse sistema todo" (decisão 015); "o sistema tem que ficar igualzinho, lembre de só
  mexer nos fundos" (Thiago, 29/10, spec 032).
- **A ideia:** a tela do NM ONE, igual, falando com o NM 2.0 em vez do Supabase (spec 030). No menu, o Chat fica no
  ambiente Empresarial, bloco "Começo do dia" (spec 032).
- **O que a pessoa vê:** a mesma tela de hoje. Nada de layout, texto ou fluxo muda (spec 030).

## Tamanho

- **Front:** 25 arquivos, 3.801 linhas, 2 acima de 250 (`useChat.ts` 399, `NovaConversaModal.tsx` 312). Do módulo: 15
  (página, 9 componentes de `chat/`, `useChat`, `useChatMensagens`, `useChatPresence`, `lib/chat.ts`, `lib/gravatar.ts`);
  o resto é de outro módulo (clientes, processos, tarefas, login, toast).
- **Tabelas:** 13; do módulo, 5 (`chat_conversas`, `chat_participantes`, `chat_mensagens`, `chat_mensagem_anexos`,
  `chat_reacoes`). O resto é de outro módulo (`profiles`, `clientes`, `cliente_anexos`, `organizacoes`, `processos`,
  `processo_movimentacoes`, `tarefas`, `tarefa_observacoes`).
- **RPC:** 0. **Edge functions:** 0. **Storage:** 4 buckets (do módulo: `chat-anexos`, `chat-capas`).
- **Tempo real:** `postgres_changes` em 4 tabelas (`useChat.ts:155-169`, `useChatMensagens.ts:109-121`), mais Presence e
  Broadcast do Supabase Realtime para "online" e "digitando" (`useChatPresence.ts:21`, `:57`), que a raspagem não marca.
- **Também usa o chat:** a conversa da pasta do cliente (`src/components/controladoria/ChatDaPasta.tsx`), deixada para
  cá pela spec 031 ("Fora do escopo", item 12), e o contador de não lidas do menu (`AppSidebar.tsx:175`), deixado
  para cá pela spec 032 ("Fora do escopo").

## O que o NM 2.0 já cobre

- **Usuários e sessão** (`usuarios`, `0030_cria_usuarios_e_sessoes.sql`): `profiles` vira `usuarios`; o
  `currentProfileId()` (`useChat.ts:47-52`) vira o usuário da sessão.
- **Tempo real:** o SSE único (`GET /v1/eventos`, `api/internal/plataforma/temporeal/`), decisão 001. Nada de
  WebSocket novo.
- **Arquivo em disco e conversão de áudio:** módulo `midia` (decisão 008): disco em `<MIDIA_DIR>/<tenant>/<id>`,
  detecção do tipo real, `ffmpeg` para m4a/aac. A tabela `midias` é presa a `mensagens` do WhatsApp
  (`0033_envio_e_midias.sql:20`, `mensagem_id NOT NULL`), por isso o chat guarda os metadados na tabela dele e usa só o
  armazenamento e a conversão do `midia`.
- **Processos** (spec 026) e **clientes** (spec 031) para os vínculos da conversa.

## Problema

No NM ONE a privacidade do chat é toda feita por RLS (`20260824000000_chat_module.sql:96-176`, mais duas correções em
`…000002` e `…000003`); sem Supabase, ela passa a ser regra do Go e precisa de teste. A lista conta as não lidas **no
navegador**, sobre as 2.000 mensagens mais recentes de todas as conversas (`useChat.ts:83-117`): conversa fora da janela
aparece com zero. É o mesmo defeito que o próprio NM ONE corrigiu no WhatsApp (`20260902000001_chat_estado_e_resumo.sql:7-10`)
e não corrigiu aqui. Conversa direta duplicada é possível: consulta e depois insere (`useChat.ts:193-220`). A conversa
da pasta também (`ChatDaPasta.tsx:50-90`, trava só no navegador).

## Comportamento esperado

### Lista e conversa

1. **Dado** a pessoa logada, **quando** abre `/chat`, **então** vê só as conversas em que é participante, mais recentes
   primeiro (`useChat.ts:64-71`, `:140`), sem as arquivadas (`ChatPage.tsx`), com busca por nome e os filtros todas,
   não lidas, grupos, diretas e canais (`ChatPage.tsx:36-45`).
2. **Nome exibido:** direta mostra o nome do outro participante ("Colaborador" se não houver); grupo e canal sem nome
   mostram "Grupo" ou "Canal" (`useChat.ts:121-127`).
3. **Não lidas:** mensagens de outra pessoa depois da minha `ultima_leitura_em` (`useChat.ts:113-116`), contadas **no
   banco**, por conversa e sem janela.
4. **Abrir a conversa marca como lida** (`ConversaThread.tsx:36-38`); enviar também (`useChatMensagens.ts:175`).
   **A DEFINIR:** lá a mensagem que chega com a conversa aberta conta como não lida até reabrir. Proposta: a tela marca
   lida ao receber o aviso da conversa aberta.
5. **Mensagens** em ordem de envio, separadas por "Hoje", "Ontem" ou a data (`lib/chat.ts:37-46`), com resposta citada,
   anexos e reações (`useChatMensagens.ts:77-96`). Lá vêm as 500 primeiras (`:49`): as mais novas somem numa conversa longa.
   Proposta: as 50 mais recentes e "carregar anteriores" por cursor.

### Criar

6. **Direta:** escolher uma pessoa da equipe abre a conversa que já existe com ela ou cria uma, os dois como admin
   (`useChat.ts:186-225`). Duas chamadas ao mesmo tempo dão **uma** conversa (UNIQUE, ver Dados).
7. **Grupo:** nome obrigatório e ao menos um participante (`NovaConversaModal.tsx:89-90`); descrição, capa, prioridade
   (normal, importante, urgente), data de encerramento opcional e vínculo com cliente ou processo (`:92-105`); quem cria
   entra como único admin (`useChat.ts:262-265`).
8. **Canal:** nome obrigatório (`NovaConversaModal.tsx:116`), público ou privado (padrão público, `:48`), participantes
   opcionais, capa (`useChat.ts:280-301`).
9. **Capa:** só imagem, até 3 MB (`NovaConversaModal.tsx:68-69`).
10. **Canal público:** lá a regra deixa qualquer um da equipe ver (`chat_module.sql:105`), mas a lista só parte das
    conversas em que a pessoa já está (`useChat.ts:65-68`) e não há botão de entrar. **A DEFINIR.** Proposta: manter
    como a tela se comporta hoje (só participante vê); "entrar em canal público" fica para depois.

### Mensagem

11. **Texto** (Enter envia), com `@primeironome` e `@todos` (`lib/chat.ts:9-21`). A menção é conferida **no Go** contra os
    participantes da conversa: nunca se menciona quem não está nela.
12. **Arquivo** até 25 MB (`ComposerChat.tsx:13`, `:61`); **áudio** gravado no navegador com a duração
    (`GravadorAudio.tsx:27-45`). Lá o áudio é sempre rotulado `audio/webm` (`:38`), mesmo no Safari, que grava mp4.
    Proposta: o Go detecta o tipo real e converte para m4a/aac pelo `midia`, que toca em todos os navegadores.
13. **Responder** uma mensagem cita o texto e o autor dela (`useChatMensagens.ts:79-90`).
14. **Reação** com os 7 emojis rápidos (`lib/chat.ts:3`); a mesma reação de novo tira (`useChatMensagens.ts:186-207`).
    Uma por pessoa, emoji e mensagem (`chat_module.sql:73`).
15. **Copiar** e **criar tarefa** a partir da mensagem (`MensagemBubble.tsx:197-201`). "Criar tarefa" é do módulo
    Tarefas, ainda não convertido: o item fica desligado até ele chegar (como na spec 031, item 39).
16. **Editar e apagar mensagem:** a regra lá permite (`chat_module.sql:134-139`), a tela não tem botão. Não entra.

### Painel da conversa

17. Mostra participantes, vínculos (cliente e processo), "Encerra em" e os arquivos enviados (`PainelInfoConversa.tsx`).
18. **Adicionar participante** (`useChat.ts:379-388`): qualquer participante, como lá (`…000003_chat_fix_rls_participantes.sql`).
19. **Silenciar** é por pessoa (`useChat.ts:345-356`). Lá não muda nada além do ícone: a conversa silenciada continua
    no contador. Proposta: manter como lá.
20. **Arquivar** é da conversa, para todos, e qualquer participante pode (`useChat.ts:321-330`, `chat_module.sql:113`).
    **A DEFINIR.** Proposta: manter como lá.
21. **Sair** apaga a minha participação (`useChat.ts:332-343`); a conversa some da minha lista.
22. **Grupo temporário:** passou do `encerra_em`, ele conta como arquivado. Lá o navegador grava `arquivada_em` ao listar
    (`useChat.ts:54-62`). Proposta: a query trata `encerra_em < now()` como arquivada, sem job e sem escrita.

### Tempo real, presença e "digitando"

23. **Aviso:** mensagem, reação, conversa ou participante mudou → aviso no SSE (`chat.mensagem`, `chat.reacao`,
    `chat.conversa`) na mesma transação (decisão 001). O aviso não leva texto; a tela relê pela API com a sessão e, se
    não for participante, recebe 404 e ignora.
24. **Online:** a direta mostra "Online" ou "Offline" (`ConversaThread.tsx:57-58`). **A DEFINIR.** Proposta: online =
    usuário com o SSE aberto, contado pelo hub em memória (servidor único, decisão 011); com duas instâncias, passa ao
    Redis (decisão 000).
25. **Digitando:** "Fulano está digitando…" some em 3,5 s (`useChatPresence.ts:41-66`). Proposta: `POST …/digitando`, no
    máximo um a cada 3 s, vira aviso `chat.digitando` com o usuário, sem gravar nada.

### Pasta do cliente e menu

26. **Conversa da pasta** (`ChatDaPasta.tsx:36-100`): abrir a pasta acha a conversa do cliente ou cria um grupo com o nome
    dele, descrição "Conversa da equipe sobre esta pasta" e **a equipe toda**; quem abre depois entra. Uma por cliente.
27. **Contador do menu** (`AppSidebar.tsx:175`): soma das não lidas, atualizado pelo aviso do SSE (spec 032).

### Cenários de falha

- **Primeira execução:** sem conversa, a lista mostra o estado vazio de hoje.
- **SSE caiu:** a tela reconecta e relê lista e conversa aberta (decisão 001); nada se perde.
- **Repetição:** enviar leva `idCliente` (UUID gerado na tela); repetir devolve a mesma mensagem. Direta e pasta são
  UNIQUE. Reação é PUT/DELETE idempotente.
- **Dado inválido:** texto vazio sem anexo, arquivo acima do limite, capa que não é imagem → 422 com o campo.
- **Falha parcial:** anexo grava o arquivo antes da transação; se a transação falhar, o arquivo órfão é apagado pelo
  mesmo caminho do `midia`. Lá a mensagem nascia antes do upload e ficava sem anexo (`useChatMensagens.ts:145-172`).
- **Sem permissão:** não participante pedindo conversa, mensagem ou anexo → 404 (`rules/api.md`).

## Fora do escopo

- Chamada de voz e vídeo e IA no chat (resumo, "perguntar à IA"): o próprio NM ONE deixou para depois
  (`chat_module.sql:1-3`).
- Editar e apagar mensagem (item 16); entrar em canal público (item 10).
- Vínculo com tarefa e audiência: as colunas existem lá (`chat_module.sql:16-17`), a tela nunca preenche
  (`NovaConversaModal.tsx:41-42`). Não entram.
- Mensagem `sistema`: o tipo existe (`chat_module.sql:46`), nada a produz.
- "Criar tarefa" (item 15) e "novo cliente" pelo combobox (`NewClienteModal`): ligam quando Tarefas e a 031-A estiverem
  na main.
- O estado de conversa de `20260902000001_chat_estado_e_resumo.sql` é do WhatsApp CRM, não deste chat.
- Agente: o chat é conversa privada da equipe; o agente não lê nem escreve aqui (`x-agente: nao`). **A DEFINIR.**
  Proposta: manter assim até haver caso de uso.

## Dados

Módulo dono: `chat` (`api/internal/chat/`). Todas com `tenant_id` e índice começando por ele (`rules/banco.md`).
A RLS do NM ONE vira **uma regra na query:** toda leitura e escrita junta `chat_participantes` com o usuário da sessão.

| Tabela NM 2.0 | De onde vem | Colunas e índices |
|---|---|---|
| `chat_conversas` | `chat_conversas` (`chat_module.sql:6-23`) | `tipo` CHECK (`direta`, `grupo`, `canal`), `nome`, `descricao`, `capa_midia` (caminho no disco), `publico`, `prioridade` CHECK (3), `cliente_id` → `clientes` (031), `processo_id` → `processos` (026), `da_pasta` bool, `par_direto` text (os dois ids em ordem, só na direta), `encerra_em`, `arquivada_em`, `criado_por` → `usuarios`, `criada_em`, `atualizada_em`. UNIQUE `(tenant_id, par_direto)`; UNIQUE parcial `(tenant_id, cliente_id) WHERE da_pasta`; índice `(tenant_id, atualizada_em DESC)` |
| `chat_participantes` | `chat_participantes` (`:25-34`) | `conversa_id`, `usuario_id` → `usuarios`, `admin`, `silenciado`, `ultima_leitura_em`, `entrou_em`. PK `(tenant_id, conversa_id, usuario_id)`; índice `(tenant_id, usuario_id)` |
| `chat_mensagens` | `chat_mensagens` (`:36-46`) | `conversa_id`, `autor_id` → `usuarios`, `texto`, `tipo` CHECK (`texto`, `arquivo`, `audio`), `resposta_a_id`, `mencionados uuid[]`, `id_cliente uuid`, `criada_em`. UNIQUE `(tenant_id, autor_id, id_cliente)`; índice `(tenant_id, conversa_id, criada_em DESC)` |
| `chat_anexos` | `chat_mensagem_anexos` (`:48-57`) | `mensagem_id`, `caminho` (disco do `midia`), `nome_arquivo`, `mime` (detectado), `tamanho`, `duracao_segundos`, `sha256`. Índice `(tenant_id, mensagem_id)` |
| `chat_reacoes` | `chat_reacoes` (`:59-66`) | `mensagem_id`, `usuario_id`, `emoji` CHECK (os 7 de `lib/chat.ts:3`). PK `(tenant_id, mensagem_id, usuario_id, emoji)` |

- **Consistência (decisão 003):** direta por `ON CONFLICT (tenant_id, par_direto)`; pasta por `ON CONFLICT` na UNIQUE
  parcial; entrar na pasta por `ON CONFLICT DO NOTHING` (`ChatDaPasta.tsx:58-64`); a mensagem atualiza
  `atualizada_em` da conversa no mesmo `INSERT … ; UPDATE` (lá era trigger, `chat_module.sql:180-191`); aviso na mesma
  transação. Não lidas numa query só com `count(*) FILTER`, sem query dentro de `for`.
- `editado_em` e o tipo `sistema` não entram (itens 16 e Fora).

## Contrato

Rotas novas em `contrato/openapi.yaml`, todas `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente`,
`x-agente: nao` (motivo: conversa privada da equipe). Não participante → 404.

| Caso de uso | Rota | Substitui |
|---|---|---|
| Listar conversas com não lidas e última mensagem | `GET /v1/chat/conversas` | `montarConversas` (4 leituras, `useChat.ts:64-141`) e `arquivarExpiradas` |
| Total de não lidas (menu) | `GET /v1/chat/nao-lidas` | `useChatUnreadTotal` (`useChat.ts:174-177`) |
| Abrir direta | `POST /v1/chat/diretas` `{usuarioId}` → 200 existente ou 201 | `useCriarConversaDireta` |
| Criar grupo ou canal | `POST /v1/chat/conversas` | `useCriarConversaGrupo`, `useCriarConversaCanal` |
| Trocar capa / ver capa | `PUT`/`GET /v1/chat/conversas/{id}/capa` (multipart, 3 MB) | bucket `chat-capas` (URL pública, `useChat.ts:358-377`) |
| Marcar lida | `POST /v1/chat/conversas/{id}/lida` | `useMarcarConversaLida` |
| Silenciar | `PUT /v1/chat/conversas/{id}/silenciado` | `useSilenciarConversa` |
| Arquivar | `POST /v1/chat/conversas/{id}/arquivar` | `useArquivarConversa` |
| Adicionar participantes / sair | `POST /v1/chat/conversas/{id}/participantes`, `DELETE …/participantes/eu` | `useAdicionarParticipante`, `useSairDaConversa` |
| Ler mensagens | `GET /v1/chat/conversas/{id}/mensagens?antes=<cursor>` | `montarMensagens` (4 leituras) |
| Enviar texto | `POST /v1/chat/conversas/{id}/mensagens` `{texto, respostaAId, idCliente}` | insert + menções + leitura (`useChatMensagens.ts:136-184`) |
| Enviar arquivo ou áudio | `POST /v1/chat/conversas/{id}/mensagens/anexo` (multipart, 25 MB) | bucket `chat-anexos` + `chat_mensagem_anexos` |
| Baixar anexo | `GET /v1/chat/anexos/{id}` (`nosniff`, decisão 008) | `createSignedUrl` (`useChatMensagens.ts:210-220`) |
| Reagir / tirar | `PUT`/`DELETE /v1/chat/mensagens/{id}/reacoes/{emoji}` | `useReagir` (consulta e depois insere) |
| Digitando | `POST /v1/chat/conversas/{id}/digitando` (`x-limites`: 1 a cada 3 s) | Broadcast (`useChatPresence.ts:44-87`) |
| Quem está online | `GET /v1/chat/online` | Presence (`useChatPresence.ts:10-39`) |
| Conversa da pasta | `POST /v1/clientes/{id}/chat` (acha ou cria, e me põe nela) | `useConversaDaPasta` (`ChatDaPasta.tsx:36-100`) |
| Pessoas da equipe | `GET /v1/chat/pessoas` (id, nome, avatar) | `useTeamProfiles` (`useUserRole.ts`) |

- **`x-limites`:** envio 60/min por usuário; anexo 25 MB e 10/min; capa 3 MB.
- **Evento SSE:** o `Aviso` (`temporeal/hub.go:23-27`) ganha `usuarioId` opcional, só para `chat.digitando`; os outros
  tipos usam `conversaId` com o id da conversa do chat. Os tipos novos vão no contrato de eventos.
- **Pessoas da equipe:** **A DEFINIR.** Proposta: a rota fica no chat agora; quando a spec 040 (Equipe) trouxer a lista de
  usuários, o chat passa a usar a dela.

## Front

Vai para `web/src/features/chat/` (decisão 005), depois do backend no Go. Rota `/chat` no TanStack Router.

| NM ONE | Linhas | No NM 2.0 |
|---|---|---|
| `src/pages/ChatPage.tsx` | 147 | rota `/chat` |
| `src/hooks/useChat.ts` | 399 | quebra em `api/conversas.ts` (lista e não lidas), `api/criar-conversa.ts` e `api/acoes-da-conversa.ts`; `iniciais` e `outrosParticipantes` vão para `lib/` |
| `src/components/chat/NovaConversaModal.tsx` | 312 | quebra em modal com abas e um formulário por aba (direta, grupo, canal) |
| `src/hooks/useChatMensagens.ts` | 221 | `api/mensagens.ts`; sai o upload direto ao storage |
| `src/hooks/useChatPresence.ts` | 88 | lê `chat.digitando` do SSE único e `GET /v1/chat/online` |
| `src/components/chat/` (Painel, Bolha, Composer, Thread, Seletor, ListItem, Gravador) | 934 | entram como estão, trocando os hooks |
| `src/lib/chat.ts`, `src/lib/gravatar.ts` | 179 | entram; `detectarMencoes` fica só para destacar, quem decide é o Go |
| `src/lib/caminhoDoArquivo.ts` | 49 | sai: o caminho é do servidor |
| `ChatDaPasta.tsx` (322, raspagem da 031) | — | entra na feature `chat`; a rota da pasta junta pela `index.ts` |
| `useClientes`, `useProcessos`, `ClienteCombobox`, `ProcessoCombobox` | 599 | de outro módulo: pela `index.ts` das features `controladoria` e `processos` |
| `useTarefas`, `NewTarefaModal`, `NewClienteModal` | 439 | não entram (Fora do escopo) |
| `useAuth`, `useUserRole` (`supabase.auth`, 6 chamadas) | 247 | viram a sessão por cookie (spec 002) e `GET /v1/eu` |

- O `postgres_changes` sai: o SSE único invalida `['chat-conversas']` e `['chat-mensagens', id]`.
- O contador do menu entra no `AppSidebar` da spec 032 pela `index.ts` da feature `chat`.

## Riscos

- **Privacidade:** o chat guarda conversa privada. Teste por rota: tenant A não lê o B (404) e não participante do mesmo
  tenant também não (404), inclusive no anexo e na capa.
- **Aviso para o tenant todo:** o SSE vai a todas as telas do escritório. Mitigação: o aviso não leva texto nem nome.
- **Presença em memória:** perde-se ao reiniciar o servidor; volta quando a tela reconecta.
- **Disco:** anexos de 25 MB enchem o volume do `midia`; entram no backup (decisão 008).
- Volta atrás: rotas novas; tirar o Chat do menu desliga o módulo sem tocar no resto.

## Valor e medição

- **Loop de valor:** dúvida sobre um caso → mensagem a quem sabe → resposta → conversa fica ligada à pasta.
- **Hipótese:** com a conversa da equipe no sistema e ligada ao cliente, menos recado se perde fora dele, porque a
  conversa fica na pasta.
- **Métrica principal:** conversas com resposta em até 1 hora útil, por semana.
- **Métricas de proteção:** mensagens com mais de 24 h sem leitura; 404 de não participante (deve ser zero na tela).
- **Eventos (sem dado pessoal):** `chat_mensagem_enviada` (tipo, tipo da conversa), `chat_conversa_criada` (tipo,
  com vínculo ou não).
- **Linha de base:** primeira medição.
- **Comparar em:** 30 dias de uso → manter, ajustar ou remover.

## Como medir

Testes do Go por cenário (1–27), o teste de isolamento por tenant e por participante, e captura lado a lado da tela com
o NM ONE.

## Partes da entrega

Cada parte é um PR de até ~400 linhas.

1. **041-A Banco e conversa de texto:** migration das 5 tabelas, lista, não lidas, direta, grupo e canal, ler e enviar
   texto, lida, avisos no SSE.
2. **041-B Anexo, áudio, capa e reação:** pelo armazenamento e conversão do `midia`.
3. **041-C Painel, pasta e presença:** participantes, silenciar, arquivar, sair, conversa da pasta (depende da 031-A),
   digitando e online.
4. **041-D Tela (lista e nova conversa)**, **041-E Tela (conversa e painel)**, **041-F Pasta e contador do menu**: igual
   ao NM ONE, captura lado a lado.

**Depende de:** 031 (clientes e a pasta), 026 (processos), 032 (menu). **Não depende** de Funil, Marketing, Financeiro
nem BI.

## A DEFINIR (resumo)

1. Marcar lida com a conversa aberta (item 4) → **proposta:** sim, ao receber o aviso.
2. Canal público (item 10) → **proposta:** como hoje, só participante vê.
3. Silenciar no contador (item 19) → **proposta:** como lá, continua contando.
4. Quem arquiva (item 20) → **proposta:** como lá, qualquer participante, para todos.
5. Online (item 24) → **proposta:** hub em memória; Redis quando houver duas instâncias.
6. Agente no chat (Fora) → **proposta:** não lê nem escreve.
7. Lista de pessoas (Contrato) → **proposta:** rota no chat até a 040 chegar.
