---
name: onde-paramos
description: Use no começo de toda sessão nova do NM 2.0, ou quando o Thiago perguntar "onde paramos?", "o que já temos?", "qual é a próxima?". Cruza a memória da última sessão com a main, os PRs e as specs, mostra o que está feito, o que está no meio e o que espera o Thiago, e propõe a próxima tarefa para ele confirmar. No fim da sessão, grava onde parou. Acione com "/onde-paramos", "onde paramos", "qual a próxima", "o que falta".
---

# Onde paramos

A memória diz o que a última sessão **achava**; o git e o `gh` dizem o que **aconteceu**. Quando discordam, vale o git,
e a memória é corrigida. Esta skill só lê e propõe: não lança agente, não cria worktree e não começa a próxima tarefa
sem o "sim" do Thiago (ele pediu calma antes de lançar, 25/10).

## Começo da sessão

1. **Memória:** ler `pendencias-agentes.md` e as memórias de estado (`*-estado.md`, as de feature) apontadas no `MEMORY.md`.
   Anotar a data de cada uma: memória de outro dia é ponto de partida, não verdade.
2. **O que aconteceu desde então** (numa chamada só, em paralelo):
   - `git fetch -q && git log origin/main --first-parent --format='%h %ad %s' --date=short -20`
   - `gh pr list --state merged --limit 20 --json number,title,headRefName,mergedAt`
   - `gh pr list --state open --json number,title,headRefName,isDraft,statusCheckRollup`
   - `grep -H -m1 '^- \*\*Status:\*\*' docs/specs/[0-9]*.md` (em `origin/main`: `git show origin/main:<arquivo>` se o checkout estiver atrás)
   - `git worktree list` e, para cada branch sem PR, `git log origin/main..<branch> --oneline | head -3`
3. **Cruzar spec com entrega:** spec aprovada cujo número (ou nome) não aparece em nenhum PR mesclado, nem em
   `headRefName`, é **aprovada e não feita**. Spec em partes (ex.: 018 parte 2, 019 (b) e (c)) conta parte a parte, pelo
   texto da spec e da memória. `docs/produto/features.md` mostra a ordem do produto; a coluna "Estado" de lá costuma
   estar atrasada, então não é fonte de "feito".
4. **Escolher a próxima**, nesta ordem:
   1. PR aberto com CI vermelho ou parado (terminar antes de começar outra coisa);
   2. correção que o Thiago achou ao testar a última feature (`rules/qualidade.md`: vem antes da próxima);
   3. a ordem combinada com o Thiago na memória, se o git não mostrou que já foi feita;
   4. spec aprovada e não feita, pela ordem do `features.md`;
   5. nada disso: perguntar qual ideia vira a próxima spec (`rules/spec.md`).
   Tarefa que depende de algo pendente com o Thiago (chave, teste, senha) não é a próxima: vai para "Espera o Thiago".
5. **Mostrar**, curto, sem tabela grande:

   ```
   Onde paramos (memória de DD/MM, conferida com a main em DD/MM)

   Feito desde a última sessão: <PR #N — o quê>, ...
   No meio: <PR aberto / branch sem PR — estado do CI, o que falta>
   Espera o Thiago: <item — o que ele faz>
   Memória desatualizada: <o que a memória dizia e o git desmentiu>  (só se houver)

   Próxima: <tarefa> — <por quê, uma linha> (spec NNN, skill que segue)
   ```

   Depois perguntar com AskUserQuestion: a próxima proposta (Recomendado), a segunda opção e "outra coisa".
6. **Corrigir a memória** na hora quando o git desmentiu algo (item feito que ela dava como pendente, PR que ela não sabia).

## Seguir

Com o "sim", a tarefa segue pela skill dela, num worktree e branch próprios (`rules/orquestracao.md`):
spec aprovada → `entregar-feature`; pedido pequeno já na spec → `feature-pequena`; ideia nova → spec pelo `_modelo.md`;
trazer do nm-connect ou do NM ONE → spec com as regras do `consultor-nm-connect` / `consultor-nm-one`.

## Fim da sessão

Quando a tarefa fecha, ou o Thiago diz que vai parar: reescrever `pendencias-agentes.md` com a data de hoje, no formato
**Feito e na main** (com o PR), **Próximo, nesta ordem**, **Pendente com o Thiago** e **Pegadinhas**. Item resolvido sai;
nada de histórico acumulado (o histórico é o git).

## Proibido

- Dar como feito o que não está mesclado na `main`, ou como pendente o que o git mostra mesclado.
- Começar a próxima tarefa, lançar agente ou criar worktree sem o "sim" do Thiago.
- Mexer em worktree, branch ou processo de outra sessão ao conferir o estado (só ler).
- Inventar prioridade: o que não está na memória, nas specs ou no `features.md` é pergunta ao Thiago.
