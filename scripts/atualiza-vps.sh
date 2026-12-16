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

registra() { echo "$(date '+%F %T') ${alvo:0:7} $1" >> "$logs/deploys.log"; }
trap 'registra "falhou (no ar continua ${no_ar:0:7})"' ERR

echo "atualizando ${no_ar:0:7} -> ${alvo:0:7}"
git checkout -q --detach "$alvo"
set -a; . "$raiz/.env"; set +a

# a cor no ar é a porta gravada; a primeira vez (serviço antigo sem cor) conta como 8080
atual="$(cat "$logs/porta-no-ar" 2>/dev/null || echo 8080)"
# 8081 é da Evolution (decisão 031)
nova=$([ "$atual" = 8080 ] && echo 8082 || echo 8080)

docker compose -f "$raiz/compose.yaml" up -d --wait postgres
# leis-mcp (decisão 032): sobe se não estiver no ar, sem --wait (a primeira subida baixa o índice) e sem derrubar o resto
docker compose -f "$raiz/compose.yaml" up -d --no-deps leis || registra "leis-mcp não subiu (segue sem ele)"
# mcp-brasil (decisão 033): jurisprudência, mesmo jeito do leis
docker compose -f "$raiz/compose.yaml" up -d --no-deps mcp-brasil || registra "mcp-brasil não subiu (segue sem ele)"
(cd api && go build -ldflags "-X main.versao=${alvo:0:7}" -o "$logs/nm-$nova" ./cmd/nm)
# migration roda com a versão antiga no ar: tem que ser compatível com ela (decisão 030)
"$logs/nm-$nova" migrar

node="$(cat .node-version)"
(cd web && fnm exec --using="$node" pnpm install --frozen-lockfile --prefer-offline)
(cd web && fnm exec --using="$node" pnpm exec vite build --outDir "dist-${alvo:0:7}" --emptyOutDir)

# Unidades do systemd vêm do repo: mudou em infra/vps, vale nesta rodada.
cp infra/vps/*.service infra/vps/*.timer "$HOME/.config/systemd/user/"
systemctl --user daemon-reload
systemctl --user enable --now nm-saude.timer
systemctl --user restart "nm-api@$nova"
for _ in $(seq 60); do
  curl -fsS -o /dev/null "http://127.0.0.1:$nova/readyz" 2>/dev/null && break
  sleep 1
done
if ! curl -fsS -o /dev/null "http://127.0.0.1:$nova/readyz"; then
  systemctl --user stop "nm-api@$nova"
  false
fi

# front: o link troca de uma vez (rename atômico); quem está com a página aberta segue com os assets antigos
# primeira troca: o dist antigo é pasta, não link
[ -L web/dist ] || rm -rf web/dist
ln -sfn "dist-${alvo:0:7}" web/dist.novo && mv -T web/dist.novo web/dist
systemctl --user stop "nm-api@$atual" nm-api 2>/dev/null || true
# no boot sobe só a cor no ar
systemctl --user disable "nm-api@$atual" nm-api 2>/dev/null || true
systemctl --user enable "nm-api@$nova"
echo "$nova" > "$logs/porta-no-ar"
echo "$alvo" > "$logs/versao-no-ar"
# guarda as 3 últimas builds do front, para voltar atrás na mão
ls -1dt web/dist-* | tail -n +4 | xargs -r rm -rf
registra "ok na porta $nova"
echo "ok no ar: ${alvo:0:7} (porta $nova)"
