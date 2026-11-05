# 022 — Pesquisa web na geração do MinutoNM

- **Status:** aprovada pelo Thiago em 05/11/2026 (spec 056, A DEFINIR 3: "aprovado a 056", com a proposta)
- **Contexto:** a spec 056, item 19, deixa a IA pesquisar na web durante a geração e mostrar cada fonte usada. Nada no
  NM 2.0 pesquisa na web; é peça nova (AGENTS.md, princípio 7).

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Provedor | A ferramenta de servidor `web_search` do próprio provedor de IA (decisão 010), versão `web_search_20250305` (busca direta, sem filtragem por código), no mesmo pedido à Messages API que já gera a minuta ([Web search tool](https://platform.claude.com/docs/en/agents-and-tools/tool-use/web-search-tool)) | Serviço de busca à parte (Google, Bing, Brave, Serper): chave nova, contrato novo e a IA não cita direto; `web_search_20260209`/`20260318`: a filtragem dinâmica roda em execução de código e não é elegível a retenção zero (mesma página, "Data handling") |
| Quando | Só com `pesquisaWeb = true` na minuta (padrão desligado); `max_uses: 5` por pedido | Sempre ligada (custo e ruído) |
| O que sai | Só o texto já anonimizado (spec 019, itens 7 e 14): a IA monta a consulta a partir do contexto tarjado, então nome, CPF etc. não vão para a busca | Pesquisar com o texto original |
| Fontes | As citações `web_search_result_location` (`url`, `title`, `cited_text` até 150 caracteres) vão para `minutas.fontes` ("Veio de") e aparecem na tela; a doc exige mostrar a fonte ao usuário final | Esconder as fontes |
| Histórico | Em conversa de vários turnos (chat), os blocos `web_search_tool_result` voltam iguais, com `encrypted_content` (a API recusa com 400 se mudar) | Guardar só o texto |
| Custo | US$ 10 por 1.000 buscas + os tokens dos resultados; `usage.server_tool_use.web_search_requests` somado ao custo da minuta e ao gasto da IA (spec 023) | Custo invisível |
| Erro | Erro de busca vem com 200 e `web_search_tool_result_error` (`too_many_requests`, `max_uses_exceeded`, `unavailable`…): a geração segue sem a fonte e a tela avisa "pesquisa web indisponível" | Falhar a minuta |

## Consequências

- Sem dependência nova: é um campo `tools` no mesmo `net/http` do pacote `plataforma/ia`.
- Se o administrador da conta na Anthropic desligar a pesquisa web, o pedido volta 400 `invalid_request_error`: a
  minuta gera sem pesquisa e abre aviso na Central.
- Conferir nos termos comerciais da Anthropic antes do 1º escritório, como na decisão 010.
- Voltar atrás: tirar a ferramenta do pedido; o campo `pesquisaWeb` fica ignorado.
