#!/usr/bin/env bash
# Limite de linhas por arquivo (AGENTS.md, regra 2): código até 250, teste até 400. Linha em branco não conta.
# Código gerado (marcado "DO NOT EDIT") fica de fora. O limite por função é do golangci-lint (funlen).
set -euo pipefail

estouro=0
while IFS= read -r arquivo; do
  head -5 "$arquivo" | grep -q 'DO NOT EDIT' && continue
  limite=250
  [[ "$arquivo" =~ (_test\.go|\.test\.tsx?)$ ]] && limite=400
  linhas="$(grep -cv '^[[:space:]]*$' "$arquivo" || true)"
  if [ "$linhas" -gt "$limite" ]; then
    echo "$arquivo: $linhas linhas (limite $limite). Divida em arquivos com nome próprio."
    estouro=1
  fi
done < <(git ls-files '*.go' '*.ts' '*.tsx')
exit "$estouro"
