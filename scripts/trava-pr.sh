#!/usr/bin/env bash
# Trava do PR: riscos e impactos escritos, integração agêntica declarada e API Quality Gate.
# Uso: trava-pr.sh <ref-base> < corpo-do-pr
# Usado pelo hook do Claude Code (.claude/hooks/trava-pr.sh) e pelo CI (.github/workflows/ci.yml).
set -euo pipefail

base="${1:?uso: trava-pr.sh <ref-base> < corpo-do-pr}"
corpo="$(cat)"

# Texto de verdade dentro da seção, sem contar o comentário do modelo.
secao() {
  awk -v t="^## $1" '$0 ~ t {f=1; next} /^## /{f=0} f' <<<"$corpo" \
    | sed -E 's/<!--.*-->//' | grep -E '[^[:space:]]' || true
}

if [ -z "$(secao 'Riscos e impactos')" ]; then
  echo "Trava do PR: falta a seção \"## Riscos e impactos\" preenchida (AGENTS.md, \"Antes de implementar\")."
  echo "Use o modelo em .github/pull_request_template.md."
  exit 1
fi

api="$(git diff --name-only "$base"...HEAD | grep -E '^(api/|contrato/)' | grep -vE '_test\.go$|/testdata/' || true)"
if [ -n "$api" ] && [ -z "$(secao 'Integração agêntica')" ]; then
  echo "Trava do PR: o PR mexe na API e falta a seção \"## Integração agêntica\" (decisão 007)."
  echo "Diga a ferramenta, a autonomia e o evento de cada rota nova, ou por que o agente não deve usá-la."
  exit 1
fi

bash "$(dirname "$0")/api-gate.sh" "$base" <<<"$corpo"
