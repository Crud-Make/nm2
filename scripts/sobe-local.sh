#!/usr/bin/env bash
# Sobe o NM 2.0 na máquina para o Thiago testar na prática: Postgres, migrations, API e front.
# Só diz "pronto" depois de conferir que cada serviço responde. Falhou um, para tudo e mostra o log.
# Uso: sobe-local.sh [--parar]     (lê o .env da raiz; modelo em .env.example)
set -euo pipefail

raiz="$(git rev-parse --show-toplevel)"
logs="$raiz/.local"
mkdir -p "$logs"

parar() {
  # O laço do túnel sai antes do ssh dele; senão o laço abre outro ssh.
  [ -f "$logs/tunel.pid" ] && { pkill -P "$(cat "$logs/tunel.pid")" 2>/dev/null; kill "$(cat "$logs/tunel.pid")" 2>/dev/null; } || true
  rm -f "$logs/tunel.pid"
  for nome in api web; do
    [ -f "$logs/$nome.pid" ] && kill "$(cat "$logs/$nome.pid")" 2>/dev/null || true
    rm -f "$logs/$nome.pid"
  done
}

# Docker em outra máquina (contexto ssh://, o Xavi): o Postgres publica só no loopback de lá, então a API daqui
# chega por túnel. O laço refaz o túnel quando a rede oscila; o ServerAlive derruba o ssh morto em ~45 s.
tunel() {
  local host
  host="$(docker context inspect --format '{{.Endpoints.docker.Host}}' 2>/dev/null || true)"
  [[ "$host" = ssh://* ]] || return 0
  host="${host#ssh://}"
  nohup bash -c 'while true; do
    ssh -N -o BatchMode=yes -o ExitOnForwardFailure=yes -o ServerAliveInterval=15 -o ServerAliveCountMax=3 \
      -L 127.0.0.1:5432:127.0.0.1:5432 "$1"
    sleep 3
  done' _ "$host" > "$logs/tunel.log" 2>&1 & echo $! > "$logs/tunel.pid"
  for _ in $(seq 20); do
    nc -z 127.0.0.1 5432 2>/dev/null && { echo "ok túnel do banco até $host"; return 0; }
    sleep 1
  done
  echo "falhou: túnel até $host não abriu a porta 5432. Fim do log ($logs/tunel.log):" >&2
  tail -20 "$logs/tunel.log" >&2
  exit 1
}

esperar() { # nome url segundos log
  for _ in $(seq "$3"); do
    curl -fsS -o /dev/null "$2" 2>/dev/null && { echo "ok $1 em $2"; return 0; }
    sleep 1
  done
  echo "falhou: $1 não respondeu em $2 depois de $3 s. Fim do log ($4):" >&2
  tail -20 "$4" >&2
  exit 1
}

[ "${1:-}" = --parar ] && { parar; echo "ok API, front e túnel parados (o Postgres continua no compose)"; exit 0; }
[ -f "$raiz/.env" ] || { echo "falta o .env na raiz: copie o .env.example e preencha." >&2; exit 1; }
set -a; . "$raiz/.env"; set +a
parar

docker compose -f "$raiz/compose.yaml" up -d --wait postgres
for _ in $(seq 30); do docker compose -f "$raiz/compose.yaml" exec -T postgres pg_isready -q && break; sleep 1; done
docker compose -f "$raiz/compose.yaml" exec -T postgres pg_isready -q || { echo "falhou: Postgres não ficou pronto" >&2; exit 1; }
echo "ok Postgres"
tunel
(cd "$raiz/back" && go run ./cmd/nm migrar) > "$logs/migrar.log" 2>&1 || { echo "falhou: migrations" >&2; tail -20 "$logs/migrar.log" >&2; exit 1; }
echo "ok migrations"

(cd "$raiz/back" && go build -o "$logs/nm" ./cmd/nm)
nohup "$logs/nm" servidor > "$logs/api.log" 2>&1 & echo $! > "$logs/api.pid"
esperar API "http://localhost${ENDERECO:-:8080}/readyz" 30 "$logs/api.log"

(cd "$raiz/web" && pnpm install --frozen-lockfile --prefer-offline > "$logs/web-install.log" 2>&1)
(cd "$raiz/web" && nohup pnpm dev --port 5173 --strictPort > "$logs/web.log" 2>&1 & echo $! > "$logs/web.pid")
esperar front "http://localhost:5173/" 60 "$logs/web.log"

echo "pronto: front http://localhost:5173  ·  API http://localhost${ENDERECO:-:8080}  ·  logs em .local/  ·  parar: $0 --parar"
