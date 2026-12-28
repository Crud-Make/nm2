#!/usr/bin/env bash
# Fase 3 da spec 094: valida os 573 registros históricos num banco local e descartável, sem modelo de IA.
# Roda dentro dos containers do scripts/windows/compose-fase3.yaml (chamado pelo validar-573.ps1), em dois passos:
#   fase3-validar.sh compilar   compila o teste (só este passo tem internet, e ele não vê o arquivo real)
#   fase3-validar.sh validar    roda o teste compilado contra o banco, numa rede sem saída
# Regra do banco (a mesma do eval-caco-registros.sh): host 127.0.0.1, localhost ou ::1, e o nome do banco contém
# "f3" ou "eval"; qualquer outro é recusado. Chave de modelo e NM_EVAL_* são recusados: aqui não há IA.
set -euo pipefail

binario=/bin-fase3/registros.test
teste='^TestFase3Validacao$'

compilar() {
  cd "$(dirname "$0")/../api"
  echo "Compilando o validador (baixa os módulos do Go na primeira vez)..."
  go test -c -o "$binario" ./internal/agente/registros
  echo "Validador compilado."
}

recusar() { echo "recusado: $*" >&2; exit 2; }

conferir_banco() {
  local url="${TEST_DATABASE_URL:-}" host banco
  [[ -n "$url" ]] || recusar "TEST_DATABASE_URL não informada"
  host=$(sed -E 's#^[a-z]+://([^@/]*@)?(\[[^]]+\]|[^:/?]+).*#\2#' <<<"$url")
  banco=$(sed -E 's#^[a-z]+://[^/]*/([^?]*).*#\1#' <<<"$url")
  case "$host" in
    127.0.0.1|localhost|"[::1]") ;;
    *) recusar "o banco tem de ser local (host $host)" ;;
  esac
  # o pgx deixa a query trocar host e banco: só aceita host= local e recusa o resto
  if [[ "$url" == *\?* ]]; then
    local kv chave valor params
    IFS='&' read -ra params <<<"${url#*\?}"
    for kv in "${params[@]}"; do
      chave="${kv%%=*}"; valor="${kv#*=}"
      case "$chave" in
        host) [[ "$valor" == /* || "$valor" =~ ^(127\.0\.0\.1|localhost|::1)$ ]] || recusar "host= na URL não é local" ;;
        hostaddr|dbname|database|service|servicefile|target_session_attrs) recusar "a URL não pode trocar $chave" ;;
      esac
    done
  fi
  grep -Eqi 'f3|eval' <<<"$banco" || recusar "o nome do banco ($banco) não é de teste (precisa conter f3 ou eval)"
}

conferir_ambiente() {
  local v
  # variável PG* também troca o destino do banco
  unset PGHOST PGHOSTADDR PGDATABASE PGSERVICE PGSERVICEFILE
  for v in $(compgen -e); do
    case "$v" in
      NM_EVAL_*|ANTHROPIC_*|OPENAI_*|GEMINI_*|GOOGLE_API_KEY|GROQ_*|MISTRAL_*|XAI_*|*_API_KEY)
        recusar "a variável $v não pode estar aqui: a Fase 3 não usa modelo de IA" ;;
    esac
  done
  # opcional vazio = valor de referência dos 573 (o teste usa o padrão quando a variável não existe)
  for v in NM_FASE3_SHA256 NM_FASE3_MD5 NM_FASE3_BYTES NM_FASE3_REGISTROS; do
    [[ -n "${!v:-}" ]] || unset "$v"
  done
}

conferir_isolamento() {
  # o validar não pode ter internet: se alguma destas conexões abrir, para antes de ler o arquivo
  local alvo
  for alvo in 1.1.1.1/443 8.8.8.8/53 140.82.112.3/443; do
    if timeout 3 bash -c "exec 3<>/dev/tcp/${alvo}" 2>/dev/null; then
      recusar "a rede do validador tem saída para a internet ($alvo); nada foi lido"
    fi
  done
  echo "Rede isolada: sem saída para a internet (conferido)."
}

conferir_arquivo() {
  local arq="${NM_FASE3_ARQUIVO:-}"
  [[ -n "$arq" && -f "$arq" && -r "$arq" ]] || recusar "o arquivo não chegou ao validador (NM_FASE3_ARQUIVO)"
  # montado só para leitura: o validador não consegue alterar o original
  [[ ! -w "$arq" ]] || recusar "o arquivo não veio só para leitura"
  [[ -x "$binario" ]] || recusar "o validador não foi compilado ($binario)"
}

validar() {
  conferir_banco
  conferir_ambiente
  conferir_isolamento
  conferir_arquivo
  local log="${NM_FASE3_LOG:-/dev/null}" status
  unset CI
  export TEST_DATABASE_URL
  echo "Validando os registros (integridade, carga, permissões, contagens, rastreabilidade e listagem)..."
  set +e
  "$binario" -test.run "$teste" -test.count=1 -test.v -test.timeout 20m 2>&1 | tee "$log"
  status=${PIPESTATUS[0]}
  set -e
  # o teste pula (sai 0) sem o arquivo ou sem o banco: só vale APROVADO com o PASS do teste no registro
  if [[ "$status" -eq 0 ]] && ! grep -q -- '--- PASS: TestFase3Validacao' "$log"; then
    echo "O teste não rodou de verdade (foi pulado)." >&2
    status=1
  fi
  if [[ "$status" -eq 0 ]]; then
    echo "RESULTADO: APROVADO"
  else
    echo "RESULTADO: REPROVADO"
  fi
  return "$status"
}

case "${1:-}" in
  compilar) compilar ;;
  validar) validar ;;
  *) echo "uso: $0 compilar|validar" >&2; exit 2 ;;
esac
