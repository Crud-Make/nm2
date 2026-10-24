#!/usr/bin/env bash
# PreToolUse/Bash: nega `git push` que leva à main. Tudo chega na main por PR, depois do CI.
# O plano free não protege branch em repo privado; esta trava fecha a porta para os agentes.
# Sem arrays: o bash 3.2 do macOS quebra com "${vazio[@]}" sob set -u, e a trava quebrada não nega nada.
set -fuo pipefail

in="$(cat)"
cmd="$(jq -r '.tool_input.command // ""' <<<"$in")"
cwd="$(jq -r '.cwd // ""' <<<"$in")"

nega() {
  jq -n --arg m "$1" '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"deny",permissionDecisionReason:$m}}'
  exit 0
}
na_main() { nega "Push para a main é proibido: crie um branch e abra um PR (AGENTS.md, \"Fluxo\"). Mensagem de commit que cita push na main: use git commit -F <arquivo>."; }

# Aspas e crases saem: `"main"` e `'HEAD:main'` contam como main. Texto citado pode dar falso positivo; preferimos negar.
limpo="$(tr '\t`"'"'" '    ' <<<"$cmd")"
cd_dir="$(grep -oE 'cd +[^ ;&|()]+' <<<"$limpo" | tail -1 | sed -E 's/^cd +//; s#^~#'"$HOME"'#')"

# Um segmento por comando: separa em ; & | ( ) e quebra de linha.
while read -r seg; do
  set -- $seg
  # Acha `git [opções globais] push`; -C e -c levam valor.
  dir="${cd_dir:-$cwd}"
  while [ $# -gt 0 ] && [ "$1" != "git" ]; do shift; done
  [ $# -gt 0 ] || continue
  shift
  while [ $# -gt 0 ] && [[ "$1" = -* ]]; do
    case "$1" in
      -C) dir="${2:-$dir}"; shift ;;
      -c) shift ;;
    esac
    shift
  done
  [ "${1:-}" = "push" ] || continue
  shift

  # O 1º posicional é o remoto; os demais são refspecs. Sem refspec, vale o branch atual.
  atual="$(git -C "$dir" branch --show-current 2>/dev/null)"
  posicionais=0
  while [ $# -gt 0 ]; do
    case "$1" in
      --all | --mirror) nega "Push com --all ou --mirror leva a main junto: envie só o branch da feature." ;;
      -o | --push-option | --repo | --receive-pack | --exec) shift ;;
      -*) ;;
      *)
        posicionais=$((posicionais + 1))
        if [ "$posicionais" -ge 2 ]; then
          destino="${1##*:}"
          destino="${destino#+}"
          destino="${destino#refs/heads/}"
          case "$destino" in
            main) na_main ;;
            HEAD | @) [ "$atual" = "main" ] && na_main ;;
          esac
        fi
        ;;
    esac
    shift
  done
  [ "$posicionais" -le 1 ] && [ "$atual" = "main" ] && na_main
done < <(tr ';&|()' '\n\n\n\n\n' <<<"$limpo")
exit 0
