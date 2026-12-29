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

**29/12/2026:** nesta versão nenhum tribunal responde (STJ 403, STF e TST 404), e o servidor devolve "Nenhum ... encontrado" em vez de erro.
O Caco passou a tratar busca vazia como não consultada e a pesquisar julgado na internet, só em site oficial (spec 114, item 30). O projeto
corrigiu os endereços em 21/12 (`6ce82ea7`).

**29/12/2026, com o ok do Thiago:** versão trocada para a 0.16.0 (`0ac8e1f0`), só com a feature `jurisprudencia` ligada
(`MCP_BRASIL_FEATURES`). STF e TST respondem pelo endereço dos próprios portais; o STJ vem dos dados abertos (CC-BY) e só do último
mês publicado. Tribunal fora do ar agora volta como erro, e "Nenhum ... encontrado" quer dizer que ele respondeu sem nada.
A busca exige todas as palavras, então o Caco manda só os termos do tema (`jurisprudencia/consultar.go`, `soOsTermos`).
Limites: a ementa vem cortada em 300 caracteres; a primeira busca no STJ depois de o serviço subir baixa ~11 MB e pode passar
dos 15 s; o serviço usa ~450 MB dos 512 MB. O `robots.txt` do portal do TST pede que robôs não o varram: só vai uma
consulta por pergunta de pessoa, nunca varredura.
