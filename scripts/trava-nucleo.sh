#!/usr/bin/env bash
# Trava do núcleo (decisão 020): só PR chore/nucleo-* edita os arquivos que toda sessão disputa.
# Rota nova vai num api/cmd/nm/rotas_<modulo>.go e o teste num rotas_<modulo>_test.go do pacote servidor.
# Uso: trava-nucleo.sh <branch do PR> <ref-base>   (branch chore/nucleo-* pode mexer)
set -euo pipefail

branch="${1:?uso: trava-nucleo.sh <branch> <ref-base>}"
base="${2:?uso: trava-nucleo.sh <branch> <ref-base>}"

# Só o branch chore/nucleo-* mexe; qualquer outro (feat, fix, refactor, docs...) reprova.
case "$branch" in
  chore/nucleo-*) exit 0 ;;
esac

mexidos="$(git diff --name-only "$base"...HEAD -- api/cmd/nm/main.go api/internal/plataforma/servidor/contrato_test.go api/sqlc.yaml)"
if [ -n "$mexidos" ]; then
  echo "Trava do núcleo: branch $branch altera arquivo compartilhado: $(tr '\n' ' ' <<<"$mexidos")"
  echo "Crie api/cmd/nm/rotas_<modulo>.go (e rotas_<modulo>_test.go no pacote servidor) com init() + registrar(...)."
  echo "Mudança no núcleo vai num PR próprio, branch chore/nucleo-<assunto> (decisão 020)."
  exit 1
fi
