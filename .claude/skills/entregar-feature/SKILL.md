---
name: entregar-feature
description: Use para entregar uma feature do NM 2.0 depois da spec aprovada — do lançamento dos agentes ao merge, ao relatório e ao sistema aberto para o Thiago testar. Segue sempre os mesmos passos, e cada gate é um script que para o fluxo quando falha. Acione com "entregar feature", "/entregar-feature", "pode começar a feature", "spec aprovada, vai".
---

# Entregar feature

A skill orienta; **os scripts, os hooks e o CI impõem**. Gate que falhou **para o fluxo**: corrija a causa e rode o
gate de novo. Nunca contorne um gate (pular, enfraquecer teste, `--admin`, merge na mão) para terminar.

## Passos (sempre nesta ordem)

1. **Gate da spec:** `bash scripts/gate-spec.sh docs/specs/NNN-nome.md [branch-da-spec]` (aprovada na `main`, ou no branch
   com o PR aberto, que mescla em paralelo aos agentes). Falhou: a spec não está aprovada;
   peça o "aprovado" do Thiago ou mescle a spec. Anote o número do PR da spec (início do ciclo).
2. **Preparar** (`.claude/rules/orquestracao.md`): completar na spec os cenários de falha (`rules/spec.md`), fixar
   contrato e tabelas, e dividir em partes de até ~10 min que não mexem nos mesmos arquivos. Juntar todas as decisões
   em aberto numa única pergunta, com o padrão proposto marcado; nada de rodada de perguntas no meio da entrega.
3. **Lançar os agentes** numa mensagem só: `bash scripts/prepara-feature.sh <feature> <parte>...` (rode enquanto o Thiago
   lê a spec) cria o branch, um worktree por parte e imprime o cabeçalho do brief; cole-o antes do escopo de cada agente.
   Logo depois de lançar, mande a cada agente o id dos colegas.
4. **Integrar:** avisar o back quando o banco terminar; juntar os branches num só (`feat/<feature>`), com a `main` mesclada.
5. **Em paralelo, no branch integrado:** `bash scripts/gate-lint.sh <worktree integrado>`, `agente-qa` e `revisor-brigador`
   ao mesmo tempo, numa mensagem só. O QA confere também os eventos e as proibições da `engenharia-de-engajamento`.
   Lint falhou ou QA/revisor reprovaram: devolve a falha ao agente da camada e volta a este passo. Cada volta conta como retrabalho no relatório.
6. **PR** só depois que os três passaram, com a spec citada, "Riscos e impactos", "Integração agêntica" e o API Quality Gate quando mexe na API.
7. **Gate do merge:** `bash scripts/gate-merge.sh <PR>`. É o único jeito de mesclar (o hook `trava-merge` nega
   `gh pr merge`). Falhou: leia o check vermelho, corrija no branch, rode o gate de novo.
8. **Relatório:** `bash scripts/relatorio-feature.sh <PR> <PR da spec>` dá o ciclo e as pastas; mande ao Thiago
   `✅ Feature pronta: <nome>` com o que faz, as pastas, a conformidade item a item com prova
   (seção "Relatório" abaixo), o ciclo, as voltas de retrabalho, a métrica de valor a acompanhar (e quando comparar) e o que depende de fora.
9. **Abrir para teste:** `git -C <repo> pull` na `main` e `bash scripts/sobe-local.sh`. Só mande o link depois do
    `pronto:` do script, com um roteiro de 3 a 5 passos. Falhou: o problema é da feature; corrija antes de fechar.
10. **Medir:** anote início, fim, voltas e tempo por agente e compare com o ciclo anterior (linha de base: parte A do
    e-mail, 24 min e 3 voltas). Ganho só se diz depois da comparação.

## Relatório de feature pronta (no merge, para o Thiago)

Notificação e mensagem começando por `✅ Feature pronta: <nome>`, curtas, com:
1. O que faz, em uma frase de produto.
2. **Pastas do código:** a árvore das pastas e arquivos novos ou mudados (`git diff --stat origin/main...` agrupado por pasta).
3. **Conformidade:** seguiu os padrões e a arquitetura? Uma linha por item, com a prova: lint, limites de tamanho,
   tenant filtrado e testado, contrato e inventário, decisões 003/006 (ou 005), segurança. O que não seguiu, dito.
4. Tempo do ciclo (spec aprovada → merge) e voltas de retrabalho.
5. O que depende de fora (credencial, App Review, ação do Thiago).

## Abrir para o Thiago testar na prática (último passo de toda feature)

Depois do merge, a orquestradora sobe o sistema na máquina com a `main` atualizada e entrega o link e o roteiro:

1. `bash scripts/sobe-local.sh` (Postgres, migrations, API e front, cada um conferido; para com o log se um falhar).
2. Só manda o link depois do `pronto:` do script.
3. Feature que depende da internet (webhook da Meta): túnel `cloudflared` e o link público.
4. Manda o link (ex.: `http://localhost:5173/...`) e um roteiro de 3 a 5 passos: o que fazer e o que deve aparecer.
   Feature sem tela: o roteiro é a ação (ex.: mandar um e-mail com número de processo) e onde ver o resultado.

A feature só fecha quando o Thiago testou ou disse que testa depois; o que ele achar vira correção antes da próxima.
