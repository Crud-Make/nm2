#!/usr/bin/env bash
# PreToolUse/Write|Edit: nega mexer em migration que já está na main (AGENTS.md, regra 9).
# A mesma regra roda no CI em scripts/trava-migration.sh.
set -uo pipefail

in="$(cat)"
arquivo="$(jq -r '.tool_input.file_path // ""' <<<"$in")"
[[ "$arquivo" == */back/banco/migrations/*.sql ]] || exit 0

raiz="$(git -C "$(dirname "$arquivo")" rev-parse --show-toplevel 2>/dev/null)" || exit 0
relativo="${arquivo#"$raiz"/}"
# Na main antes da decisão 028 a pasta era api/migrations: o mesmo arquivo conta como migration aplicada.
antigo="api/migrations/$(basename "$relativo")"
git -C "$raiz" cat-file -e "origin/main:$relativo" 2>/dev/null || git -C "$raiz" cat-file -e "origin/main:$antigo" 2>/dev/null || exit 0

jq -n --arg m "Migration aplicada não se edita ($relativo): crie uma migration nova (AGENTS.md, regra 9)." \
  '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"deny",permissionDecisionReason:$m}}'
exit 0
