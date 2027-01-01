#!/usr/bin/env bash
# Prova o compara-caco.sh sem modelo nem contêiner: docker e go de mentira, num repositório de mentira.
# Uso: bash scripts/compara-caco_teste.sh
set -euo pipefail
aqui="$(cd "$(dirname "$0")" && pwd)"
t="$(mktemp -d)"
trap 'rm -rf "$t"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t
export HOME="$t/casa" ESTADO="$t/estado" PATH="$t/bin:$PATH" NM_EVAL_CHAVE_ARQUIVO="$t/chave"
mkdir -p "$t/bin" "$HOME" "$ESTADO" "$t/repo/scripts" "$t/repo/api/cmd/nm/testdata"
echo sk-proj-FALSA_0123456789-Zz > "$t/chave"
cat > "$t/bin/docker" <<'D'
#!/usr/bin/env bash
case "$1" in
  # quem cria é o serviço do Docker, fora do grupo de quem chamou: cria mesmo com o cliente morto
  run) touch "$ESTADO/subindo"; setsid -w bash -c 'sleep 0.5; touch "$ESTADO/conteiner"' ;;
  port) echo 127.0.0.1:59999 ;;
  stop | rm) [ -e "$ESTADO/conteiner" ] || exit 1; sleep 0.5; rm -f "$ESTADO/conteiner" ;;
esac
D
cat > "$t/bin/go" <<'G'
#!/usr/bin/env bash
[ "$CENARIO" != nao-compila ] || { echo "undefined: coisa" >&2; exit 1; }
ls cmd/nm > "$ESTADO/arquivos-$(basename "$4" .test)"; cp "$ESTADO/teste" "$4"; chmod +x "$4"
G
chmod +x "$t"/bin/*
cat > "$ESTADO/teste" <<'T'
#!/usr/bin/env bash
# imita o binário do teste: um relatório no formato de relatorioDasRespostas
r="$(basename "$NM_EVAL_RELATORIO" .md)"; v="${r%-*}" i="${r#*-}"
mktemp -d "$GOTMPDIR/sobra-XXXX" >/dev/null
bloco() { printf '\n## %s (memoria)\n\n- Pergunta: x\n- Veredito: %s\n\n> %s\n' "$1" "$2" "$3" >> "$NM_EVAL_RELATORIO"; }
echo "WARN agente_interno.falhou erro=\"429 chave $NM_EVAL_RESPOSTAS_CHAVE organization org-AbC123\""
case "$CENARIO-$v-$i" in
  lento-*) sleep 20 ;;
  morre-agora-2) echo "panic: test timed out"; exit 2 ;;
  mudo-agora-*) bloco caso-a 'ERRADO: faltou "x"; o Caco falhou ao responder' 'O crédito acabou.' ;;
  motivo-antes-*) bloco caso-a 'ERRADO: faltou "x"' 'Li o documento.' ;;
  motivo-agora-*) bloco caso-a 'ERRADO: gravou memória que a pessoa não pediu' 'Li o documento.' ;;
  caiu-agora-2) bloco caso-a 'ERRADO: faltou "x"' 'Outra coisa.' ;;
  *) bloco caso-a certo 'Tudo certo.' ;;
esac
T
cd "$t/repo"; git init -q -b main
cp "$aqui/compara-caco.sh" scripts/; touch api/cmd/nm/velho_test.go; git add -A; git commit -qm base
git mv api/cmd/nm/velho_test.go api/cmd/nm/novo_test.go; git commit -qm nova
compara() { CENARIO="$1" bash scripts/compara-caco.sh "$2" 2 HEAD~1 > "$t/saida" 2>&1; }
passa() { if "${@:2}"; then echo "ok: $1"; else echo "FALHOU: $1"; cat "$t/saida"; exit 1; fi; }
recusa() { if "${@:2}"; then echo "FALHOU: $1"; cat "$t/saida"; exit 1; else echo "ok: $1"; fi; }
diz() { grep -qF -- "$1" "$t/saida"; }
limpo() { [ ! -e "$ESTADO/conteiner" ] && [ -z "$(ls -A "$HOME/.cache/nm2-gotmp")" ] && [ "$(git worktree list | wc -l)" = 1 ] && [ -z "$(git status --porcelain)" ]; }

passa "mede as duas versões" compara ok caso-a
passa "conta os acertos" diz "caso-a: antes 2/2, agora 2/2"
passa "não deixa nada para trás" limpo
passa "o material é o mesmo nas duas" cmp -s "$ESTADO/arquivos-antes" "$ESTADO/arquivos-agora"
recusa "a chave não aparece" diz FALSA
recusa "a conta não aparece" diz AbC123
passa "mostra por que não respondeu" diz "429 chave [chave]"
passa "caso que caiu" compara caiu caso-a
passa "diz que caiu" diz "agora 1/2  CAIU"
passa "mesma resposta, outro motivo" compara motivo caso-a
passa "mostra o motivo" diz "[agora] ERRADO: gravou memória que a pessoa não pediu"
recusa "nome errado não passa calado" compara ok 'caso-a|caso-digitado-errado'
passa "diz qual nome" diz "nenhum caso se chama caso-digitado-errado"
recusa "parênteses não passam" compara ok '(caso-a|caso-digitado-errado)'
passa "diz que é por causa deles" diz "sem parênteses"
recusa "sem resposta não é medição" compara mudo caso-a
passa "sem resposta não vira erro" diz "agora 0/0; 2 sem resposta em agora"
recusa "rodada que morre não passa" compara morre caso-a
passa "diz por que morreu" diz "a rodada 2 de agora não saiu: panic: test timed out"
passa "mostra as rodadas que saíram" diz "caso-a: antes 2/2, agora 1/1"
recusa "não compila" compara nao-compila caso-a
passa "limpo depois das falhas" limpo
NM_EVAL_CHAVE_ARQUIVO="$t/nao-ha" recusa "sem chave" compara ok caso-a
CENARIO=lento setsid bash scripts/compara-caco.sh caso-a 2 HEAD~1 > "$t/saida" 2>&1 & p=$!
until [ -e "$ESTADO/conteiner" ] && ls "$HOME"/.cache/nm2-gotmp/compara-*/tmp/sobra-* >/dev/null 2>&1; do sleep 0.1; done
kill -TERM "$p"; sleep 0.2; kill -TERM "$p" 2>/dev/null || true; wait "$p" || true
passa "interrompido duas vezes, limpa tudo" limpo
recusa "interrompido, não deixa teste rodando" pgrep -f "$HOME/.cache/nm2-gotmp/compara-"
rm -f "$ESTADO/subindo"
CENARIO=lento setsid bash scripts/compara-caco.sh caso-a 2 HEAD~1 > "$t/saida" 2>&1 & p=$!
until [ -e "$ESTADO/subindo" ]; do sleep 0.02; done
kill -TERM -- "-$p"; wait "$p" || true; sleep 1 # ao grupo, como o Ctrl+C; o contêiner que ficasse para trás já teria aparecido
passa "interrompido com o contêiner subindo, limpa tudo" limpo
