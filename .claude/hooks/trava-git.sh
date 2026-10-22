#!/usr/bin/env bash
# PreToolUse/Bash: nega `git push` para a main. Tudo chega na main por PR, depois do CI.
# O plano free não protege branch em repo privado; esta trava fecha a porta para os agentes.
set -uo pipefail

in="$(cat)"
cmd="$(jq -r '.tool_input.command // ""' <<<"$in")"
cwd="$(jq -r '.cwd // ""' <<<"$in")"

nega() {
  jq -n --arg m "$1" '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"deny",permissionDecisionReason:$m}}'
  exit 0
}

dir="$(grep -oE 'cd +[^ ;&]+' <<<"$cmd" | tail -1 | sed -E 's/^cd +//; s#^~#'"$HOME"'#')"
dir="${dir:-$cwd}"

while read -r seg; do
  [ -n "$seg" ] || continue
  grep -qE '(^|[ :+])main( |$)' <<<"$seg" && nega "Push direto para a main é proibido: abra um PR (AGENTS.md, \"Fluxo\")."

  # Sem destino explícito, vale o branch atual.
  read -ra args <<<"${seg#*push}"
  posicionais=0
  for a in "${args[@]}"; do [[ "$a" = -* ]] || posicionais=$((posicionais + 1)); done
  atual="$(git -C "$dir" branch --show-current 2>/dev/null)"
  [ "$posicionais" -le 1 ] && [ "$atual" = "main" ] && nega "Você está na main: crie um branch e abra um PR (AGENTS.md, \"Fluxo\")."
done < <(grep -oE 'git( -C [^ ]+)? push[^;&|]*' <<<"$cmd")
exit 0
