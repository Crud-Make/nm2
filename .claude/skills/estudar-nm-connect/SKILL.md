---
name: estudar-nm-connect
description: Use quando o Thiago pedir para estudar uma área do nm-connect antes de decidir o que trazer ("estuda a caixa do nm-connect", "o que o nm-connect tinha de funil?"). Lista função por função o que ela faz, como serve ao escritório (advocacia, zero trabalho manual) e como fazer melhor no NM 2.0; o Thiago escolhe e as escolhidas seguem pela trazer-do-nm-connect. Acione com "/estudar-nm-connect", "estudar o nm-connect", "o que dá para reciclar de".
---

# Estudar o nm-connect

Processo do Thiago (23/10/2026): estudar a feature, o `consultor-nm-connect` mapeia o que dá para reciclar, o Thiago
escolhe. Exemplo pronto: `docs/produto/estudos/inbox.md`. Esta skill só estuda; spec e código são da `trazer-do-nm-connect`.

## Passos

1. **Já estudado?** `ls docs/produto/estudos/` e `grep -i <tema> docs/produto/nm-connect-mapa.md`. Se o estudo existe,
   atualizar só o que falta, sem refazer.
2. **Lançar na mesma mensagem**, em segundo plano:
   - `consultor-nm-connect`: listar **todas** as funções da área (tela, rota, job, regra), cada uma com `arquivo:linha`,
     o que faz em 1 linha de produto, maturidade (testado, parcial, rascunho) e o bug que ela evita;
   - `consultor-meta`, só se a área tocar na Meta: o que a API atual permite ou mudou para essas funções.
3. **Enquanto rodam**, ler o que o NM 2.0 já tem da área: `docs/specs/`, `docs/produto/features.md`, migrations e
   `contrato/openapi.yaml`, para preencher a coluna "No NM 2.0".
4. **Julgar cada função** com três perguntas, uma linha cada:
   - **Para o escritório:** que trabalho manual do atendimento de advocacia ela elimina ou que risco tira (prazo,
     prova da conversa, sigilo, cliente sem resposta)? Se só cria clique, a resposta é "não".
   - **Melhor no NM 2.0:** o que fazer diferente — a IA preencher em vez do humano (`rules/produto.md`), virar
     ferramenta do agente (`x-agente`, decisão 007), regra no servidor em vez da tela, o bug que lá ficou aberto.
   - **Reciclar:** `sim (spec NNN)`, `sim, barato`, `depois de <feature>` ou `não: <motivo>` (WAHA, Supabase,
     campanha em massa, contraria o zero trabalho manual).
5. **Gravar** `docs/produto/estudos/<area>.md` no formato do `inbox.md`, com as colunas
   `# | Função | Onde | O que faz | Para o escritório | Melhor no NM 2.0 | Reciclar`; as recomendadas numeradas no topo.
6. **Mostrar ao Thiago** só as recomendadas (até 5, uma linha cada) e pedir a escolha (AskUserQuestion, `multiSelect`).
   As escolhidas seguem na hora pela `trazer-do-nm-connect`, que já parte deste estudo sem varrer de novo.

## Proibido

- Afirmação sem `arquivo:linha` do nm-connect.
- Inventar uso do escritório que o Thiago não disse: o que não se sabe fica `A DEFINIR`.
- Copiar código; escrever spec ou código nesta skill.
