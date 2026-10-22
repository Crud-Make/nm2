#!/usr/bin/env bash
# API Quality Gate: um PR que mexe na API só passa com os 4 níveis marcados e com evidência.
# Uso: api-gate.sh <ref-base> < corpo-do-pr
# Usado pelo hook do Claude Code (.claude/hooks/api-gate.sh) e pelo CI (.github/workflows/api-gate.yml).
set -euo pipefail

base="${1:?uso: api-gate.sh <ref-base> < corpo-do-pr}"
corpo="$(cat)"

# Superfície da API: código Go do backend (fora de teste) e o contrato OpenAPI.
tocados="$(git diff --name-only "$base"...HEAD \
  | grep -E '^(api/|contrato/)' \
  | grep -vE '_test\.go$|/testdata/' || true)"
[ -n "$tocados" ] || exit 0

if ! grep -qE '^## API Quality Gate' <<<"$corpo"; then
  echo "API Quality Gate: o PR mexe na API e a descrição não tem a seção \"## API Quality Gate\"."
  echo "Arquivos: $(tr '\n' ' ' <<<"$tocados")"
  echo "Use o modelo em .github/pull_request_template.md."
  exit 1
fi

faltando=()
for nivel in Contrato Segurança Confiabilidade Operação; do
  # Marcado [x] e com evidência depois dos dois-pontos.
  grep -qE "^- \[[xX]\] \*\*${nivel}\*\*: *[^ ]" <<<"$corpo" || faltando+=("$nivel")
done

if [ "${#faltando[@]}" -gt 0 ]; then
  echo "API Quality Gate: níveis sem [x] ou sem evidência: ${faltando[*]}."
  echo "Cada nível precisa de \"- [x] **Nível**: <onde está a prova>\" (teste, arquivo:linha, métrica)."
  exit 1
fi
