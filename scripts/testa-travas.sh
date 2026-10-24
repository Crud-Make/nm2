#!/usr/bin/env bash
# Testa os hooks de .claude/hooks com entradas simuladas: cada caso diz se a trava nega ou deixa passar.
# Uso: bash scripts/testa-travas.sh   (roda no CI, job travas; sai 1 se algum caso falhar)
set -euo pipefail

raiz="$(git rev-parse --show-toplevel)"
hooks="$raiz/.claude/hooks"
falhas=0

# Repositório descartável: a trava do git decide pelo branch atual.
repo="$(mktemp -d)"
trap 'rm -rf "$repo"' EXIT
git -C "$repo" init -q -b main
git -C "$repo" -c user.name=t -c user.email=t@t commit -q --allow-empty -m inicio

confere() { # <esperado nega|passa> <descrição> <hook> <json de entrada>
  local saida obtido
  saida="$(bash "$hooks/$3" <<<"$4" 2>&1)" || true
  obtido=passa
  grep -q '"permissionDecision":"deny"' <<<"$(tr -d ' \n' <<<"$saida")" && obtido=nega
  if [ "$obtido" = "$1" ]; then echo "ok    $2"; else echo "FALHA $2 (esperado $1, veio $obtido: $saida)"; falhas=$((falhas + 1)); fi
}

push() { # <esperado> <branch atual> <comando>
  git -C "$repo" switch -q -C "$2"
  confere "$1" "[$2] $3" trava-git.sh "$(jq -nc --arg c "$3" --arg d "$repo" '{tool_input:{command:$c},cwd:$d}')"
}
push nega main "git push"
push nega main "git push origin"
push nega main "git push -u origin HEAD"
push nega main "git push --force-with-lease"
push nega feat/x "git push origin main"
push nega feat/x "git push origin HEAD:main"
push nega feat/x "git push origin +HEAD:refs/heads/main"
push nega feat/x "git push --all origin"
push passa feat/x "git push"
push passa feat/x "git push -u origin HEAD"
push passa feat/x "git push origin feat/x"
push passa main "git push origin feat/x"
push passa feat/x "git commit -m 'trava: \`git push\` na main é barrado'"

bash_cmd() { # <esperado> <comando>
  confere "$1" "$2" trava-merge.sh "$(jq -nc --arg c "$2" '{tool_input:{command:$c}}')"
}
bash_cmd nega "gh pr merge 82 --squash"
bash_cmd nega "gh api -X PUT repos/o/r/pulls/82/merge"
bash_cmd passa "bash scripts/gate-merge.sh 82"

grava() { # <esperado> <descrição> <conteúdo>
  confere "$1" "$2" trava-segredo.sh "$(jq -nc --arg c "$3" '{tool_input:{file_path:"/x/a.go",content:$c}}')"
}
repete() { printf "%${2}s" "" | tr ' ' "$1"; }
grava nega "token da Meta" "x=EAA$(repete A 45)"
grava nega "chave da Anthropic" "sk-""ant-$(repete a 30)"
grava nega "segredo OAuth do Google" "GOCSPX-$(repete a 28)"
grava nega "chave privada" "-----BEGIN RSA PRIV""ATE KEY-----"
grava nega "senha em URL de banco remoto" "postgres://nm:$(repete s 12)@db.exemplo.com:5432/nm"
grava passa "senha de desenvolvimento em localhost" "postgres://nm:nm-local@localhost:5432/nm"
grava passa "URL sem senha" "https://graph.facebook.com/v23.0/me"

migracao="$(git -C "$raiz" ls-tree --name-only origin/main api/migrations/ 2>/dev/null | grep '\.sql$' | head -1 || true)"
if [ -n "$migracao" ]; then
  confere nega "editar $migracao (já na main)" trava-migration.sh "$(jq -nc --arg f "$raiz/$migracao" '{tool_input:{file_path:$f}}')"
fi
confere passa "criar migration nova" trava-migration.sh "$(jq -nc --arg f "$raiz/api/migrations/99999999999999_nova.sql" '{tool_input:{file_path:$f}}')"

[ "$falhas" = 0 ] || { echo "$falhas caso(s) falharam"; exit 1; }
echo "travas: todos os casos ok"
