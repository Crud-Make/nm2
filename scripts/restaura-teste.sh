#!/usr/bin/env bash
# Prova que o backup restaura (spec 092): o último dump vai para um banco descartável, as contagens das tabelas-chave
# têm que bater com o banco de produção (ou passar de zero), e o resultado fica em ~/backups/restaura-teste.log.
# Sai != 0 se falhar (o systemd marca o unit como falho). Uso: scripts/restaura-teste.sh [arquivo.dump]
set -euo pipefail

pg="${PG_CONTAINER:-nm2-postgres-1}"
pasta="$HOME/backups"
log="$pasta/restaura-teste.log"
dump="${1:-$(ls -1t "$pasta"/nm-*.dump 2>/dev/null | head -1)}"
tabelas=(tenants usuarios contatos conversas mensagens)
teste=nm_restaura_teste

registra() { echo "$(date '+%F %T') $*" | tee -a "$log"; }
psql_() { docker exec -i "$pg" psql -U nm -At -v ON_ERROR_STOP=1 "$@"; }
trap 'psql_ -d postgres -qc "DROP DATABASE IF EXISTS $teste" >/dev/null 2>&1 || true' EXIT

[ -s "$dump" ] || { registra "FALHOU: sem dump em $pasta"; exit 1; }
psql_ -d postgres -qc "SET client_min_messages=warning" -c "DROP DATABASE IF EXISTS $teste" -c "CREATE DATABASE $teste"
docker exec -i "$pg" pg_restore -U nm -d "$teste" --no-owner --exit-on-error < "$dump" \
  || { registra "FALHOU: pg_restore de $(basename "$dump")"; exit 1; }

falhou=0
for t in "${tabelas[@]}"; do
  r="$(psql_ -d "$teste" -c "SELECT count(*) FROM $t")"
  # produção só cresce depois do dump: restaurado > atual é erro; zero com produção cheia também
  a="$(psql_ -d nm -c "SELECT count(*) FROM $t")"
  if [ "$r" -gt "$a" ] || { [ "$r" -eq 0 ] && [ "$a" -gt 0 ]; }; then falhou=1; fi
  resumo+="$t=$r/$a "
done
[ "$falhou" = 0 ] || { registra "FALHOU: $(basename "$dump") restaurado/atual $resumo"; exit 1; }
registra "ok: $(basename "$dump") restaurado/atual $resumo"
