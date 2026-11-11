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

push() { # <esperado> <branch atual> <comando> [cwd]
  git -C "$repo" switch -q -C "$2"
  confere "$1" "[$2] $3" trava-git.sh "$(jq -nc --arg c "$3" --arg d "${4:-$repo}" '{tool_input:{command:$c},cwd:$d}')"
}
push nega main "git push"
push nega main "git push origin"
push nega main "git push -u origin HEAD"
push nega main "git push origin @"
push nega main "git push --force-with-lease"
push nega main "git push -o ci.skip origin"
push nega main "git -c a=b push"
push nega feat/x "git push origin main"
push nega feat/x "git push origin HEAD:main"
push nega feat/x "git push origin +HEAD:refs/heads/main"
push nega feat/x "git push origin \"main\""
push nega feat/x "git push origin 'HEAD:main'"
push nega feat/x "git push origin	main"
push nega feat/x "git  push origin main"
push nega feat/x "git -c push.default=current push origin main"
push nega feat/x "git --no-pager push origin main"
push nega feat/x "cd /tmp && git push origin main"
push nega feat/x "git push --all origin"
push passa feat/x "git push"
push passa feat/x "git push -u origin HEAD"
push passa feat/x "git push origin feat/x"
push passa feat/x "git push origin main:feat/x"
push passa main "git push origin feat/x"
push passa feat/x "git commit -m \"evitar git push origin main\" && git push"

# git -C vale mais que o cwd: worktree num branch de feature ao lado do checkout na main.
wt="$repo-wt"
git -C "$repo" switch -q main
git -C "$repo" worktree add -q -b feat/w "$wt"
trap 'rm -rf "$repo" "$wt"' EXIT
push passa main "git -C $wt push -u origin HEAD"
push nega main "git -C $repo push" "$wt"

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
grava nega "senha em URL do Redis sem usuário" "redis://:$(repete r 10)@cache.prod:6379"
grava passa "senha de desenvolvimento entre aspas" "DATABASE_URL='postgres://nm:nm-local@localhost:5432/nm'"
grava passa "senha vinda de variável" 'postgres://nm:${SENHA}@db:5432/nm'
grava passa "URL sem senha" "https://graph.facebook.com/v23.0/me"

# Sem o caso que nega, uma trava-migration quebrada sairia verde: falta de origin/main é falha, não pulo.
# Antes da decisão 028 a main guardava as migrations em api/migrations: o mesmo nome vale no caminho novo.
migracao="$(git -C "$raiz" ls-tree --name-only origin/main back/banco/migrations/ api/migrations/ 2>/dev/null | grep '\.sql$' | head -1 || true)"
[ -z "$migracao" ] || migracao="back/banco/migrations/$(basename "$migracao")"
[ -n "$migracao" ] || { echo "FALHA sem origin/main com migration: rode git fetch origin main (no CI, fetch-depth: 0)"; exit 1; }
confere nega "editar $migracao (já na main)" trava-migration.sh "$(jq -nc --arg f "$raiz/$migracao" '{tool_input:{file_path:$f}}')"
confere passa "criar migration nova" trava-migration.sh "$(jq -nc --arg f "$raiz/back/banco/migrations/99999999999999_nova.sql" '{tool_input:{file_path:$f}}')"

# Trava do núcleo (decisão 020): roda no repositório descartável, com um commit por branch.
nucleo() { # <esperado nega|passa> <branch> <arquivo>
  local obtido=passa
  git -C "$repo" switch -q main
  git -C "$repo" switch -q -C "$2"
  mkdir -p "$repo/$(dirname "$3")"
  echo "// $2" >>"$repo/$3"
  git -C "$repo" add -A
  git -C "$repo" -c user.name=t -c user.email=t@t commit -q -m "$2"
  (cd "$repo" && bash "$raiz/scripts/trava-nucleo.sh" "$2" main >/dev/null 2>&1) || obtido=nega
  if [ "$obtido" = "$1" ]; then echo "ok    [$2] $3"; else echo "FALHA [$2] $3 (esperado $1, veio $obtido)"; falhas=$((falhas + 1)); fi
}
nucleo nega feat/n1 back/cmd/nm/main.go
nucleo nega fix/n2 back/internal/plataforma/servidor/contrato_test.go
nucleo nega feat/n3 back/banco/sqlc.yaml
nucleo passa feat/n4 back/cmd/nm/rotas_novo.go
nucleo passa chore/nucleo-n5 back/cmd/nm/main.go
nucleo nega refactor/n6 back/cmd/nm/main.go

[ "$falhas" = 0 ] || { echo "$falhas caso(s) falharam"; exit 1; }
echo "travas: todos os casos ok"
