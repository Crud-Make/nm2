#!/usr/bin/env bash
# PreToolUse/Bash: nega `git push` para a main. Tudo chega na main por PR, depois do CI.
# O plano free não protege branch em repo privado; esta trava fecha a porta para os agentes.
set -fuo pipefail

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
  grep -qE '(^|[ :+])(refs/heads/)?main( |$)' <<<"$seg" && nega "Push direto para a main é proibido: abra um PR (AGENTS.md, \"Fluxo\")."
  grep -qE -- ' --(all|mirror)( |$)' <<<"$seg" && nega "Push com --all ou --mirror leva a main junto: envie só o branch da feature."

  # O 1º posicional é o remoto; os demais são refspecs. Sem refspec, ou com HEAD, vale o branch atual.
  # Sem array: o bash 3.2 do macOS quebra com "${vazio[@]}" sob set -u, e a trava quebrada não nega nada.
  posicionais=0
  usa_atual=1
  for a in ${seg#*push}; do
    [[ "$a" = -* ]] && continue
    posicionais=$((posicionais + 1))
    [ "$posicionais" -ge 2 ] || continue
    destino="${a##*:}"
    [ "${destino#+}" = "HEAD" ] || usa_atual=0
  done
  atual="$(git -C "$dir" branch --show-current 2>/dev/null)"
  [ "$usa_atual" = 1 ] && [ "$atual" = "main" ] && nega "Você está na main: crie um branch e abra um PR (AGENTS.md, \"Fluxo\")."
done < <(grep -oE "git( -C [^ ]+)? push[^;&|\`\"')]*" <<<"$cmd")
exit 0
