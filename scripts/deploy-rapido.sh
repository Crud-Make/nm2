#!/usr/bin/env bash
# Deploy rápido: monta API e front nesta máquina, envia pronto para a VPS e dispara a troca azul-verde de lá
# (atualiza-vps.sh usa o que chegou em .local/releases/<sha> e web/dist-<sha7> em vez de compilar).
# O blue-green já dá zero downtime; migration segue no atualiza-vps.sh. Uso: scripts/deploy-rapido.sh
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
git fetch -q origin main
sha="$(git rev-parse HEAD)"
[ "$sha" = "$(git rev-parse origin/main)" ] || { echo "HEAD não é a origin/main"; exit 1; }
[ -z "$(git status --porcelain)" ] || { echo "há mudança não commitada"; exit 1; }

inicio=$SECONDS
saida="$(mktemp -d)"
trap 'rm -rf "$saida"' EXIT
(cd web && pnpm install --frozen-lockfile --prefer-offline >/dev/null && pnpm exec vite build --outDir "$saida/dist" --emptyOutDir >/dev/null) &
(cd api && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w -X main.versao=${sha:0:7}" -o "$saida/nm" ./cmd/nm)
wait $!
echo "montado em $((SECONDS - inicio))s"

vps=/home/nm/nm2
rsync -az --chown=nm:nm --mkpath "$saida/nm" "vps:$vps/.local/releases/$sha/"
rsync -az --chown=nm:nm --mkpath "$saida/dist/" "vps:$vps/web/dist-${sha:0:7}/"
echo "enviado em $((SECONDS - inicio))s"
ssh vps "systemctl --machine=nm@.host --user start nm-atualiza.service; tail -1 $vps/.local/deploys.log"
echo "no ar em $((SECONDS - inicio))s"
