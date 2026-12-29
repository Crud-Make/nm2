# 112 — Aprendizado institucional do Caco

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); pedido de 28/12/2026: "vamos finalizar essa lista"
- **Continua:** 078 (memória e avaliação), 099 (canal), 106 (oficial e vigente). Fase 8 da skill `caco-7`.

## Definição do dono

- **Quem usa:** quem corrige o Caco; a direção, que aprova o que vale para todos.
- **Por quê:** "Quando corrigirmos uma informação ou estabelecermos um novo procedimento, o CACO deve possuir um mecanismo
  supervisionado para incorporar esse conhecimento à base institucional. Não quero ensinar repetidamente a mesma coisa em conversas diferentes."
- **O que a pessoa vê:** corrige uma vez; a direção aprova; dali em diante todo mundo recebe a resposta certa.

## Hoje

Correção da direção já vira conhecimento na hora. A de qualquer outra pessoa fica só na memória dela, e a direção nem sabe.

## Comportamento esperado

1. Dada correção com a resposta certa feita por quem não é da direção, então ela vira uma **proposta de conhecimento** e continua
   valendo só para quem corrigiu até alguém da direção decidir.
2. Dado que alguém conta ao Caco um procedimento ou uma decisão nova do escritório, então ele oferece "ensinar ao Caco" no
   mesmo cartão das outras ações; nada vira conhecimento sem o aceite.
3. A direção vê as propostas com a pergunta, o que o Caco disse, a resposta sugerida, quem sugeriu e, se houver, o que já existe
   na base sobre o assunto. Pode aprovar, ajustar o texto antes, pôr "vale até" ou recusar com motivo.
4. Aprovada, entra na base como oficial, com quem ensinou, quem aprovou e a data, e vale na pergunta seguinte de qualquer
   pessoa, mesmo com outras palavras.
5. Aprovada sobre assunto já ensinado, substitui o anterior, que fica no histórico e não responde mais.
6. Vencida a data, deixa de valer e a direção é avisada para renovar ou trocar.
7. O que cita tarefa de espaço privado, cliente ou processo não vira proposta: conhecimento é do escritório, não de um caso.
8. Correção da direção continua valendo na hora, como hoje, agora com autor, data e histórico.
   Se a mesma pessoa reavalia a mesma resposta sem resposta certa que sirva ao escritório (👍, por exemplo), o que ela ensinou ali
   sai do ar na hora e fica no histórico; o que outra pessoa também ensinou continua. Nota, memória e base gravam juntas ou nada fica.
9. A mesma correção, sugerida por duas pessoas, é uma proposta só.
10. Quem sugeriu fica sabendo do resultado, com o motivo quando recusada.
11. Página da internet não vira proposta sozinha: conversa que acabou de pesquisar na internet não monta o cartão.

## Dados

Migration `0254`: `conhecimentos_propostos` (escritório, pergunta, resposta dada, resposta sugerida, autor, estado, decisor, motivo,
vale até, o que substituiu, datas).

## Front

A fila entra na tela Conhecimento, só para a direção, com a contagem de pendentes. Sem tela nova.

## Agente integrado

**Agentic Workflow.** Ferramenta nova: `propor_conhecimento`, que só monta o cartão. O Caco não aprova nem muda o que já é oficial.
