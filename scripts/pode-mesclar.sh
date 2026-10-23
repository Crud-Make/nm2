#!/usr/bin/env bash
# Diz se o PR pode mesclar sozinho depois do CI verde.
# Uso: pode-mesclar.sh <ref-base>   → sai 0 se pode; sai 1 e explica se precisa do ok do Thiago.
# Só as regras do projeto esperam o ok do Thiago; código, migration e contrato mesclam com o CI verde.
set -euo pipefail

base="${1:?uso: pode-mesclar.sh <ref-base>}"

sensiveis="$(git diff --name-only "$base"...HEAD | grep -E \
  '^(\.github/|\.claude/|scripts/|AGENTS\.md$|CLAUDE\.md$)' || true)"

if [ -n "$sensiveis" ]; then
  echo "Precisa do ok: o PR mexe nas regras do projeto."
  echo "Arquivos: $(tr '\n' ' ' <<<"$sensiveis")"
  exit 1
fi
