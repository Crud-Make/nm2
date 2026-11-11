#!/usr/bin/env bash
# Gate 2 da entrega: o lint do CI passa no branch ANTES do QA, só nas metades que o branch mexeu.
# Uso: gate-lint.sh [pasta do worktree]   → sai 1 no primeiro apontamento.
set -euo pipefail

raiz="$(git -C "${1:-.}" rev-parse --show-toplevel)"
cd "$raiz"
git fetch -q origin main
mudou="$(git diff --name-only origin/main...HEAD)"
[ -n "$mudou" ] || { echo "Gate do lint: o branch não muda nada em relação à main." >&2; exit 1; }

bash scripts/limite-linhas.sh
if grep -qE '^(back/|contrato/)' <<<"$mudou"; then
  (cd back && test -z "$(gofmt -l .)" || { echo "Gate do lint: gofmt pendente." >&2; gofmt -l . >&2; exit 1; })
  (cd back && go vet ./... && go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 run ./...)
fi
if grep -qE '^(web/|contrato/)' <<<"$mudou"; then
  (cd web && pnpm install --frozen-lockfile --prefer-offline >/dev/null && pnpm gerar:api && pnpm lint && pnpm tipos)
fi
echo "ok lint do CI limpo"
