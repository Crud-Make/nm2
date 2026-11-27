# Fluxo, travas e merge

Tudo chega na `main` por PR: branch → PR → CI verde → auto-merge (decisão 002). A suíte do Go roda na máquina, com `bash scripts/testa-go.sh`, e a prova vai no PR (decisão 029); o resto roda no CI.
Antes de abrir PR de código, rode o agente `revisor-brigador` (`.claude/agents/`), em paralelo ao QA, e trate o que ele apontar. Push de branch, PR e merge de spec e feature são da orquestradora quando o gate passa (Thiago, 27/11/2026); push para a `main` continua barrado.

| Trava | Onde | Barra |
|---|---|---|
| Trava do PR | hook + CI (`scripts/trava-pr.sh`) | PR sem "Riscos e impactos"; código de feature sem spec aprovada pelo Thiago (ou de migração do NM ONE); PR na API sem "Integração agêntica" ou sem os 4 níveis do gate; PR com Go sem "Testes do Go" |
| Trava da main | hook (`trava-git.sh`) | `git push` para a `main` |
| Merge | `scripts/gate-merge.sh` (opcional) | Sem hook (Thiago, 11/11/2026: GitHub Actions bloqueado por cobrança): merge com o CI verde ou com a seção "## Testes do Go" provando o teste local |
| Gates da entrega | `scripts/gate-spec.sh`, `gate-lint.sh` (skill `entregar-feature`) | Agente lançado com spec fora da `main` ou não aprovada; QA com lint sujo |
| Trava de segredo | hook (`trava-segredo.sh`) + gitleaks no CI | Token, chave ou certificado gravado em arquivo |
| Trava de migration | hook + CI (`scripts/trava-migration.sh`) | Editar, apagar ou renomear migration que já está na `main` |
| Trava do núcleo | CI (`scripts/trava-nucleo.sh`, job `travas`) | Branch `feat/` ou `fix/` que altera `api/cmd/nm/main.go`, `contrato_test.go` do servidor ou `api/sqlc.yaml`: rota nova vai em `rotas_<modulo>.go` (decisão 020) |
| Cara de IA | CI (`scripts/unslop-scan.py`, job `web`) | Tela com roxo de IA, texto em degradê, degradê roxo-azul, cartão padrão do shadcn ou creme com serif (achado alto); médio só avisa |
| Tamanho de arquivo | CI (`scripts/limite-linhas.sh`) | Arquivo acima de 250 linhas (teste: 400), em Go e TypeScript |
| Lint e vulnerabilidade | CI (job `go-lint`, `api/.golangci.yml`) | Go fora do `gofmt`, erro ignorado, I/O sem contexto, `fmt.Print`, função acima de 40 linhas (teste: 80), Go fora do idiomático, complexidade acima de 15, achado do gosec; dependência com vulnerabilidade conhecida (govulncheck) |
| Inventário e Security Gate | CI (`go test`) | Rota fora do contrato ou o contrário; campo do inventário faltando; `x-agente` ausente; 401, 413 ou vazamento de detalhe interno |
| Teste dos hooks | CI (`scripts/testa-travas.sh`, job `travas`) | Hook que deixa de negar o que deve negar, ou passa a negar o permitido |
| Ok humano | CI (`scripts/pode-mesclar.sh`) | Mescla sozinho PR que mexe nas regras do projeto (CI, hooks, scripts, `AGENTS.md`) |

