# 041 — O CI roda na máquina, não no GitHub

- **Data:** 30/12/2026
- **Status:** aceita (Thiago, 30/12/2026: "vamos organizar esse CI, o GitHub cobra demais, por isso deixei"); substitui a 002 no que ela
  diz do GitHub Actions

## Contexto

O CI do GitHub não inicia desde 19/12/2026: a conta está bloqueada por cobrança. Todo PR ficava vermelho sem nada ter sido conferido.

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Onde roda | `scripts/ci-local.sh`, chamado pelo `.githooks/pre-push` em todo `git push` | GitHub Actions; servidor de CI próprio: mais uma peça para cuidar |
| O que confere | Segredo nos commits (gitleaks), sempre; compilar, só a parte que mudou; o medidor de arquitetura mostra e não barra | Suíte e lint: seguem opcionais (`rules/qualidade.md`) |
| Falhou | O push não sai | Só avisar |
| O que é compilado | A pasta, que tem de estar igual ao commit enviado; diferente, barra | Copiar o commit para outra pasta: mais lento |
| GitHub | `ci.yml` só roda se alguém disparar à mão | Apagar: perderia o caminho de volta |

## Consequências

- Cada clone liga uma vez: `git config core.hooksPath .githooks`. A configuração vale para os worktrees dele, mas o hook só
  roda onde existe a pasta `.githooks/`: branch anterior a esta decisão precisa mesclar a `main` antes, senão o push sai sem conferir.
- `git push --no-verify` pula a conferência: ninguém usa.
- O gitleaks não vê o que só entrou na resolução de um conflito de merge.
- Não mede o Caco: isso é da skill `caco-7` e do `supervisor`.
