# 032 — Legislação pelo leis-mcp (RAG híbrido do Caco)

- **Data:** 16/12/2026
- **Quem decidiu:** Thiago ("liga o leis-mcp no Caco no RAG híbrido")

## Contexto

O Caco cita lei. Hoje o servidor baixa a norma do planalto.gov.br na hora e falha (WARN "carregar norma" no log):
o site recusa ou demora, e o agente fica sem o texto. O leis-mcp (github.com/mazulo/leis-mcp, MIT, Python) já resolve:
índice SQLite pronto (~100 MB) do acervo ctresb/leis (1,2 mi de normas), texto baixado sob demanda e conferido pelo
hash, cache local, avisos de revogação e link da fonte oficial.

## Decisão

- Serviço `leis` no `compose.yaml`, construído do repo no commit `7e3df30c69d8722c133e2f4f7d4c633f0c0a5582`
  (tag v0.3.1; o projeto não publica imagem). Nunca `latest`; atualizar é trocar o commit aqui.
- MCP por **streamable HTTP** em `/mcp`, porta 8000 do container publicada só em `127.0.0.1:8083` (a API roda no
  host pelo systemd); env `LEIS_MCP_URL=http://127.0.0.1:8083/mcp`. Vazio, o Caco segue sem as ferramentas de lei.
- Volume `leis` com índice e cache; na primeira subida roda `index` e `warm` (~40 normas dos apelidos).
- Ferramentas (só leitura): `buscar_norma`, `ler_artigo`, `buscar_texto`, `listar_normas`.

## Por que não reescrever em Go

Parser de dispositivo (artigo, parágrafo, inciso, alínea, bloco), apelidos, vigência online (normas.leg.br, Senado)
e o índice semanal já estão prontos e testados lá. Reescrever é semanas para chegar no mesmo.

## Riscos

- Dependência externa de um mantenedor só: versão fixada por commit; se sumir, a imagem local continua.
- Faz chamadas de saída (GitHub raw, releases, normas.leg.br, Senado); só a URN da norma sai, nenhum dado do cliente.
- Texto convertido por OCR pode ter erro: toda resposta traz `fonte` e `aviso_legal`, que o Caco repassa.
- Memória: limite de 512 MB no container.
