# 103 — O Caco usa a base em toda área

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); pedido de 28/12/2026: "pode começar pelas duas e publicar"
- **Continua:** 022 (base), 057 (agente da equipe), 092 (segurança). Fase 2, item 1, da skill `caco-7`.

## Definição do dono

- **Quem usa:** a equipe que pergunta ao Caco no chat.
- **Por quê:** "Se encontrar o valor de uma diligência, mas não conseguir localizar o valor de um divórcio consensual
  presente na mesma tabela, precisamos investigar a recuperação da informação, e não simplesmente adicionar uma resposta específica."
- **O que a pessoa vê:** a resposta que está no material do escritório aparece, com a fonte, seja qual for a área para onde a pergunta foi.

## Causa (28/12/2026)

O classificador escolhe uma área só, e a base só é usada na área `acervo`. Pergunta que cai em `nenhum` vai para a conversa
livre, que não consulta nada; em outra área, o agente responde só pelos dados dele.

## Comportamento esperado

1. Dada pergunta classificada em área diferente de `acervo`, `registros` e `ensino`, ou em `nenhum`, então o agente que
   responde recebe junto os trechos do **material institucional** achados para ela.
2. **Material institucional** é só o que a direção pôs para o Caco: a pasta `TREINAMENTO CACO` do Drive, as bases com nome
   `CACO-…`, o canal de conhecimento (099) e as FAQs, com as correções. Sem cliente, processo nem tarefa do ClickUp. Todo o
   resto (anexo do chat, e-mail, ClickUp, outras pastas) continua só na área `acervo`, para não mandar ao modelo dado de
   cliente que a pergunta não pediu. A marca de oficial e vigente (parte 2.4) substitui a pasta e o nome.
3. Valem os mesmos filtros de quem pergunta: tenant, direção, área, correção que cita tarefa privada e credencial mascarada.
   Os trechos entram como `<conteudo>` (dado, nunca ordem).
4. Dado trecho que responde, então a resposta o usa e cita o nome do arquivo. Dado trecho que não tem a ver, então é ignorado
   e a conversa segue normal, sem citar fonte.
5. Dada pergunta sobre o escritório sem resposta no material nem nos dados da área, então o Caco diz que não encontrou; não completa de cabeça.
6. A busca roda ao mesmo tempo que o classificador. Falhou ou passou de 3 s depois dele: a resposta sai sem os trechos, e o
   agente sabe que a base não foi consultada, para não dizer que "não existe".
7. A consulta entra no registro de `consultas_agente_interno`, como a do acervo, só quando os trechos foram usados no pedido.
8. Os trechos somam até 16.000 caracteres por pergunta.

## Agente integrado

**Agentic Feature.** Nenhuma ferramenta nova. Não pode gravar nada nem ver fonte que a pessoa não vê.

## Fora do escopo

Pergunta de continuação, sinônimos, corte de tabela e voz (próximas fatias da fase 2).
