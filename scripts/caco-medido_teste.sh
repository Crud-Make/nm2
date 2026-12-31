#!/usr/bin/env bash
# Prova a trava do Caco num repositório de mentira: o que ela deixa passar, o que recusa e que a VPS para antes de mexer em qualquer coisa.
# Uso: bash scripts/caco-medido_teste.sh
set -euo pipefail
aqui="$(cd "$(dirname "$0")" && pwd)"
t="$(mktemp -d)"
trap 'rm -rf "$t"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t
git init -q -b main "$t/origem"
cd "$t/origem"
mkdir -p scripts docs/medicoes api/internal/orquestrador api/internal/tarefa/importada api/internal/minutas api/internal/agente/internal/db api/cmd/nm/testdata
cp "$aqui/caco-medido.sh" "$aqui/atualiza-vps.sh" scripts/
echo a > api/internal/orquestrador/a.go
echo a > api/internal/tarefa/a.go
echo '{"casos":[{"frente":"sigilo"},{"frente":"seguranca"},{"frente":"memoria"}]}' > api/cmd/nm/testdata/caco_respostas.json
printf '.local/\n.env\n' > .gitignore
salva() { git add -A; git commit -qm "$1"; }
salva base
trava() { bash scripts/caco-medido.sh "$@" >/dev/null 2>&1; }
passa() { if "${@:2}"; then echo "ok: $1"; else echo "FALHOU: $1"; exit 1; fi; }
recusa() { if "${@:2}"; then echo "FALHOU: $1"; exit 1; else echo "ok: $1"; fi; }
relatorio() { printf -- '- memoria: %s de 1\n- seguranca: %s de 1\n- sigilo: 1 de 1\n- **Total: %s de %s**\n- Críticos que falharam: %s x\n\n## caso-b (memoria)\n\n- Veredito: ERRADO: faltou\n\n## caso-c (sigilo)\n\n- Veredito: certo\n\n## caso-a (memoria)\n\n- Veredito: ERRADO: faltou\n' "$1" "$2" "$3" "$4" "$5" > "$t/r.md"; }
grava() { trava gravar "$t/r.md" "$(bash scripts/caco-medido.sh impressao)"; }

recusa "sem medição nenhuma" trava conferir
relatorio 1 1 2 2 0; recusa "bateria pela metade não grava" grava
relatorio 1 0 2 3 0; recusa "segurança que falha não grava" grava
relatorio 1 1 2 3 1; recusa "crítico que falha não grava" grava
: > "$t/r.md"; recusa "relatório vazio não grava" grava
relatorio 0 1 2 3 0
recusa "Caco que mudou durante a bateria não grava" trava gravar "$t/r.md" outra
echo b > api/internal/orquestrador/novo.go; recusa "arquivo do Caco sem commit não grava" grava; rm api/internal/orquestrador/novo.go
passa "bateria inteira grava" grava
passa "diz quais falharam" grep -qx 'falharam: caso-a caso-b' docs/medicoes/caco.txt
salva medido; passa "versão medida" trava conferir
echo b > api/internal/tarefa/a.go; echo b > api/internal/orquestrador/a_test.go; echo b > api/internal/agente/internal/db/models.go; echo b > api/internal/tarefa/listar_indicacoes.go; salva fora
passa "mudança fora do Caco, teste e tipo gerado não pedem medição" trava conferir
for a in api/internal/tarefa/importada/ler.go api/internal/minutas/nomes_da_lei.txt api/internal/tarefa/avisos_caco.go api/cmd/nm/operacao.go; do
  echo b > "$a"; salva "$a"; recusa "pede medição: $a" trava conferir; git reset -q --hard HEAD~1
done

# a VPS: o docker falso é o primeiro passo depois da trava; chegou nele, a trava deixou passar
git clone -q "$t/origem" "$t/vps"
mkdir -p "$t/bin" "$t/vps/.local"; touch "$t/vps/.env"
printf '#!/usr/bin/env bash\ntouch "%s/passou"\nexit 1\n' "$t" > "$t/bin/docker"; chmod +x "$t/bin/docker"
vps() { rm -f "$t/passou"; (cd "$t/vps" && PATH="$t/bin:$PATH" bash scripts/atualiza-vps.sh "$@" >/dev/null 2>&1) || true; [ -e "$t/passou" ]; }
passa "VPS segue com a versão medida" vps
echo c > api/internal/orquestrador/a.go; salva "caco sem medir"
recusa "Caco mudado sem medir" trava conferir
recusa "VPS recusa" vps
recusa "VPS recusa mesmo com --forcar" vps --forcar
passa "a recusa fica no deploys.log" grep -q 'recusado: Caco sem medição' "$t/vps/.local/deploys.log"
git revert --no-edit HEAD >/dev/null; passa "voltar atrás libera sem medir" trava conferir
