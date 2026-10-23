#!/usr/bin/env bash
# Túnel fixo para a Meta alcançar a API local (webhooks e mídia do Instagram): ngrok com o domínio grátis da conta,
# como serviço do usuário que sobe junto com a máquina. Rodar de novo depois de formatar; é seguro repetir.
# Antes, uma vez por máquina: ngrok config add-authtoken <token do dashboard.ngrok.com>
# Uso: tunel-ngrok.sh <dominio.ngrok-free.dev> [porta]   (porta padrão 8080, a da API)
set -euo pipefail

dominio="${1:?uso: tunel-ngrok.sh <dominio.ngrok-free.dev> [porta]}"
porta="${2:-8080}"

if ! command -v ngrok >/dev/null; then
  # Arch: pacote do AUR, que só baixa o binário oficial com sha256 (sem script de instalação)
  tmp="$(mktemp -d)"
  git clone -q https://aur.archlinux.org/ngrok.git "$tmp/ngrok"
  (cd "$tmp/ngrok" && makepkg -f >/dev/null && sudo pacman -U --noconfirm ./ngrok-*.pkg.tar.zst)
  rm -rf "$tmp"
fi
ngrok config check >/dev/null 2>&1 || { echo "falta o token: ngrok config add-authtoken <token>" >&2; exit 1; }

servico="$HOME/.config/systemd/user/ngrok-nm2.service"
mkdir -p "$(dirname "$servico")"
cat >"$servico" <<EOF
[Unit]
Description=Túnel ngrok do NM 2.0 (https://$dominio -> localhost:$porta)
After=network-online.target

[Service]
ExecStart=/usr/bin/ngrok http $porta --url https://$dominio --log stdout
Restart=always
RestartSec=5

[Install]
WantedBy=default.target
EOF

loginctl show-user "$USER" -p Linger | grep -q yes || sudo loginctl enable-linger "$USER" # sobe sem precisar logar
systemctl --user daemon-reload
systemctl --user enable --now ngrok-nm2.service
echo "ok túnel: https://$dominio -> localhost:$porta (logs: journalctl --user -u ngrok-nm2)"
echo "no .env: API_URL_PUBLICA=https://$dominio · webhook do Instagram: https://$dominio/webhooks/instagram"
