---
name: comparar-referencia
description: Use quando o Thiago pedir para comparar uma área do NM 2.0 com outro sistema que não seja o nm-connect nem o NM ONE ("deixa igual ou melhor que X", "compara os agentes com o repo Y", "o que o outro tem e eu não"). Lista capacidade por capacidade o que a referência tem, o que o NM 2.0 tem e se serve ao escritório; o Thiago escolhe e as escolhidas viram spec. Acione com "/comparar-referencia", "comparar com", "igual ou melhor que".
---

# Comparar com um sistema de referência

Esta skill só compara: não escreve spec nem código. Referência nm-connect: use `estudar-nm-connect`. Referência
NM ONE: `trazer-do-nm-one`. Lacuna de uma feature contra a própria spec: `melhorar-feature`.

Argumento: a área e a referência (ex.: `agentes de IA, Crud-Make/deskcomm-saas`). Faltou um dos dois: perguntar
(AskUserQuestion), sem chutar.

## Passos

1. **Já comparado?** `ls docs/produto/estudos/` e `grep -il <referencia> docs/produto/estudos/*.md`. Se existe,
   atualizar só o que mudou.
2. **Trazer a referência**, fora do repo do nm2 e de qualquer worktree dele, só para leitura e sem rodar o código
   dela: `git clone -q --depth 1 <url> /tmp/ref-<nome>` (já clonado: `git -C /tmp/ref-<nome> pull -q --ff-only`).
3. **Lançar na mesma mensagem**, em segundo plano e em `model: sonnet` (só leem):
   - `Explore` na referência: todas as capacidades da área (tela, rota, job, regra), cada uma com `arquivo:linha`,
     o que faz em 1 linha de produto e a maturidade (testado, parcial, só documentado);
   - `consultor-<domínio>` (`docs/esqueleto/README.md` diz qual): o que o NM 2.0 já tem da área, com `arquivo:linha`
     e a spec que cobre;
   - `consultor-meta`, só se a área tocar na Meta.
4. **Julgar cada capacidade**, uma linha cada:
   - **No NM 2.0:** `sim (arquivo:linha)`, `parcial` ou `não`.
   - **Para o escritório:** que trabalho manual elimina ou que risco tira (`rules/produto.md`). Se só cria clique,
     a resposta é "não".
   - **Trazer:** `sim, barato`, `sim (spec nova)`, `depois de <feature>` ou `não: <motivo>` (API não oficial,
     Supabase, campanha em massa, prospecção ativa, contraria uma decisão de `docs/decisoes/`).
5. **Gravar** `docs/produto/estudos/comparar-<referencia>-<area>.md` com as colunas
   `# | Capacidade | Na referência | No NM 2.0 | Para o escritório | Trazer`; as recomendadas numeradas no topo.
6. **Mostrar ao Thiago** só as recomendadas (até 5, uma linha cada) e pedir a escolha (AskUserQuestion, `multiSelect`).
   Cada escolhida segue pelo fluxo normal: spec → "aprovado" → `entregar-feature`, ou `feature-pequena` se couber.

## Proibido

- Afirmação sem `arquivo:linha` da referência ou do NM 2.0; o que só aparece em README é "só documentado".
- Inventar uso do escritório que o Thiago não disse: o que não se sabe fica `A DEFINIR`.
- Copiar código da referência; escrever spec ou código nesta skill.
- Clonar a referência dentro do checkout do nm2.
