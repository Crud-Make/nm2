#!/usr/bin/env bash
# Backup diário da VPS (decisão 011, spec 092): roda como o usuário nm-backup, que a API não alcança.
# Dump do Postgres em ~nm-backup/backups (guarda 7) e, com o remoto "drive" do rclone (config só do nm-backup),
# cópia dos dumps e das mídias para o Google Drive. Sempre `copy`: nada apagado aqui some lá.
set -euo pipefail

pasta="$HOME/backups"
mkdir -p "$pasta"
f="$pasta/nm-$(date +%Y%m%d-%H%M).dump"
docker exec nm2-postgres-1 pg_dump -U nm -d nm -Fc > "$f.parcial" && mv "$f.parcial" "$f"
ls -1t "$pasta"/nm-*.dump | tail -n +8 | xargs -r rm --

rclone listremotes 2>/dev/null | grep -qx 'drive:' || { echo "sem remoto drive: backup só local"; exit 0; }
rclone copy "$pasta" drive:nm2-backup/banco
rclone copy "${MIDIA_DIR:?MIDIA_DIR vem do .env pelo unit}" drive:nm2-backup/midia
echo "backup no Drive ok"
