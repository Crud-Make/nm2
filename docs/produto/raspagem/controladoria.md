# Raspagem do NM ONE: /controladoria, /controladoria/:id (NM ONE 5fc32e5 de 2026-10-29)

Gerado por `scripts/raspa-nm-one.py`; não editar à mão. Regra, não código: nada daqui é copiado.

É o **teto**: entra tudo que os imports da tela alcançam, inclusive hooks de outro módulo que um componente importa. A coluna Imports diz a quantos passos da página o uso aparece; quanto maior, mais provável que seja de outro módulo. Escrita feita só por rpc e `.from(variável)` não aparecem em Lê/Escreve.

## Telas

- `/controladoria` → ControladoriaPage (`src/pages/ControladoriaPage.tsx`)
- `/controladoria/:id` → ClientePastaPage (`src/pages/ClientePastaPage.tsx`)

## Arquivos do front (49, 9816 linhas)

Acima de 250 linhas precisam ser quebrados ao entrar no `web/`.

- `src/pages/ClientePastaPage.tsx`: 657 ⚠
- `src/pages/ControladoriaPage.tsx`: 615 ⚠
- `src/lib/documentos/conversores.ts`: 541 ⚠
- `src/hooks/useAudiencias.ts`: 517 ⚠
- `src/components/documentos/ConversorDocumentos.tsx`: 499 ⚠
- `src/components/controladoria/DemandaDoCliente.tsx`: 454 ⚠
- `src/components/documentos/EscanerDocumento.tsx`: 454 ⚠
- `src/hooks/useChat.ts`: 399 ⚠
- `src/hooks/useProducaoJuridica.ts`: 379 ⚠
- `src/components/controladoria/ChatDaPasta.tsx`: 322 ⚠
- `src/hooks/useLeads.ts`: 257 ⚠
- `src/lib/documentos/imagem.ts`: 249
- `src/hooks/useProcessos.ts`: 248
- `src/hooks/useFinanceiro.ts`: 236
- `src/hooks/useChatMensagens.ts`: 221
- `src/hooks/useClientes.ts`: 219
- `src/components/documentos/GuardarNaPasta.tsx`: 218
- `src/hooks/use-toast.ts`: 187
- `src/hooks/useBarema.ts`: 179
- `src/components/controladoria/BaremaManagerModal.tsx`: 177
- `src/hooks/useTarefas.ts`: 168
- `src/components/controladoria/CabecalhoDaDemanda.tsx`: 168
- `src/components/controladoria/NewClientePastaModal.tsx`: 161
- `src/components/controladoria/PastaCliente.tsx`: 160
- `src/components/documentos/formatos.tsx`: 157
- `src/components/chat/ComposerChat.tsx`: 146
- `src/hooks/useAuth.ts`: 125
- `src/hooks/useUserRole.ts`: 122
- `src/lib/chat.ts`: 122
- `src/components/controladoria/IniciarProducaoModal.tsx`: 121
- `src/components/controladoria/StatusDot.tsx`: 120
- `src/hooks/useClienteAnexos.ts`: 112
- `src/components/layout/FaixaDeNumeros.tsx`: 110
- `src/hooks/useControladoria.ts`: 101
- `src/lib/status-cliente.ts`: 86
- `src/components/controladoria/UploadAnexoModal.tsx`: 85
- `src/lib/financeiroPeriodos.ts`: 75
- `src/components/layout/PageHeader.tsx`: 74
- `src/components/chat/GravadorAudio.tsx`: 72
- `src/components/controladoria/LeadCombobox.tsx`: 70
- `src/hooks/useGuardarDocumento.ts`: 67
- `src/lib/gravatar.ts`: 57
- `src/components/documentos/DocumentosProvider.tsx`: 55
- `src/lib/financeiroContas.ts`: 51
- `src/lib/caminhoDoArquivo.ts`: 49
- `src/components/layout/BotaoIcone.tsx`: 48
- `src/lib/documentos/arquivo.ts`: 44
- `src/components/shared/AiSummaryCard.tsx`: 34
- `src/components/shared/FaseDoisCard.tsx`: 28

## Tabelas (30)

| Tabela | Imports | Lê | Escreve | Nasce em | Políticas RLS vivas |
|---|---|---|---|---|---|
| `audiencia_barema_itens` | 1 | `src/hooks/useAudiencias.ts:351`, `src/hooks/useAudiencias.ts:369` | `src/hooks/useAudiencias.ts:242`, `src/hooks/useAudiencias.ts:387`, `src/hooks/useAudiencias.ts:401`, `src/hooks/useAudiencias.ts:417` | `20260809000000_audiencias_centro_preparacao.sql` | 4 |
| `audiencias` | 1 | `src/hooks/useAudiencias.ts:193`, `src/hooks/useAudiencias.ts:209`, `src/hooks/useControladoria.ts:35` | `src/hooks/useAudiencias.ts:224`, `src/hooks/useAudiencias.ts:286`, `src/hooks/useAudiencias.ts:309`, `src/hooks/useAudiencias.ts:333` | `20260728_audiencias_module.sql` | 3 |
| `chat_conversas` | 1 | `src/components/controladoria/ChatDaPasta.tsx:51`, `src/hooks/useChat.ts:76` | `src/components/controladoria/ChatDaPasta.tsx:75`, `src/hooks/useChat.ts:211`, `src/hooks/useChat.ts:244`, `src/hooks/useChat.ts:288` e mais 3 | `20260824000000_chat_module.sql` | 3 |
| `chat_participantes` | 1 | `src/hooks/useChat.ts:194`, `src/hooks/useChat.ts:203`, `src/hooks/useChat.ts:66`, `src/hooks/useChat.ts:80` | `src/components/controladoria/ChatDaPasta.tsx:61`, `src/components/controladoria/ChatDaPasta.tsx:88`, `src/hooks/useChat.ts:217`, `src/hooks/useChat.ts:263` e mais 6 | `20260824000000_chat_module.sql` | 4 |
| `cliente_anexos` | 1 | `src/hooks/useClienteAnexos.ts:25`, `src/hooks/useClientes.ts:189` | `src/hooks/useClienteAnexos.ts:57`, `src/hooks/useClienteAnexos.ts:84`, `src/hooks/useClienteAnexos.ts:98` | `20260802_controladoria.sql` | 3 |
| `cliente_barema_itens` | 1 | `src/hooks/useBarema.ts:119`, `src/hooks/useControladoria.ts:33`, `src/hooks/useGuardarDocumento.ts:25` | `src/hooks/useBarema.ts:143`, `src/hooks/useBarema.ts:168`, `src/hooks/useGuardarDocumento.ts:53` | `20260802_controladoria.sql` | 4 |
| `clientes` | 1 | `src/hooks/useClientes.ts:134`, `src/hooks/useClientes.ts:148`, `src/hooks/useControladoria.ts:32` | `src/hooks/useClientes.ts:167`, `src/hooks/useClientes.ts:193`, `src/hooks/useClientes.ts:207` | `20260726_processos_module.sql` | 3 |
| `lead_messages` | 1 | `src/hooks/useLeads.ts:122` | `src/hooks/useLeads.ts:245` | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 3 |
| `lead_status_history` | 1 | `src/hooks/useLeads.ts:159` | — | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 2 |
| `leads` | 1 | `src/hooks/useControladoria.ts:47`, `src/hooks/useFinanceiro.ts:227`, `src/hooks/useLeads.ts:79`, `src/hooks/useLeads.ts:94` | `src/hooks/useLeads.ts:195`, `src/hooks/useLeads.ts:220` | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 5 |
| `pautas_audiencia` | 1 | `src/hooks/useAudiencias.ts:458` | `src/hooks/useAudiencias.ts:441` | `20260728_audiencias_module.sql` | 2 |
| `post_sale_stages` | 1 | `src/hooks/useLeads.ts:176` | — | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 3 |
| `processo_movimentacoes` | 1 | `src/hooks/useProcessos.ts:155` | `src/hooks/useProcessos.ts:226` | `20260726_processos_module.sql` | 2 |
| `processos` | 1 | `src/hooks/useControladoria.ts:34`, `src/hooks/useProcessos.ts:117`, `src/hooks/useProcessos.ts:145` | `src/hooks/useProcessos.ts:190` | `20260726_processos_module.sql` | 3 |
| `producao_biblioteca` | 1 | `src/hooks/useProducaoJuridica.ts:219` | `src/hooks/useProducaoJuridica.ts:233`, `src/hooks/useProducaoJuridica.ts:244` | `20260731_producao_juridica_fase1.sql` | 4 |
| `producao_documentos` | 1 | `src/hooks/useProducaoJuridica.ts:258` | `src/hooks/useProducaoJuridica.ts:281`, `src/hooks/useProducaoJuridica.ts:297`, `src/hooks/useProducaoJuridica.ts:308` | `20260731_producao_juridica_fase1.sql` | 4 |
| `producao_favoritos` | 1 | `src/hooks/useProducaoJuridica.ts:188` | `src/hooks/useProducaoJuridica.ts:202`, `src/hooks/useProducaoJuridica.ts:205` | `20260731_producao_juridica_fase1.sql` | 3 |
| `producao_modelos` | 1 | `src/hooks/useProducaoJuridica.ts:135` | `src/hooks/useProducaoJuridica.ts:151`, `src/hooks/useProducaoJuridica.ts:162`, `src/hooks/useProducaoJuridica.ts:173` | `20260731_producao_juridica_fase1.sql` | 4 |
| `profiles` | 1 | `src/hooks/useAudiencias.ts:150`, `src/hooks/useAudiencias.ts:157`, `src/hooks/useBarema.ts:129`, `src/hooks/useBarema.ts:166` e mais 16 | `src/hooks/useUserRole.ts:109` | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 3 |
| `tarefa_observacoes` | 1 | `src/hooks/useTarefas.ts:143` | `src/hooks/useTarefas.ts:160` | `20260801_meu_painel.sql` | 2 |
| `tarefas` | 1 | `src/hooks/useTarefas.ts:73` | `src/hooks/useAudiencias.ts:251`, `src/hooks/useTarefas.ts:108`, `src/hooks/useTarefas.ts:119`, `src/hooks/useTarefas.ts:130` e mais 1 | `20260801_meu_painel.sql` | 4 |
| `barema_template_itens` | 2 | — | `src/hooks/useBarema.ts:104`, `src/hooks/useBarema.ts:68`, `src/hooks/useBarema.ts:93` | `20260802_controladoria.sql` | 4 |
| `barema_templates` | 2 | `src/hooks/useBarema.ts:44` | `src/hooks/useBarema.ts:61`, `src/hooks/useBarema.ts:82` | `20260802_controladoria.sql` | 4 |
| `chat_mensagem_anexos` | 2 | `src/hooks/useChatMensagens.ts:57` | `src/hooks/useChatMensagens.ts:165` | `20260824000000_chat_module.sql` | 2 |
| `chat_mensagens` | 2 | `src/hooks/useChat.ts:84`, `src/hooks/useChatMensagens.ts:45` | `src/hooks/useChatMensagens.ts:146` | `20260824000000_chat_module.sql` | 4 |
| `chat_reacoes` | 2 | `src/hooks/useChatMensagens.ts:193`, `src/hooks/useChatMensagens.ts:58` | `src/hooks/useChatMensagens.ts:200`, `src/hooks/useChatMensagens.ts:202` | `20260824000000_chat_module.sql` | 3 |
| `organizacoes` | 2 | `src/lib/caminhoDoArquivo.ts:21` | — | `20261027_organizacoes.sql` | 2 |
| `honorario_parcelas` | 5 | — | `src/hooks/useFinanceiro.ts:192`, `src/hooks/useFinanceiro.ts:210` | `20260901000005_financeiro.sql` | 4 |
| `honorarios` | 5 | `src/hooks/useFinanceiro.ts:74` | `src/hooks/useFinanceiro.ts:158` | `20260901000005_financeiro.sql` | 4 |
| `pagamentos_a_confirmar` | 5 | `src/hooks/useFinanceiro.ts:98` | — | `20260901000005_financeiro.sql` | 4 |

## Tabela por variável (ler à mão) (0)

Nenhum.

## Funções SQL (rpc) (2)

- `confirmar_pagamento`: `src/hooks/useFinanceiro.ts:118`
- `descartar_pagamento`: `src/hooks/useFinanceiro.ts:136`

## Storage (buckets) (5)

- `chat-anexos`: `src/hooks/useChatMensagens.ts:163`, `src/hooks/useChatMensagens.ts:211`, `src/hooks/useChatMensagens.ts:217`
- `chat-capas`: `src/hooks/useChat.ts:360`, `src/hooks/useChat.ts:362`
- `cliente-anexos`: `src/hooks/useClienteAnexos.ts:108`, `src/hooks/useClienteAnexos.ts:53`, `src/hooks/useClienteAnexos.ts:97`, `src/hooks/useClientes.ts:191`
- `pautas-audiencia`: `src/hooks/useAudiencias.ts:438`
- `processo-movimentacoes`: `src/hooks/useProcessos.ts:219`

## Tempo real (1)

- `postgres_changes`: `src/hooks/useChat.ts`, `src/hooks/useChatMensagens.ts`

## Login (supabase.auth) (6)

- `getSession`: `src/hooks/useAuth.ts:26`
- `getUser`: `src/hooks/useAudiencias.ts:148`, `src/hooks/useBarema.ts:165`, `src/hooks/useBarema.ts:57`, `src/hooks/useChat.ts:48` e mais 6
- `onAuthStateChange`: `src/hooks/useAuth.ts:17`
- `signInWithPassword`: `src/hooks/useAuth.ts:75`
- `signOut`: `src/hooks/useAuth.ts:100`
- `signUp`: `src/hooks/useAuth.ts:46`

## Edge functions (0)

