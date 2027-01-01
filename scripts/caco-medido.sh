#!/usr/bin/env bash
# Trava do Caco (decisão 042): a versão só vai ao ar se a bateria foi medida, com o modelo real, no mesmo código do Caco.
# A impressão é o resumo dos arquivos do Caco num commit, sem os testes; a medida fica em docs/medicoes/caco.txt.
# Uso: caco-medido.sh impressao [commit] | conferir [commit] | gravar <relatório da bateria> <impressão de antes da bateria>
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
registro=docs/medicoes/caco.txt
# O que é do Caco: as pastas dele, o que só ele usa (pelos imports) e todo arquivo com "caco" no nome.
# shortcut: fora ficam os módulos que ele só consulta (queries de tarefa, processo...); acrescentar aqui o que mudar resposta. Mudar a
# lista muda a impressão: sem o Caco ter mudado desde o medido, recalcule com "impressao" e troque a linha do registro; senão, meça.
caminhos='api/internal/(agente|orquestrador|caco|conhecimento|controladoria/dossie|processo/andamentos|tarefa/(importada|docliente)|plataforma/(ia|embedding|leis|datajud|periodo|nome))/'
caminhos+='|api/internal/(painel/operacao|processo/operacao|controladoria/acervo|tarefa/(pendentes_por_pessoa|titulos_privados)|minutas/(tema_|[a-z]+_da_lei\.txt))|api/nicho/'
caminhos+='|api/internal/([^ ]*[/_])?caco[^/ ]*$|api/cmd/nm/[^/]*(caco|agente|acervo|conhecimento|legislacao|base_institucional|explicar_documento|pasta_do_cliente)|api/cmd/nm/operacao\.go'

# models.go é só o tipo das tabelas, que o sqlc refaz em todo módulo a cada migration
do_caco() { grep -E "$1($caminhos)" | grep -vE '_test\.go$|/testdata/|/internal/db/models\.go$' || true; }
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
    falharam="$(awk '/^## /{caso=$2} /^- Veredito: ERRADO/{print caso}' "$relatorio" | sort | paste -sd' ')"
    printf 'impressao: %s\ntotal: %s de %s\ncommit medido: %s\ndata: %s\nfalharam: %s\n' "$antes" "$certos" "$casos" "$(git rev-parse --short=7 HEAD)" "$(date +%F)" "$falharam" > "$registro"
    echo "medição gravada em $registro: $certos de $casos. Compare os que falharam agora e antes (git diff) com scripts/compara-caco.sh e faça commit"
    ;;
  *) sed -n 4p "$0" >&2; exit 2 ;;
esac
