#!/usr/bin/env bash
# Migration aplicada não se edita, não se apaga, não se renomeia: só se cria uma nova.
# Uso: trava-migration.sh <ref-base>
set -euo pipefail

base="${1:?uso: trava-migration.sh <ref-base>}"

mexidas="$(git diff --diff-filter=MDR --name-only "$base"...HEAD -- 'back/banco/migrations/*.sql')"
if [ -n "$mexidas" ]; then
  echo "Trava de migration: o PR altera migration que já está na main. Crie uma migration nova."
  echo "Arquivos: $(tr '\n' ' ' <<<"$mexidas")"
  exit 1
fi
