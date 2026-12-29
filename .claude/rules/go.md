---
paths:
  - "api/**/*.go"
---

# Go

Consulta antes de escrever: `documentacao-e-mcps.md`: MCP do gopls e `consultor-go`.

- **Antes de escrever:** API de pacote pelo MCP do gopls (`go_package_api`) ou `go doc`, nunca de memória; padrão pelo
  `consultor-go` (`docs/referencia/go/`). Depois de editar, `go_diagnostics` (ou `go build` + `go vet`) sem erro.
- **Lugar e limites:** skill `arquitetura` antes de escrever; `go run scripts/arquitetura.go` antes do PR. Dividir: skill `refatorar`.
- **Tamanho:** função até 40 linhas (teste 80); arquivo até 250 (teste 400), sem linha em branco nem código gerado.
- Comentário só o porquê, em uma linha; doc em todo exportado; doc de pacote em uma linha.
- Idiomático: *Effective Go* e *Go Code Review Comments* (cobrados pelo `revive`).
- Erro sempre tratado e embrulhado (`fmt.Errorf("...: %w", err)`); `context.Context` primeiro em todo I/O; timeout em
  toda chamada externa; goroutine sempre com dono.
- Separação de responsabilidades: um arquivo por caso de uso, handler fino; interface só na fronteira externa (Meta, LLM,
  Microsoft), declarada por quem usa; sem abstração com uma implementação só.
- Proibido `utils/`, `helpers/`, `common/`, código morto ou comentado.
- IA com limites: timeout, teto de tokens, ferramentas tipadas, log de cada decisão, passagem para humano explícita.
- Regra de negócio nasce com teste; bug corrigido nasce com o teste que o reproduz.
