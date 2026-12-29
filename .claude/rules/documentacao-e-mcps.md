# Documentação e MCPs (consultar antes, nunca de memória)

Antes de escrever ou revisar, a API, a sintaxe e o padrão vêm da fonte abaixo. Afirmação sem fonte não entra.

**Toda alteração usa o MCP oficial** (Thiago, 29/12/2026): antes de escrever, consultar o MCP da camada; depois, conferir por ele.
Vale para a sessão principal e para os agentes. MCP fora do ar: avisar e usar a fonte da coluna "Depois", nunca a memória.

| Camada | Antes | Depois |
|---|---|---|
| Go | gopls: `go_workspace` no início, `go_file_context` ao ler cada arquivo `.go`, `go_symbol_references` antes de mudar um símbolo, `go_package_api`; pacote externo: **pkgsite** | `"$(go env GOPATH)/bin/gopls" check <arquivos>` dentro do `api/` do worktree (e `go_vulncheck` se mudou dependência) |
| Meta | **meta_social_technologies** (`devtools_discovery`) | — |
| API do Claude | MCP de docs **claude-platform** (`search_docs`, `get_doc`) | — |

O MCP do gopls só enxerga o checkout principal: em worktree o `go_diagnostics` dá "undefined" falso; as consultas valem para o código que já está na `main`.

Front e Postgres não têm MCP oficial ligado: vale a referência local abaixo.

| Assunto | Primeiro | Depois | Quem consulta |
|---|---|---|---|
| Go (API de pacote) | MCP do **gopls** (`go_package_api`, `go_search`, `go_diagnostics`, `go_vulncheck`) ou `go doc` | `docs/referencia/go/` | `consultor-go` |
| Front (React, TS, TanStack, shadcn, Tailwind, Vitest) | `docs/referencia/front/` | tipos em `web/node_modules` | `consultor-front` |
| Postgres e pgvector | `docs/referencia/postgres/` | — | `consultor-banco` |
| Meta (WhatsApp, Instagram) | `docs/referencia/meta/` | MCP **meta_social_technologies** (`devtools_discovery`); MCP **whatsapp_business_tools** para ler a conta | `consultor-meta` |
| Microsoft Graph e outros externos | doc oficial (learn.microsoft.com etc.) pelo Firecrawl | — | o agente da camada |

- **Comece pelo `INDICE.md`** da pasta de referência (`grep -i <tema> docs/referencia/<pasta>/INDICE.md`) e leia só a seção apontada.
- Internet (Firecrawl) só para o que não está salvo; achou algo que vai voltar a ser usado, acrescente a página no
  `fontes.txt` da pasta e rode o script `scripts/atualiza-referencia-<pasta>.py`.
- MCP da Meta age como o Thiago nos ativos do escritório: **só leitura** por conta própria; enviar mensagem, registrar
  número, criar ou apagar template, só com o ok dele.
- Na resposta e no PR, cite a fonte (`arquivo:linha`, ferramenta do MCP ou URL).
