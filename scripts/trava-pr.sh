#!/usr/bin/env bash
# Trava do PR: riscos e impactos escritos + API Quality Gate.
# Uso: trava-pr.sh <ref-base> < corpo-do-pr
# Usado pelo hook do Claude Code (.claude/hooks/trava-pr.sh) e pelo CI (.github/workflows/ci.yml).
set -euo pipefail

base="${1:?uso: trava-pr.sh <ref-base> < corpo-do-pr}"
corpo="$(cat)"

# A seção precisa de texto de verdade, não só o comentário do modelo.
riscos="$(awk '/^## Riscos e impactos/{f=1; next} /^## /{f=0} f' <<<"$corpo" \
  | sed -E 's/<!--.*-->//' | grep -E '[^[:space:]]' || true)"
if [ -z "$riscos" ]; then
  echo "Trava do PR: falta a seção \"## Riscos e impactos\" preenchida (AGENTS.md, \"Antes de implementar\")."
  echo "Use o modelo em .github/pull_request_template.md."
  exit 1
fi

bash "$(dirname "$0")/api-gate.sh" "$base" <<<"$corpo"
