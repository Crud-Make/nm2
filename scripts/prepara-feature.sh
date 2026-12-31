#!/usr/bin/env bash
# Prepara uma feature para lançar os agentes num passo só: branch da feature, um worktree por parte,
# dependências do front e tipos do contrato, e o cabeçalho do brief de cada parte (pasta, regras, pronto).
# Roda enquanto o Thiago lê a spec; não escreve código. Reusar é seguro: o que já existe é mantido.
# Uso: prepara-feature.sh <nome> <parte>...   ex.: prepara-feature.sh envio banco back back-midia front front-midia
#      O papel da parte é o que vem antes do "-" (banco, back, front); a parte "back-midia" é um agente-back.
set -euo pipefail

nome="${1:?uso: prepara-feature.sh <nome> <parte>...}"
shift
[ $# -gt 0 ] || { echo "diga as partes: banco, back, front (ou back-<algo>, front-<algo>)" >&2; exit 1; }

principal="$(cd "$(git rev-parse --git-common-dir)/.." && pwd)"
raiz="$(dirname "$principal")"
base="feat/$nome"
integrado="$raiz/nm2-$nome"

git -C "$principal" fetch -q origin main
if [ ! -d "$integrado" ]; then
  git -C "$principal" worktree add -q -b "$base" "$integrado" origin/main
fi
git -C "$principal" show-ref -q "refs/remotes/origin/$base" || git -C "$integrado" push -q -u origin "$base"
echo "ok integração: $integrado ($base)"

for parte in "$@"; do
  papel="${parte%%-*}"
  case "$papel" in banco | back | front) ;; *) echo "parte \"$parte\": papel \"$papel\" não existe" >&2; exit 1 ;; esac
  pasta="$raiz/nm2-$nome-$parte"
  [ -d "$pasta" ] || git -C "$principal" worktree add -q -b "$base-$parte" "$pasta" "$base"
  if [ "$papel" = front ]; then
    (cd "$pasta/web" && pnpm install --frozen-lockfile --prefer-offline >/dev/null && pnpm -s gerar:api >/dev/null && pnpm -s gerar:ferramentas >/dev/null) &
  fi
done
wait
echo "ok worktrees e front com dependências e tipos do contrato"

regras() {
  case "$1" in
    banco) echo ".claude/rules/banco.md, decisão 003; dúvida de SQL: consultor-banco" ;;
    back) echo ".claude/rules/go.md, api.md, banco.md e seguranca.md, decisões 003, 006 e 007; dúvida: consultor-go, consultor-banco, Meta: consultor-meta" ;;
    front) echo ".claude/rules/front.md, decisão 005, .interface-design/system.md; dúvida: consultor-front" ;;
  esac
}
pronto() {
  case "$1" in
    banco | back) echo "go build ./... em api/ e go run scripts/arquitetura.go na raiz, sem PIOROU; teste da mudança e do caso errado passando" ;;
    front) echo "pnpm tipos, pnpm build e pnpm arquitetura em web/, sem PIOROU; teste da mudança e do caso errado passando (só aparência: a tela aberta)" ;;
  esac
}

echo
echo "===== cabeçalho do brief de cada parte (colar antes do escopo) ====="
for parte in "$@"; do
  papel="${parte%%-*}"
  cat <<EOF

--- $parte (agente-$papel) ---
Trabalhe SÓ no worktree $raiz/nm2-$nome-$parte (branch $base-$parte, a partir de $base, que tem o contrato fixado).
Leia antes: AGENTS.md, $(regras "$papel"). Código clean, nada para o futuro.
Consulte o MCP da camada (ou a documentação salva) antes de escrever e siga a skill de arquitetura que você já carregou.
Equipe: logo depois do lançamento a orquestradora manda o id de cada colega; fale direto com eles por SendMessage
(o nome não resolve) e avise quem depende de você assim que a sua parte responder. Nunca espere um colega terminar.
Pronto quando: $(pronto "$papel"). Commit e push do seu branch, sem PR.
Relatório curto em pt-BR: Consultado (ferramenta do MCP ou arquivo:linha, e o que decidiu), saída do medidor, arquivos, comandos rodados e resultado, o que não rodou.
EOF
done
