#!/usr/bin/env bash
# Mantém o NM 2.0 rodando na máquina com a main mais nova: a cada merge, atualiza a pasta nm2-main e sobe de novo.
# A pasta é fixa (irmã do checkout principal), para não depender do branch em que se está trabalhando.
# Uso: acompanha-main.sh [segundos]     (padrão 30; parar: kill "$(cat ../nm2-main/.local/acompanha.pid)")
set -euo pipefail

principal="$(cd "$(git rev-parse --git-common-dir)/.." && pwd)" # onde fica o .env
pasta="$(dirname "$principal")/nm2-main"
intervalo="${1:-30}"
export COMPOSE_PROJECT_NAME=nm2 # o mesmo Postgres, com os mesmos dados, do checkout principal

[ -d "$pasta" ] || git -C "$principal" worktree add --detach "$pasta" origin/main
[ -e "$pasta/.env" ] || ln -s "$principal/.env" "$pasta/.env"
mkdir -p "$pasta/.local"
exec 9>"$pasta/.local/acompanha.lock"
flock -n 9 || { echo "já está rodando (pid $(cat "$pasta/.local/acompanha.pid"))" >&2; exit 1; }
echo $$ >"$pasta/.local/acompanha.pid"

atualizar_e_subir() {
  git -C "$pasta" checkout -q --detach origin/main
  echo "$(date +%H:%M:%S) main: $(git -C "$pasta" log --oneline -1)"
  (cd "$pasta" && bash scripts/sobe-local.sh) || echo "falhou ao subir; tenta de novo no próximo merge" >&2
}

git -C "$pasta" fetch -q origin main
atualizar_e_subir
while sleep "$intervalo"; do
  git -C "$pasta" fetch -q origin main || continue
  [ "$(git -C "$pasta" rev-parse HEAD)" = "$(git -C "$pasta" rev-parse origin/main)" ] || atualizar_e_subir
done
