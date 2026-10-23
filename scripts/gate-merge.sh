#!/usr/bin/env bash
# Gate 3 da entrega: só mescla com TODOS os checks do PR em pass ou skipping; nunca com fail, pending ou sem check.
# É o único caminho de merge da orquestradora (o hook trava-merge nega `gh pr merge` direto).
# Uso: gate-merge.sh <número do PR>
set -euo pipefail

pr="${1:?uso: gate-merge.sh <número do PR>}"
repo="Crud-Make/nm2"

estado="$(gh pr view "$pr" -R "$repo" --json state -q .state)"
[ "$estado" = MERGED ] && { echo "ok PR #$pr já mesclado"; exit 0; }
[ "$estado" = OPEN ] || { echo "Gate do merge: PR #$pr está $estado." >&2; exit 1; }

gh pr checks "$pr" -R "$repo" --watch --interval 10 >/dev/null 2>&1 || true
checks="$(gh pr checks "$pr" -R "$repo" --json name,bucket -q '.[] | "\(.bucket) \(.name)"')"
[ -n "$checks" ] || { echo "Gate do merge: PR #$pr sem nenhum check." >&2; exit 1; }
if ruins="$(grep -vE '^(pass|skipping) ' <<<"$checks")"; then
  echo "Gate do merge: PR #$pr não está verde; nada foi mesclado:" >&2
  echo "$ruins" >&2
  exit 1
fi

[ "$(gh pr view "$pr" -R "$repo" --json state -q .state)" = MERGED ] || gh pr merge "$pr" -R "$repo" --squash --delete-branch
echo "ok PR #$pr mesclado com todos os checks verdes"
