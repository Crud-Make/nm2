#!/usr/bin/env bash
# PreToolUse/Write|Edit: nega gravar arquivo com cara de segredo. Segredo só em env, fora do repositório.
# Rede de segurança no git push: gitleaks (decisão 041).
set -uo pipefail

in="$(cat)"
conteudo="$(jq -r '[.tool_input.content, .tool_input.new_string, (.tool_input.edits // [] | .[].new_string)] | map(select(. != null)) | join("\n")' <<<"$in")"

padroes='EAA[A-Za-z0-9]{40,}|sk-ant-[A-Za-z0-9_-]{20,}|gh[pousr]_[A-Za-z0-9]{30,}|AKIA[0-9A-Z]{16}|GOCSPX-[A-Za-z0-9_-]{20,}|-----BEGIN [A-Z ]*PRIVATE KEY-----'
achado="$(grep -oE "$padroes" <<<"$conteudo" | head -1 | cut -c1-12)"
# Senha escrita dentro de URL, antes do arroba: só a de desenvolvimento, em localhost, pode ficar no repo.
# Senha vinda de variável (${SENHA}, $SENHA) passa; usuário vazio (redis://:senha@) conta.
[ -n "$achado" ] || achado="$(grep -oE "[a-z][a-z0-9+.-]*://[^/:@ \"'\`]*:[^/@ \"'\`\$]+@[A-Za-z0-9.-]+" <<<"$conteudo" |
  grep -vE '@(localhost|127\.0\.0\.1)$' | head -1 | sed -E 's#(://[^:]*:).*#\1#')"
[ -n "$achado" ] || exit 0

jq -n --arg m "Parece segredo (${achado}…): use variável de ambiente e deixe só o nome no .env.example (AGENTS.md, regra 12)." \
  '{hookSpecificOutput:{hookEventName:"PreToolUse",permissionDecision:"deny",permissionDecisionReason:$m}}'
exit 0
