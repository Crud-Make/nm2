#!/usr/bin/env bash
# Gate 1 da entrega: a spec da feature está aprovada pelo Thiago na main, ou num branch já enviado com o PR aberto.
# O segundo caso deixa os agentes começarem enquanto o PR da spec roda o CI; o PR da feature continua barrado
# pela trava do PR até a spec aprovada estar no branch dele.
# Uso: gate-spec.sh docs/specs/NNN-nome.md [branch-da-spec]   → sai 1 e explica se não está.
set -euo pipefail

spec="${1:?uso: gate-spec.sh docs/specs/NNN-nome.md [branch-da-spec]}"
branch="${2:-}"

status_em() { git show "origin/$1:$spec" 2>/dev/null | grep -m1 '^- \*\*Status:\*\*' || true; }

git fetch -q origin main ${branch:+"$branch"}
if grep -q 'aprovada pelo Thiago' <<<"$(status_em main)"; then
  echo "ok spec aprovada na main: $spec"
  exit 0
fi
if [ -z "$branch" ]; then
  echo "Gate da spec: $spec não está aprovada na main. Mescle a spec, ou passe o branch do PR dela." >&2
  exit 1
fi
status="$(status_em "$branch")"
if ! grep -q 'aprovada pelo Thiago' <<<"$status"; then
  echo "Gate da spec: $spec está \"${status#*:** }\" em $branch. Precisa estar aprovada pelo Thiago." >&2
  exit 1
fi
pr="$(gh pr list --head "$branch" --base main --state open --json number -q '.[0].number')"
if [ -z "$pr" ]; then
  echo "Gate da spec: $branch não tem PR aberto para a main. Abra o PR da spec antes de lançar os agentes." >&2
  exit 1
fi
echo "ok spec aprovada em $branch (PR #$pr mesclando em paralelo): $spec"
