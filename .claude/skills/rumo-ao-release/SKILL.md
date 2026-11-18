---
name: rumo-ao-release
description: Use quando o Thiago pedir uma varredura geral do projeto ("varredura", "onde chegamos", "falta quanto pro release", "resumo dos commits", "estamos prontos pra release?"). Resume o que foi entregue (commits e PRs na main), o que está no meio, o que falta e quão perto o NM 2.0 está do release. Só lê e reporta. Acione com "/rumo-ao-release", "varredura", "rumo ao release", "onde chegamos".
---

# Rumo ao release

Panorama do projeto inteiro, não da última sessão (isso é a `onde-paramos`). Só lê: não cria worktree, não lança
agente, não altera código. Git e `gh` mandam; memória e `features.md` ficam atrás e se corrigem pelo que o git mostrar.

## Passos

1. **Coletar** (em paralelo, em `origin/main` após `git fetch -q`):
   - `git log origin/main --first-parent --since='14 days ago' --format='%h %ad %s' --date=short` (commits recentes) e `git rev-list --count origin/main` (total)
   - `gh pr list --state merged --limit 40 --json number,title,headRefName,mergedAt`
   - `gh pr list --state open --json number,title,headRefName,isDraft,statusCheckRollup`
   - `grep -H -m1 '^- \*\*Status:\*\*' docs/specs/[0-9]*.md` (via `git show origin/main:` se o checkout estiver atrás)
   - `git worktree list` + `git log origin/main..<branch> --oneline | head -3` das branches sem PR
   - `docs/produto/features.md` (MVP e fase 2), `pendencias-agentes.md` na memória, `git status --short` do checkout atual
2. **Classificar cada spec**: **entregue** (PR mesclado com o número/nome), **no meio** (PR aberto ou branch sem PR),
   **aprovada e não feita**, **rascunho** (espera o "aprovado" do Thiago). Spec em partes conta parte a parte.
3. **Release**: o critério é o MVP do `features.md` (itens 1–13) mais o que o Thiago marcou como obrigatório.
   Para cada item do MVP: pronto na main / parcial / não começou. Item sem spec conta como "não começou".
   Não inventar data nem porcentagem: contar itens (ex.: "9 de 13 do MVP na main").
4. **Bloqueios de release**: CI vermelho na main, PR aberto parado, correção pendente do teste do Thiago,
   chave/credencial/aprovação da Meta pendente, migration sem teste de tenant, mudança local não commitada.

## Formato da resposta

```
Varredura NM 2.0 (main em DD/MM, N commits, M nos últimos 14 dias)

Entregue: <feature — PR #N>, ... (agrupado por área)
No meio: <PR/branch — estado do CI, o que falta>
Aprovado e não feito: <spec NNN>
Espera o Thiago: <spec a aprovar, teste, chave, decisão>

Release: <X de Y itens do MVP na main>
Falta para o release: <lista curta, em ordem>
Bloqueios: <ou "nenhum">
```

Curto: uma linha por item, nomes de feature e número de PR, sem recapitular commit por commit.
Terminar com a próxima ação proposta numa linha; só começa com o "sim" do Thiago.

## Proibido

- Dar como entregue o que não está mesclado na `main`.
- Estimar prazo ou inventar item de release que não está no `features.md`, nas specs ou na memória.
- Mexer em worktree, branch ou processo de outra sessão.
