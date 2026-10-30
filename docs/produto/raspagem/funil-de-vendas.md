# Raspagem do NM ONE: /funil-vendas (NM ONE 5fc32e5 de 2026-10-29)

Gerado por `scripts/raspa-nm-one.py`; não editar à mão. Regra, não código: nada daqui é copiado.

É o **teto**: entra tudo que os imports da tela alcançam, inclusive hooks de outro módulo que um componente importa. A coluna Imports diz a quantos passos da página o uso aparece; quanto maior, mais provável que seja de outro módulo. Escrita feita só por rpc e `.from(variável)` não aparecem em Lê/Escreve.

## Telas

- `/funil-vendas` → FunilVendasPage (`src/pages/FunilVendasPage.tsx`)

## Arquivos do front (13, 1980 linhas)

Acima de 250 linhas precisam ser quebrados ao entrar no `web/`.

- `src/pages/FunilVendasPage.tsx`: 332 ⚠
- `src/components/calls/ParecerDaLigacao.tsx`: 302 ⚠
- `src/components/funil/PainelDoContato.tsx`: 279 ⚠
- `src/components/funil/TriagemDeContatos.tsx`: 183
- `src/hooks/useOpcoes.ts`: 157
- `src/components/calls/HistoricoDeLigacoes.tsx`: 149
- `src/hooks/useFunilVendas.ts`: 130
- `src/hooks/useTriagemContatos.ts`: 83
- `src/hooks/useParecerDaLigacao.ts`: 82
- `src/hooks/useLigacoesDoContato.ts`: 81
- `src/components/layout/PageHeader.tsx`: 74
- `src/hooks/usePainelDoContato.ts`: 73
- `src/components/funil/RelatorioFunil.tsx`: 55

## Tabelas (5)

| Tabela | Imports | Lê | Escreve | Nasce em | Políticas RLS vivas |
|---|---|---|---|---|---|
| `leads` | 1 | `src/hooks/useFunilVendas.ts:61` | `src/hooks/useFunilVendas.ts:99`, `src/hooks/useTriagemContatos.ts:66` | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 5 |
| `profiles` | 1 | `src/hooks/useFunilVendas.ts:79`, `src/hooks/useTriagemContatos.ts:58` | — | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 3 |
| `organizacao_opcoes` | 2 | `src/hooks/useOpcoes.ts:132`, `src/hooks/useOpcoes.ts:48`, `src/hooks/useOpcoes.ts:68` | `src/hooks/useOpcoes.ts:139`, `src/hooks/useOpcoes.ts:97` | `20261027_catalogo_de_opcoes.sql` | 2 |
| `organizacoes` | 2 | `src/hooks/useOpcoes.ts:120` | — | `20261027_organizacoes.sql` | 2 |
| `call_history` | 3 | `src/hooks/useLigacoesDoContato.ts:37`, `src/hooks/useParecerDaLigacao.ts:50` | — | `20260210193824_45a8564c-8e75-48c9-93fb-dd8aba2e7b2b.sql` | 3 |

## Tabela por variável (ler à mão) (0)

Nenhum.

## Funções SQL (rpc) (1)

- `contatos_para_triar`: `src/hooks/useTriagemContatos.ts:34`

## Storage (buckets) (0)

Nenhum.

## Tempo real (0)

Nenhum.

## Login (supabase.auth) (1)

- `getUser`: `src/hooks/useTriagemContatos.ts:54`

## Edge functions (2)

- `ia-painel-do-contato` (227 linhas, decidir na spec: vira Go ou cai no Fora de `docs/produto/features.md`); chamada em `src/hooks/usePainelDoContato.ts:39`
  - tabelas: `fatos_conversa`, `lead_messages`, `leads`
  - serviços externos: `api.openai.com`
  - variáveis de ambiente: `SUPABASE_SERVICE_ROLE_KEY`, `SUPABASE_URL`
- `uazapi-send-message` (220 linhas, **sai**: o NM 2.0 já faz pelo WhatsApp oficial e pelos agentes); chamada em `src/hooks/usePainelDoContato.ts:63`
  - tabelas: `lead_messages`, `leads`, `profiles`, `whatsapp_instances`
  - variáveis de ambiente: `SUPABASE_SERVICE_ROLE_KEY`, `SUPABASE_URL`
