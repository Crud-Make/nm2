# Fluxo e travas

Thiago (09/12/2026): "remova todas as travas [...] vamos produzir". Sobraram estas:

| Trava | Onde | Barra |
|---|---|---|
| Trava da main | GitHub (proteção de branch, vale até para administrador) | `git push` para a `main`: tudo entra por PR, que eu mesmo mesclo |
| Trava de segredo | hook (`trava-segredo.sh`) + gitleaks no push | Token, chave ou certificado gravado em arquivo |
| CI na máquina | `.githooks/pre-push` (`scripts/ci-local.sh`, decisão 041) | `git push` com segredo no commit, ou com `api/` ou `web/` que não compila |
| Caco medido | `scripts/caco-medido.sh`, na VPS e no `deploy-rapido.sh` (decisão 042) | Publicar mudança no Caco sem a bateria medida, com o modelo real, no mesmo código |

Sem trava de PR, de migration, de núcleo, de tamanho de arquivo, de lint, de testes, de cara de IA, de QA ou de revisor.

Não é trava automática, é ordem de trabalho: o `supervisor` aprova antes do merge (Thiago, 30/12/2026; `orquestracao.md`).
