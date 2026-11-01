#!/usr/bin/env bash
# Gate 1 da entrega: a spec da feature está aprovada pelo Thiago (ou é migração do NM ONE) na main, ou num branch já enviado com o PR aberto.
# O segundo caso deixa os agentes começarem enquanto o PR da spec roda o CI; o PR da feature continua barrado
# pela trava do PR até a spec aprovada estar no branch dele.
# Spec nova (número acima de 042) também precisa da seção "## Agente integrado" (rules/produto.md, 31/10/2026).
# Uso: gate-spec.sh docs/specs/NNN-nome.md [branch-da-spec]   → sai 1 e explica se não está.
set -euo pipefail

spec="${1:?uso: gate-spec.sh docs/specs/NNN-nome.md [branch-da-spec]}"
branch="${2:-}"
ultima_sem_agente=42 # specs até a 042 foram aprovadas antes da regra

status_em() { git show "origin/$1:$spec" 2>/dev/null | grep -m1 '^- \*\*Status:\*\*' || true; }

# Liberada para código: aprovada pelo Thiago, ou migração do NM ONE (Thiago, 01/11/2026: migração não espera "aprovado").
liberada='aprovada pelo Thiago|migração do NM ONE'

# exige_agente <ref>: sai 1 se a spec nova não tem a seção "Agente integrado" com conteúdo.
exige_agente() {
  local num secao
  num="$(basename "$spec" | grep -oE '^[0-9]+' || echo 0)"
  [ "$((10#$num))" -le "$ultima_sem_agente" ] && return 0
  secao="$(git show "origin/$1:$spec" | awk '/^## /{dentro=($0 ~ /^## Agente integrado/); next} dentro && NF')"
  if [ -z "$secao" ]; then
    echo "Gate da spec: $spec não tem a seção \"## Agente integrado\" preenchida (tipo, ferramentas, o que não pode, teste; ou o motivo de não ter). Regra em .claude/rules/produto.md." >&2
    exit 1
  fi
}

git fetch -q origin main ${branch:+"$branch"}
if grep -qE "$liberada" <<<"$(status_em main)"; then
  exige_agente main
  echo "ok spec aprovada na main: $spec"
  exit 0
fi
if [ -z "$branch" ]; then
  echo "Gate da spec: $spec não está aprovada na main. Mescle a spec, ou passe o branch do PR dela." >&2
  exit 1
fi
status="$(status_em "$branch")"
if ! grep -qE "$liberada" <<<"$status"; then
  echo "Gate da spec: $spec está \"${status#*:** }\" em $branch. Precisa estar aprovada pelo Thiago (ou ser migração do NM ONE)." >&2
  exit 1
fi
exige_agente "$branch"
pr="$(gh pr list --head "$branch" --base main --state open --json number -q '.[0].number')"
if [ -z "$pr" ]; then
  echo "Gate da spec: $branch não tem PR aberto para a main. Abra o PR da spec antes de lançar os agentes." >&2
  exit 1
fi
echo "ok spec aprovada em $branch (PR #$pr mesclando em paralelo): $spec"
