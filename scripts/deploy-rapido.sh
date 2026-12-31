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
bash scripts/caco-medido.sh conferir # recusa antes de montar; a VPS confere de novo (decisão 042)

inicio=$SECONDS
saida="$(mktemp -d)"
trap 'rm -rf "$saida"' EXIT
(cd web && pnpm install --frozen-lockfile --prefer-offline >/dev/null && pnpm exec vite build --outDir "$saida/dist" --emptyOutDir >/dev/null) &
(cd api && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w -X main.versao=${sha:0:7}" -o "$saida/nm" ./cmd/nm)
wait $!
echo "montado em $((SECONDS - inicio))s"

vps=/home/nm/nm2
# a VPS não tem rsync: tar comprimido por ssh, um envio só
mkdir -p "$saida/pacote/.local/releases/$sha" "$saida/pacote/web"
mv "$saida/nm" "$saida/pacote/.local/releases/$sha/"
mv "$saida/dist" "$saida/pacote/web/dist-${sha:0:7}"
tar -C "$saida/pacote" -cz . | ssh vps "runuser -u nm -- tar -xz -C $vps"
echo "enviado em $((SECONDS - inicio))s"
# a prova é a versão gravada na VPS, que só muda no fim da troca (atualiza-vps.sh); o serviço pode falhar ou já estar rodando outra
no_ar="$(ssh vps "systemctl --machine=nm@.host --user start nm-atualiza.service; tail -1 $vps/.local/deploys.log >&2; cat $vps/.local/versao-no-ar")"
if [ "$no_ar" != "$sha" ]; then
  echo "NÃO PUBLICOU: no ar está ${no_ar:0:7}, devia ser ${sha:0:7}. A VPS tenta de novo sozinha a cada 2 min; o motivo está no journalctl do nm-atualiza" >&2
  exit 1
fi
echo "no ar em $((SECONDS - inicio))s: ${sha:0:7}"
