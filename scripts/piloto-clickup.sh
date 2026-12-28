#!/usr/bin/env bash
# Piloto da importação do ClickUp num NM isolado nesta máquina (docs/piloto-importacao-clickup.md): banco, portas, chaves
# e mídia próprios. Não lê o .env nem DATABASE_URL, então não alcança produção. O token só é digitado na tela.
# Uso: scripts/piloto-clickup.sh [--parar | --apagar]    (precisa de docker, go, node e pnpm)
set -euo pipefail

raiz="$(git -C "$(dirname "$0")" rev-parse --show-toplevel)"
pasta="$raiz/.local/piloto-clickup"
container=nm-piloto-clickup
banco="postgres://nm:piloto@127.0.0.1:55432/nm?sslmode=disable"

parar() {
  for nome in api web; do
    [ -f "$pasta/$nome.pid" ] && kill "$(cat "$pasta/$nome.pid")" 2>/dev/null || true
    rm -f "$pasta/$nome.pid"
  done
}
esperar() { # nome url segundos
  for _ in $(seq "$3"); do curl -fsS -o /dev/null "$2" 2>/dev/null && return 0; sleep 1; done
  echo "falhou: $1 não respondeu; veja $pasta/$1.log" >&2; exit 1
}

case "${1:-}" in
  "") ;;
  --parar) parar; docker stop "$container" >/dev/null 2>&1 || true; echo "ok piloto parado; os dados ficam até --apagar"; exit 0 ;;
  --apagar) parar; docker rm -fv "$container" >/dev/null 2>&1 || true; rm -rf "$pasta"
    echo "ok piloto apagado: banco, token cifrado, chaves e anexos"; exit 0 ;;
  *) echo "uso: $0 [--parar | --apagar]" >&2; exit 2 ;;
esac

umask 077
mkdir -p "$pasta/midia"
parar
if [ ! -f "$pasta/env" ]; then
  chave() { openssl rand -base64 32; }
  { echo "CHAVE_CIFRA=$(chave)"; echo "MIDIA_CHAVE_URL=$(chave)"; echo "CPF_CHAVE=$(chave)"
    echo "META_APP_SECRET=$(chave)"; echo "INSTAGRAM_VERIFY_TOKEN=$(chave)"; echo "INSTAGRAM_APP_SECRET=$(chave)"; } > "$pasta/env"
fi
docker start "$container" >/dev/null 2>&1 || docker run -d --name "$container" -e POSTGRES_USER=nm -e POSTGRES_PASSWORD=piloto \
  -e POSTGRES_DB=nm -p 127.0.0.1:55432:5432 pgvector/pgvector:0.8.1-pg18 >/dev/null
for _ in $(seq 60); do docker exec "$container" pg_isready -q -h 127.0.0.1 -U nm && break; sleep 1; done

(cd "$raiz/api" && go build -o "$pasta/nm" ./cmd/nm)
# env -i: nada do ambiente de quem roda (DATABASE_URL, chaves de IA, Meta) chega ao piloto; só o proxy da rede
# exec: troca o processo; por isso sempre chamada em subshell, e o pid guardado é o da API
nm() {
  local vars=() linha
  while IFS= read -r linha; do vars+=("$linha"); done < "$pasta/env" # sem mapfile: o bash do macOS é o 3.2
  exec env -i PATH="$PATH" HOME="$HOME" ${HTTPS_PROXY:+HTTPS_PROXY="$HTTPS_PROXY"} ${SSL_CERT_FILE:+SSL_CERT_FILE="$SSL_CERT_FILE"} \
    "${vars[@]}" DATABASE_URL="$banco" MIDIA_DIR="$pasta/midia" ENDERECO=127.0.0.1:18080 \
    API_URL_PUBLICA=http://localhost:18080 IA_TETO_MENSAL_DOLARES=0.01 "$pasta/nm" "$@"
}
(nm migrar) > "$pasta/migrar.log" 2>&1 || { echo "falhou: migrations; veja $pasta/migrar.log" >&2; exit 1; }
if [ "$(docker exec "$container" psql -U nm -d nm -Atc 'SELECT count(*) FROM usuarios')" = 0 ]; then
  email="" senha=""
  until [[ "$email" == *@* ]]; do read -rp "Seu e-mail (o mesmo do ClickUp): " email; done
  until [ "${#senha}" -ge 8 ]; do read -rsp "Crie uma senha só para o piloto (8 caracteres ou mais): " senha; echo; done
  printf '%s\n' "$senha" | (nm criar-admin -email "$email" -nome "Admin do piloto" -escritorio "Piloto ClickUp") > "$pasta/admin.log" 2>&1 \
    || { echo "falhou: criar o admin; veja $pasta/admin.log" >&2; exit 1; }
fi
nm servidor > "$pasta/api.log" 2>&1 & echo $! > "$pasta/api.pid"
esperar api http://127.0.0.1:18080/readyz 40
(cd "$raiz/web" && pnpm install --frozen-lockfile --prefer-offline && pnpm gerar:api && pnpm gerar:ferramentas) > "$pasta/web-install.log" 2>&1 \
  || { echo "falhou: front; veja $pasta/web-install.log" >&2; exit 1; }
(cd "$raiz/web" && NM_API=http://127.0.0.1:18080 exec node_modules/.bin/vite --host 127.0.0.1 --port 15173 --strictPort) > "$pasta/web.log" 2>&1 &
echo $! > "$pasta/web.pid"
esperar web http://127.0.0.1:15173/ 60
disown -a
echo "pronto: http://127.0.0.1:15173/clicknm/importar  ·  parar: $0 --parar  ·  apagar tudo: $0 --apagar"
