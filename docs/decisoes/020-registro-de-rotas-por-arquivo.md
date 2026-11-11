# 020 — Registro de rotas por arquivo

- **Status:** aprovada pelo Thiago (04/11/2026, "faz tudo")
- **Substitui em parte:** a [006](006-backend.md) na montagem do app ("na mão, no `main.go`"): as peças continuam montadas
  no `main.go`, mas as rotas passam a ser registradas por arquivo.
- **Contexto:** `back/cmd/nm/main.go` mudou em 54 commits em 10 dias: toda feature acrescentava uma linha em
  `montarServidor`, e sessões paralelas conflitavam ali (#281 x #282). O mesmo valia para a lista única
  `rotasDosModulos` do teste do servidor. E havia uma brecha: o gate conferia a lista do teste, não a de produção;
  rota esquecida no `main.go` passava no CI.

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Produção | Cada módulo (ou grupo) tem `back/cmd/nm/rotas_<modulo>.go` com `init()` chamando `registrar(...)`; `montarServidor` monta `dependencias` (ctx, cfg, pool, fila, usuarios, envio, modulos) e percorre o registro | Uma linha por módulo em `main.go`; gerador de código |
| Feature nova | Cria o próprio arquivo `rotas_<modulo>.go` (ou edita o do seu módulo); não edita `main.go` | — |
| Ordem | Não importa: o `http.ServeMux` casa por método e caminho; caminho repetido derruba a subida (panic do mux). Um montador não depende de outro ter rodado antes | Ordenar o registro |
| Teste do servidor | O mesmo padrão: `rotas_<modulo>_test.go` no pacote `servidor` registra no `init`; `contrato_test.go` só monta a base compartilhada (`baseDoGate`) e percorre | A lista única `rotasDosModulos` |
| Brecha | `back/cmd/nm/rotas_test.go` monta as rotas pelo caminho de produção (config de teste, pool preguiçoso, sem rede) e confere contra `contrato/openapi.yaml` | Confiar só na lista do teste |
| Trava | `scripts/trava-nucleo.sh` no CI (job `travas`): branch que não seja `chore/nucleo-*` e altere `back/cmd/nm/main.go`, `back/internal/plataforma/servidor/contrato_test.go` ou `back/banco/sqlc.yaml` reprova; mudança no núcleo vai em `chore/nucleo-<assunto>` | Só a regra escrita |

## Consequências

- `init()` em `package main` roda antes de `main`, na ordem dos arquivos; como a ordem não importa, não há acoplamento.
- `montarModulos` e a struct `modulos` continuam no `main.go`: módulo que precisa de peça nova montada no `servir`
  pede um PR `chore/nucleo-*` (ou monta a peça dentro do próprio `rotas_<modulo>.go`, quando só as rotas a usam).
- Efeito colateral de um `Rotas(...)` (como os enviadores do `RotasEnvio`) é lido em tempo de requisição, nunca por outro montador.
