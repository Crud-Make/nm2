# Qualidade, pronto e relatório

## Antes de entregar (agente que implementou; o QA não substitui)

1. Lint com a configuração do CI: Go `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 run ./...` em `api/`; front `pnpm lint` e `pnpm tipos` em `web/`.
2. Go: `bash scripts/testa-go.sh` (suíte inteira, Postgres de verdade descartável); a prova vai na seção "Testes do Go" do PR (decisão 029). Front: `pnpm test`.
3. Corrigir o que apareceu; nunca enfraquecer teste, lint ou trava para passar.
4. Conferir cada critério de aceitação da spec.
5. Informar os comandos rodados e o resultado; dizer o que **não** rodou.
6. Revisar o próprio diff: nada fora do escopo, nada morto, nada "para o futuro".

## Pronto é

Critérios de aceitação conferidos; lint e testes verdes; contratos preservados; front, back e banco ligados de verdade;
nenhum botão sem função, dado fictício, stub ou TODO fingindo estar pronto; bloqueio externo escrito com impacto e ação.
O merge depende do CI verde ou, com o Actions indisponível, dos testes rodados local (`scripts/testa-go.sh`) e citados no PR; o merge direto está liberado (Thiago, 11/11/2026).

## Depois do merge

Toda feature termina com o relatório `✅ Feature pronta` e o sistema aberto para o Thiago testar (passos na skill
`entregar-feature`). A feature só fecha quando o Thiago testou ou disse que testa depois; o que ele achar vira correção antes da próxima.
