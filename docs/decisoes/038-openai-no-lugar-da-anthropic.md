# 038 — OpenAI (GPT) no lugar da Anthropic

- **Data:** 26/12/2026
- **Status:** aceita (Thiago, 26/12/2026: "não iremos usar mais Anthropic e sim o GPT"); substitui a 010 no provedor e nos modelos

## Contexto

Todos os agentes chamavam a Anthropic pelo pacote `plataforma/ia` (decisão 010). A OpenAI já atende a base de
conhecimento, a transcrição e a voz do Caco (decisões 012 e 018), com a chave na Central (decisão 013).

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Provedor | OpenAI, um só, com a mesma chave `openai` da Central que já atende voz e base | Manter os dois e escolher na tela: ninguém pediu e dobra o que testar |
| Modelo | `gpt-6-luna` em tudo: US$ 0,10 de entrada e 0,50 de saída por milhão, o preço do Haiku 5.5 (Thiago, 13/12/2026: "pra não gastar muito") | `gpt-6.1-terra` e `gpt-6.2-sol`: 10 e 20 vezes mais caros |
| API | Responses (`POST /v1/responses`) por `net/http`, sem dependência nova | Chat Completions: só aceita ferramenta com o raciocínio desligado no Luna |
| Guarda | `store: false`: a resposta não fica guardada na OpenAI; o raciocínio volta cifrado e é devolvido intacto entre as chamadas de ferramenta | `previous_response_id`: exige guardar a conversa lá por 30 dias |
| Teto de saída | `max_output_tokens` = teto de quem chama + 25.000 de folga, porque o raciocínio conta no teto | Mandar o teto puro: resposta curta (300 tokens) voltaria vazia |
| Esforço | Quem não pede esforço vai com `low`, o indicado para atendimento e assistente de chat; quem pede fica como está | Deixar vazio: o Luna usa `medium`, mais lento e mais caro, e estoura a rodada do Caco (1 minuto) |
| Ferramentas | `strict: false`, o mesmo contrato de antes | Modo estrito: campo opcional passaria a vir nulo |
| MinutoNM | Continua com chave própria (spec 019, item 19), agora da OpenAI (`MINUTAS_OPENAI_API_KEY` ou a Central) | — |
| Dados | A OpenAI não treina modelo com dado da API, salvo adesão explícita; registros de abuso por até 30 dias | — |

Fontes, lidas em 26/12/2026: https://developers.openai.com/api/docs/models/gpt-6-luna, `/pricing`, `/guides/reasoning`,
`/guides/function-calling`, `/guides/tools-web-search`, `/guides/file-inputs`, `/guides/error-codes`, `/guides/your-data`.

## Consequências

- Os módulos não mudam: dependem só de `ia.Modelo`.
- Chave da Anthropic cadastrada na Central deixa de ser lida e sai da tela; a linha fica no banco, sem uso.
- Sem crédito e teto de gasto chegam como 429 na OpenAI: contam como chave recusada, para não repetir à toa.
- A citação da pesquisa na web traz endereço e título, sem o trecho da página: `Trecho` sai vazio.
