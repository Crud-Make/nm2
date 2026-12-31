---
name: entregar-feature
description: Use para entregar uma feature do NM 2.0 — do lançamento dos agentes ao merge e ao sistema aberto para o Thiago testar. Acione com "entregar feature", "/entregar-feature", "pode começar a feature".
---

# Entregar feature

Dois agentes e um supervisor (Thiago, 30/12/2026; `rules/orquestracao.md`). Fora o supervisor, sem gates (Thiago, 09/12/2026).

Thiago (29/12/2026): "a nova feature consulta o MCP e faz seguindo os padrões". Vale também para o ajuste que a sessão principal
escreve sozinha. O hook `consulta-e-padrao.sh` lembra disso a cada pedido e no começo de cada agente.

1. **Consultar, antes da spec:** `consultor-<domínio>` e o MCP da camada (`rules/documentacao-e-mcps.md`) dizem o que já existe
   e quem é o dono. Sem MCP na camada (front, Postgres), a documentação salva. MCP fora do ar: avisar, nunca usar a memória.
2. **Escolher o lugar:** skill `arquitetura` (Go e banco) e `arquitetura-front` (web). Meça o pacote e a feature que vão mudar. O
   resultado dos dois passos vai na seção "Onde mora" da spec, com a fonte.
3. **Preparar:** `bash scripts/prepara-feature.sh <feature> <parte>...` cria o branch de integração e um worktree por parte.
4. **Lançar os agentes, no máximo dois,** numa mensagem só, cada um no seu worktree, sem tocar os mesmos arquivos; mande a cada um o id dos colegas. Relatório sem a linha
   "Consultado" volta para o agente completar.
5. **Integrar** os branches em `feat/<feature>` com a `main` mesclada. Precisa compilar: `go build ./...` e `pnpm tipos && pnpm build`.
   Medidores no conjunto: `go run scripts/arquitetura.go` e `pnpm arquitetura`. `PIOROU` se conserta ou se explica no PR.
   Depois, o **`supervisor`** confere o conjunto; reprovou, volta ao agente da parte, e na segunda reprovação para e mostra ao Thiago.
6. **PR**, só com o "aprovado", citando a spec, com duas linhas: **Consultado** (ferramenta do MCP ou `arquivo:linha`, e o que isso decidiu) e **Medidor**
   (`ok` ou o que piorou e por quê). Merge na hora (`gh pr merge <n> --merge`).
7. **Abrir para teste:** `git pull` na `main`, `bash scripts/sobe-local.sh`, e mande o link com um roteiro de 3 a 5 passos.
