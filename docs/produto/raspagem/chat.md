# Raspagem do NM ONE: /chat (NM ONE 5fc32e5 de 2026-10-29)

Gerado por `scripts/raspa-nm-one.py`; não editar à mão. Regra, não código: nada daqui é copiado.

É o **teto**: entra tudo que os imports da tela alcançam, inclusive hooks de outro módulo que um componente importa. A coluna Imports diz a quantos passos da página o uso aparece; quanto maior, mais provável que seja de outro módulo. Escrita feita só por rpc e `.from(variável)` não aparecem em Lê/Escreve.

## Telas

- `/chat` → ChatPage (`src/pages/ChatPage.tsx`)

## Arquivos do front (25, 3801 linhas)

Acima de 250 linhas precisam ser quebrados ao entrar no `web/`.

- `src/hooks/useChat.ts`: 399 ⚠
- `src/components/chat/NovaConversaModal.tsx`: 312 ⚠
- `src/hooks/useProcessos.ts`: 248
- `src/hooks/useChatMensagens.ts`: 221
- `src/hooks/useClientes.ts`: 219
- `src/components/chat/PainelInfoConversa.tsx`: 211
- `src/components/chat/MensagemBubble.tsx`: 207
- `src/hooks/use-toast.ts`: 187
- `src/hooks/useTarefas.ts`: 168
- `src/pages/ChatPage.tsx`: 147
- `src/components/chat/ComposerChat.tsx`: 146
- `src/components/chat/ConversaThread.tsx`: 143
- `src/components/processos/NewClienteModal.tsx`: 138
- `src/components/tarefas/NewTarefaModal.tsx`: 133
- `src/hooks/useAuth.ts`: 125
- `src/hooks/useUserRole.ts`: 122
- `src/lib/chat.ts`: 122
- `src/hooks/useChatPresence.ts`: 88
- `src/components/chat/SeletorParticipantes.tsx`: 78
- `src/components/chat/ConversaListItem.tsx`: 77
- `src/components/processos/ClienteCombobox.tsx`: 76
- `src/components/chat/GravadorAudio.tsx`: 72
- `src/lib/gravatar.ts`: 57
- `src/components/processos/ProcessoCombobox.tsx`: 56
- `src/lib/caminhoDoArquivo.ts`: 49

## Tabelas (13)

| Tabela | Imports | Lê | Escreve | Nasce em | Políticas RLS vivas |
|---|---|---|---|---|---|
| `chat_conversas` | 1 | `src/hooks/useChat.ts:76` | `src/hooks/useChat.ts:211`, `src/hooks/useChat.ts:244`, `src/hooks/useChat.ts:288`, `src/hooks/useChat.ts:325` e mais 2 | `20260824000000_chat_module.sql` | 3 |
| `chat_mensagens` | 1 | `src/hooks/useChat.ts:84`, `src/hooks/useChatMensagens.ts:45` | `src/hooks/useChatMensagens.ts:146` | `20260824000000_chat_module.sql` | 4 |
| `chat_participantes` | 1 | `src/hooks/useChat.ts:194`, `src/hooks/useChat.ts:203`, `src/hooks/useChat.ts:66`, `src/hooks/useChat.ts:80` | `src/hooks/useChat.ts:217`, `src/hooks/useChat.ts:263`, `src/hooks/useChat.ts:295`, `src/hooks/useChat.ts:311` e mais 4 | `20260824000000_chat_module.sql` | 4 |
| `profiles` | 1 | `src/hooks/useChat.ts:50`, `src/hooks/useChatMensagens.ts:59`, `src/hooks/useClientes.ts:161`, `src/hooks/useProcessos.ts:184` e mais 5 | `src/hooks/useUserRole.ts:109` | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 3 |
| `chat_mensagem_anexos` | 2 | `src/hooks/useChatMensagens.ts:57` | `src/hooks/useChatMensagens.ts:165` | `20260824000000_chat_module.sql` | 2 |
| `chat_reacoes` | 2 | `src/hooks/useChatMensagens.ts:193`, `src/hooks/useChatMensagens.ts:58` | `src/hooks/useChatMensagens.ts:200`, `src/hooks/useChatMensagens.ts:202` | `20260824000000_chat_module.sql` | 3 |
| `cliente_anexos` | 3 | `src/hooks/useClientes.ts:189` | — | `20260802_controladoria.sql` | 3 |
| `clientes` | 3 | `src/hooks/useClientes.ts:134`, `src/hooks/useClientes.ts:148` | `src/hooks/useClientes.ts:167`, `src/hooks/useClientes.ts:193`, `src/hooks/useClientes.ts:207` | `20260726_processos_module.sql` | 3 |
| `organizacoes` | 3 | `src/lib/caminhoDoArquivo.ts:21` | — | `20261027_organizacoes.sql` | 2 |
| `processo_movimentacoes` | 3 | `src/hooks/useProcessos.ts:155` | `src/hooks/useProcessos.ts:226` | `20260726_processos_module.sql` | 2 |
| `processos` | 3 | `src/hooks/useProcessos.ts:117`, `src/hooks/useProcessos.ts:145` | `src/hooks/useProcessos.ts:190` | `20260726_processos_module.sql` | 3 |
| `tarefa_observacoes` | 3 | `src/hooks/useTarefas.ts:143` | `src/hooks/useTarefas.ts:160` | `20260801_meu_painel.sql` | 2 |
| `tarefas` | 3 | `src/hooks/useTarefas.ts:73` | `src/hooks/useTarefas.ts:108`, `src/hooks/useTarefas.ts:119`, `src/hooks/useTarefas.ts:130`, `src/hooks/useTarefas.ts:97` | `20260801_meu_painel.sql` | 4 |

## Tabela por variável (ler à mão) (0)

Nenhum.

## Funções SQL (rpc) (0)

Nenhum.

## Storage (buckets) (4)

- `chat-anexos`: `src/hooks/useChatMensagens.ts:163`, `src/hooks/useChatMensagens.ts:211`, `src/hooks/useChatMensagens.ts:217`
- `chat-capas`: `src/hooks/useChat.ts:360`, `src/hooks/useChat.ts:362`
- `cliente-anexos`: `src/hooks/useClientes.ts:191`
- `processo-movimentacoes`: `src/hooks/useProcessos.ts:219`

## Tempo real (1)

- `postgres_changes`: `src/hooks/useChat.ts`, `src/hooks/useChatMensagens.ts`

## Login (supabase.auth) (6)

- `getSession`: `src/hooks/useAuth.ts:26`
- `getUser`: `src/hooks/useChat.ts:48`, `src/hooks/useClientes.ts:159`, `src/hooks/useProcessos.ts:182`, `src/hooks/useProcessos.ts:208` e mais 1
- `onAuthStateChange`: `src/hooks/useAuth.ts:17`
- `signInWithPassword`: `src/hooks/useAuth.ts:75`
- `signOut`: `src/hooks/useAuth.ts:100`
- `signUp`: `src/hooks/useAuth.ts:46`

## Edge functions (0)

