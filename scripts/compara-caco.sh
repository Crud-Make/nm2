#!/usr/bin/env bash
# Repete casos da bateria do Caco, com o modelo real, na versão de base e na desta pasta, e mostra os acertos lado a lado e as respostas
# erradas das duas. Caso que já falhava também entra: ele pode passar a errar de outro jeito, e só lendo a resposta se vê.
# Uso: scripts/compara-caco.sh '<regex com o id inteiro dos casos, ex.: anexo-.*|marta-.*>' [vezes, 12] [base, origin/main]
# A chave de teste vem do arquivo NM_EVAL_CHAVE_ARQUIVO (padrão ~/.config/nm2/chave-eval). Não grava medição: isso é da bateria inteira.
set -euo pipefail
regex="${1:?diga os casos}" vezes="${2:-12}" base="${3:-origin/main}"
cd "$(git rev-parse --show-toplevel)"
agora="$PWD" chave="${NM_EVAL_CHAVE_ARQUIVO:-$HOME/.config/nm2/chave-eval}"
[ -r "$chave" ] || { echo "falta medir: sem a chave de teste em $chave" >&2; exit 2; }
mkdir -p "$HOME/.cache/nm2-gotmp"; export GOTMPDIR="$HOME/.cache/nm2-gotmp"
t="$(mktemp -d "$GOTMPDIR/compara-XXXX")"; pg="nm2-compara-$$"
trap 'docker stop "$pg" >/dev/null 2>&1 || true; git worktree remove --force "$t/antes" 2>/dev/null || true; rm -rf "$t"' EXIT
git worktree add -q --detach "$t/antes" "$base"
# as mesmas perguntas e o mesmo material nas duas versões
rm -rf "$t/antes/api/cmd/nm/testdata"; cp -r api/cmd/nm/testdata "$t/antes/api/cmd/nm/"; cp api/cmd/nm/*_test.go "$t/antes/api/cmd/nm/"
docker run -d --rm --name "$pg" -e POSTGRES_PASSWORD=teste -p 127.0.0.1::5432 pgvector/pgvector:0.8.1-pg18 -c fsync=off -c synchronous_commit=off >/dev/null
porta="$(docker port "$pg" 5432 | cut -d: -f2)"
until docker exec "$pg" pg_isready -q -h 127.0.0.1; do sleep 1; done
rodar() { # versão, pasta, rodada; a chave só no ambiente do teste, nunca na tela
  (cd "$2/api/cmd/nm" && TEST_DATABASE_URL="postgres://postgres:teste@127.0.0.1:$porta/eval_$1?sslmode=disable" NM_EVAL_RELATORIO="$t/$1-$3.md" \
    NM_EVAL_RESPOSTAS_CHAVE="$(tr -d '\r\n' < "$chave")" "$t/$1.test" -test.run "TestEvalCacoRespostasComProvedor/^($regex)\$" -test.timeout 5m >/dev/null 2>&1) || true
}
for v in antes agora; do
  pasta="$agora"; [ "$v" = agora ] || pasta="$t/antes"
  docker exec "$pg" createdb -h 127.0.0.1 -U postgres "eval_$v"
  (cd "$pasta/api" && nice go test -c -o "$t/$v.test" ./cmd/nm/)
  rodar "$v" "$pasta" 1 # sozinha: é ela que migra o banco
  for ((i = 2; i <= vezes; i += 3)); do
    for ((j = i; j < i + 3 && j <= vezes; j++)); do rodar "$v" "$pasta" "$j" & done; wait
  done
done
python3 -I - "$t" "$vezes" <<'P'
import glob, sys
pasta, vezes = sys.argv[1], int(sys.argv[2])
certos, erradas, rodadas = {}, [], {"antes": 0, "agora": 0}
for v in rodadas:
    for f in sorted(glob.glob(f"{pasta}/{v}-*.md")):
        blocos = open(f).read().split("\n## ")[1:]
        rodadas[v] += bool(blocos)
        for b in blocos:
            caso, certo = b.split(" ")[0], "- Veredito: certo" in b
            certos.setdefault(caso, {"antes": 0, "agora": 0})[v] += certo
            if not certo:
                erradas.append((caso, v, " ".join(l[2:] for l in b.splitlines() if l.startswith("> "))[:400]))
if not certos or min(rodadas.values()) < vezes:
    sys.exit(f"falta medir: rodaram {rodadas} de {vezes} em cada versão")
for caso, n in sorted(certos.items()):
    print(f"{caso}: antes {n['antes']}/{vezes}, agora {n['agora']}/{vezes}{'  CAIU' if n['agora'] < n['antes'] else ''}")
print("\nRespostas erradas (leia todas: o jeito de errar mudou?)")
for caso, v, r in sorted(erradas):
    print(f"- {caso} [{v}] {r}")
P
