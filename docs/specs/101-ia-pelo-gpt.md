# 101 — IA pelo GPT

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)

## Definição do dono

- **Quem usa:** todo mundo que fala com um agente: cliente no atendimento, equipe no Caco, MinutoNM, Produção.
- **Por quê:** a chave da Anthropic passou a ser recusada e o escritório vai usar o GPT.
- **A ideia:** Thiago, 26/12/2026: "não iremos usar mais Anthropic e sim o GPT".
- **O que a pessoa vê:** nada muda nas telas dos agentes; em Conexões, as chaves de IA são só da OpenAI.

## Comportamento esperado

1. **Dado** a chave `openai` na Central, **quando** um agente conversa, **então** o pedido vai à Responses API com
   `gpt-6-luna` e `store: false`, e texto, ferramentas e custo voltam no formato de `ia.Resposta`.
2. **Dado** nenhuma chave, **então** `ErrChaveRecusada`, sem ir à rede.
3. **Dado** 401, 403 ou 429 de crédito ou teto de gasto, **então** `ErrChaveRecusada`; 408, 429 de ritmo, 5xx e prazo
   vencido, `ErrIndisponivel`; o resto dos 4xx, `ErrPedidoInvalido`.
4. **Dado** um turno com ferramentas, **quando** o resultado volta, **então** o raciocínio cifrado e as chamadas vão
   intactos antes dele, na mesma ordem; resultado com erro chega ao modelo marcado como erro.
5. **Dado** um teto de 300 tokens, **então** o pedido leva 25.300, e a resposta cortada volta com `Parada` "max_tokens".
6. **Dado** recusa do modelo ou filtro de conteúdo, **então** `ErrRecusado`, com o uso para gravar o custo.
7. **Dado** foto ou PDF, **então** vai junto da mensagem, antes do texto.
8. **Dado** pesquisa na web com sites permitidos, **então** só eles entram; as fontes voltam em `Citacoes`, sem a marca
   de link no meio do texto; só a busca é cobrada (abrir página não); busca com erro liga `BuscaFalhou`. A busca
   vai com o Brasil como localização, e a lista de fontes já aparece aberta na tela, como a OpenAI exige.
9. **Dado** quem escuta o texto parcial, **então** ele chega durante a resposta; se o stream falhar, cai na chamada inteira.
10. **Dado** o uso devolvido, **então** o custo separa entrada, cache lido (0,1x), cache gravado (1,25x) e saída, e dobra
    a entrada (1,5x a saída) acima de 272 mil tokens.
11. **Dado** a tela de chaves, **então** aparecem OpenAI (agentes, voz e base de conhecimento) e OpenAI (MinutoNM), as duas
    testadas na OpenAI; a da Anthropic não aparece nem pode ser gravada.
12. **Dado** todas as ferramentas dos agentes, **então** cada esquema é aceito pela OpenAI: raiz objeto com `properties`,
    lista com `items`, nome com letras, números, `_` ou `-` até 64.
13. **Dado** um pedido sem esforço definido, **então** vai `low`; com esforço definido, vai o que foi pedido.
14. **Dado** um escritório sem prazo, tarefa, reunião, pendência, e-mail nem combinado, **quando** a rodada do Caco passa
    por ele, **então** o modelo não é chamado: a rodada tem um prazo só para todos, e os vazios tomavam a vez dos outros.
15. **Dado** um job sem prazo próprio, **então** ele tem 4 minutos: o padrão da fila (1 minuto) cortava quem esperava o
    modelo, que pode levar 2.

## Fora do escopo

Escolher modelo ou provedor pela tela; trocar os modelos de voz, transcrição e base.

## Dados

Nenhuma tabela nova. `chaves_plataforma` fica como está: a linha `anthropic` deixa de ser lida.

## API

Mesmas rotas. `ChavePlataforma.provedor` perde `anthropic`; `x-externos` passa a `openai`.

## Agente integrado

Todos: esta spec troca o modelo que move cada agente. Nenhuma ferramenta nova; as travas de cada agente não mudam.
Prova: os cenários 1, 4 e 12 e o Caco respondendo em produção com ferramenta.

## Riscos

- O GPT pode seguir os prompts de outro jeito: conferir Caco, atendimento e uma peça depois do deploy.
- Volta atrás: reverter o PR e cadastrar uma chave válida da Anthropic.

## Valor e medição

- **Resultado:** os agentes voltam a responder.
- **Métrica principal:** turnos concluídos por dia, contra zero desde a recusa da chave.
- **Métricas de proteção:** custo por turno e entradas de ferramenta recusadas.
