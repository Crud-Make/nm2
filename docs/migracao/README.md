# Migração do NM ONE — leia antes de qualquer tarefa

Esta pasta tem **uma tarefa por arquivo** para o Grok (no Cursor). O Thiago manda só:

> Leia `docs/migracao/README.md` e `docs/migracao/<tarefa>.md` e execute.

Este README vale para **todas** as tarefas. O arquivo da tarefa diz o que fazer naquela parte; se os dois
divergirem, vale o da tarefa, e você avisa no PR.

## 1. Regras (ler sempre, nesta ordem)

1. `docs/produto/raspagem/REGRAS-GROK.md` — o que fica igual, onde o código vai, comunicação entre pastas, limites.
2. A spec citada na tarefa (`docs/specs/NNN-*.md`).
3. As decisões 001, 003, 004 e 005 em `docs/decisoes/`, e o `AGENTS.md`.
4. `.claude/rules/front.md` e `.claude/rules/telas.md`.
5. As rotas citadas no `contrato/openapi.yaml`.

A tela original fica em `~/Documents/pedro/nm-one`. É **só leitura**: nunca editar esse repositório.

## 2. Boas práticas

- **Tela igual ao NM ONE:** layout, cores, textos, ícones, ordem dos elementos. Diferença visual é erro, mesmo que
  pareça melhoria. Muda só a camada de dados.
- **Reaproveite o que o NM 2.0 já tem:** se a feature já existe em `web/src/features/`, use a `api/`, as `regras/`,
  os `mocks/` e os testes dela. Não duplique hook nem regra.
- **Tipos do contrato:** nada de tipo redeclarado à mão, nada de rota inventada. Faltou endpoint: pare e pergunte.
- **Texto ao usuário em português**, dizendo o que aconteceu e o que fazer. Texto em inglês do NM ONE (mensagem crua
  do Supabase) é traduzido e avisado no PR.
- **Tamanho:** 250 linhas por arquivo, 40 por função (80 em teste). Arquivo grande do NM ONE entra quebrado.
- **Sem** `any`, `as unknown as`, `@ts-ignore`, `@supabase/*`, `SUPABASE_*` ou `fetch` em componente.
- **Quatro estados** em toda tela: carregando, vazio, erro e com dados.
- **Teste confere o que a pessoa vê** (a tela muda, o aviso aparece), não só o retorno de uma função. Um teste por
  cenário da spec.
- **Funcionalidade do NM 2.0 que o NM ONE não mostra continua funcionando.** Sem lugar no visual: pare e pergunte.
- Um PR por tarefa, até cerca de 400 linhas alteradas.

## 3. Como trabalhar

1. Worktree próprio, **nunca o checkout principal**:
   `git fetch && git worktree add ../nm2-<tarefa> -b feat/nmone-<tarefa> origin/main`
2. Antes do PR, rode e mostre a saída de:
   - `pnpm -C web test`
   - `pnpm -C web tipos`, `pnpm -C web lint`, `pnpm -C web build`
   - `pnpm -C web fronteira`
   - `python3 -I scripts/trava-front.py web/src`
3. Capturas lado a lado com o NM ONE (ou com o código dele, se não abrir sem Supabase) em cada estado.
4. PR **em rascunho** contra a `main`. O corpo cita a spec pelo **caminho completo**
   (`docs/specs/NNN-<nome>.md`) e segue o template: "O que muda e por quê", "Riscos e impactos", "Como testei".
   Diga o que foi testado e o que não foi.
5. Mande ao Thiago o link do PR e o que ficou pendente.

Não faça merge, push na `main`, nem mexa em `contrato/`, `.claude/`, travas do CI ou em outra feature.

## 4. Pare e pergunte se

- faltar no contrato um endpoint que a tela precise;
- não der para manter a tela igual sem mexer fora da feature;
- a raspagem não bater com o que o código chama;
- a spec não disser o que fazer em algum estado;
- uma funcionalidade atual do NM 2.0 não tiver lugar no visual do NM ONE.

## 5. Depois do PR

O Claude Code revisa (skill `revisar-grok`): CI, regras, contrato e a tela rodando contra a API e o Postgres de
verdade. Corrige o que estiver errado, leva ao Thiago o que é decisão dele e faz o merge com o ok.

## 6. Erros que já aconteceram (não repita)

- **#151:** corpo do PR citou "spec 030" sem o caminho e a `trava-pr` reprovou.
- **#151:** manteve "Invalid login credentials" em inglês.
- **#151:** trabalhou no checkout principal em vez de um worktree.
- **#151:** o teste de sessão expirada conferia só o `null`, não a volta para a tela de entrar.
- **#164:** começou antes de puxar a decisão mais nova (#160): rode `git pull` antes de começar e releia a tarefa.
- **#174:** filtrou os prazos pelo período do painel; um prazo vencido nunca pode sumir da vista do advogado.
- **#155:** campo de formulário sem `name`: o navegador não oferecia salvar a senha.

## Tarefas

| Arquivo | Spec | Estado |
|---|---|---|
| `030-A-login.md` | 030, parte A | mesclada (#151, #155) |
| `030-B1-whatsapp-lista.md` | 030, parte B1 | cancelada (a caixa do NM 2.0 fica) |
| `030-B2-whatsapp-envio.md` | 030, parte B2 | cancelada |
| `032-menu-lateral.md` | 032 | mesclada (#164) |
| `042-processos-painel.md` | 042 | mesclada (#174, #175) |
| `031-A-controladoria-lista.md` | 031, parte A | a fazer (backend #169 pronto) |
| `035-calculos-tela.md` | 035, parte 1 | a fazer (backend #171 pronto) |
| `033-A-audiencias.md` | 033, parte A | a fazer (backend #177 pronto) |
| `034-A-producao-juridica.md` | 034, parte A | a fazer (backend #179 pronto) |
| `031-B-controladoria-pasta.md` | 031, parte B | a fazer depois da 031-A (backend #182 pronto) |
| `034-D-peca-da-movimentacao.md` | 034, parte D | a fazer depois da 034-A (backend #184 pronto) |
| `044-propostas-do-agente.md` | 044 | a fazer (backend #195 pronto; tela nova, não vem do NM ONE) |
