#!/usr/bin/env bash
# PreToolUse/Bash: nega `gh pr create` sem riscos e impactos, ou que mexe na API e não passa no API Quality Gate.
# A regra mora em scripts/trava-pr.sh, a mesma que o CI roda.
set -uo pipefail

in="$(cat)"
cmd="$(jq -r '.tool_input.command // ""' <<<"$in")"
cwd="$(jq -r '.cwd // ""' <<<"$in")"
grep -qE '(^|[;&| ])gh pr create' <<<"$cmd" || exit 0

# `cd <pasta> && gh pr create`: vale a pasta do cd.
dir="$(grep -oE 'cd +[^ ;&]+' <<<"$cmd" | tail -1 | sed -E 's/^cd +//; s#^~#'"$HOME"'#')"
dir="${dir:-$cwd}"
git -C "$dir" rev-parse --git-dir >/dev/null 2>&1 || exit 0

# Corpo inline (--body / heredoc) ou em arquivo (--body-file).
corpo="$cmd"
arq="$(grep -oE -- '--body-file[= ]+[^ ;&|]+' <<<"$cmd" | tail -1 | sed -E 's/--body-file[= ]+//')"
if [ -n "$arq" ] && [ "$arq" != "-" ]; then
  [[ "$arq" = /* ]] || arq="$dir/$arq"
  corpo="$corpo
$(cat "$arq" 2>/dev/null)"
fi

base="origin/main"
git -C "$dir" rev-parse --verify -q "$base" >/dev/null || base="main"

if ! saida="$(cd "$dir" && bash scripts/trava-pr.sh "$base" <<<"$corpo" 2>&1)"; then
  jq -n --arg m "$saida" '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"deny",permissionDecisionReason:$m}}'
fi
exit 0
