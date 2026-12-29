---
name: refatorar
description: Use para dividir ou reorganizar código Go do NM 2.0 sem mudar o que ele faz, como função grande demais, pacote com arquivos demais, tipo com métodos demais ou regra no módulo errado. Dá a ordem (medir, provar, mover, provar de novo) e como vários agentes fazem isso sem conflito. Acione com "refatora", "divide o pacote", "função complexa", "arquivo muito grande", "análise ciclomática".
---

# Refatorar sem mudar o comportamento

Os limites e o lugar de cada coisa estão na skill `arquitetura`. O método abaixo é o que funcionou nos PRs #777, #778 e #785.

## Antes de começar

- **Vale a pena?** Só se atrapalha o próximo trabalho ou piora a cada feature. Número feio em código parado fica como está.
- **Alguém está mexendo ali?** `gh pr list` e `gh pr diff <n> --name-only`. PR grande aberto no mesmo arquivo: espere ou combine
  (a `importacao` do `tarefa` espera o #749).
- **Uma coisa por PR.** Refatoração não leva correção nem feature junto. Achou bug: anote e corrija em outro PR.

## Ordem

1. **Meça:** `go run scripts/arquitetura.go <pacote>` e guarde a saída.
2. **Prove que há teste:** rode os testes do pacote antes de mexer (`bash scripts/testa-go.sh ./internal/<pacote>/...`). Trecho
   sem teste ganha um que fixa o comportamento de hoje, antes da mudança.
3. **Consulte o gopls:** `go_symbol_references` em cada nome que vai mudar ou sair.
4. **Mude** (abaixo) e confira com `"$(go env GOPATH)/bin/gopls" check <arquivos>`.
5. **Prove de novo:** `go build ./... && go vet ./...`, os mesmos testes, a mesma quantidade de `func Test`, e o medidor sem `PIOROU`.
6. **PR** com os números de antes e depois. Merge e publicação como em toda entrega.

## Função grande

- Ache as etapas pelo que elas **decidem**, não por quantidade de linhas. Cada uma vira uma função com nome de verbo do domínio.
- Muitas variáveis passando de uma etapa para outra viram um tipo pequeno com o estado daquela execução
  (exemplo: `rodada`, em `api/internal/agente/controladoria/rodada.go`).
- A função principal fica como um roteiro: lê-se de cima a baixo sem abrir as outras.
- A ordem das chamadas, os erros, os logs e os prazos continuam iguais. Trabalho em paralelo e `defer` mudam de sentido ao
  trocar de função: confira onde cada um termina.

## Pacote grande

1. Escolha um **assunto** que quase não é usado pelo resto do pacote. O novo pacote importa o antigo, nunca o contrário.
2. **Branch de base, um só agente:** exporte no pacote antigo os nomes que o novo vai usar, com
   `gopls -remote=auto rename -w <arquivo>:<linha>:<coluna> <Nome>`. Nada muda de lugar ainda.
3. **Um agente por assunto**, cada um no seu worktree saído da base, só movendo os arquivos dele (`git mv`) com os testes junto.
   Até 4 ao mesmo tempo, e cada um testa com a própria `TESTE_PORTA`.
4. **Junte** os branches na base e registre as rotas novas em `cmd/nm/rotas_<modulo>.go`.
5. **Prove que só mudou de lugar:** no diff, fora o nome do pacote e os nomes exportados, não sobra diferença.

## Tipo com métodos demais

Separe por campo: os métodos que só usam dois ou três campos formam um tipo próprio, criado no `cmd/nm` e passado pronto.
Não troque por uma interface com os mesmos métodos: isso só esconde o tamanho.
