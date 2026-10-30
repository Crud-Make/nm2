# Raspagem do NM ONE: /audiencias, /audiencias/:id (NM ONE 5fc32e5 de 2026-10-29)

Gerado por `scripts/raspa-nm-one.py`; não editar à mão. Regra, não código: nada daqui é copiado.

É o **teto**: entra tudo que os imports da tela alcançam, inclusive hooks de outro módulo que um componente importa. A coluna Imports diz a quantos passos da página o uso aparece; quanto maior, mais provável que seja de outro módulo. Escrita feita só por rpc e `.from(variável)` não aparecem em Lê/Escreve.

## Telas

- `/audiencias` → AudienciasPage (`src/pages/AudienciasPage.tsx`)
- `/audiencias/:id` → AudienciaDetailPage (`src/pages/AudienciaDetailPage.tsx`)

## Arquivos do front (38, 5821 linhas)

Acima de 250 linhas precisam ser quebrados ao entrar no `web/`.

- `src/hooks/useAudiencias.ts`: 517 ⚠
- `src/components/agenda/EventModal.tsx`: 396 ⚠
- `src/hooks/useProducaoJuridica.ts`: 379 ⚠
- `src/pages/AudienciasPage.tsx`: 271 ⚠
- `src/hooks/useLeads.ts`: 257 ⚠
- `src/hooks/useProcessos.ts`: 248
- `src/hooks/useClientes.ts`: 219
- `src/pages/AudienciaDetailPage.tsx`: 217
- `src/hooks/useTestemunhas.ts`: 199
- `src/hooks/use-toast.ts`: 187
- `src/components/audiencias/TestemunhaCard.tsx`: 175
- `src/components/audiencias/NewAudienciaModal.tsx`: 171
- `src/hooks/useTarefas.ts`: 168
- `src/components/audiencias/NewTestemunhaModal.tsx`: 162
- `src/hooks/useSellers.ts`: 153
- `src/components/audiencias/BaremaChecklist.tsx`: 152
- `src/components/audiencias/DocumentosAudienciaTab.tsx`: 144
- `src/components/processos/NewClienteModal.tsx`: 138
- `src/components/audiencias/PosAudienciaCard.tsx`: 135
- `src/hooks/useAuth.ts`: 125
- `src/hooks/useUserRole.ts`: 122
- `src/hooks/useLeadTasks.ts`: 116
- `src/components/producao/DocumentoEditorModal.tsx`: 115
- `src/components/audiencias/AcordoConciliacaoCard.tsx`: 113
- `src/components/audiencias/AudienciaMonthView.tsx`: 111
- `src/components/layout/FaixaDeNumeros.tsx`: 110
- `src/components/audiencias/ImportarPautaModal.tsx`: 93
- `src/components/agenda/PersonCombobox.tsx`: 84
- `src/components/processos/ClienteCombobox.tsx`: 76
- `src/components/layout/PageHeader.tsx`: 74
- `src/lib/gravatar.ts`: 57
- `src/components/processos/ProcessoCombobox.tsx`: 56
- `src/components/audiencias/TestemunhasTab.tsx`: 53
- `src/components/audiencias/AnaliseIaTab.tsx`: 53
- `src/components/audiencias/AudienciaListCard.tsx`: 50
- `src/lib/caminhoDoArquivo.ts`: 49
- `src/components/layout/BotaoIcone.tsx`: 48
- `src/components/shared/FaseDoisCard.tsx`: 28

## Tabelas (24)

| Tabela | Imports | Lê | Escreve | Nasce em | Políticas RLS vivas |
|---|---|---|---|---|---|
| `audiencia_barema_itens` | 1 | `src/hooks/useAudiencias.ts:351`, `src/hooks/useAudiencias.ts:369` | `src/hooks/useAudiencias.ts:242`, `src/hooks/useAudiencias.ts:387`, `src/hooks/useAudiencias.ts:401`, `src/hooks/useAudiencias.ts:417` | `20260809000000_audiencias_centro_preparacao.sql` | 4 |
| `audiencia_testemunha_contatos` | 1 | `src/hooks/useTestemunhas.ts:176` | `src/hooks/useTestemunhas.ts:193` | `20260809000000_audiencias_centro_preparacao.sql` | 2 |
| `audiencia_testemunhas` | 1 | `src/hooks/useTestemunhas.ts:113`, `src/hooks/useTestemunhas.ts:98` | `src/hooks/useTestemunhas.ts:132`, `src/hooks/useTestemunhas.ts:146`, `src/hooks/useTestemunhas.ts:160` | `20260809000000_audiencias_centro_preparacao.sql` | 4 |
| `audiencias` | 1 | `src/hooks/useAudiencias.ts:193`, `src/hooks/useAudiencias.ts:209` | `src/hooks/useAudiencias.ts:224`, `src/hooks/useAudiencias.ts:286`, `src/hooks/useAudiencias.ts:309`, `src/hooks/useAudiencias.ts:333` | `20260728_audiencias_module.sql` | 3 |
| `pautas_audiencia` | 1 | `src/hooks/useAudiencias.ts:458` | `src/hooks/useAudiencias.ts:441` | `20260728_audiencias_module.sql` | 2 |
| `profiles` | 1 | `src/components/agenda/EventModal.tsx:181`, `src/hooks/useAudiencias.ts:150`, `src/hooks/useAudiencias.ts:157`, `src/hooks/useClientes.ts:161` e mais 12 | `src/hooks/useUserRole.ts:109` | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 3 |
| `tarefas` | 1 | `src/hooks/useTarefas.ts:73` | `src/hooks/useAudiencias.ts:251`, `src/hooks/useTarefas.ts:108`, `src/hooks/useTarefas.ts:119`, `src/hooks/useTarefas.ts:130` e mais 1 | `20260801_meu_painel.sql` | 4 |
| `organizacoes` | 2 | `src/lib/caminhoDoArquivo.ts:21` | — | `20261027_organizacoes.sql` | 2 |
| `processo_movimentacoes` | 2 | `src/hooks/useProcessos.ts:155` | `src/hooks/useProcessos.ts:226` | `20260726_processos_module.sql` | 2 |
| `processos` | 2 | `src/hooks/useProcessos.ts:117`, `src/hooks/useProcessos.ts:145` | `src/hooks/useProcessos.ts:190` | `20260726_processos_module.sql` | 3 |
| `producao_biblioteca` | 2 | `src/hooks/useProducaoJuridica.ts:219` | `src/hooks/useProducaoJuridica.ts:233`, `src/hooks/useProducaoJuridica.ts:244` | `20260731_producao_juridica_fase1.sql` | 4 |
| `producao_documentos` | 2 | `src/hooks/useProducaoJuridica.ts:258` | `src/hooks/useProducaoJuridica.ts:281`, `src/hooks/useProducaoJuridica.ts:297`, `src/hooks/useProducaoJuridica.ts:308` | `20260731_producao_juridica_fase1.sql` | 4 |
| `producao_favoritos` | 2 | `src/hooks/useProducaoJuridica.ts:188` | `src/hooks/useProducaoJuridica.ts:202`, `src/hooks/useProducaoJuridica.ts:205` | `20260731_producao_juridica_fase1.sql` | 3 |
| `producao_modelos` | 2 | `src/hooks/useProducaoJuridica.ts:135` | `src/hooks/useProducaoJuridica.ts:151`, `src/hooks/useProducaoJuridica.ts:162`, `src/hooks/useProducaoJuridica.ts:173` | `20260731_producao_juridica_fase1.sql` | 4 |
| `tarefa_observacoes` | 2 | `src/hooks/useTarefas.ts:143` | `src/hooks/useTarefas.ts:160` | `20260801_meu_painel.sql` | 2 |
| `cliente_anexos` | 3 | `src/hooks/useClientes.ts:189` | — | `20260802_controladoria.sql` | 3 |
| `clientes` | 3 | `src/hooks/useClientes.ts:134`, `src/hooks/useClientes.ts:148` | `src/hooks/useClientes.ts:167`, `src/hooks/useClientes.ts:193`, `src/hooks/useClientes.ts:207` | `20260726_processos_module.sql` | 3 |
| `lead_tasks` | 3 | `src/components/agenda/EventModal.tsx:91`, `src/hooks/useLeadTasks.ts:31` | `src/hooks/useLeadTasks.ts:104`, `src/hooks/useLeadTasks.ts:63`, `src/hooks/useLeadTasks.ts:83` | `20260224192412_8e3452aa-3f25-4f36-8771-baa6ca03a6d4.sql` | 4 |
| `leads` | 4 | `src/hooks/useLeads.ts:79`, `src/hooks/useLeads.ts:94`, `src/hooks/useSellers.ts:57` | `src/hooks/useLeads.ts:195`, `src/hooks/useLeads.ts:220` | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 5 |
| `user_roles` | 4 | `src/hooks/useSellers.ts:103`, `src/hooks/useSellers.ts:28`, `src/hooks/useSellers.ts:84` | `src/hooks/useSellers.ts:119`, `src/hooks/useSellers.ts:140` | `20260119202621_19d89f5e-98b0-4cb1-a1bb-7da3388c5df9.sql` | 4 |
| `whatsapp_instances` | 4 | `src/hooks/useSellers.ts:51` | — | `20260119202621_19d89f5e-98b0-4cb1-a1bb-7da3388c5df9.sql` | 4 |
| `lead_messages` | 5 | `src/hooks/useLeads.ts:122` | `src/hooks/useLeads.ts:245` | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 3 |
| `lead_status_history` | 5 | `src/hooks/useLeads.ts:159` | — | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 2 |
| `post_sale_stages` | 5 | `src/hooks/useLeads.ts:176` | — | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 3 |

## Tabela por variável (ler à mão) (0)

Nenhum.

## Funções SQL (rpc) (0)

Nenhum.

## Storage (buckets) (3)

- `cliente-anexos`: `src/hooks/useClientes.ts:191`
- `pautas-audiencia`: `src/hooks/useAudiencias.ts:438`
- `processo-movimentacoes`: `src/hooks/useProcessos.ts:219`

## Tempo real (0)

Nenhum.

## Login (supabase.auth) (6)

- `getSession`: `src/hooks/useAuth.ts:26`
- `getUser`: `src/components/agenda/EventModal.tsx:177`, `src/hooks/useAudiencias.ts:148`, `src/hooks/useClientes.ts:159`, `src/hooks/useProcessos.ts:182` e mais 5
- `onAuthStateChange`: `src/hooks/useAuth.ts:17`
- `signInWithPassword`: `src/hooks/useAuth.ts:75`
- `signOut`: `src/hooks/useAuth.ts:100`
- `signUp`: `src/hooks/useAuth.ts:46`

## Edge functions (0)

