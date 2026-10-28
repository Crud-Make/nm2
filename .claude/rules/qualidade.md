# Qualidade, pronto e relatório

## Antes de entregar (agente que implementou; o QA não substitui)

1. Lint com a configuração do CI: Go `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 run ./...` em `api/`; front `pnpm lint` e `pnpm tipos` em `web/`.
2. Testes do que mudou, contra Postgres de verdade (banco descartável, apagado no fim).
3. Corrigir o que apareceu; nunca enfraquecer teste, lint ou trava para passar.
4. Conferir cada critério de aceitação da spec.
5. Informar os comandos rodados e o resultado; dizer o que **não** rodou.
6. Revisar o próprio diff: nada fora do escopo, nada morto, nada "para o futuro".

## Pronto é

Critérios de aceitação conferidos; lint e testes verdes; contratos preservados; front, back e banco ligados de verdade;
nenhum botão sem função, dado fictício, stub ou TODO fingindo estar pronto; bloqueio externo escrito com impacto e ação.
O merge depende do CI verde: o `auto-merge` do CI ou `bash scripts/gate-merge.sh <PR>` (o hook nega `gh pr merge` direto).

## Depois do merge

Toda feature termina com o relatório `✅ Feature pronta` e o sistema aberto para o Thiago testar (passos na skill
`entregar-feature`). A feature só fecha quando o Thiago testou ou disse que testa depois; o que ele achar vira correção antes da próxima.

## Fim de toda tarefa

Thiago (28/10/2026): "a cada final vc deve me explicar o que foi feito". Toda tarefa, feature ou não, termina com um
resumo em linguagem simples: o que mudou e para que serve, onde está (PR, tela, servidor), o que foi testado e o que não
foi, e o que ainda depende dele.
