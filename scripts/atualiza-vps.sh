#!/usr/bin/env bash
# Atualiza o NM 2.0 da VPS para a origin/main (decisão 011). Roda pelo nm-atualiza.timer a cada 2 min.
# Só troca o binário e o dist/ depois do build ok; falhou, o que está no ar continua e tenta de novo na próxima rodada.
# O Caddy serve web/dist direto: não há serviço do front para reiniciar.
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

echo "atualizando ${no_ar:0:7} -> ${alvo:0:7}"
git checkout -q --detach "$alvo"
set -a; . "$raiz/.env"; set +a

docker compose -f "$raiz/compose.yaml" up -d --wait postgres
(cd api && go build -o "$logs/nm.novo" ./cmd/nm)
"$logs/nm.novo" migrar

node="$(cat .node-version)"
(cd web && fnm exec --using="$node" pnpm install --frozen-lockfile --prefer-offline)
(cd web && fnm exec --using="$node" pnpm exec vite build --outDir dist-novo --emptyOutDir)

mv "$logs/nm.novo" "$logs/nm"
rm -rf web/dist && mv web/dist-novo web/dist
# Unidades do systemd vêm do repo: mudou em infra/vps, vale na próxima rodada.
cp infra/vps/*.service infra/vps/*.timer "$HOME/.config/systemd/user/"
systemctl --user daemon-reload
systemctl --user enable --now nm-saude.timer
systemctl --user restart nm-api
echo "$alvo" > "$logs/versao-no-ar"
echo "ok no ar: ${alvo:0:7}"
