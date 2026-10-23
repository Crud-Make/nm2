#!/usr/bin/env bash
# Gate 4 da entrega: os números do relatório de feature pronta, tirados do GitHub e do git (não da memória).
# Uso: relatorio-feature.sh <PR da feature> <PR da spec aprovada>
set -euo pipefail

pr="${1:?uso: relatorio-feature.sh <PR da feature> <PR da spec>}"
spec="${2:?uso: relatorio-feature.sh <PR da feature> <PR da spec>}"
repo="Crud-Make/nm2"

fim="$(gh pr view "$pr" -R "$repo" --json mergedAt -q .mergedAt)"
[ -n "$fim" ] || { echo "Relatório: PR #$pr ainda não foi mesclado." >&2; exit 1; }
inicio="$(gh pr view "$spec" -R "$repo" --json mergedAt -q .mergedAt)"
[ -n "$inicio" ] || { echo "Relatório: a spec (PR #$spec) não está na main." >&2; exit 1; }

minutos=$(( ($(date -d "$fim" +%s) - $(date -d "$inicio" +%s)) / 60 ))
echo "Ciclo: $minutos min (spec mesclada $inicio → feature mesclada $fim)"
echo "Commits no PR (cada volta de retrabalho deixa ao menos um): $(gh pr view "$pr" -R "$repo" --json commits -q '.commits | length')"
echo "Pastas do código (sem código gerado):"
gh pr diff "$pr" -R "$repo" --name-only | grep -v '/internal/db/' | sed 's|/[^/]*$|/|' | sort | uniq -c | sort -rn
