# 029 — Teste do Go roda na máquina, não no GitHub Actions

- **Status:** aprovada pelo Thiago em 11/11/2026 ("simmm"). Muda a 002 ("Onde roda: só no GitHub Actions"); a mudança nos arquivos vem em PR próprio.
- **Por quê:** o job `go-test` é o que mais gasta minutos do Actions (repo privado, plano free). Em 11/11/2026 o job
  deixou de iniciar por falha de pagamento / limite de gasto. Medido na máquina do Thiago (8 núcleos, `nice 19`,
  `-p 2 -parallel 2`): suíte inteira em 2 min 12 s, contra ~9 min no CI.

## Decisão proposta

| Ponto | Decisão |
|---|---|
| `go-test` | Sai do `ci.yml`. Lint, vuln, web, travas e gates continuam no CI |
| Quem roda | O agente que implementou, antes do PR: `scripts/testa-go.sh` (sobe `pgvector/pgvector:0.8.1-pg18` em porta própria, roda `go test -p 2 -parallel 2 ./...` com `nice`, apaga o banco no fim) |
| Prova no PR | Seção "Testes do Go" no corpo do PR com comando, duração e resultado; `trava-pr.sh` barra PR de `api/**` sem ela |
| Merge | `auto-merge` deixa de depender do `go-test`; depende da seção acima e dos demais checks |
| Limite | Passou de 20 min local, cancela e investiga (regra de orquestração mantida) |

## O que muda nos arquivos

- `.github/workflows/ci.yml`: remover o job `go-test` e tirá-lo dos `needs` do `auto-merge` e da trava final.
- `scripts/testa-go.sh` (novo), `scripts/trava-pr.sh` (cobra a seção), `scripts/testa-travas.sh` (cobre a nova regra).
- `AGENTS.md`, `rules/qualidade.md`, `rules/travas.md`, `rules/orquestracao.md` ("Teste do Go é no CI, não no Xavi"), decisão 002.

## Riscos

- Teste verde na máquina de um e vermelho na de outro (fuso, versão do Postgres). Já apareceu:
  `TestAgenda_EventoEPeriodo` falha fora do fuso UTC (compara a string do horário, e a API devolve no fuso local); precisa de correção antes.
- Sem o CI, ninguém confere a prova sozinho além da trava de texto no PR.
