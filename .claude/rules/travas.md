# Fluxo e travas

Thiago (09/12/2026): "remova todas as travas [...] vamos produzir". Sobraram só duas:

| Trava | Onde | Barra |
|---|---|---|
| Trava da main | GitHub (proteção de branch, vale até para administrador) | `git push` para a `main`: tudo entra por PR, que eu mesmo mesclo |
| Trava de segredo | hook (`trava-segredo.sh`) + gitleaks no CI | Token, chave ou certificado gravado em arquivo |

Sem trava de PR, de migration, de núcleo, de tamanho de arquivo, de lint, de testes, de cara de IA, de QA ou de revisor.

Não é trava automática, é ordem de trabalho: o `supervisor` aprova antes do merge (Thiago, 30/12/2026; `orquestracao.md`).
