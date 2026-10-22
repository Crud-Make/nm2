#!/usr/bin/env bash
# Diz se o PR pode mesclar sozinho depois do CI verde.
# Uso: pode-mesclar.sh <ref-base>   → sai 0 se pode; sai 1 e explica se precisa do ok do Thiago.
# Migration, contrato da API, segurança e as próprias regras do projeto esperam aprovação humana:
# são os erros que custam caro e que o teste nem sempre pega.
set -euo pipefail

base="${1:?uso: pode-mesclar.sh <ref-base>}"

sensiveis="$(git diff --name-only "$base"...HEAD | grep -E \
  '^(api/migrations/|contrato/|api/internal/(plataforma|tenant)/|\.github/|\.claude/|scripts/|AGENTS\.md$|CLAUDE\.md$)' || true)"

if [ -n "$sensiveis" ]; then
  echo "Precisa do ok: o PR mexe em migration, contrato, segurança ou nas regras do projeto."
  echo "Arquivos: $(tr '\n' ' ' <<<"$sensiveis")"
  exit 1
fi
