# 110 — Inteligência operacional do Caco

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); pedido de 28/12/2026: "vamos finalizar essa lista"
- **Continua:** 063, 068, 088, 093, 095, 096. Fase 6 da skill `caco-7`.

## Definição do dono

- **Quem usa:** a direção, que quer saber como está o escritório; cada pessoa, que quer saber o que é dela.
- **Por quê:** "O CACO deve conseguir cruzar informações de diferentes fontes autorizadas e apresentar respostas objetivas,
  acompanhadas das respectivas evidências."
- **O que a pessoa vê:** pergunta do jeito dela e recebe a lista com nome, motivo, há quanto tempo, responsável e o link da tela.

## Comportamento esperado

O Caco responde, com dados do momento:

1. **Quais clientes estão aguardando atendimento?** Conversas em que a última palavra é do cliente e ninguém respondeu, as
   passadas para a equipe e as consultas que esperam resposta, da espera maior para a menor.
2. **Quais tarefas estão atrasadas?** Não concluídas com prazo vencido, por pessoa, com os dias de atraso.
3. **Quais processos precisam de atenção?** Prazo vencido ou nas próximas 48 h, audiência próxima, parado há 30 dias ou mais e
   sem responsável. O mesmo processo aparece uma vez, com todos os motivos.
4. **Quem é responsável por tal demanda?** Pelo nome do cliente, pelo processo ou pelo assunto da tarefa: quem responde pela
   pasta, pelo processo e pela tarefa. Ninguém definido, diz isso.
5. **O que precisa ser resolvido hoje?** Prazos, audiências, reuniões, tarefas e retornos de hoje, mais o que já venceu, de quem
   pergunta; a direção pode pedir de todos ou de uma pessoa.
6. **Quais riscos o escritório apresenta?** Prazo fatal sem responsável, prazo vencido, pessoa com carga muito acima das outras,
   cliente sem resposta há mais de um dia útil, processo parado, pasta sem documento perto de audiência. Cada risco com a prova.

Para todas:

7. O número é o mesmo da tela de origem, porque usa a mesma regra dela; a resposta leva o link.
8. A contagem vem do código, inteira. Lista cortada diz quantos ficaram de fora e nunca é tratada como o total.
9. Cada pessoa vê o que veria na tela: tarefa de espaço privado, financeiro e pendência de colega seguem as regras de hoje.
10. Parte que não respondeu é dita; o resto aparece. Nada pendente é dito como nada pendente.
11. Risco é regra fixa, escrita na spec e no código. O modelo explica e ordena; não cria risco nem número.
12. A resposta diz a hora em que os dados foram lidos.

## Regras fixas

Os limites são constantes no topo de `api/internal/painel/operacao_processos.go` e `operacao_riscos.go`.

| Regra | Quando entra |
|---|---|
| Cliente aguardando | está na aba Fila, no filtro Esperando da caixa ou tem consulta `aguardando_equipe`; uma linha por conversa, com a espera mais antiga |
| Tarefa atrasada | não concluída nem arquivada, com prazo antes de agora (a regra do quadro da semana) |
| Prazo de processo | vencido: data limite antes de hoje; próximo: hoje ou amanhã, como o cartão das 48 h da tela |
| Audiência próxima | agendada de hoje até o sétimo dia |
| Processo parado | ativo, sem movimentação há 30 dias ou mais (a regra do painel e do Bom dia) |
| Processo sem responsável | ativo, sem advogado nem estagiário na pasta do cliente e sem responsável na caixa da última movimentação; quem saiu da equipe não conta |
| Risco: prazo fatal sem responsável | prazo de processo ou tarefa vencido ou nas próximas 48 h, sem ninguém ativo |
| Risco: prazo vencido | prazo de processo vencido e tarefa atrasada |
| Risco: carga muito acima | 10 tarefas abertas ou mais e pelo menos 2 vezes a média das outras pessoas ativas, contando quem não tem nenhuma |
| Risco: cliente sem resposta | a última mensagem é do cliente e já passou a mesma hora do dia útil seguinte; mensagem de dia sem expediente conta do começo do próximo dia útil; dia útil é o do cálculo de prazo (`processo.DiaUtil`); quem pediu para não receber mensagem fica fora |
| Risco: pasta sem documento | audiência em até 7 dias e item do barema da pasta pendente |

- **Quem vê:** conversa, processo, audiência e pasta, todo papel, como nas telas. Tarefa de colega em "atrasadas", "hoje" e "riscos" e a
  carga da equipe, só a administração. Tarefa de espaço privado sem acesso sai sem o título e não é achada pelo termo.
- **Pessoa:** "hoje" é de quem pergunta; "atrasadas", da administração, é de todos. Nome que serve para mais de uma pessoa devolve as opções.
- **Visão de uma pessoa:** o que não tem responsável fica fora do total dela e vem contado à parte.
- **Corte:** 30 itens na pergunta de uma lista só e 10 por parte nas outras; o total é sempre o inteiro.

## Agente integrado

**Multi-Agent Feature.** Ferramenta nova, só leitura (nível 1): `ver_operacao`, com o assunto (aguardando, atrasadas, processos,
responsavel, hoje, riscos), a pessoa e o termo. Não grava, não cobra ninguém e não manda mensagem.

## Dados

Sem tabela, migration nem rota nova: `ver_operacao` junta leituras de vários módulos e por isso não está no `x-agente` do contrato.
Cada módulo dono expõe a leitura; o painel (`painel.Operador`) junta.

## Fora do escopo

Tela nova, aviso automático de risco e as chaves desligadas (`consulta_estruturada`, `NM_CACO_FATOS`, `indexarNoCaco`).
