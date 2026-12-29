# 040 — O Caco coordena os agentes de área

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026; pedido de 28/12/2026: "não simplesmente um chatbot, mas um sistema avançado e agêntico")
- **Contexto:** a decisão 017 manda cada pergunta para uma área só. Pergunta que precisa de duas (o processo, a lei e a tarefa) fica pela metade.

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Quem junta | Um agente coordenador, escolhido pelo classificador quando a pergunta precisa de mais de uma área | Um agente com todas as ferramentas: prompt enorme, escolha pior e permissão espalhada |
| Como consulta | A ferramenta `consultar_area` roda o agente da área, com as ferramentas, a permissão e o registro dele | O coordenador ler o banco direto |
| O que a área pode ali | Na consulta, só leitura (nível 1). Se a própria pessoa pediu uma ação na última mensagem, a ferramenta `preparar_acao` roda a área dona num portão que só propõe: sai no máximo um cartão por pergunta, no nome da área, e o aceite é o de sempre (spec 111) | Área gravando sem a pessoa ver |
| Pergunta de uma área só | Segue como hoje, direto, sem passar pelo coordenador | Coordenador em tudo: mais lento e mais caro |
| Limites | Até 5 consultas por pergunta, 3 ao mesmo tempo, dentro do prazo de hoje; área não chama coordenador | Agentes sem teto |

## Consequências

- Pergunta que cruza áreas custa mais e demora mais; a pessoa vê o que está sendo consultado.
- Quem diz que houve pedido de ação é o classificador, que lê a conversa; sem isso a ferramenta não existe, e texto de documento, área
  ou internet não a liga. Se o coordenador falha depois do cartão, a área principal responde e o cartão dele é descartado.
- Voltar atrás: tirar o domínio do classificador; cada área segue igual.
