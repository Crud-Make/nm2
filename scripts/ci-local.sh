#!/usr/bin/env bash
# O CI do projeto, nesta máquina e de graça (decisão 041): segredo nos commits que ainda não estão na main e, só do que
# mudou, compilar; o medidor só avisa. O .githooks/pre-push roda isto em todo push. Uso: scripts/ci-local.sh [commit]
set -euo pipefail
raiz="$(git rev-parse --show-toplevel)"
cd "$raiz"
commit="$(git rev-parse "${1:-HEAD}^{commit}")"
comum="$(cd "$(git rev-parse --git-common-dir)" && pwd)"
base="$(git merge-base origin/main "$commit")"
inicio=$SECONDS

echo "ci-local: segredos"
# o worktree guarda o git no checkout principal: os dois são montados no mesmo caminho
# o gitleaks sai com 0 quando o git não lê os commits: qualquer erro na saída também reprova
saida="$(docker run --rm -v "$raiz:$raiz:ro" -v "$comum:$comum:ro" -w "$raiz" ghcr.io/gitleaks/gitleaks:v8.30.1 \
  git --redact --no-banner --no-color --log-level warn --log-opts="$base..$commit" . 2>&1)" && achou=0 || achou=1
if [ "$achou" = 1 ] || grep -qE 'ERR|FTL|fatal:' <<<"$saida"; then
  echo "$saida" >&2
  echo "ci-local: BARRADO, há segredo num commit ou a busca não rodou" >&2
  exit 1
fi

# só avisa: o branch pode subir antes da medição, mas mesclado assim a VPS para de publicar tudo (decisão 042)
bash scripts/caco-medido.sh conferir "$commit" || echo "ci-local: NÃO MESCLE antes de medir o Caco (não barra o push)"

mudou() { ! git diff --quiet "$base" "$commit" -- "$@"; }
# compila a pasta, não o commit: os dois têm de ser iguais
if mudou api web contrato; then
  [ "$commit" = "$(git rev-parse HEAD)" ] || { echo "ci-local: BARRADO, envie do worktree em que este branch está aberto" >&2; exit 1; }
  sobra="$(git status --porcelain -- api web contrato)"
  [ -z "$sobra" ] || { printf 'ci-local: BARRADO, há mudança sem commit:\n%s\n' "$sobra" >&2; exit 1; }
fi
confere_api() {
  (cd api && go build ./...)
  go run scripts/arquitetura.go || echo "ci-local: o medidor piorou; conserte ou explique no PR (não barra)"
}
confere_web() {
  cd web
  pnpm install --frozen-lockfile --prefer-offline >/dev/null
  pnpm -s gerar:api >/dev/null
  pnpm -s gerar:ferramentas >/dev/null
  pnpm -s tipos
  pnpm -s build >/dev/null
  pnpm -s arquitetura || echo "ci-local: o medidor piorou; conserte ou explique no PR (não barra)"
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
