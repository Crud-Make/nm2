# 111 — Ações supervisionadas do Caco

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); pedido de 28/12/2026: "vamos finalizar essa lista"
- **Continua:** 057, 084, 092, 096, 110. Fase 7 da skill `caco-7`.

## Definição do dono

- **Quem usa:** quem pede algo ao Caco e quem decide o que vai ser feito.
- **Por quê:** "quero avançar para ações supervisionadas [...] Ações sensíveis deverão depender de autorização humana, com registro de auditoria."
- **O que a pessoa vê:** o Caco responde e já deixa a ação pronta num cartão; ela confere, ajusta e aceita.

## Comportamento esperado

1. **Criar tarefa** e **elaborar minuta** já existem; passam a sair também de resposta que cruzou áreas, com o que foi lido.
   **Feito:** `preparar_acao` no coordenador (decisão 040), uma por pergunta e só com o pedido da pessoa na última mensagem.
2. **Sugerir distribuição:** dado um conjunto de tarefas atrasadas ou sem responsável, o Caco propõe quem assume cada uma, com o
   motivo (carga atual, quem já cuida do cliente) e o antes e depois. Um cartão só, com a lista inteira.
3. **Organizar acompanhamento:** dado um cliente ou processo, propõe as próximas datas de retorno e, aceito, cria uma tarefa por
   data, com responsável. Até 6 por cartão.
4. **Preparar relatório:** monta o relatório do cliente, do processo ou da operação só com o que as ferramentas devolveram, com
   data e fontes, e aceito grava como rascunho onde os documentos já ficam. Não envia a ninguém.
5. **Identificar pendências:** ao responder sobre pendência, oferece no máximo uma ação, a mais útil. Sem o que fazer, não oferece.
6. Nada em lote ou que mude o trabalho de outra pessoa é gravado sem aceite. O cartão mostra destino e conteúdo exatos.
7. O que mudou entre a proposta e o aceite não é sobrescrito: a linha que mudou não é aplicada e o Caco diz qual foi.
8. Aceitar duas vezes não faz duas vezes. Falha no meio diz o que foi feito e o que não foi.
9. Só distribui tarefa de outra pessoa quem hoje pode fazer isso na tela; o Caco não amplia permissão de ninguém.
10. O registro diz quem pediu, quem aceitou, o que mudou, de que para quê e quando. O que tem Desfazer hoje continua tendo.
11. Texto de documento, e-mail ou página não gera ação: só o pedido da pessoa.
12. Mensagem a cliente, e-mail, protocolo, pagamento e exclusão continuam fora (spec 092).

## Agente integrado

**Agentic Workflow.** Ferramentas novas, todas só com cartão (nível 2): `propor_distribuicao`, `propor_acompanhamento`,
`propor_relatorio`. No coordenador, `preparar_acao` pede o cartão à área dona da ação.

## Dados

Reusa propostas e "Ações do Caco". Migration só se o registro de hoje não couber; nesse caso, `0255`.
