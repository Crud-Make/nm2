# 109 — Inteligência jurídica e coordenação entre áreas

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); pedido de 28/12/2026: "vamos finalizar essa lista"
- **Continua:** 080 (lei), 082 (jurisprudência), 094 (cálculos), 103 a 107. Decisão 040. Fase 4 da skill `caco-7`.

## Definição do dono

- **Quem usa:** o advogado que traz um problema, e a equipe que pergunta algo que passa por mais de uma área.
- **Por quê:** "O advogado não vai perguntar ao CACO o que consta no manual. Ele vai apresentar um problema jurídico real." "Não pode
  inventar legislação, jurisprudência ou prazos."
- **O que a pessoa vê:** conta o problema e recebe a medida a analisar, o prazo, os documentos e a fonte de cada coisa, sabendo o
  que é fato, o que é interpretação e o que falta confirmar.

## Comportamento esperado

### Coordenação
1. Pergunta que precisa de mais de uma área vai ao coordenador, que consulta as áreas necessárias e responde uma vez só.
2. Cada área consultada usa as ferramentas e a permissão de quem perguntou, só para ler. Área que a pessoa não pode ver responde
   isso, e o coordenador diz.
3. Área que falha ou demora não derruba a resposta: o coordenador diz o que não conseguiu ver.
4. A pessoa vê o andamento ("Consultando processos").
5. Pergunta de uma área só segue como hoje, sem custo nem espera a mais.

### Problema jurídico
6. Dado um problema contado sem o nome da lei, então o Caco identifica o assunto e procura na norma, nos julgados, na base do
   escritório e, se preciso, nos sites oficiais.
7. A resposta traz o que se aplica: a medida a analisar, o prazo (dias, se úteis ou corridos, de quando conta), os documentos e os riscos.
8. **Prazo, artigo, súmula e julgado só saem do que foi lido naquela pergunta.** O código confere os números de artigo, lei, súmula,
   tema e processo da resposta contra o que as ferramentas devolveram; o que não foi lido sai marcado como "não confirmado na
   fonte oficial".
9. A resposta separa fato (o que a pessoa contou ou está no sistema), o que a norma ou o tribunal diz, a interpretação e o que falta saber.
10. Faltando dado que muda a resposta (tipo de ação, juizado ou vara comum, data da intimação), o Caco responde o que dá, com as
    hipóteses, e pergunta no máximo duas coisas.
11. Vigência dita quando a fonte a traz; revogada ou alterada, avisa. Sem fonte no ar, diz que não confirmou e não completa de cabeça.
12. Data final de prazo sai do cálculo que o sistema já tem, nunca de conta do modelo; sem ele, dá a regra e não a data.
13. O Caco apoia; quem decide a medida é o advogado, dito uma vez e sem repetir em toda linha.

## Agente integrado

**Multi-Agent Feature.** Ferramenta nova: `consultar_area` (nível 1). Não pode gravar pela área consultada nem consultar a si mesmo.

## Fora do escopo

DataJud (desligado por ordem do Thiago), minuta a partir da análise (parte 7) e voz.
