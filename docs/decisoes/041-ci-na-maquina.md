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
| O que confere | Segredo nos commits (gitleaks), sempre; compilar e medidor de arquitetura, só da parte que mudou | Suíte e lint: seguem opcionais (`rules/qualidade.md`) |
| Falhou | O push não sai | Só avisar |
| GitHub | `ci.yml` só roda se alguém disparar à mão | Apagar: perderia o caminho de volta |

## Consequências

- Cada clone liga uma vez: `git config core.hooksPath .githooks`. Os worktrees dele já herdam.
- `git push --no-verify` pula a conferência: ninguém usa.
- Não mede o Caco: isso é da skill `caco-7` e do `supervisor`.
