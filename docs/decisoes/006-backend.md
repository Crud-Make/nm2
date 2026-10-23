# 006 — Arquitetura do backend

- **Status:** aprovada em 21/10/2026
- **Princípio:** um binário, módulos por domínio, fronteiras garantidas pelo compilador sempre que der.
  Interface só onde paga: nas fronteiras externas.

## Pastas

```
api/
├── cmd/nm/                 main: monta tudo à mão; subcomandos `servidor` e `migrar`
├── internal/
│   ├── plataforma/         config, pool e transação, telemetria, middlewares, cliente da fila, hub do SSE
│   ├── tenant/
│   ├── whatsapp/           webhook de entrada + cliente da Meta (WhatsApp)
│   ├── instagram/          webhook de entrada + cliente da Meta (Direct)
│   ├── contato/
│   ├── conversa/
│   ├── funil/
│   └── agente/
└── migrations/             goose, um histórico só
```

Dentro de cada módulo, um arquivo por caso de uso ([004](004-padroes-de-escrita.md)):

```
conversa/
├── modulo.go         porta pública: type Modulo + New(...)
├── conversa.go       tipos e erros do domínio
├── atribuir.go       comando
├── listar.go         consulta
├── http.go           handlers das rotas do módulo
├── jobs.go           workers da fila do módulo
├── queries.sql       SQL do sqlc
└── internal/db/      gerado pelo sqlc
```

**Dono da tabela pelo compilador:** o sqlc gera em `<módulo>/internal/db/`, e a regra de `internal/` do Go
impede outro módulo de importar essas queries ([003](003-dados-e-consistencia.md)).

## Comunicação entre módulos

| Caso | Como |
|---|---|
| Precisa de resposta agora | Chamada direta à porta pública: `contatos.Garantir(ctx, tx, ...)` |
| Pode ser depois | Evento na fila River com contrato versionado ([001](001-comunicacao.md)) |
| Serviço externo (Meta, LLM) | Interface pequena, declarada por quem usa; é onde entra o falso dos testes |

## Transação

- Quem inicia o caso de uso abre a transação: `pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error)`.
- Dentro dela: `db.New(tx)` nas queries e `river.InsertTx(ctx, tx, ...)` no job. Dado e evento nascem juntos.
- Caso de uso que precisa de outro módulo na mesma transação passa o `tx` para a porta pública dele.
- Chamada externa fica fora da transação, sempre.

## Peças

| Peça | Escolha | Descartado |
|---|---|---|
| Roteamento | `net/http` da stdlib, padrões do Go 1.22+ | Gin, Echo, Fiber |
| Contrato → código | **oapi-codegen**, *strict server* com `net/http` | ogen (router próprio, muito código gerado) |
| Montagem dos handlers | Um struct que embute o `HTTP` de cada módulo e cumpre a interface gerada | Arquivo único de handlers |
| Segurança das rotas | Middlewares nossos guiados pelo inventário (`x-auth`, `x-papel`, `x-tenant`); o gerador não aplica os esquemas de segurança | Confiar no gerador |
| Erro na API | Erro de domínio → HTTP num lugar só (`errors.Is`), corpo em **Problem Details (RFC 9457)** | Cada handler montando o seu |
| SQL | `sqlc` + `pgx/v5` | ORM |
| IDs | **UUIDv7** pelo Postgres 18 (`uuidv7()`) | `SERIAL` (expõe contagem) |
| Datas | `timestamptz` em UTC; a tela converte | `timestamp` sem fuso |
| Tenant | Vem do middleware e entra **explícito** como parâmetro em toda query; teste de isolamento por módulo | Tenant escondido no contexto |
| Config | Struct lida do ambiente na subida; faltou variável, não sobe | Biblioteca de config |
| Montagem do app | Na mão, no `main.go` | wire, fx |
| Observabilidade | `slog` JSON com `tenant_id` e `trace_id`; OpenTelemetry no HTTP, no pgx e no River | — |
| Desligamento | SIGTERM: para de aceitar requisição, espera o River, fecha o pool | Matar o processo |
| Processo | Um só: HTTP, SSE e workers do River juntos | Worker separado antes de medir |

## Testes

| Tipo | Como |
|---|---|
| Padrão | Postgres de verdade; cada teste numa transação desfeita no fim |
| LISTEN/NOTIFY ou job que precisa de commit | **pgtestdb**: banco clonado de um template já migrado, por teste |
| Sempre | `-race`, isolamento de tenant, idempotência, fuzzing no parser do webhook |

## Lint

golangci-lint v2: gofmt, govet, staticcheck, errcheck, gosec, complexidade até ~15, `noctx`, `bodyclose`
e `forbidigo` (`fmt.Print`, `==` em token).

## Suplentes

| Suplente | Quando |
|---|---|
| Worker em processo separado | Jobs disputando CPU com o HTTP, medido |
| RLS do Postgres como segunda trava de tenant | Antes do primeiro cliente com dado sensível em volume, se o teste de isolamento não bastar para a auditoria |
| Módulo virar serviço próprio | Mais de um time, ou carga muito diferente dos outros ([000](000-stack.md)) |

## Evidência (pesquisa de 21/10/2026)

- oapi-codegen, servidor `net/http` e strict server: https://github.com/oapi-codegen/oapi-codegen
- O gerador não aplica segurança nem validação sozinho: https://www.reddit.com/r/golang/comments/1gmhz08/confused_by_the_openapi_options_for_go/
- Transação na camada de serviço em Go: https://threedots.tech/post/database-transactions-in-go/
- pgtestdb e o limite da transação de teste com LISTEN/NOTIFY: https://news.ycombinator.com/item?id=49135546
- Go para monolito modular: https://medium.com/@saatvikawasthi1998/go-is-the-language-built-for-modular-monoliths-1cb1df7950cc
