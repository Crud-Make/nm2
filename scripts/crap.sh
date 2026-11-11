#!/usr/bin/env bash
# Roda o crapper no back/ com a cobertura dos testes de banco: sobe um Postgres descartável igual ao do CI, aponta o
# TEST_DATABASE_URL para ele e derruba tudo no fim. Sem o banco, os testes de banco pulam e a cobertura mente.
# Testes que pedem pdftotext/tesseract (o CI instala) só contam se eles estiverem na máquina.
# Uso: crap.sh [opções do crapper]      (ex.: crap.sh --changed, crap.sh --threshold 10)
set -euo pipefail

raiz="$(git rev-parse --show-toplevel)"
porta="${CRAP_PORTA:-5433}" # a 5432 é do Postgres do compose (e do pit-stop no Xavi)
nome="nm2-crap-teste-$(basename "$raiz")" # um por worktree: sessões em paralelo não derrubam o banco da outra
command -v crapper >/dev/null || { echo "falta o crapper no PATH (github.com/unclebob/crapper)" >&2; exit 1; }
if nc -z 127.0.0.1 "$porta" 2>/dev/null; then
  echo "porta $porta já ocupada (outra rodada?): use CRAP_PORTA=<outra> $0" >&2
  exit 1
fi

tunel_pid=""
limpar() {
  [ -n "$tunel_pid" ] && kill "$tunel_pid" 2>/dev/null || true
  docker stop "$nome" >/dev/null 2>&1 || true
}
trap limpar EXIT
limpar

# Mesma imagem do job go-test do ci.yml. --rm: parar o container já apaga o banco.
docker run -d --rm --name "$nome" -e POSTGRES_PASSWORD=teste -e POSTGRES_DB=nm_teste \
  -p "127.0.0.1:$porta:5432" pgvector/pgvector:0.8.1-pg18 >/dev/null
# Por TCP: o servidor temporário do initdb só escuta no socket, então isto só passa no servidor final.
pronto() { docker exec "$nome" pg_isready -q -h 127.0.0.1 -d nm_teste 2>/dev/null; }
for _ in $(seq 30); do pronto && break; sleep 1; done
pronto || { echo "falhou: Postgres de teste não ficou pronto" >&2; exit 1; }
echo "ok Postgres de teste"

# Docker em outra máquina (contexto ssh://, o Xavi): a porta é publicada no loopback de lá, então vem por túnel.
host="$(docker context inspect --format '{{.Endpoints.docker.Host}}' 2>/dev/null || true)"
if [[ "$host" = ssh://* ]]; then
  ssh -N -o BatchMode=yes -o ExitOnForwardFailure=yes -o ServerAliveInterval=15 -o ServerAliveCountMax=3 \
    -L "127.0.0.1:$porta:127.0.0.1:$porta" "${host#ssh://}" &
  tunel_pid=$!
  for _ in $(seq 20); do nc -z 127.0.0.1 "$porta" 2>/dev/null && break; sleep 1; done
  nc -z 127.0.0.1 "$porta" || { echo "falhou: túnel até ${host#ssh://} não abriu a porta $porta" >&2; exit 1; }
  echo "ok túnel até ${host#ssh://}"
fi

export TEST_DATABASE_URL="postgres://postgres:teste@127.0.0.1:$porta/nm_teste?sslmode=disable"
cd "$raiz/api" && crapper "$@"
