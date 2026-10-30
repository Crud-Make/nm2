# Raspagem do NM ONE: /calculos (NM ONE 5fc32e5 de 2026-10-29)

Gerado por `scripts/raspa-nm-one.py`; não editar à mão. Regra, não código: nada daqui é copiado.

É o **teto**: entra tudo que os imports da tela alcançam, inclusive hooks de outro módulo que um componente importa. A coluna Imports diz a quantos passos da página o uso aparece; quanto maior, mais provável que seja de outro módulo. Escrita feita só por rpc e `.from(variável)` não aparecem em Lê/Escreve.

## Telas

- `/calculos` → CalculosPage (`src/pages/CalculosPage.tsx`)

## Arquivos do front (11, 2436 linhas)

Acima de 250 linhas precisam ser quebrados ao entrar no `web/`.

- `src/components/calculos/AtrasadosPrevidenciarios.tsx`: 401 ⚠
- `src/lib/calculos/previdenciario.ts`: 381 ⚠
- `src/lib/calculos/memoriaDeCalculo.ts`: 345 ⚠
- `src/components/calculos/CalculadoraDePrazos.tsx`: 272 ⚠
- `src/lib/calculos/prazos.ts`: 262 ⚠
- `src/components/calculos/LerDocumentoDoInss.tsx`: 245
- `src/lib/calculos/lerDocumentoInss.ts`: 160
- `src/lib/calculos/feriados.ts`: 157
- `src/pages/CalculosPage.tsx`: 99
- `src/components/layout/PageHeader.tsx`: 74
- `src/hooks/useIndices.ts`: 40

## Tabelas (1)

| Tabela | Imports | Lê | Escreve | Nasce em | Políticas RLS vivas |
|---|---|---|---|---|---|
| `indices_economicos` | 2 | `src/hooks/useIndices.ts:18` | — | `20260907000001_indices_economicos.sql` | 0 |

## Tabela por variável (ler à mão) (0)

Nenhum.

## Funções SQL (rpc) (0)

Nenhum.

## Storage (buckets) (0)

Nenhum.

## Tempo real (0)

Nenhum.

## Login (supabase.auth) (0)

Nenhum.

## Edge functions (1)

- `ia-ler-documento-inss` (184 linhas, decidir na spec: vira Go ou cai no Fora de `docs/produto/features.md`); chamada em `src/lib/calculos/lerDocumentoInss.ts:131`
  - serviços externos: `api.openai.com`
  - variáveis de ambiente: `SUPABASE_SERVICE_ROLE_KEY`, `SUPABASE_URL`
