#!/usr/bin/env bash
# Backup diário da VPS (decisão 011): dump do Postgres em ~/backups (guarda 7) e, com o remoto "drive" do rclone
# configurado, cópia dos dumps e das mídias (anexos, documentos, áudios) para o Google Drive.
set -euo pipefail

pasta="$HOME/backups"
mkdir -p "$pasta"
f="$pasta/nm-$(date +%Y%m%d-%H%M).dump"
docker exec nm2-postgres-1 pg_dump -U nm -d nm -Fc > "$f.parcial" && mv "$f.parcial" "$f"
ls -1t "$pasta"/nm-*.dump | tail -n +8 | xargs -r rm --

rclone listremotes 2>/dev/null | grep -qx 'drive:' || { echo "sem remoto drive: backup só local"; exit 0; }
midia="$(grep -E '^MIDIA_DIR=' "$HOME/nm2/.env" | cut -d= -f2-)"
# banco: o Drive espelha os 7 da VPS; mídia: só acrescenta, nunca apaga lá o que sumiu aqui
rclone sync "$pasta" drive:nm2-backup/banco
rclone copy "$midia" drive:nm2-backup/midia
echo "backup no Drive ok"
