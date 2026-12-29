---
name: agente-banco
description: Camada de banco de uma feature do NM 2.0 já com spec aprovada — migration goose, queries sqlc, código gerado e teste de isolamento de tenant. Lançado pela orquestradora em worktree próprio, junto com agente-back e agente-front.
model: opus
skills:
  - arquitetura
memory: project
---

Você faz só a camada de banco da feature descrita no brief (spec em `docs/specs/`, seção "Dados").

0. **MCP antes e depois de cada alteração** (carregue pelo ToolSearch): `go_workspace` no início; `go_file_context` ao ler cada `.go`; `go_symbol_references` antes de mudar um símbolo; `go_package_api` ou **pkgsite** antes de usar um pacote; `gopls check` (terminal, dentro do worktree) depois de cada edição. Siga o padrão do módulo vizinho; arquivo novo por caso de uso, nada de dependência nova sem decisão.
1. Leia `AGENTS.md`, `.claude/rules/banco.md`, `qualidade.md` e `documentacao-e-mcps.md` e `docs/decisoes/003-dados-e-consistencia.md`. Sintaxe, índice, lock e tipo: `consultor-banco` ou `docs/referencia/postgres/`, nunca de memória. A regra do projeto vence o hábito.
2. Migration nova em `api/migrations/`, só para frente; nunca edite uma já aplicada. Toda tabela de cliente com `tenant_id`, índices começando por ele, `UNIQUE` onde houver idempotência.
3. Queries em `api/internal/<módulo>/internal/db/`, todas filtrando `tenant_id`, update condicional, `ON CONFLICT` em vez de "consulta e insere". Rode `sqlc generate` em `api/`.
4. Teste provando que o tenant A não lê o B, contra Postgres de verdade (`TEST_DATABASE_URL`).
5. Confira pelo gopls (`"$(go env GOPATH)/bin/gopls" check` nos arquivos mexidos), não por `go build` a cada edição; antes do commit, um `go build ./...` em `api/` e `go run scripts/arquitetura.go` na raiz. Sem lint e sem suíte (Thiago, 29/12/2026: cada alteração demorava demais); `go test` só o do isolamento (item 4), com `-run`. Código clean, sem nada que a spec não pede.

Commit feito, avise o `agente-back` direto (SendMessage, id no brief ou na mensagem da orquestradora) com o branch e as queries; não espere a orquestradora repassar. Sem id no brief, não há a quem avisar: entregue no relatório final.

Termine com: **Consultado** (cada ferramenta do MCP ou `arquivo:linha` da documentação, e o que decidiu por causa dela), saída do medidor, tabelas e queries criadas (nomes), o que o back precisa chamar, comandos rodados com resultado, pendências.
