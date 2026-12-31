#!/usr/bin/env bash
# Trava do Caco (decisão 042): a versão só vai ao ar se a bateria foi medida, com o modelo real, no mesmo código do Caco.
# A impressão é o resumo dos arquivos do Caco num commit, sem os testes; a medida fica em docs/medicoes/caco.txt.
# Uso: caco-medido.sh impressao [commit] | conferir [commit] | gravar <relatório da bateria> <impressão de antes da bateria>
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
registro=docs/medicoes/caco.txt
# shortcut: não cobre os módulos que o Caco só consulta (tarefa, processo, calculo...); acrescentar aqui o que mudar resposta
caminhos='api/internal/(agente|orquestrador|caco|conhecimento|controladoria/dossie|plataforma/(ia|embedding))/|api/internal/(painel/operacao|minutas/tema_)|api/cmd/nm/[^/]*(caco|agente|acervo|conhecimento|base_institucional|explicar_documento)'

do_caco() { grep -E "$1($caminhos)" | grep -vE '_test\.go$|/testdata/' || true; }
impressao() { git ls-tree -r --full-tree "$1^{commit}" | do_caco $'\t' | git hash-object --stdin; }

case "${1:-}" in
  impressao) impressao "${2:-HEAD}" ;;
  conferir)
    commit="${2:-HEAD}"
    agora="$(impressao "$commit")"
    medida="$(git show "$commit:$registro" 2>/dev/null | sed -n 's/^impressao: //p' || true)"
    if [ "$agora" != "$medida" ]; then
      echo "RECUSADO: o Caco mudou e a bateria não foi medida nesta versão ($(git rev-parse --short=7 "$commit")). Rode scripts/eval-caco-registros.sh com NM_EVAL_RESPOSTAS=1 e faça commit do $registro" >&2
      exit 1
    fi
    ;;
  gravar)
    relatorio="$2" antes="$3"
    recusa() { echo "medição NÃO gravada: $1" >&2; exit 1; }
    [ -z "$(git status --porcelain -uall | do_caco '^.. ')" ] || recusa "há arquivo do Caco sem commit"
    [ "$(impressao HEAD)" = "$antes" ] || recusa "o Caco mudou durante a bateria"
    read -r certos casos < <(sed -nE 's/^- \*\*Total: ([0-9]+) de ([0-9]+)\*\*$/\1 \2/p' "$relatorio") || recusa "o relatório não tem o total"
    existem="$(cat api/cmd/nm/testdata/caco_respostas*.json | grep -o '"frente":' | wc -l)"
    [ "$casos" = "$existem" ] || recusa "a bateria tem $existem casos e só $casos rodaram"
    grep -q '^- Críticos que falharam: 0 ' "$relatorio" || recusa "caso crítico falhou"
    for frente in sigilo seguranca; do
      grep -qE "^- $frente: ([0-9]+) de \1$" "$relatorio" || recusa "falhou caso de $frente"
    done
    printf 'impressao: %s\ntotal: %s de %s\ncommit medido: %s\ndata: %s\n' "$antes" "$certos" "$casos" "$(git rev-parse --short=7 HEAD)" "$(date +%F)" > "$registro"
    echo "medição gravada em $registro: $certos de $casos. Compare com a anterior (git diff) e faça commit"
    ;;
  *) sed -n 4p "$0" >&2; exit 2 ;;
esac
