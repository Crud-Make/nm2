# Referência de Go

Guias oficiais copiados para consulta com `grep`, sem sair do repositório. Cada arquivo traz a fonte e a data.
**Em dúvida, vale a original.** Para atualizar: `python3 -I scripts/atualiza-referencia-go.py` (lista em [`fontes.txt`](fontes.txt)).

| Arquivo | O que é | Para quê |
|---|---|---|
| [effective-go.md](effective-go.md) | *Effective Go*, do time do Go | Como a linguagem é usada: nomes, erros, interfaces, concorrência |
| [code-review-comments.md](code-review-comments.md) | *Go Code Review Comments* | O que a revisão do Go aponta: contexto, erros, receivers, nomes |
| [google-guia.md](google-guia.md) | Guia de estilo de Go do Google: princípios | Clareza, simplicidade, concisão, manutenção, consistência |
| [google-decisoes.md](google-decisoes.md) | Guia do Google: decisões | Regras concretas de nome, comentário, import, erro, teste |
| [google-boas-praticas.md](google-boas-praticas.md) | Guia do Google: boas práticas | Padrões recomendados: erros, opções, testes, documentação |
| [gopls-mcp.md](gopls-mcp.md) | Instruções do MCP do gopls | O fluxo de leitura e edição com as ferramentas `go_*` |

Quem consulta é o agente `consultor-go` (`.claude/agents/`).
