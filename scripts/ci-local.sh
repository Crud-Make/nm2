#!/usr/bin/env bash
# O CI do projeto, nesta máquina e de graça (decisão 041): segredo nos commits que ainda não estão na main e, só do que
# mudou, compilar e medir. O .githooks/pre-push roda isto em todo push. Uso: scripts/ci-local.sh [commit]
set -euo pipefail
raiz="$(git rev-parse --show-toplevel)"
cd "$raiz"
commit="$(git rev-parse "${1:-HEAD}")"
comum="$(cd "$(git rev-parse --git-common-dir)" && pwd)"
base="$(git merge-base origin/main "$commit")"
inicio=$SECONDS

echo "ci-local: segredos"
# o worktree guarda o git no checkout principal: os dois são montados no mesmo caminho
docker run --rm -v "$raiz:$raiz:ro" -v "$comum:$comum:ro" -w "$raiz" ghcr.io/gitleaks/gitleaks:v8.30.1 \
  git --redact --no-banner --log-level warn --log-opts="$base..$commit" . ||
  { echo "ci-local: BARRADO, há segredo num commit ou a busca não rodou" >&2; exit 1; }

mudou() { ! git diff --quiet "$base" "$commit" -- "$@"; }
confere_api() {
  (cd api && go build ./...)
  go run scripts/arquitetura.go
}
confere_web() {
  cd web
  pnpm install --frozen-lockfile --prefer-offline >/dev/null
  pnpm -s gerar:api >/dev/null
  pnpm -s gerar:ferramentas >/dev/null
  pnpm -s tipos
  pnpm -s build >/dev/null
  pnpm -s arquitetura
}
# em paralelo; cada parte num bash próprio, porque o set -e não vale dentro de função chamada com ||
partes=()
export -f confere_api confere_web
if mudou api contrato; then echo "ci-local: api"; bash -euo pipefail -c confere_api & partes+=($!); fi
if mudou web contrato; then echo "ci-local: web"; bash -euo pipefail -c confere_web & partes+=($!); fi
falhou=0
for p in "${partes[@]}"; do wait "$p" || falhou=1; done
[ "$falhou" = 0 ] || { echo "ci-local: BARRADO, veja o erro acima" >&2; exit 1; }
echo "ci-local: ok em $((SECONDS - inicio))s"
