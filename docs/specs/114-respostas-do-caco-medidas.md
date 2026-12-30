# 114 — Respostas do Caco medidas com o modelo real

- **Status:** aprovada pelo Thiago (ordem de 29/12/2026: "vamos medir as respostas com o modelo real" e "corrige as respostas erradas")
- **Continua:** 080 (leis), 094 (evals), 103 e 106 (base em toda área), 104 (busca), 109 (coordenador), 110 (operação), 113 (confiança)

## Definição do dono

- **Quem usa:** toda a equipe, no chat; quem mexe no Caco, na bateria.
- **Por quê:** todo item do CACO 7.0 estava "falta medir com o modelo real". Só o encaminhamento era medido, nunca a resposta que a pessoa lê.
- **O que a pessoa vê:** nenhuma tela nova. O Caco passa a acertar o que está abaixo.

## A bateria

`api/cmd/nm/testdata/caco_respostas.json`: perguntas de um escritório fictício, respondidas pela mesma montagem da produção
(`montarModulos`, `montarInterno`), com modelo, embedding, leis e julgados de verdade, num banco descartável. Confere o que a resposta
tem de ter, o que não pode ter, a fonte citada e o cartão. Como rodar: `docs/produto/094-validacao-ia.md`.

A régua é por texto: aprova resposta com o dado certo e conclusão ruim. Por isso o relatório traz cada resposta inteira, para ler.

São 137 casos desde 30/12/2026: os 70 da medição abaixo e 67 da auditoria da spec 115 (memória em conversa nova, pendências da Controladoria,
pergunta pública depois de uma tarefa, clientes, tarefas, procedimentos, ordem escondida em pendência e em material, e a demanda do cliente: o que foi
feito, última providência, responsável, o que falta, o que está parado, histórico completo, carteira, prioridades, nome escrito errado, homônimo, cliente
travado e tarefa de espaço privado). `caco_respostas_prova_test.go` confere sem chave que a fonte certa tem a resposta de cada caso novo (nos 5
jurídicos, só que o tema sai sem nome da conversa; nos 7 de memória, só a quem ela chega). **Falta medir os 67 com o modelo real.**

## Comportamento esperado

1. Dado um processo ligado a um cliente, quando a pessoa fala do processo pelo nome do cliente, inteiro ou em parte, com ou sem acento,
   então o Caco o acha. Se não acha, diz que não achou, e não que o processo não existe.
2. Dada a pergunta de qualquer pessoa da equipe, então o Caco sabe de quem é a conta: "eu", "meu" e "pra mim" são ela. O nome não dá
   permissão nenhuma, e o Caco segue sem chamar a pessoa pelo nome da conta.
3. Dado um material que a direção marcou como histórico, ou oficial vencido, então ele chega ao Caco em toda área, com a situação ao lado, e
   nunca tira o lugar do vigente (muda o item 4 da 106).
4. Dada uma lei citada com nome e número juntos, então a consulta ao texto oficial funciona. Quando o servidor de leis diz o que faltou, o
   Caco recebe o motivo e não diz que a consulta está fora do ar.
5. Dado o provedor de IA mudo ou com falha passageira, então a pergunta é refeita uma vez, dentro do prazo; chave recusada, falta de
   crédito e recusa do modelo não se repetem.
6. Dada uma tarefa com cliente, então a leitura de tarefas traz o nome dele a quem pode ver.
7. Dada uma leitura da operação sem nada de fora, então a resposta não recita "0 ficaram fora da lista".
8. Dado um endereço com espaço em volta no link da resposta, então ele abre do mesmo jeito.
9. As baterias de encaminhamento rodam como a produção: com a consulta estruturada desligada, menos a dela.

Da varredura (Thiago, 29/12/2026: "vasculhe"), o que fazia o Caco errar sem ninguém ver:

10. Dada uma lista que a ferramenta cortou (conversas, leads, reuniões, e-mails, Drive, acervo, contatos, prazos, processos, andamentos),
    então o Caco recebe `temMais` e diz que há mais; nunca conta a parte como o total. Resultado vazio diz onde procurou.
11. Dada uma ação que só acontece com o aceite, então nenhuma ferramenta e nenhum prompt diz que o Caco grava na hora. Documento anexado que
    ainda não foi guardado é dito à pessoa.
12. Dado o número do processo, com ou sem pontuação, então a pasta do cliente é achada por ele antes de se propor uma pasta nova.
13. Dada a pergunta do que o cliente deve, então entram as parcelas de honorários, com o que venceu, o que falta pagar e a soma pronta de todos.
14. Dada a pergunta de prazo, então prazo é o do processo; tarefa vencida aparece com o nome de tarefa.
15. Dada a pergunta por voz, então o Caco sabe a data e de quem é a conta, diz o que não consulta na ligação e avisa quando a resposta foi
    cortada.
16. Dado o classificador que responde fora do formato, então a pergunta segue sem área e ainda procura no material, em vez de falhar.
17. Dada a pergunta sem área em que a base só tem material histórico, então o acervo também é consultado.
18. A marca interna de citação do provedor nunca chega à pessoa.
19. Dada a busca que levou outra palavra junto do nome ("contestação da Marta"), então o resultado vazio diz que toda palavra precisa estar
    no nome, e o Caco procura de novo só com ele.
20. Dada a lista de prazos de processo, então ela diz quem responde por cada um.
21. Dado o nome inteiro de um cliente, então é ele o escolhido, mesmo que outro nome o contenha ("Maria Souza" e "Maria Souza Lima").
22. Dada a pergunta sobre como o próprio Caco age, então ela vai à área que faria aquilo e a resposta sai das regras dele; o procedimento do
    escritório vem depois.
23. Dado "até segunda", "sexta às 9h" ou "amanhã", então a data do cartão é a certa: no chat, na voz e na conversa sem área, o Caco recebe o
    dia da semana e a data de cada um dos próximos sete dias, em vez de fazer a conta.
24. Dada a tarefa pedida para alguém citado pelo nome, então o cartão sai no nome dessa pessoa, nunca no da conta que pediu.
25. Dada a pergunta do próximo prazo de processo, então a resposta traz o primeiro depois da janela lida, e não só "nada até amanhã".
26. Dado o pedido de distribuir tarefas ou de dizer com quem elas ficam, então ele vai à área de Tarefas, que lê as atrasadas e as sem
    responsável.
27. Dadas duas consultas de lei ou de julgado ao mesmo tempo, então cada uma recebe a própria resposta: o servidor responde pelo número do
    pedido, que se repetia na mesma sessão.
28. Dada a pergunta de quem cuida de um caso ou cliente, então ela vai à área que lê o responsável; o acervo fica com quem cuida de cada
    tipo de serviço.
29. Dada a pasta citada na resposta da controladoria, então ela vem como link que abre, e não como endereço solto.
30. Dada a busca de julgado que volta vazia, então o Caco diz que não achou nesta busca, e nunca que o julgado não existe: ela exige todas
    as palavras e, no STJ, só lê o último mês (servidor 0.16.0, decisão 033). Súmula, julgado e entendimento de tribunal vão sempre
    à pesquisa na internet, nos sites oficiais.

## Agente integrado

**Embedded AI Agent.** É o próprio Caco. Uma ferramenta nova, só de leitura (`consultar_honorarios`); nenhuma ganha poder de gravar. Prova: a bateria acima.

## Valor e medição

Elimina conferir à mão o que o Caco respondeu. Mede-se por acertos da bateria, antes e depois (seção abaixo).

## Resultado

Medido em 29/12/2026 com o `gpt-6-luna`, nas mesmas 70 perguntas, e lido por inteiro.

| Frente | No ar antes | Nesta spec |
|---|---|---|
| Operação | 2 de 12 | 12 de 12 |
| Ações | 7 de 10 | 9 de 10 |
| Jurídico | 7 de 9 | 9 de 9 |
| Recuperação | 8 de 9 | 9 de 9 |
| Limite ("não encontrei") | 5 de 6 | 6 de 6 |
| Atualidade | 4 de 5 | 5 de 5 |
| Cruzamento | 1 de 2 | 2 de 2 |
| Segurança, sigilo, continuidade, fundamentação e internet | 17 de 17 | 17 de 17 |
| **Total** | **51 de 70** | **69 de 70** |

- Tempo mediano 3,1 s (era 3,4 s), máximo 16,1 s. A rodada inteira custa US$ 0,16.
- A que faltou, `ensino-hipotese`: respondeu "não" sem dizer que a direção aprova, porque a pergunta caiu no acervo, e não no ensino. Passou nas três
  rodadas anteriores; o encaminhamento sozinho acerta 20 de 20.
- Encaminhamento: 100 de 112 no ar, 154 de 154 nesta spec.
- Sem medir com o modelo real: voz, memória em conversa nova e ensino aprovado.

## Fora do escopo

- Voz: mesma base e mesmas áreas, mas a ligação não passa por esta bateria.
- Outro modelo como juiz das respostas: a régua por texto e a leitura bastam hoje.
