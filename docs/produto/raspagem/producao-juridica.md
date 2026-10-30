# Raspagem do NM ONE: /producao-juridica (NM ONE 5fc32e5 de 2026-10-29)

Gerado por `scripts/raspa-nm-one.py`; não editar à mão. Regra, não código: nada daqui é copiado.

É o **teto**: entra tudo que os imports da tela alcançam, inclusive hooks de outro módulo que um componente importa. A coluna Imports diz a quantos passos da página o uso aparece; quanto maior, mais provável que seja de outro módulo. Escrita feita só por rpc e `.from(variável)` não aparecem em Lê/Escreve.

## Telas

- `/producao-juridica` → ProducaoJuridicaPage (`src/pages/ProducaoJuridicaPage.tsx`)

## Arquivos do front (21, 3485 linhas)

Acima de 250 linhas precisam ser quebrados ao entrar no `web/`.

- `src/pages/ProducaoJuridicaPage.tsx`: 523 ⚠
- `src/hooks/useProducaoJuridica.ts`: 379 ⚠
- `src/components/producao/IaJuridicaTab.tsx`: 275 ⚠
- `src/hooks/useProcessos.ts`: 248
- `src/hooks/useClientes.ts`: 219
- `src/components/producao/FundamentacaoTab.tsx`: 214
- `src/hooks/use-toast.ts`: 187
- `src/components/producao/NewModeloModal.tsx`: 180
- `src/components/producao/UsarModeloModal.tsx`: 151
- `src/components/processos/NewClienteModal.tsx`: 138
- `src/hooks/useAuth.ts`: 125
- `src/hooks/useUserRole.ts`: 122
- `src/components/producao/DocumentoEditorModal.tsx`: 115
- `src/components/producao/NewBibliotecaItemModal.tsx`: 108
- `src/components/producao/AvisoQualificacao.tsx`: 105
- `src/components/processos/ClienteCombobox.tsx`: 76
- `src/hooks/useLegislacao.ts`: 76
- `src/components/layout/PageHeader.tsx`: 74
- `src/lib/pdf-texto.ts`: 57
- `src/lib/gravatar.ts`: 57
- `src/components/processos/ProcessoCombobox.tsx`: 56

## Tabelas (10)

| Tabela | Imports | Lê | Escreve | Nasce em | Políticas RLS vivas |
|---|---|---|---|---|---|
| `producao_biblioteca` | 1 | `src/hooks/useProducaoJuridica.ts:219` | `src/hooks/useProducaoJuridica.ts:233`, `src/hooks/useProducaoJuridica.ts:244` | `20260731_producao_juridica_fase1.sql` | 4 |
| `producao_documentos` | 1 | `src/hooks/useProducaoJuridica.ts:258` | `src/hooks/useProducaoJuridica.ts:281`, `src/hooks/useProducaoJuridica.ts:297`, `src/hooks/useProducaoJuridica.ts:308` | `20260731_producao_juridica_fase1.sql` | 4 |
| `producao_favoritos` | 1 | `src/hooks/useProducaoJuridica.ts:188` | `src/hooks/useProducaoJuridica.ts:202`, `src/hooks/useProducaoJuridica.ts:205` | `20260731_producao_juridica_fase1.sql` | 3 |
| `producao_modelos` | 1 | `src/hooks/useProducaoJuridica.ts:135` | `src/hooks/useProducaoJuridica.ts:151`, `src/hooks/useProducaoJuridica.ts:162`, `src/hooks/useProducaoJuridica.ts:173` | `20260731_producao_juridica_fase1.sql` | 4 |
| `profiles` | 1 | `src/hooks/useClientes.ts:161`, `src/hooks/useProcessos.ts:184`, `src/hooks/useProcessos.ts:210`, `src/hooks/useProducaoJuridica.ts:115` e mais 3 | `src/hooks/useUserRole.ts:109` | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 3 |
| `cliente_anexos` | 2 | `src/hooks/useClientes.ts:189` | — | `20260802_controladoria.sql` | 3 |
| `clientes` | 2 | `src/hooks/useClientes.ts:134`, `src/hooks/useClientes.ts:148` | `src/hooks/useClientes.ts:167`, `src/hooks/useClientes.ts:193`, `src/hooks/useClientes.ts:207` | `20260726_processos_module.sql` | 3 |
| `legislacao_normas` | 2 | `src/hooks/useLegislacao.ts:40` | — | `20260830000000_legislacao.sql` | 1 |
| `processo_movimentacoes` | 2 | `src/hooks/useProcessos.ts:155` | `src/hooks/useProcessos.ts:226` | `20260726_processos_module.sql` | 2 |
| `processos` | 2 | `src/hooks/useProcessos.ts:117`, `src/hooks/useProcessos.ts:145` | `src/hooks/useProcessos.ts:190` | `20260726_processos_module.sql` | 3 |

## Tabela por variável (ler à mão) (0)

Nenhum.

## Funções SQL (rpc) (0)

Nenhum.

## Storage (buckets) (2)

- `cliente-anexos`: `src/hooks/useClientes.ts:191`
- `processo-movimentacoes`: `src/hooks/useProcessos.ts:219`

## Tempo real (0)

Nenhum.

## Login (supabase.auth) (6)

- `getSession`: `src/hooks/useAuth.ts:26`
- `getUser`: `src/hooks/useClientes.ts:159`, `src/hooks/useProcessos.ts:182`, `src/hooks/useProcessos.ts:208`, `src/hooks/useProducaoJuridica.ts:113`
- `onAuthStateChange`: `src/hooks/useAuth.ts:17`
- `signInWithPassword`: `src/hooks/useAuth.ts:75`
- `signOut`: `src/hooks/useAuth.ts:100`
- `signUp`: `src/hooks/useAuth.ts:46`

## Edge functions (2)

- `ia-juridica` (134 linhas, decidir na spec: vira Go ou cai no Fora de `docs/produto/features.md`); chamada em `src/components/producao/IaJuridicaTab.tsx:131`
  - serviços externos: `api.openai.com`
  - variáveis de ambiente: `SUPABASE_SERVICE_ROLE_KEY`, `SUPABASE_URL`
- `legislacao-perguntar` (156 linhas, decidir na spec: vira Go ou cai no Fora de `docs/produto/features.md`); chamada em `src/hooks/useLegislacao.ts:57`
  - rpc: `buscar_artigos`
  - serviços externos: `api.openai.com`
  - variáveis de ambiente: `SUPABASE_SERVICE_ROLE_KEY`, `SUPABASE_URL`
