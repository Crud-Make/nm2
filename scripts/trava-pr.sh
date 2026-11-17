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

# Nada de dedução: código de feature só com spec aprovada pelo Thiago, ou spec de migração do NM ONE
# (Thiago, 01/11/2026: copiar o que o NM ONE já faz não espera "aprovado"; AGENTS.md, princípio 2).
feature="$(git diff --name-only "$base"...HEAD | grep -E '^(api/internal/|web/src/features/)' \
  | grep -vE '_test\.go$|\.test\.tsx?$|/internal/db/' || true)"
if [ -n "$feature" ] && [ -z "$(secao 'Sem feature nova')" ]; then
  specs="$(grep -oE 'docs/specs/[0-9]{3}-[a-z0-9-]+\.md' <<<"$corpo" | sort -u || true)"
  if [ -z "$specs" ]; then
    echo "Trava do PR: código de feature sem spec citada (docs/specs/NNN-<nome>.md)."
    echo "Escreva a spec com a ideia do Thiago antes, ou use \"## Sem feature nova\" com o motivo (refatoração, correção)."
    exit 1
  fi
  for spec in $specs; do
    if ! grep -qE '^- \*\*Status:\*\* (aprovada pelo Thiago|migração do NM ONE)' "$spec" 2>/dev/null; then
      echo "Trava do PR: $spec não está aprovada pelo Thiago nem é migração do NM ONE. Nada de dedução: peça o "aprovado" dele na spec."
      exit 1
    fi
  done
fi

api="$(git diff --name-only "$base"...HEAD | grep -E '^(api/|contrato/)' | grep -vE '_test\.go$|/testdata/' || true)"
if [ -n "$api" ] && [ -z "$(secao 'Integração agêntica')" ]; then
  echo "Trava do PR: o PR mexe na API e falta a seção \"## Integração agêntica\" (decisão 007)."
  echo "Diga a ferramenta, a autonomia e o evento de cada rota nova, ou por que o agente não deve usá-la."
  exit 1
fi

# Decisão 029: o teste do Go roda na máquina, não no Actions; a prova (comando, duração, resultado) vai no PR.
go="$(git diff --name-only "$base"...HEAD | grep -E '^api/.*\.go$' || true)"
if [ -n "$go" ] && [ -z "$(secao 'Testes do Go')" ]; then
  echo "Trava do PR: o PR mexe em Go e falta a seção \"## Testes do Go\" (decisão 029)."
  echo "Rode \`bash scripts/testa-go.sh\` e cole o comando, a duração e o resultado."
  exit 1
fi

bash "$(dirname "$0")/api-gate.sh" "$base" <<<"$corpo"
