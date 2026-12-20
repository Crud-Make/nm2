#!/usr/bin/env bash
# Roda os evals da spec 094 com o modelo real: o do Caco (registros) e o do classificador.
# Uso: TEST_DATABASE_URL=postgres://...@127.0.0.1:PORTA/nm_teste NM_EVAL_CACO_CHAVE=... NM_EVAL_CLASSIFICADOR_CHAVE=... scripts/eval-caco-registros.sh
# Regra do banco: o host tem de ser 127.0.0.1, localhost ou ::1, e o nome do banco tem de conter "test", "eval" ou "f2";
# qualquer outro (produção, staging, IP remoto) é recusado. Nunca use chave de produção: só a chave de teste.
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
if ! grep -Eqi 'test|eval|f2' <<<"$banco"; then
  echo "recusado: o nome do banco ($banco) não é de teste (precisa conter test, eval ou f2)" >&2; exit 2
fi
if [[ -z "${NM_EVAL_CACO_CHAVE:-}" && -z "${NM_EVAL_CLASSIFICADOR_CHAVE:-}" ]]; then
  echo "sem NM_EVAL_CACO_CHAVE nem NM_EVAL_CLASSIFICADOR_CHAVE: nada a rodar" >&2; exit 2
fi

cd "$(dirname "$0")/../api"
export TEST_DATABASE_URL
unset CI
go test ./internal/agente/registros/ -run 'TestEvalCacoRegistrosComProvedor' -count=1 -v
go test ./internal/orquestrador/ -run 'TestEvalClassificadorComProvedor' -count=1 -v
