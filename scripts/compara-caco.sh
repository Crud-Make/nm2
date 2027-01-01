#!/usr/bin/env bash
# Repete casos da bateria do Caco, com o modelo real, na versão de base e na desta pasta, e mostra os acertos lado a lado e as respostas
# erradas das duas. Caso que já falhava também entra: ele pode passar a errar de outro jeito, e só lendo a resposta se vê.
# Uso: scripts/compara-caco.sh '<regex com o id inteiro dos casos, ex.: anexo-.*|marta-.*>' [vezes, 12] [base, origin/main]
# A chave de teste vem do arquivo NM_EVAL_CHAVE_ARQUIVO (padrão ~/.config/nm2/chave-eval). Não grava medição: isso é da bateria inteira.
set -euo pipefail
regex="${1:?diga os casos}" vezes="${2:-12}" base="${3:-origin/main}"
case "$regex" in *[\(\)]*) echo "escreva os casos sem parênteses, separados por |: com eles não dá para conferir nome por nome" >&2; exit 2 ;; esac
cd "$(git rev-parse --show-toplevel)"
agora="$PWD" chave="${NM_EVAL_CHAVE_ARQUIVO:-$HOME/.config/nm2/chave-eval}"
[ -r "$chave" ] || { echo "falta medir: sem a chave de teste em $chave" >&2; exit 2; }
mkdir -p "$HOME/.cache/nm2-gotmp"
t="$(mktemp -d "$HOME/.cache/nm2-gotmp/compara-XXXX")"; pg="nm2-compara-$$"
mkdir "$t/tmp"; export GOTMPDIR="$t/tmp" # rodada morta deixa pasta: que fique dentro da que será apagada
trap 'trap "" INT TERM HUP; pkill -f "$t/" || true; docker rm -f "$pg" >/dev/null 2>&1 || true; git worktree remove --force "$t/antes" 2>/dev/null || true; rm -rf "$t"' EXIT
git worktree add -q --detach "$t/antes" "$base"
# as mesmas perguntas e o mesmo material nas duas versões
rm -rf "$t/antes/api/cmd/nm/testdata" "$t"/antes/api/cmd/nm/*_test.go; cp -r api/cmd/nm/testdata "$t/antes/api/cmd/nm/"; cp api/cmd/nm/*_test.go "$t/antes/api/cmd/nm/"
# interrompido no meio do docker run, o contêiner nasceria depois da limpeza: espera ele nascer e só então sai
trap 'exit 130' INT TERM HUP
setsid -w docker run -d --rm --name "$pg" -e POSTGRES_PASSWORD=teste -p 127.0.0.1::5432 pgvector/pgvector:0.8.1-pg18 -c fsync=off -c synchronous_commit=off >/dev/null
trap - INT TERM HUP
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
python3 -I - "$t" "$vezes" "$regex" <<'P'
import collections, os, re, sys
pasta, vezes, regex = sys.argv[1], int(sys.argv[2]), sys.argv[3]
versoes = ("antes", "agora")
certos, mudos, n = collections.Counter(), collections.Counter(), collections.Counter()
erradas, casos, motivos, falta = [], set(), collections.Counter(), []
for v in versoes:
    for i in range(1, vezes + 1):
        log = open(f"{pasta}/{v}-{i}.log", errors="replace").read().splitlines()
        relatorio = f"{pasta}/{v}-{i}.md"
        blocos = open(relatorio).read().split("\n## ")[1:] if os.path.exists(relatorio) else []
        if not blocos:
            fim = [l for l in log if l.startswith("panic:")] or log[-3:]
            falta.append(f"a rodada {i} de {v} não saiu: {' / '.join(fim)[:300] or 'sem registro'}")
        for b in blocos:
            caso, texto = b.split(" ")[0], " ".join(l[2:] for l in b.splitlines() if l.startswith("> "))
            veredito = re.search(r"^- Veredito: (.*)$", b, re.M)[1]
            casos.add(caso)
            if "o Caco falhou ao responder" in veredito:  # caco_respostas_eval_test.go: toda falha, não só a do provedor
                mudos[caso, v] += 1
                continue
            n[caso, v] += 1
            if veredito == "certo":
                certos[caso, v] += 1
            else:
                erradas.append((caso, v, veredito, texto[:400]))
        for l in log:
            if "agente_interno.falhou" in l:
                motivos[v, re.sub(r"^\S+ \S+ |\w+_id=\S+ ?", "", l.strip())[:200]] += 1
for parte in regex.split("|"):
    if not any(re.fullmatch(parte, c) for c in casos):
        falta.append(f"nenhum caso se chama {parte}")
for caso in sorted(casos):
    a, d = n[caso, "antes"], n[caso, "agora"]
    if min(a, d) * 2 < vezes:
        falta.append(f"{caso} teve resposta em menos da metade das rodadas")
    mudo = "".join(f"; {mudos[caso, v]} sem resposta em {v}" for v in versoes if mudos[caso, v])
    caiu = certos[caso, "agora"] * a < certos[caso, "antes"] * d
    print(f"{caso}: antes {certos[caso, 'antes']}/{a}, agora {certos[caso, 'agora']}/{d}{mudo}{'  CAIU' if caiu else ''}")
if motivos:
    print("\nNão respondeu (falha do provedor ou do código? leia o motivo):")
    for (v, m), k in motivos.most_common(10):
        print(f"- {k}x [{v}] {m}")
print("\nRespostas erradas (leia todas: o motivo ou o jeito de errar mudou?)")
for caso, v, veredito, r in sorted(erradas):
    print(f"- {caso} [{v}] {veredito} | {r}")
if falta:
    sys.exit("\nfalta medir:\n- " + "\n- ".join(falta))
P
