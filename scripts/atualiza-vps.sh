#!/usr/bin/env bash
# Atualiza o NM 2.0 da VPS para a origin/main (decisões 011 e 030). Roda pelo nm-atualiza.timer a cada 2 min.
# Troca azul-verde: a API nova sobe na outra porta, só recebe pedido depois do /readyz, e só então a antiga para.
# Falhou qualquer passo, o que está no ar continua e tenta de novo na próxima rodada. Cada tentativa vai para .local/deploys.log.
# Uso: atualiza-vps.sh [--forcar]
set -euo pipefail

raiz="$(git rev-parse --show-toplevel)"
logs="$raiz/.local"
mkdir -p "$logs"
cd "$raiz"

git fetch -q origin main
alvo="$(git rev-parse origin/main)"
no_ar="$(cat "$logs/versao-no-ar" 2>/dev/null || true)"
[ "${1:-}" != --forcar ] && [ "$alvo" = "$no_ar" ] && exit 0

inicio=$SECONDS
registra() { echo "$(date '+%F %T') ${alvo:0:7} $1 ($((SECONDS - inicio))s)" >> "$logs/deploys.log"; }
trap 'registra "falhou (no ar continua ${no_ar:0:7})"' ERR

echo "atualizando ${no_ar:0:7} -> ${alvo:0:7}"
git checkout -q --detach "$alvo"
# a trava vale também aqui porque o timer publica a main sozinho; usa o script da versão nova (decisão 042)
bash scripts/caco-medido.sh conferir "$alvo" || { registra "recusado: Caco sem medição (no ar continua ${no_ar:0:7})"; exit 1; }
set -a; . "$raiz/.env"; set +a

# a cor no ar é a porta gravada; a primeira vez (serviço antigo sem cor) conta como 8080
atual="$(cat "$logs/porta-no-ar" 2>/dev/null || echo 8080)"
# 8081 é da Evolution (decisão 031)
nova=$([ "$atual" = 8080 ] && echo 8082 || echo 8080)

# mudou desde a versão no ar? (--forcar ou sem versão anterior: refaz tudo)
mudou() { [ "${1:-}" = --forcar ] || [ -z "$no_ar" ] || ! git diff --quiet "$no_ar" "$alvo" -- "${@:2}"; }
forcar="${1:-}"

docker compose -f "$raiz/compose.yaml" up -d --wait postgres
if mudou "$forcar" compose.yaml; then
  # leis-mcp (decisão 032): sobe se não estiver no ar, sem --wait (a primeira subida baixa o índice) e sem derrubar o resto
  docker compose -f "$raiz/compose.yaml" up -d --no-deps leis || registra "leis-mcp não subiu (segue sem ele)"
  # mcp-brasil (decisão 033): jurisprudência, mesmo jeito do leis
  docker compose -f "$raiz/compose.yaml" up -d --no-deps mcp-brasil || registra "mcp-brasil não subiu (segue sem ele)"
fi

# front e API montam em paralelo; o que não mudou reaproveita o da versão no ar
dist="dist-${alvo:0:7}"
web_pid=""
if [ -f "web/$dist/index.html" ]; then
  : # veio pronto do deploy-rapido.sh
elif mudou "$forcar" web/ contrato/ .node-version || [ ! -d "web/dist-${no_ar:0:7}" ]; then
  node="$(cat .node-version)"
  (
    cd web
    if mudou "$forcar" web/pnpm-lock.yaml web/package.json .node-version || [ ! -d node_modules ]; then
      fnm exec --using="$node" pnpm install --frozen-lockfile --prefer-offline
    fi
    fnm exec --using="$node" pnpm exec vite build --outDir "$dist" --emptyOutDir
  ) &
  web_pid=$!
else
  dist="dist-${no_ar:0:7}"
  touch "web/$dist" # não sai na limpeza das 3 últimas
fi

if [ -x "$logs/releases/$alvo/nm" ]; then
  cp "$logs/releases/$alvo/nm" "$logs/nm-$nova" # veio pronto do deploy-rapido.sh
elif mudou "$forcar" api/ contrato/ || [ ! -x "$logs/nm-$atual" ]; then
  (cd api && go build -ldflags "-X main.versao=${alvo:0:7}" -o "$logs/nm-$nova" ./cmd/nm)
else
  cp "$logs/nm-$atual" "$logs/nm-$nova"
fi
[ -z "$web_pid" ] || wait "$web_pid"
# migration roda com a versão antiga no ar: tem que ser compatível com ela (decisão 030)
# migrations com o dono das tabelas; a API roda com nm_app, só DML (spec 092)
DATABASE_URL="${DATABASE_URL_MIGRACAO:-$DATABASE_URL}" "$logs/nm-$nova" migrar

# Unidades do systemd vêm do repo: mudou em infra/vps, vale nesta rodada.
cp infra/vps/*.service infra/vps/*.timer "$HOME/.config/systemd/user/"
systemctl --user daemon-reload
systemctl --user enable --now nm-saude.timer
systemctl --user restart "nm-api@$nova"
for _ in $(seq 120); do
  curl -fsS -o /dev/null "http://127.0.0.1:$nova/readyz" 2>/dev/null && break
  sleep 0.5
done
if ! curl -fsS -o /dev/null "http://127.0.0.1:$nova/readyz"; then
  systemctl --user stop "nm-api@$nova"
  false
fi

# front: o link troca de uma vez (rename atômico); quem está com a página aberta segue com os assets antigos
# primeira troca: o dist antigo é pasta, não link
[ -L web/dist ] || rm -rf web/dist
ln -sfn "$dist" web/dist.novo && mv -T web/dist.novo web/dist
systemctl --user stop "nm-api@$atual" nm-api 2>/dev/null || true
# no boot sobe só a cor no ar
systemctl --user disable "nm-api@$atual" nm-api 2>/dev/null || true
systemctl --user enable "nm-api@$nova"
echo "$nova" > "$logs/porta-no-ar"
echo "$alvo" > "$logs/versao-no-ar"
# guarda as 3 últimas builds do front, para voltar atrás na mão
ls -1dt web/dist-* | tail -n +4 | xargs -r rm -rf
ls -1dt "$logs"/releases/* 2>/dev/null | tail -n +4 | xargs -r rm -rf
registra "ok na porta $nova"
echo "ok no ar: ${alvo:0:7} (porta $nova)"
