#!/usr/bin/env bash
# Prova que o deploy-rapido.sh só diz "no ar" com a versão certa na VPS. Nada sai da máquina: git, pnpm, go, ssh e systemctl são falsos.
# Uso: bash scripts/deploy-rapido_teste.sh
set -euo pipefail
script="$(cd "$(dirname "$0")" && pwd)/deploy-rapido.sh"
t="$(mktemp -d)"
trap 'rm -rf "$t"' EXIT
mkdir -p "$t/bin" "$t/repo/web" "$t/repo/api" "$t/repo/scripts" "$t/vps/.local"
echo 'exit "${TRAVA:-0}"' > "$t/repo/scripts/caco-medido.sh"
export T="$t" SHA=aaaaaaa111

falso() { printf '#!/usr/bin/env bash\n%s\n' "$2" > "$t/bin/$1"; chmod +x "$t/bin/$1"; }
falso git 'case "$*" in *--show-toplevel) echo "$T/repo" ;; rev-parse*) echo "$SHA" ;; esac'
falso pnpm 'while [ $# -gt 0 ]; do [ "$1" = --outDir ] && mkdir -p "$2"; shift; done'
falso go 'while [ $# -gt 0 ]; do [ "$1" = -o ] && : > "$2"; shift; done'
falso ssh 'case "$2" in *"tar -xz"*) cat > /dev/null ;; *) bash -c "${2//\/home\/nm\/nm2/$T/vps}" ;; esac'
falso systemctl 'echo "tentativa $VERSAO" >> "$T/vps/.local/deploys.log"; echo "$VERSAO" > "$T/vps/.local/versao-no-ar"; exit "$SAIDA"'

# caso <nome> <saída do serviço> <versão que ficou na VPS> <saída esperada>
caso() {
  local st=0 saida
  saida="$(PATH="$t/bin:$PATH" SAIDA="$2" VERSAO="$3" bash "$script" 2>&1)" || st=1
  local disse=1
  grep -q '^no ar em' <<<"$saida" && disse=0
  if [ "$st" = "$4" ] && [ "$disse" = "$4" ]; then echo "ok: $1"; else echo "FALHOU: $1 (saída $st)"; echo "$saida"; exit 1; fi
}
caso "publicou" 0 "$SHA" 0
caso "serviço falhou e ficou a versão antiga" 1 bbbbbbb222 1
caso "serviço respondeu certo, mas ficou a versão antiga" 0 bbbbbbb222 1
rm "$t/vps/.local/deploys.log"
TRAVA=1 caso "Caco sem medição" 0 "$SHA" 1
[ ! -e "$t/vps/.local/deploys.log" ] || { echo "FALHOU: chegou à VPS com a trava recusando"; exit 1; }
