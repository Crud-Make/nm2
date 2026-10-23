#!/usr/bin/env bash
# Gate 1 da entrega: a spec da feature está aprovada pelo Thiago NA MAIN (não só num branch).
# Uso: gate-spec.sh docs/specs/NNN-nome.md   → sai 1 e explica se não está.
set -euo pipefail

spec="${1:?uso: gate-spec.sh docs/specs/NNN-nome.md}"
git fetch -q origin main
if ! status="$(git show "origin/main:$spec" 2>/dev/null | grep -m1 '^- \*\*Status:\*\*')"; then
  echo "Gate da spec: $spec não existe na main. Mescle a spec antes de lançar os agentes." >&2
  exit 1
fi
if ! grep -q 'aprovada pelo Thiago' <<<"$status"; then
  echo "Gate da spec: $spec está \"${status#*:** }\" na main. Precisa estar aprovada pelo Thiago." >&2
  exit 1
fi
echo "ok spec aprovada na main: $spec"
