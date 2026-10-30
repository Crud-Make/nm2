# Raspagem do NM ONE: /financeiro, /recebimentos (NM ONE 5fc32e5 de 2026-10-29)

Gerado por `scripts/raspa-nm-one.py`; não editar à mão. Regra, não código: nada daqui é copiado.

É o **teto**: entra tudo que os imports da tela alcançam, inclusive hooks de outro módulo que um componente importa. A coluna Imports diz a quantos passos da página o uso aparece; quanto maior, mais provável que seja de outro módulo. Escrita feita só por rpc e `.from(variável)` não aparecem em Lê/Escreve.

## Telas

- `/financeiro` → FinanceiroPage (`src/pages/FinanceiroPage.tsx`)
- `/recebimentos` → RecebimentosPage (`src/pages/RecebimentosPage.tsx`)

## Arquivos do front (32, 5194 linhas)

Acima de 250 linhas precisam ser quebrados ao entrar no `web/`.

- `src/components/financeiro/PagamentosAConfirmar.tsx`: 326 ⚠
- `src/pages/RecebimentosPage.tsx`: 306 ⚠
- `src/components/financeiro/AgendaDePagamentos.tsx`: 282 ⚠
- `src/pages/FinanceiroPage.tsx`: 280 ⚠
- `src/components/financeiro/DefinirMetaDialog.tsx`: 265 ⚠
- `src/components/recebimentos/NewRecebimentoModal.tsx`: 238
- `src/hooks/useFinanceiro.ts`: 236
- `src/hooks/useFinanceiroPainel.ts`: 223
- `src/components/financeiro/NovoHonorarioDialog.tsx`: 219
- `src/components/financeiro/MetaDoPeriodo.tsx`: 219
- `src/hooks/useClientes.ts`: 219
- `src/hooks/use-toast.ts`: 187
- `src/components/financeiro/DadosDoPixDialog.tsx`: 179
- `src/components/financeiro/GraficoDesempenho.tsx`: 177
- `src/components/financeiro/ResumoFinanceiro.tsx`: 164
- `src/hooks/useRecebimentos.ts`: 155
- `src/components/financeiro/RecebiveisDaSemana.tsx`: 149
- `src/components/processos/NewClienteModal.tsx`: 138
- `src/lib/recebiveisPdf.ts`: 132
- `src/hooks/useAuth.ts`: 125
- `src/hooks/useUserRole.ts`: 122
- `src/components/financeiro/CobrarPeloWhatsApp.tsx`: 121
- `src/lib/cobrancaFinanceiro.ts`: 118
- `src/components/layout/FaixaDeNumeros.tsx`: 110
- `src/components/financeiro/PecasDoPainel.tsx`: 89
- `src/components/processos/ClienteCombobox.tsx`: 76
- `src/lib/financeiroPeriodos.ts`: 75
- `src/components/layout/PageHeader.tsx`: 74
- `src/lib/gravatar.ts`: 57
- `src/lib/financeiroContas.ts`: 51
- `src/components/layout/BotaoIcone.tsx`: 48
- `src/components/shared/AiSummaryCard.tsx`: 34

## Tabelas (11)

| Tabela | Imports | Lê | Escreve | Nasce em | Políticas RLS vivas |
|---|---|---|---|---|---|
| `financeiro_config` | 1 | `src/hooks/useFinanceiroPainel.ts:54` | `src/hooks/useFinanceiroPainel.ts:66` | `20260914_financeiro_painel.sql` | 4 |
| `financeiro_meta_tarefas` | 1 | `src/hooks/useFinanceiroPainel.ts:139` | `src/hooks/useFinanceiroPainel.ts:145`, `src/hooks/useFinanceiroPainel.ts:159`, `src/hooks/useFinanceiroPainel.ts:160`, `src/hooks/useFinanceiroPainel.ts:186` | `20260914_financeiro_painel.sql` | 4 |
| `financeiro_metas` | 1 | `src/hooks/useFinanceiroPainel.ts:87` | `src/hooks/useFinanceiroPainel.ts:123`, `src/hooks/useFinanceiroPainel.ts:174` | `20260914_financeiro_painel.sql` | 4 |
| `honorario_parcelas` | 1 | — | `src/hooks/useFinanceiro.ts:192`, `src/hooks/useFinanceiro.ts:210`, `src/hooks/useFinanceiroPainel.ts:216` | `20260901000005_financeiro.sql` | 4 |
| `honorarios` | 1 | `src/hooks/useFinanceiro.ts:74` | `src/hooks/useFinanceiro.ts:158` | `20260901000005_financeiro.sql` | 4 |
| `leads` | 1 | `src/hooks/useFinanceiro.ts:227` | — | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 5 |
| `pagamentos_a_confirmar` | 1 | `src/hooks/useFinanceiro.ts:98` | — | `20260901000005_financeiro.sql` | 4 |
| `profiles` | 1 | `src/hooks/useClientes.ts:161`, `src/hooks/useRecebimentos.ts:109`, `src/hooks/useRecebimentos.ts:131`, `src/hooks/useUserRole.ts:29` e mais 1 | `src/hooks/useUserRole.ts:109` | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 3 |
| `recebimentos_previdenciarios` | 1 | `src/hooks/useRecebimentos.ts:99` | `src/hooks/useRecebimentos.ts:137`, `src/hooks/useRecebimentos.ts:149` | `20260730_recebimentos_previdenciarios.sql` | 4 |
| `cliente_anexos` | 3 | `src/hooks/useClientes.ts:189` | — | `20260802_controladoria.sql` | 3 |
| `clientes` | 3 | `src/hooks/useClientes.ts:134`, `src/hooks/useClientes.ts:148` | `src/hooks/useClientes.ts:167`, `src/hooks/useClientes.ts:193`, `src/hooks/useClientes.ts:207` | `20260726_processos_module.sql` | 3 |

## Tabela por variável (ler à mão) (0)

Nenhum.

## Funções SQL (rpc) (2)

- `confirmar_pagamento`: `src/hooks/useFinanceiro.ts:118`
- `descartar_pagamento`: `src/hooks/useFinanceiro.ts:136`

## Storage (buckets) (1)

- `cliente-anexos`: `src/hooks/useClientes.ts:191`

## Tempo real (0)

Nenhum.

## Login (supabase.auth) (6)

- `getSession`: `src/hooks/useAuth.ts:26`
- `getUser`: `src/hooks/useClientes.ts:159`, `src/hooks/useFinanceiroPainel.ts:120`, `src/hooks/useFinanceiroPainel.ts:65`, `src/hooks/useRecebimentos.ts:129`
- `onAuthStateChange`: `src/hooks/useAuth.ts:17`
- `signInWithPassword`: `src/hooks/useAuth.ts:75`
- `signOut`: `src/hooks/useAuth.ts:100`
- `signUp`: `src/hooks/useAuth.ts:46`

## Edge functions (1)

- `uazapi-send-message` (220 linhas, **sai**: o NM 2.0 já faz pelo WhatsApp oficial e pelos agentes); chamada em `src/hooks/useFinanceiroPainel.ts:209`
  - tabelas: `lead_messages`, `leads`, `profiles`, `whatsapp_instances`
  - variáveis de ambiente: `SUPABASE_SERVICE_ROLE_KEY`, `SUPABASE_URL`
