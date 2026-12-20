#!/usr/bin/env bash
# Monta uma VPS Debian 13 do zero para o NM 2.0 (decisões 011 e 030). Roda como root; pode rodar de novo sem estragar.
# Antes: a deploy key só de leitura em /home/nm/.ssh/id_ed25519 (cadastrada no GitHub). Depois: preencher /home/nm/nm2/.env.
# Uso: sudo bash instala-vps.sh
set -euo pipefail

[ "$(id -u)" = 0 ] || { echo "rode como root (sudo)" >&2; exit 1; }
usuario=nm
casa=/home/$usuario
repo=git@github.com:Crud-Make/nm2.git

# ffmpeg converte a gravação em nota de voz (midia/converter.go); sem ele o áudio falha
apt-get update -q
apt-get install -y -q ca-certificates curl git unzip ffmpeg rclone ufw caddy
# Docker do Debian só se ainda não houver um (o docker-compose do Debian briga com o docker-compose-plugin do repo oficial)
command -v docker >/dev/null || apt-get install -y -q docker.io docker-compose

id "$usuario" >/dev/null 2>&1 || useradd -m -s /bin/bash "$usuario"
usermod -aG docker "$usuario"
loginctl enable-linger "$usuario"
chmod o+x,g+x "$casa" # o Caddy lê o web/dist; o grupo nm (nm-backup) chega às mídias

# backup num usuário separado (spec 092): a API não lê os dumps nem a config do rclone
id nm-backup >/dev/null 2>&1 || useradd -m -s /usr/sbin/nologin nm-backup
usermod -aG docker,"$usuario" nm-backup # docker para o pg_dump; grupo nm para ler as mídias
chmod 700 /home/nm-backup
install -d -o nm-backup -g nm-backup /home/nm-backup/.config

[ -d "$casa/nm2/.git" ] || sudo -u "$usuario" git clone -q "$repo" "$casa/nm2"

# Go da versão do go.mod em /usr/local (o nm-atualiza.service só vê /usr/local/bin e /usr/bin)
go_versao="$(awk '/^go /{print $2}' "$casa/nm2/api/go.mod")"
if [ "$(/usr/local/go/bin/go env GOVERSION 2>/dev/null)" != "go$go_versao" ]; then
  rm -rf /usr/local/go
  curl -fsSL "https://go.dev/dl/go$go_versao.linux-amd64.tar.gz" | tar -C /usr/local -xz
fi
ln -sf /usr/local/go/bin/go /usr/local/bin/go

# Node do .node-version pelo fnm, com pnpm pelo corepack
[ -x /usr/local/bin/fnm ] || curl -fsSL https://fnm.vercel.app/install | bash -s -- --install-dir /usr/local/bin --skip-shell
node_versao="$(cat "$casa/nm2/.node-version")"
sudo -u "$usuario" -i bash -c "fnm install $node_versao && fnm exec --using=$node_versao corepack enable"

if [ ! -f "$casa/nm2/.env" ]; then
  install -m 600 -o "$usuario" -g "$usuario" "$casa/nm2/.env.example" "$casa/nm2/.env"
  echo "preencha $casa/nm2/.env e rode este script de novo" >&2
  exit 1
fi

sudo -u "$usuario" mkdir -p "$casa/.config/systemd/user"
install -m 644 -o "$usuario" -g "$usuario" "$casa"/nm2/infra/vps/*.service "$casa"/nm2/infra/vps/*.timer "$casa/.config/systemd/user/"

install -m 644 "$casa"/nm2/infra/vps/sistema/* /etc/systemd/system/
rm -f "$casa/.config/systemd/user/nm-backup."* # antes o backup rodava como nm
systemctl daemon-reload
systemctl enable --now nm-backup.timer nm-restaura-teste.timer

cp "$casa/nm2/infra/vps/Caddyfile" /etc/caddy/Caddyfile
systemctl reload-or-restart caddy

ufw allow 22/tcp && ufw allow 80/tcp && ufw allow 443/tcp && ufw --force enable

# primeira subida: build, migrations e API no ar; depois o timer segue sozinho
como_nm() { sudo -u "$usuario" XDG_RUNTIME_DIR="/run/user/$(id -u "$usuario")" "$@"; }
como_nm bash -c "cd $casa/nm2 && scripts/atualiza-vps.sh --forcar"
como_nm systemctl --user daemon-reload
como_nm systemctl --user enable --now nm-atualiza.timer nm-saude.timer
echo "pronto: https://$(awk 'NR>1 && /{$/{print $1; exit}' /etc/caddy/Caddyfile)"
