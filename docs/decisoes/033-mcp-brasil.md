# 033 — mcp-brasil para jurisprudência no Caco

- **Data:** 16/12/2026
- **Status:** aceita

## Contexto
O Caco precisa responder "como os tribunais decidem" (spec 082) com fonte, sem citar julgado de memória.

## Decisão
- Serviço `mcp-brasil` no `compose.yaml` (github.com/mcp-brasil/mcp-brasil, commit `2efb258370b1`), build pelo Dockerfile
  do projeto, porta só em `127.0.0.1:8084` (container 8061), `MCP_BRASIL_TOOL_SEARCH=none` para chamar as ferramentas
  pelo nome. O Caco usa só a feature `jurisprudencia` (STF, STJ, TST, súmulas, repercussão geral, informativos), que não exige chave.
- Cliente Go: o mesmo de `plataforma/leis` (MCP streamable HTTP, genérico), com `MCP_BRASIL_URL`; vazio, desligado.
- `scripts/atualiza-vps.sh` sobe com `--no-deps` sem derrubar o deploy.

## Licença
MIT (LICENSE do repositório, "Copyright (c) 2025-2026 MCP Brasil"): uso livre, só manter o aviso. Roda como serviço à parte, sem código copiado.

## Consequências
Os tribunais podem mudar as APIs públicas; a falha vira "não consegui consultar a jurisprudência agora" e o resto do Caco segue.
