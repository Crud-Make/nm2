# 082 — Jurisprudência no Caco

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Pedido:** "liga o mcp-brasil no caco"

## Objetivo
O Caco responde sobre súmulas, precedentes, julgados, temas de repercussão geral e informativos do STF, STJ e TST pela
feature `jurisprudencia` do mcp-brasil (decisão 033), sempre citando tribunal, processo e link.

## Agente integrado
**Agentic Feature.** Domínio `jurisprudencia` no classificador do agente interno; ferramentas (só leitura):
`buscar_jurisprudencia` (stf|stj|tst), `buscar_sumulas`, `buscar_repercussao_geral`, `buscar_informativos`.
Não pode citar julgado de memória nem escrever em lugar nenhum. O RAG do acervo (e o `buscar_acervo` da voz ao vivo)
junta julgados quando a pergunta pede precedente.

## Critérios de aceitação
- Dado o mcp-brasil no ar, quando perguntam "entendimento do TST sobre X", então o acervo chama `jurisprudencia_buscar_jurisprudencia_tst`.
- Dada pergunta sem precedente, então nada vai ao mcp-brasil.
- Dado `MCP_BRASIL_URL` vazio, então o domínio some e o Caco segue sem jurisprudência.

## Falhas
Tribunal fora do ar ou timeout (15 s): o agente diz que não conseguiu consultar; tribunal fora de stf/stj/tst: recusa.
