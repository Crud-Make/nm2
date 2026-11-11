# 042 — Processos: painéis com gráficos e prazos (API em Go + tela)

**Estado:** a fazer. **Branch:** `feat/nmone-processos-painel`. Siga o `docs/migracao/README.md` inteiro.

Você vai fazer a rota do painel no Go **e** a tela. É a primeira tarefa com backend: **nesta tarefa você pode mexer em
`contrato/openapi.yaml` e em `api/`** (só no que esta tarefa pede). Um PR só; se passar de ~400 linhas, divida em dois
PRs: (1) contrato + Go, (2) tela.

## Leia, além do README

1. `docs/specs/042-nm-one-processos-painel.md` — aprovada. Cenários **1 a 10** e as Decisões. **Revisada em 30/10** depois do seu aviso: período, cliques, abas e a lista de prazos foram corrigidos.
2. `docs/specs/026-processos.md` (processos, movimentações, prazos, parado).
3. Para o Go: `.claude/rules/go.md`, `.claude/rules/api.md`, `.claude/rules/banco.md`, decisões 003, 006 e 007.

## O que o NM 2.0 já tem

- `back/internal/processo/` (módulo da 026): queries do sqlc em `internal/db/`, casos de uso, rotas `/v1/processos` e
  `/v1/movimentacoes`. A rota nova entra **nesse módulo**.
- `web/src/features/processos/`: a tela de Processos (lista e ficha), `api/`, mocks e testes.

## A tela original (só ler)

`~/Documents/pedro/nm-one/src/components/processos/PainelMovimentacoes.tsx` e `PainelDeProcessos.tsx`; a troca de área
em `src/pages/ProcessosPage.tsx:270-330`; os números do rpc `painel_movimentacoes` em
`supabase/migrations/20261007_central_de_movimentacoes.sql` (só para entender a regra, não copie SQL).

## O que fazer

**Go (primeiro):**
- `GET /v1/processos/painel?periodo=` no contrato, como a seção "Contrato" da spec, com `x-agente` `ler_painel_processos`.
- Queries de soma no `queries.sql` do módulo `processo`, filtradas por `tenant_id`, fuso `America/Sao_Paulo`.
- Um arquivo por caso de uso; teste de tabela das somas e teste de isolamento (o escritório A não vê o B).
- Registre a rota no teste de inventário do contrato e rode o Security Gate.
- Banco de teste: veja a memória do projeto/README — `docker exec nm2-teste-pg createdb -U postgres -T template0 <nome>`,
  túnel `ssh -N -L <porta>:127.0.0.1:55400 th`, `TEST_DATABASE_URL=...`; apague o banco no fim.

**Tela (depois):**
- Trilho de abas do NM ONE com **Painel | Processos | Movimentações | Prazos e audiências** (decisão do Thiago, 30/10);
  abre no Painel. "Processos" é a lista e a ficha que já existem; "Movimentações" é a aba que já existe.
- Só os indicadores clicáveis do NM ONE clicam (cenário 4); em Prazos e audiências, só "Movimentações novas".
- O que depende de módulo que não existe mostra "ainda não disponível" (Decisões 1 e 2 da spec).

## Antes do PR, além do README

- Go: `cd api && go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 run ./...` e
  `go test ./internal/processo/... ./internal/plataforma/servidor/...` contra o Postgres. Mostre a saída.
- O corpo do PR tem as seções "Integração agêntica" e o API Quality Gate de `.claude/rules/api.md` (a `trava-pr` cobra).

## Pare e pergunte se

- a movimentação não guarda a caixa de e-mail de origem (Decisão 1) e você achar que precisa de coluna nova;
- a soma precisar de tabela nova;
- for preciso instalar biblioteca de gráfico.
