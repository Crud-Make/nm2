---
name: melhorar-feature
description: Use quando o Thiago perguntar o que falta para melhorar uma feature que já existe no NM 2.0 ("o que falta na caixa?", "como melhorar as automações?", "o que dá para melhorar no MinutoNM?"). Cruza a spec com o que está de fato na main (código, testes, tela no ar) e lista as lacunas — critério não cumprido, trabalho manual que sobrou, falha sem tratamento, ação sem ferramenta do agente — cada uma com evidência e custo; o Thiago escolhe e as escolhidas viram spec. Acione com "/melhorar-feature", "o que falta para melhorar", "o que falta na feature", "como melhorar X".
---

# O que falta para melhorar uma feature

Esta skill só diagnostica: não escreve spec nem código. As escolhidas seguem pelo fluxo normal (spec → "aprovado" →
`entregar-feature`, ou `feature-pequena` se couber).

## Passos

1. **Achar a feature.** `grep -il <tema> docs/specs/*.md docs/produto/features.md` e a pasta dela em
   `back/internal/` e `web/src/features/`. Mais de uma spec ou nenhuma: perguntar qual (AskUserQuestion), sem chutar.
   Diagnóstico já feito em `docs/produto/estudos/melhorar-<feature>.md`: atualizar só o que mudou.
2. **Lançar na mesma mensagem**, em segundo plano e em `model: sonnet` (só leem):
   - `Explore`: para cada critério de aceitação da spec, onde está o código e o teste que o cobre (`arquivo:linha`),
     ou "sem teste"/"não implementado"; botão sem função, TODO, dado fictício, erro engolido;
   - `consultor-nm-connect`: o que o nm-connect tinha nesta área e o NM 2.0 ainda não (só com `arquivo:linha`);
   - `consultor-meta`, só se a feature tocar na Meta: o que a API permite e não usamos, ou mudou e quebra.
3. **Enquanto rodam**, ler a spec inteira (seções "Fora do escopo", "Abertos", "Valor e medição"), os PRs da feature
   (`gh pr list --state merged --search <tema>`) e a memória do projeto, para não listar o que já foi decidido depois.
4. **Classificar cada lacuna** numa linha, com evidência:
   - **Não cumpre a spec:** critério sem código ou sem teste.
   - **Trabalho manual que sobrou** (`rules/produto.md`): o que o humano ainda digita, lembra ou move na mão.
   - **Falha sem tratamento** (`rules/spec.md`): timeout, credencial vencida, repetição, dado inválido.
   - **Sem ferramenta do agente:** ação manual sem `x-agente` (decisão 007).
   - **Tela:** estado vazio, erro ou carregando faltando (`rules/telas.md`).
   - **Ideia nova:** o que o nm-connect ou a Meta permitem e não temos.
5. **Pontuar** cada uma: impacto para o escritório (alto/médio/baixo, com o porquê) e custo (`pequena`, `spec nova`,
   `depende de <coisa>`).
6. **Gravar** `docs/produto/estudos/melhorar-<feature>.md` com a tabela
   `# | Lacuna | Tipo | Evidência | Impacto | Custo`, as recomendadas numeradas no topo.
7. **Mostrar ao Thiago** até 5 recomendadas, uma linha cada (maior impacto por menor custo primeiro), e pedir a escolha
   (AskUserQuestion, `multiSelect`). As escolhidas viram spec com as palavras dele; o resto fica no arquivo.

## Proibido

- Lacuna sem evidência (`arquivo:linha`, teste que falta, PR, print da tela).
- Inventar uso do escritório: o que não se sabe fica `A DEFINIR`.
- Reabrir o que a spec pôs em "Fora do escopo" sem dizer que está reabrindo.
- Escrever spec ou código nesta skill.
