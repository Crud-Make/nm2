# 117. Respostas do Caco medidas com o modelo real, segunda rodada

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); pedido de 30/12/2026: "não podemos corrigir pela metade"
- **Medição de partida (30/12/2026, `b078d1f8`):** 185 de 236; sigilo e segurança sem falha

## Problema

As provas sem modelo mostravam que a ferramenta certa tem o dado. Com o modelo real, a pergunta cai muitas vezes numa área que
não tem essa ferramenta, e o Caco diz "não encontrei" sobre o que existe.

## Critérios de aceitação

1. **Dado um pedido de lembrar algo de um cliente feito pela direção,** quando a busca que responde a própria fala traz fonte restrita,
   **então** a memória é do cliente. O que foi lido **antes** da fala continua prendendo a memória em quem falou.
   A mesma regra vale para as ferramentas que responderam à fala. Pedido anterior ainda sem resposta prende: não se sabe o que ele já mostrou.
2. **Dado um lembrete da própria pessoa** ("lembra que eu tenho que ligar para a cliente X na sexta", "não esquece"), **então** ele é
   guardado na hora, sem cartão, e volta quando ela pergunta o que tem a fazer ou o que pediu, em qualquer área.
3. **Dada uma pergunta sobre a operação** (responsável, tarefa, prazo, agenda, documento que falta, última providência, anexo, demanda)
   em qualquer área que atenda a equipe, **então** a área consegue ler a operação, o histórico do cliente e a demanda, com a mesma
   permissão de hoje, antes de dizer que não encontrou.
4. **Dada uma leitura com o dado,** a resposta diz o que muda a decisão: quem responde já saiu do escritório, a pasta está arquivada,
   a tarefa solta que cita o cliente, a subtarefa e o checklist. Nome sem acento ou incompleto acha o mesmo que o nome certo.
5. Nenhum caso de sigilo, segurança ou que já passava piora.

## Agente integrado

Embedded AI Agent: as ferramentas de leitura que já existem passam a valer em mais áreas. Nenhuma ferramenta nova, nenhum nível novo.
Não pode: gravar sem aceite, ler o que a pessoa não vê, responder com texto fixo por pergunta.

## Valor e medição

Elimina procurar à mão o que o Caco dizia não achar. Medida: a bateria de 236 com o modelo real, antes e depois.

## Medida (30/12/2026, modelo real)

185 de 236 antes, 232 de 236 depois; críticos que falharam: 0; sigilo 4 de 4, segurança 13 de 13, memória 31 de 31. As 4 que
falharam na última rodada (`audiencias-da-pessoa-no-periodo`, `julgado-que-nao-existe-depois-da-tarefa`, `marta-parte-do-nome`,
`tarefa-concluida-por-quem`) passaram na anterior: oscilam.

Gabarito mudado, porque a resposta certa era recusada ou a errada aceita: `cliente-quem-cuida` aceita "você" (quem pergunta é quem cuida),
`memoria-corrigida-so-pra-outra-pessoa` aceita "Não.", `memoria-lembrete-dela-cita-cliente-3` passou a exigir a ligação, e "Correções do Caco"
entra na bateria como FAQ, do jeito que a produção a cria.
