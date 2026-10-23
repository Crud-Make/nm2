#!/usr/bin/env bash
# PreToolUse/Bash: nega `gh pr merge` direto. O merge passa só pelo scripts/gate-merge.sh, que exige todos os checks verdes.
# O plano free não protege a main em repo privado; esta trava fecha a porta do merge com CI vermelho ou pendente.
set -uo pipefail

cmd="$(jq -r '.tool_input.command // ""')"

nega() {
  jq -n --arg m "$1" '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"deny",permissionDecisionReason:$m}}'
  exit 0
}

grep -qE 'gh +pr +merge' <<<"$cmd" && nega "Merge direto é proibido: use bash scripts/gate-merge.sh <PR> (só mescla com todos os checks verdes)."
grep -qE 'gh +api .*(/merge|/pulls/[0-9]+/merge)' <<<"$cmd" && nega "Merge pela API é proibido: use bash scripts/gate-merge.sh <PR>."
exit 0
