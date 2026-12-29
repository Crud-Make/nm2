# 113 — Confiança do Caco: fonte, aceite, memória e correção

- **Status:** aprovada pelo Thiago (ordem de 29/12/2026: "corrija", sobre a análise do documento CACO 7.0)
- **Continua:** 081 (voz), 103 (base em toda área), 107 (internet), 108 (memória), 109 (conferência), 110 (operação), 111 (ações), 112 (aprendizado)

## Definição do dono

- **Quem usa:** toda a equipe, no chat e na voz; a direção, que decide o que vale para todos.
- **Por quê:** "Não pode inventar legislação, jurisprudência ou prazos"; "Ações sensíveis deverão depender de autorização humana,
  com registro de auditoria"; "Não quero ensinar repetidamente a mesma coisa em conversas diferentes."
- **O que a pessoa vê:** as mesmas telas; o que muda está abaixo.

## Onde mora

- **Já existe e será reusado:** `minutas.TemaPublico` e `NomesComPalavra` (`orquestrador/interno_internet.go`), `saida.conferida`
  (`orquestrador/interno_conferir.go`), `analise.VerOperacao` (`agente/analise/operacao.go`), `caco_acoes` com `InserirCacoAcaoFeita`
  (`agente/tarefas/conversa_caco.go`), fala da ligação já gravada na conversa (`chat.RotasFalasAoVivo`), `conhecimentos_propostos` (112).
- **Módulo do Go e feature do front:** `caco`, `orquestrador`, `agente/jurisprudencia`, `conhecimento`, `cmd/nm`; `web/src/features/chat`.

## Comportamento esperado

**Fonte**

1. Dada pergunta que busca julgado fora do escritório, por qualquer caminho (acervo, ferramenta, voz), então só sai o tema limpo, com a mesma regra da
   pesquisa na internet; tema que não dá para limpar não sai, e o Caco segue sem jurisprudência e diz isso.
2. Dada resposta de qualquer área que cite artigo, norma, súmula, tema ou processo que não foi lido nesta pergunta, então ela traz o aviso
   "Não confirmado na fonte oficial". Material que a própria pergunta leu, inclusive na busca antecipada, conta como lido.
3. Dado prazo processual em dias numa resposta jurídica (processos, acervo, leis, jurisprudência, coordenador ou conversa livre), então o número
   precisa estar no que foi lido ou no que a pessoa escreveu. Ter lido outra fonte jurídica não basta. Prazo de tarefa não é prazo processual.
4. Dada pergunta que não caiu em nenhuma área e que a base oficial não responde, então o Caco responde pelo acervo inteiro, com a situação da fonte
   dita. Conversa sem pergunta ("oi", "obrigado") continua como hoje. A permissão de quem pergunta vale igual.

**Voz**

5. Dada ação proposta na voz, então ela só é gravada se a pessoa disse que sim **depois** da proposta. O servidor confere pela fala dela gravada na conversa; o
   modelo não consegue confirmar sozinho. Fala que nega, muda algo ou não chegou: nada é gravado e o Caco pergunta de novo.
6. Dada ação de voz gravada, então ela aparece em "Ações do Caco" com quem pediu e aceitou, por voz. Ação e registro gravam juntos ou nada fica.
7. Dada pergunta de operação na voz, então ela usa `ver_operacao`, como no chat: mesmos números e mesma visão de cada pessoa.

**Memória**

8. O que o Caco aprende sozinho na conversa só vira memória do escritório quando quem fala é da direção; dito por outra pessoa, fica na memória dela.
   Procedimento que vale para todos segue pelo cartão "ensinar ao Caco" (112).
9. Dada conversa da direção que leu dado só da direção (financeiro, e-mail, consumo de IA, atendimento de outros, fonte "só direção"), então a memória
   fica com a pessoa.
10. Memória do escritório só é editada ou apagada pela direção; as outras continuam como hoje. `podeEditar` diz à tela o que mostrar.

**Correção**

11. Dado 👎 com a resposta certa, então ela segue o destino da 112 (escritório ou proposta) mesmo que o Caco tenha consultado acervo, Drive ou tarefas. Só
    fica de fora a que **cita** tarefa de espaço privado, cliente ou processo no texto da pergunta ou da correção.
12. Se a conversa pode ter lido tarefa privada, a proposta vai sem o que o Caco respondeu.
13. A resposta da rota diz o destino, e a tela mostra: vale para todos, foi para a direção decidir, ficou só com você ou na memória do cliente.
14. Dada proposta nova, então a direção recebe um recado; a mesma proposta não avisa duas vezes.

**Prova**

15. O endereço interno que o Caco traz (tarefa, processo, conversa, audiência) é clicável no chat e abre na mesma aba. Só caminho do próprio sistema.

## Fora do escopo

Pesquisa na internet pela voz; papel mínimo do acervo na voz; atualização do índice de leis; tabela em arquivo do Word; bateria com o modelo real.

## Dados

Sem tabela nova. `caco_acoes` recebe a ação da voz.

## API

`CacoMemoria.podeEditar`; `CacoAvaliacao.destino`; 403 em `PATCH` e `DELETE /v1/caco/memorias/{id}`.

## Agente integrado

**Agent-Based Feature.** A voz troca `situacao_do_escritorio` por `ver_operacao`. O Caco não confirma ação por conta própria, não escreve na memória do
escritório pelo que ouviu de quem não é da direção e não afirma prazo que não leu.

## Riscos

Aviso "não confirmado" em excesso (itens 2 e 3): os testes trazem respostas corretas de cada área, que não podem ganhar aviso. Volta atrás com o
revert do PR; não há migration.

## Valor e medição

- **Hipótese:** com fonte conferida e correção que chega à direção, a mesma resposta errada não volta.
- **Métrica principal:** correções com destino escritório ou proposta sobre o total de 👎 com resposta certa.
- **Métricas de proteção:** respostas com "não confirmado"; confirmações de voz recusadas.
- **Linha de base:** primeira medição.
