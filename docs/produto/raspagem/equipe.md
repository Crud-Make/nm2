# Raspagem do NM ONE: /equipe (NM ONE 5fc32e5 de 2026-10-29)

Gerado por `scripts/raspa-nm-one.py`; não editar à mão. Regra, não código: nada daqui é copiado.

É o **teto**: entra tudo que os imports da tela alcançam, inclusive hooks de outro módulo que um componente importa. A coluna Imports diz a quantos passos da página o uso aparece; quanto maior, mais provável que seja de outro módulo. Escrita feita só por rpc e `.from(variável)` não aparecem em Lê/Escreve.

## Telas

- `/equipe` → EquipePage (`src/pages/EquipePage.tsx`)

## Arquivos do front (8, 944 linhas)

Acima de 250 linhas precisam ser quebrados ao entrar no `web/`.

- `src/hooks/use-toast.ts`: 187
- `src/hooks/useTarefas.ts`: 168
- `src/hooks/useAuth.ts`: 125
- `src/hooks/useUserRole.ts`: 122
- `src/components/equipe/NovoColaboradorModal.tsx`: 122
- `src/pages/EquipePage.tsx`: 89
- `src/components/layout/PageHeader.tsx`: 74
- `src/lib/gravatar.ts`: 57

## Tabelas (3)

| Tabela | Imports | Lê | Escreve | Nasce em | Políticas RLS vivas |
|---|---|---|---|---|---|
| `profiles` | 1 | `src/hooks/useTarefas.ts:54`, `src/hooks/useTarefas.ts:61`, `src/hooks/useUserRole.ts:29`, `src/hooks/useUserRole.ts:59` | `src/hooks/useUserRole.ts:109` | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 3 |
| `tarefa_observacoes` | 1 | `src/hooks/useTarefas.ts:143` | `src/hooks/useTarefas.ts:160` | `20260801_meu_painel.sql` | 2 |
| `tarefas` | 1 | `src/hooks/useTarefas.ts:73` | `src/hooks/useTarefas.ts:108`, `src/hooks/useTarefas.ts:119`, `src/hooks/useTarefas.ts:130`, `src/hooks/useTarefas.ts:97` | `20260801_meu_painel.sql` | 4 |

## Tabela por variável (ler à mão) (0)

Nenhum.

## Funções SQL (rpc) (0)

Nenhum.

## Storage (buckets) (0)

Nenhum.

## Tempo real (0)

Nenhum.

## Login (supabase.auth) (6)

- `getSession`: `src/hooks/useAuth.ts:26`
- `getUser`: `src/hooks/useTarefas.ts:52`
- `onAuthStateChange`: `src/hooks/useAuth.ts:17`
- `signInWithPassword`: `src/hooks/useAuth.ts:75`
- `signOut`: `src/hooks/useAuth.ts:100`
- `signUp`: `src/hooks/useAuth.ts:46`

## Edge functions (0)

