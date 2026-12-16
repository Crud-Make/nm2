# 080 — Leis no Caco (leis-mcp no RAG híbrido)

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Pedido:** Thiago, 16/12/2026: "liga o leis-mcp no Caco no RAG híbrido".

## Objetivo
O Caco responde perguntas de legislação pelo texto oficial (leis-mcp, decisão 032), citando a fonte e a vigência, e
junta a lei oficial aos trechos do acervo do escritório quando a pergunta cita lei ou artigo.

## Agente integrado
- **Tipo:** Agentic Feature.
- **Ferramentas:** `buscar_lei` (buscar_norma), `ler_artigo`, `buscar_no_texto_da_lei` (buscar_texto), só leitura.
- **Não pode:** citar lei de memória; responder sem a fonte; gravar qualquer dado.
- **Teste:** `internal/agente/leis/leis_test.go` com servidor MCP falso (httptest).

## Comportamento
1. Domínio novo `leis` no classificador; conversa livre que cita lei (regex `CitaLei`) também vai ao agente de leis.
2. Toda resposta do agente de leis leva o aviso de vigência (guardrail no código).
3. RAG híbrido: no acervo, a pergunta que cita norma reconhecida (CLT, CPC, "Lei 8.245/91"...) busca em paralelo
   `ler_artigo` (com artigo) ou `buscar_norma` e o trecho entra com a fonte "Legislação (fonte oficial)".
4. Sem `LEIS_MCP_URL`: tudo desligado (WARN no boot); o domínio cai na conversa livre e o acervo segue só com a base.

## Falhas
- leis-mcp fora ou lento: timeout de 15 s por chamada; o acervo responde sem a lei, o agente diz que não consultou.
- Sessão MCP expirada: a próxima chamada refaz o initialize.

## Critérios
- Dado "o que diz o art. 482 da CLT?", quando o acervo busca, então chama `ler_artigo(CLT, 482)` e o trecho traz a fonte e o aviso.
- Dado pergunta sem lei, então o leis-mcp não é chamado.
- Dado `LEIS_MCP_URL` vazia, então nada é chamado e nada quebra.

## Fora desta entrega
- Carga de normas da produção jurídica (`producao.CarregarLegislacao`) segue no planalto.gov.br: o leis-mcp não tem
  ferramenta de texto integral da norma (só artigo a artigo), fica para parte seguinte.
- Ferramentas de lei dentro do agente de processos.
