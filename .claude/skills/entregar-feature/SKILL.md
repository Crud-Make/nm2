---
name: entregar-feature
description: Use para entregar uma feature do NM 2.0 — do lançamento dos agentes ao merge e ao sistema aberto para o Thiago testar. Acione com "entregar feature", "/entregar-feature", "pode começar a feature".
---

# Entregar feature

Sem gates, testes obrigatórios, QA ou revisor (Thiago, 09/12/2026: "remova todas as travas [...] vamos produzir").

1. **Preparar:** `bash scripts/prepara-feature.sh <feature> <parte>...` cria o branch de integração e um worktree por parte.
2. **Lançar os agentes** numa mensagem só, cada um no seu worktree, sem tocar os mesmos arquivos; mande a cada um o id dos colegas.
3. **Integrar** os branches em `feat/<feature>` com a `main` mesclada. Precisa compilar: `go build ./...` e `pnpm tipos && pnpm build`.
4. **PR** citando a spec, e merge na hora (`gh pr merge <n> --merge`).
5. **Abrir para teste:** `git pull` na `main`, `bash scripts/sobe-local.sh`, e mande o link com um roteiro de 3 a 5 passos.
