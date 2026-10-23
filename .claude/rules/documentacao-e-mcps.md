# Documentação e MCPs (consultar antes, nunca de memória)

Antes de escrever ou revisar, a API, a sintaxe e o padrão vêm da fonte abaixo. Afirmação sem fonte não entra.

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
