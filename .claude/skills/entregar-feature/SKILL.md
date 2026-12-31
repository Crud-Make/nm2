---
name: entregar-feature
description: Use para entregar uma feature do NM 2.0 — do lançamento dos agentes ao merge e ao sistema aberto para o Thiago testar. Acione com "entregar feature", "/entregar-feature", "pode começar a feature".
---

# Entregar feature

Segue os seis passos do `AGENTS.md` (Thiago, 30/12/2026). Uma feature é uma mudança: assunto diferente vai em outra branch.

Thiago (29/12/2026): "a nova feature consulta o MCP e faz seguindo os padrões". Vale também para o ajuste que a sessão principal
escreve sozinha. O hook `consulta-e-padrao.sh` lembra disso a cada pedido e no começo de cada agente.

1. **Consultar, antes da spec:** `consultor-<domínio>` e o MCP da camada (`rules/documentacao-e-mcps.md`) dizem o que já existe
   e quem é o dono. Sem MCP na camada (front, Postgres), a documentação salva. MCP fora do ar: avisar, nunca usar a memória.
2. **Escolher o lugar:** skill `arquitetura` (Go e banco) e `arquitetura-front` (web). Meça o pacote e a feature que vão mudar. O
   resultado dos dois passos vai na seção "Onde mora" da spec, com a fonte.
3. **Preparar:** `bash scripts/prepara-feature.sh <feature> <parte>...` cria o branch de integração e um worktree por parte.
4. **Lançar o agente,** ou dois se a feature tem servidor e tela, numa mensagem só, cada um no seu worktree, sem tocar os mesmos arquivos; mande a cada um o id dos colegas. O brief leva o "como voltar atrás" do passo 2 do `AGENTS.md`, também para o supervisor. Relatório sem a linha
   "Consultado" volta para o agente completar.
5. **Integrar** os branches em `feat/<feature>` com a `main` mesclada. Precisa compilar: `go build ./...` e `pnpm tipos && pnpm build`.
   Medidores no conjunto: `go run scripts/arquitetura.go` e `pnpm arquitetura`. `PIOROU` se conserta ou se explica no PR.
   Depois, o **`supervisor`** confere o conjunto; reprovou, volta ao agente da parte, e na segunda reprovação para e mostra ao Thiago.
6. **PR**, só com o "aprovado", citando a spec, com duas linhas: **Consultado** (ferramenta do MCP ou `arquivo:linha`, e o que isso decidiu) e **Medidor**
   (`ok` ou o que piorou e por quê), e como voltar atrás. Merge na hora (`gh pr merge <n> --merge`).
7. **Publicar e olhar no ar:** `git pull` na `main` e `bash scripts/deploy-rapido.sh`. O "no ar" que ele imprime não prova nada:
   confira que `ssh vps cat /home/nm/nm2/.local/versao-no-ar` é o commit da `main`. Use o que mudou no sistema publicado e olhe os erros da API
   (`ssh vps "runuser -u nm -- journalctl --user -u 'nm-api@*' --since -15min -o cat | grep ERROR"`). Só então diga "pronto" e mande o link com um roteiro de 3 a 5 passos. Quebrou: volte atrás como o PR diz (à mão: `docs/decisoes/030-deploy-sem-queda.md`, Riscos), e depois ache a causa.
