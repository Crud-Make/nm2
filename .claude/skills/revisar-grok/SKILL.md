---
name: revisar-grok
description: Use a cada PR que o Grok (no Cursor) abrir na migração do NM ONE. O Claude verifica tudo (CI, escopo, spec, regras do Grok, tela igual, testes), corrige o que estiver errado no próprio branch, organiza o PR e devolve ao Thiago um resumo com o que mudou e o que precisa de decisão. Também gera o prompt do próximo módulo para o Grok. Acione com "/revisar-grok", "olha o que o Grok fez", "revisa o PR do Grok", "prompt pro Grok".
---

# Revisar o Grok

Thiago (30/10/2026): "a cada implementação do Grok, Claude verifica o que tiver errado, Claude organiza".
Papéis (decisão 015, `docs/produto/raspagem/REGRAS-GROK.md` §9): o Grok escreve; o Claude revisa, corrige e mescla.
O Thiago só decide o que é dele: visual, escopo, texto ao cliente.

## Passos

1. **Achar o PR.** `gh pr list --state open --author @me` e o branch `feat/nmone-*` mais recente. Sem PR, perguntar.
2. **Não mexer no checkout do Grok.** Se o checkout principal estiver no branch dele e com alteração não commitada,
   parar e avisar. Limpo: trabalhar num worktree próprio (`git worktree add ../nm2-<branch> <branch>`), nunca
   apagar worktree de outra sessão (memória `sessao-isolada`).
3. **CI.** `gh pr checks <n>`. Falha: ler o log (`gh run view <run> --log-failed | grep -v git`) e classificar:
   - corpo do PR (spec não citada pelo caminho, template faltando): corrigir com `gh pr edit --body-file` e
     `gh run rerun --failed`. O rerun de `trava-pr` relê o corpo novo.
   - código: corrigir no branch (passo 6).
4. **Revisar o diff** (`git diff origin/main...HEAD`) contra, nesta ordem:
   - a spec do módulo (`docs/specs/NNN-*.md`): cada cenário coberto, e nada fora do escopo dela;
   - `REGRAS-GROK.md`: só `web/src/features/<feature>/`; nada de `@supabase/*`, `SUPABASE_*`, `fetch` em
     componente, rota inventada, `any`, `as unknown as`, `@ts-ignore`; 250 linhas por arquivo e 40 por função;
     nada em `contrato/`, `.claude/`, travas do CI;
   - decisão 004: texto ao usuário em pt-BR, dizendo o que aconteceu e o que fazer;
   - a tela original em `~/Documents/pedro/nm-one` (só ler): textos, ordem dos campos, avisos, estados;
   - teste por cenário que testa o comportamento, não só o tipo do retorno.
   Lançar o `revisor-brigador` e o `agente-qa` em segundo plano com o número do PR; `/security-review` se o PR
   mexe em sessão, permissão, upload ou dado pessoal.
5. **Separar os achados** em três grupos:
   - **corrijo eu:** erro objetivo contra spec, regra ou decisão (texto em inglês, trava falhando, teste raso,
     tipo à mão, arquivo grande);
   - **Thiago decide:** qualquer coisa visual, de escopo ou de texto que a spec não diz;
   - **depois:** dívida real que não cabe neste PR (ex.: componente comum que outra feature vai precisar). Anotar no
     corpo do PR em "Riscos e impactos".
6. **Corrigir** o grupo "corrijo eu" no branch do PR, em commit separado e pequeno, com o porquê na mensagem.
   Antes do push: `pnpm -C web test`, `pnpm -C web tipos`, `pnpm -C web lint`, `pnpm -C web fronteira`,
   `python3 -I scripts/trava-front.py web/src`. Atualizar o corpo do PR para bater com o código.
7. **Mostrar ao Thiago:** o que o Grok fez (3 linhas), o que eu corrigi, o que ele decide (com a minha sugestão),
   o que não foi testado, e o estado do CI. Pedir o ok do merge.
7b. **Gate antes do merge (obrigatório, Thiago 30/10: "antes do merge o Claude revisa o código e verifica se as
   regras e as integrações de API deram certo").** Sem os três verdes, não pede o ok do merge:
   - **Regras:** o checklist do passo 4 passou inteiro e o `revisor-brigador` não deixou achado aberto.
   - **Contrato:** cada chamada `cliente.GET/POST/PUT/DELETE` do diff existe no `contrato/openapi.yaml` com o mesmo
     método, caminho e corpo (`grep` da rota no contrato), e tem handler no Go (`grep` do `operationId` em `api/`).
   - **Integração de verdade, não só MSW:** subir API e front contra Postgres real (`scripts/sobe-local.sh`, banco de
     teste da memória `banco-de-teste-fixo`, portas próprias), abrir a tela no navegador (chrome-devtools) e fazer o
     caminho de cada cenário da spec. Conferir em `list_network_requests` que cada chamada voltou 2xx (ou o erro
     esperado no cenário de falha) e que não há erro no console. Anexar ao PR as capturas e a lista das chamadas.
   O que não rodou é dito no resumo ao Thiago, com o motivo.
8. **Merge** só com o gate 7b verde, o ok e o CI verde: `gh pr ready <n>` e `bash scripts/gate-merge.sh <n>` (o hook nega `gh pr merge` direto). Depois, conferir a
   publicação na VPS (memória `nm2-na-vps`).
9. **Próximo módulo:** gerar o prompt do Grok pelo modelo abaixo, com a próxima parte da spec (ou pedir a
   `raspar-nm-one` se não houver spec aprovada). Salvar em `~/Documents/nm2/prompts-grok/<spec>-<parte>-<assunto>.md` (fora do repo, nunca
   vai para PR), copiar com `pbcopy < <arquivo>` e mostrar inteiro. Dizer ao Thiago as duas formas: Cmd+V no chat
   do Grok, ou mandar só `Leia <caminho absoluto> e execute.`

## Modelo do prompt para o Grok

- O que fazer: a parte e os cenários da spec, um PR só.
- O que ler antes, na ordem: `REGRAS-GROK.md`, a spec, specs e decisões citadas, `AGENTS.md`, a raspagem do módulo,
  as rotas do `contrato/openapi.yaml`.
- A tela original (`~/Documents/pedro/nm-one/<arquivo>`) e as decisões do Thiago sobre ela, escritas com a data.
- Preparação: `git worktree add ../nm2-<branch> -b feat/nmone-<modulo> origin/main` (não trabalhar no checkout
  principal).
- Limites e quando parar e perguntar (copiar de `REGRAS-GROK.md` §6 e §11).
- Antes do PR: os comandos do passo 6, com a saída. Corpo do PR citando `docs/specs/NNN-<nome>.md` pelo caminho e
  no template "O que muda e por quê", "Riscos e impactos", "Como testei". PR em rascunho.
- Erros que o Grok já cometeu, para não repetir (atualizar a lista abaixo a cada revisão).

## Erros que o Grok já cometeu

- PR #151: corpo citou "spec 030" sem o caminho, e a `trava-pr` reprovou.
- PR #151: manteve o texto cru do Supabase em inglês ("Invalid login credentials"). Texto ao usuário é pt-BR.
- PR #151: trabalhou no checkout principal em vez de um worktree.
- PR #151: o teste de sessão expirada conferia só o retorno `null`, não a volta para a tela de entrar.

## Proibido

- Mesclar sem o ok do Thiago ou com CI vermelho; afrouxar trava para o PR passar.
- Reescrever o PR inteiro do Grok: corrigir o que está errado e devolver o resto como achado.
- Mudar visual, texto ou escopo sem perguntar.
- Mexer no repositório do Pedro.
