#!/usr/bin/env bash
# Roda a suíte do Go contra um Postgres descartável (decisão 029): sobe o container, aponta o TEST_DATABASE_URL,
# roda com prioridade baixa e dois núcleos (a máquina não esquenta) e apaga o banco no fim.
# Uso: testa-go.sh [argumentos do go test]   (ex.: testa-go.sh -run TestAgenda ./internal/tarefa; sem argumentos: ./...)
# Testes que pedem pdftotext, tesseract, ffmpeg ou LibreOffice só contam se estiverem na máquina.
set -euo pipefail

raiz="$(git rev-parse --show-toplevel)"
porta="${TESTE_PORTA:-5434}"
nome="nm2-go-teste-$(basename "$raiz")" # um por worktree: sessões em paralelo não derrubam o banco da outra
if nc -z 127.0.0.1 "$porta" 2>/dev/null; then
  echo "porta $porta já ocupada (outra rodada?): use TESTE_PORTA=<outra> $0" >&2
  exit 1
fi

limpar() { docker stop "$nome" >/dev/null 2>&1 || true; }
trap limpar EXIT
limpar

# Mesma imagem de antes no ci.yml. --rm: parar o container já apaga o banco, então a gravação segura em disco só atrasa.
docker run -d --rm --name "$nome" -e POSTGRES_PASSWORD=teste -e POSTGRES_DB=nm_teste \
  -p "127.0.0.1:$porta:5432" pgvector/pgvector:0.8.1-pg18 \
  -c fsync=off -c synchronous_commit=off -c full_page_writes=off >/dev/null
# Por TCP: o servidor temporário do initdb só escuta no socket, então isto só passa no servidor final.
pronto() { docker exec "$nome" pg_isready -q -h 127.0.0.1 -d nm_teste 2>/dev/null; }
for _ in $(seq 30); do pronto && break; sleep 1; done
pronto || { echo "falhou: Postgres de teste não ficou pronto" >&2; exit 1; }

export TEST_DATABASE_URL="postgres://postgres:teste@127.0.0.1:$porta/nm_teste?sslmode=disable"
[ "$#" -gt 0 ] || set -- ./...
cd "$raiz/api"
inicio="$(date +%s)"
if nice -n 19 timeout 1200 go test -p 2 -parallel 2 "$@"; then resultado=ok; else resultado=FALHOU; fi
echo "testa-go: $resultado em $(($(date +%s) - inicio)) s (go test -p 2 -parallel 2 $*)"
[ "$resultado" = ok ]
