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
rodar() { # versão, rodada; a chave só no ambiente do teste, nunca na tela nem no registro
  (cd "$t/$1-pasta/api/cmd/nm" && TEST_DATABASE_URL="postgres://postgres:teste@127.0.0.1:$porta/eval_$1?sslmode=disable" NM_EVAL_RELATORIO="$t/$1-$2.md" \
    NM_EVAL_RESPOSTAS_CHAVE="$(tr -d '\r\n' < "$chave")" "$t/$1.test" -test.run "TestEvalCacoRespostasComProvedor/^($regex)\$" -test.parallel 3 -test.timeout 8m 2>&1 \
    | sed -E 's/sk-[A-Za-z0-9_-]+/[chave]/g; s/org-[A-Za-z0-9]+/[conta]/g' > "$t/$1-$2.log") || true
}
ln -s "$t/antes" "$t/antes-pasta"; ln -s "$agora" "$t/agora-pasta"
for v in antes agora; do
  docker exec "$pg" createdb -h 127.0.0.1 -U postgres "eval_$v"
  (cd "$t/$v-pasta/api" && nice go test -c -o "$t/$v.test" ./cmd/nm/)
done
rodar antes 1 & rodar agora 1 & wait # sozinhas: são elas que migram o banco de cada uma
for ((i = 2; i <= vezes; i++)); do
  for v in antes agora; do # intercaladas: a hora ruim do provedor pega as duas
    while (($(jobs -rp | wc -l) >= 3)); do wait -n || true; done
    rodar "$v" "$i" &
  done
done
wait
python3 -I - "$t" "$vezes" <<'P'
import collections, glob, re, sys
pasta, vezes = sys.argv[1], int(sys.argv[2])
SEM = "Não consegui responder agora"  # textoFalhou, em orquestrador/interno.go
versoes = ("antes", "agora")
certos, mudos, erradas = collections.Counter(), collections.Counter(), []
rodadas, casos, motivos = collections.Counter(), set(), collections.Counter()
for v in versoes:
    for f in glob.glob(f"{pasta}/{v}-*.md"):
        blocos = open(f).read().split("\n## ")[1:]
        rodadas[v] += bool(blocos)
        for b in blocos:
            caso, texto = b.split(" ")[0], " ".join(l[2:] for l in b.splitlines() if l.startswith("> "))
            casos.add(caso)
            if SEM in texto:
                mudos[caso, v] += 1
            elif "- Veredito: certo" in b:
                certos[caso, v] += 1
            else:
                erradas.append((caso, v, texto[:400]))
    for f in glob.glob(f"{pasta}/{v}-*.log"):
        for l in open(f, errors="replace"):
            if "agente_interno.falhou" in l or l.startswith("panic:"):
                motivos[v, re.sub(r"^\S+ \S+ |\w+_id=\S+ ?", "", l.strip())[:200]] += 1
if not casos or min(rodadas[v] for v in versoes) < vezes:
    sys.exit(f"falta medir: de {vezes} rodadas, saíram {dict(rodadas)}")
for caso in sorted(casos):
    n = {v: vezes - mudos[caso, v] for v in versoes}
    mudo = "".join(f"; {mudos[caso, v]} sem resposta em {v}" for v in versoes if mudos[caso, v])
    caiu = certos[caso, "agora"] * max(n["antes"], 1) < certos[caso, "antes"] * max(n["agora"], 1)
    print(f"{caso}: antes {certos[caso, 'antes']}/{n['antes']}, agora {certos[caso, 'agora']}/{n['agora']}{mudo}{'  CAIU' if caiu else ''}")
if motivos:
    print("\nNão respondeu (falha do provedor ou do código? leia o motivo):")
    for (v, m), k in motivos.most_common(10):
        print(f"- {k}x [{v}] {m}")
print("\nRespostas erradas (leia todas: o jeito de errar mudou?)")
for caso, v, r in sorted(erradas):
    print(f"- {caso} [{v}] {r}")
P
