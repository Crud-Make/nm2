# NM 2.0

CRM agêntico de atendimento pelo WhatsApp, na API oficial da Meta. É multi-tenant e multi-nicho: o núcleo
é o mesmo para todos, cada nicho tem uma camada fina, e o sistema conversa com os sistemas que o cliente já usa.
Os agentes de IA trabalham com as mesmas ferramentas e as mesmas travas do atendente humano.

> **Estado (21/10/2026):** a arquitetura está decidida e as travas estão ligadas. O código começa na etapa 1:
> webhook da Meta → fila → contato, conversa e mensagem, com teste de isolamento entre tenants.

## Stack

| Camada | Tecnologia |
|---|---|
| Backend | Go, monolito modular, `net/http` + oapi-codegen, `pgx` + `sqlc`, River |
| Banco | PostgreSQL 18 (+ pgvector quando houver busca semântica) |
| Tempo real | SSE + LISTEN/NOTIFY |
| Frontend | SPA React + TypeScript + Vite, TanStack Router e Query, shadcn/ui |
| Contrato | OpenAPI em `contrato/`, de onde saem os tipos do Go e do front |
| Infra | Docker Compose + Caddy numa VPS; GitHub Actions |

O porquê de cada escolha, e o que foi descartado, está nas decisões.

## Onde fica cada coisa

| Caminho | O que é |
|---|---|
| [`docs/produto/features.md`](docs/produto/features.md) | **O que o sistema faz:** as features do MVP, a ordem e o estado de cada uma |
| [`AGENTS.md`](AGENTS.md) | As regras para quem escreve código aqui, gente ou agente. **Leia primeiro** |
| [`docs/decisoes/`](docs/decisoes/) | Os registros de decisão, um por assunto |
| [`docs/specs/`](docs/specs/) | Specs das features; o modelo é [`_modelo.md`](docs/specs/_modelo.md) |
| [`docs/referencia/`](docs/referencia/) | Documentação oficial copiada para consulta: Meta (WhatsApp, Instagram) e Go |
| [`docs/pesquisa/`](docs/pesquisa/) | Pesquisas de mercado e da Meta que embasam as decisões |
| `scripts/` | As travas que o hook e o CI rodam |
| `.claude/` | Hooks e o agente `revisor-brigador` do Claude Code |
| `api/` | Backend Go: `cmd/nm` (binário), `internal/<módulo>`, `migrations/` |
| `contrato/` | OpenAPI: o contrato da API e o Endpoint Inventory |
| `web/` | Frontend, quando entrar |

## Decisões

| # | Assunto |
|---|---|
| [000](docs/decisoes/000-stack.md) | Stack |
| [001](docs/decisoes/001-comunicacao.md) | Comunicação: outbox no Postgres, contrato de eventos, SSE |
| [002](docs/decisoes/002-devops-e-testes.md) | DevOps e testes: CI no GitHub Actions, auto-merge, deploy |
| [003](docs/decisoes/003-dados-e-consistencia.md) | Dados e consistência: idempotência, corridas, transação, migrations |
| [004](docs/decisoes/004-padroes-de-escrita.md) | Padrões de escrita: nomes e textos |
| [005](docs/decisoes/005-frontend.md) | Arquitetura do frontend |
| [006](docs/decisoes/006-backend.md) | Arquitetura do backend |
| [007](docs/decisoes/007-integracao-agentica.md) | Integração agêntica: `x-agente` no contrato |

Peça nova (fila, cache, WebSocket, dependência, padrão) só entra com decisão nova escrita.

## Como trabalhar

1. Feature nova começa pela spec em `docs/specs/`; cada cenário vira um teste.
2. Branch `tipo/assunto` (`feat/`, `fix/`, `docs/`, `ci/`, `chore/`). Push direto na `main` é barrado.
3. PR pelo modelo: riscos e impactos sempre; integração agêntica e API Quality Gate quando mexe na API.
4. Os testes rodam no CI. CI verde mescla sozinho, exceto PR que mexe nas regras do projeto (CI, hooks,
   scripts, `AGENTS.md`): esse ganha a etiqueta `precisa-ok` e espera aprovação.

| Trava | Barra |
|---|---|
| Trava do PR | PR sem riscos e impactos; PR na API sem integração agêntica ou sem os 4 níveis do gate |
| Trava da main | `git push` para a `main` |
| Trava de segredo | Token, chave ou certificado gravado em arquivo (hook + gitleaks no CI) |
| Trava de migration | Editar, apagar ou renomear migration que já está na `main` |
| Lint e vulnerabilidade | Go fora do padrão (golangci-lint) ou dependência vulnerável (govulncheck) |
| Inventário e Security Gate | Rota fora do contrato, inventário incompleto, falha de segurança básica |

## Rodar localmente

```
cp .env.example .env
docker compose up -d postgres
cd api && set -a && . ../.env && set +a
go run ./cmd/nm migrar
go run ./cmd/nm servidor        # http://localhost:8080/healthz
```

Os testes rodam no CI (decisão 002). Localmente, `go test ./...` pula os testes que precisam de banco.

### Front (`web/`)

Node pela versão do `.node-version` (fnm), pnpm pelo corepack (versão fixada no `packageManager`).
Com a API no ar em `:8080`, o Vite repassa `/version` para ela.

```
corepack enable
cd web
pnpm install
pnpm gerar:api                  # src/api/esquema.d.ts a partir de ../contrato/openapi.yaml
pnpm dev                        # http://localhost:5173
```

Contrato mudou: rode `pnpm gerar:api` de novo. Checagens do CI: `pnpm lint`, `pnpm tipos`, `pnpm test`, `pnpm build`.
O pnpm só instala versão publicada há 14 dias ou mais (`minimumReleaseAge` em `web/pnpm-workspace.yaml`).
