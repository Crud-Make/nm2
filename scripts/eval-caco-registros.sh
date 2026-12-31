#!/usr/bin/env bash
# Roda os evals do Caco com o modelo real. Sem pedir nada, só o de registros (spec 094). NM_EVAL_RESPOSTAS=1 roda a bateria
# das respostas (api/cmd/nm/testdata/caco_respostas.json) e NM_EVAL_CLASSIFICADOR=1 as quatro do classificador; pedindo um
# deles ou os dois, o de registros não roda. LEIS_MCP_URL e MCP_BRASIL_URL do ambiente seguem para o teste.
# Uso: TEST_DATABASE_URL=postgres://...@127.0.0.1:PORTA/nm_eval NM_EVAL_CHAVE_ARQUIVO=/caminho/fora/do/repo scripts/eval-caco-registros.sh
# Regra do banco: o host tem de ser 127.0.0.1, localhost ou ::1, e o nome do banco tem de conter "test", "eval" ou "f2";
# qualquer outro (produção, staging, IP remoto) é recusado. Nunca use chave de produção: só a chave de teste.
# A chave vem só de um arquivo fora do repositório (NM_EVAL_CHAVE_ARQUIVO) e só entra no ambiente de cada go test:
# variável NM_EVAL_*_CHAVE já preenchida é recusada, para a chave não ficar no histórico do terminal.
# A nuvem não guarda segredo de rede para o provedor de IA: rode na sua máquina,
# no Windows pelo scripts/windows/avaliar-caco.ps1. NM_EVAL_RELATORIO (opcional, fora do repositório) recebe o relatório.
set -euo pipefail

url="${TEST_DATABASE_URL:-}"
if [[ -z "$url" ]]; then
  echo "TEST_DATABASE_URL não informada" >&2; exit 2
fi
host=$(sed -E 's#^[a-z]+://([^@/]*@)?(\[[^]]+\]|[^:/?]+).*#\2#' <<<"$url")
banco=$(sed -E 's#^[a-z]+://[^/]*/([^?]*).*#\1#' <<<"$url")
case "$host" in
  127.0.0.1|localhost|"[::1]") ;;
  *) echo "recusado: o banco do eval tem de ser local (host $host)" >&2; exit 2 ;;
esac
# o pgx deixa a query trocar host e banco: só aceita host= local (socket ou loopback) e recusa o resto
if [[ "$url" == *\?* ]]; then
  IFS='&' read -ra params <<<"${url#*\?}"
  for kv in "${params[@]}"; do
    chave="${kv%%=*}"; valor="${kv#*=}"
    case "$chave" in
      host) [[ "$valor" == /* || "$valor" =~ ^(127\.0\.0\.1|localhost|::1)$ ]] || { echo "recusado: host= na URL não é local" >&2; exit 2; } ;;
      hostaddr|dbname|database|service|servicefile|target_session_attrs) echo "recusado: a URL não pode trocar $chave" >&2; exit 2 ;;
    esac
  done
fi
# variável PG* do ambiente também troca o destino: o eval roda sem elas
unset PGHOST PGHOSTADDR PGDATABASE PGSERVICE PGSERVICEFILE
if ! grep -Eqi 'test|eval|f2' <<<"$banco"; then
  echo "recusado: o nome do banco ($banco) não é de teste (precisa conter test, eval ou f2)" >&2; exit 2
fi
for v in NM_EVAL_CACO_CHAVE NM_EVAL_CLASSIFICADOR_CHAVE NM_EVAL_RESPOSTAS_CHAVE; do
  if [[ -n "${!v:-}" ]]; then
    echo "recusado: $v não vai em variável; grave a chave num arquivo fora do repositório e use NM_EVAL_CHAVE_ARQUIVO" >&2; exit 2
  fi
done
arquivo="${NM_EVAL_CHAVE_ARQUIVO:-}"
raiz="$(cd "$(dirname "$0")/.." && pwd -P)"
if [[ -z "$arquivo" || ! -r "$arquivo" ]]; then
  echo "NM_EVAL_CHAVE_ARQUIVO não informado ou ilegível: nada a rodar" >&2; exit 2
fi
case "$(cd "$(dirname "$arquivo")" && pwd -P)/" in
  "$raiz"/*) echo "recusado: o arquivo da chave não pode ficar dentro do repositório" >&2; exit 2 ;;
esac
chave="$(tr -d '\r\n' < "$arquivo")"
if [[ ${#chave} -lt 20 ]]; then
  echo "recusado: o arquivo da chave está vazio ou incompleto" >&2; exit 2
fi
cd "$(dirname "$0")/../api"
export TEST_DATABASE_URL
unset CI
# a chave só vive no ambiente de cada go test; o -v mostra os nomes dos testes, nunca a chave (ia/openai.go)
# mascarar: o que sai para o registro (log-eval-caco.txt) passa sem a chave, mesmo que algum dia ela apareça
mascarar() {
	local linha
	while IFS= read -r linha || [[ -n "$linha" ]]; do
		linha="${linha//"$chave"/[chave mascarada]}"
		printf '%s\n' "$linha" | sed -E 's/sk-(ant|proj|svcacct)-[A-Za-z0-9_-]+/[chave mascarada]/g; s/(x-api-key[=: ]+|bearer +)[^ ]+/\1[chave mascarada]/Ig'
	done
}
status=0
if [[ "${NM_EVAL_RESPOSTAS:-}" != "1" && "${NM_EVAL_CLASSIFICADOR:-}" != "1" ]]; then
	set +e # o código de saída que conta é o do go test, não o do filtro
	NM_EVAL_CACO_CHAVE="$chave" go test ./internal/agente/registros/ -run 'TestEvalCacoRegistrosComProvedor' -count=1 -timeout 40m -v 2>&1 | mascarar
	st=("${PIPESTATUS[@]}")
	set -e
	[[ "${st[0]}" -eq 0 ]] || status=1
fi
if [[ "${NM_EVAL_RESPOSTAS:-}" = "1" ]]; then
	export NM_EVAL_RELATORIO="${NM_EVAL_RELATORIO:-$(mktemp --suffix=-caco.md)}"
	[[ "$NM_EVAL_RELATORIO" = /* ]] || { echo "recusado: NM_EVAL_RELATORIO tem de ser caminho absoluto" >&2; exit 2; }
	: > "$NM_EVAL_RELATORIO" # relatório de outra rodada não vale para esta
	antes="$(bash "$raiz/scripts/caco-medido.sh" impressao)"
	set +e
	NM_EVAL_RESPOSTAS_CHAVE="$chave" go test ./cmd/nm/ -run 'TestEvalCacoRespostasComProvedor' -count=1 -parallel 4 -timeout 18m -v 2>&1 | mascarar
	st=("${PIPESTATUS[@]}")
	set -e
	[[ "${st[0]}" -eq 0 ]] || status=1
	# caso comum que falha não impede: o total fica gravado e o supervisor compara; sigilo, segurança e crítico impedem
	bash "$raiz/scripts/caco-medido.sh" gravar "$NM_EVAL_RELATORIO" "$antes" || status=1
	echo "relatório: $NM_EVAL_RELATORIO"
fi
# classificador, intenção, internet e coordenador: 112 casos pagos, um depois do outro
if [ "${NM_EVAL_CLASSIFICADOR:-}" = "1" ]; then
	set +e
	NM_EVAL_CLASSIFICADOR_CHAVE="$chave" go test ./internal/orquestrador/ -run 'TestEval(Classificador|Intencao|Internet|Coordenador)ComProvedor' -count=1 -timeout 20m -v 2>&1 | mascarar
	st=("${PIPESTATUS[@]}")
	set -e
	[[ "${st[0]}" -eq 0 ]] || status=1
fi
unset chave
exit "$status"
