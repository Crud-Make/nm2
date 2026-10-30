# 030-A — Login e sessão

**Estado:** mesclada (#151, #155). Fica como registro.

Você vai migrar o primeiro pedaço do NM ONE para o NM 2.0. Comece pela **parte A (login e sessão)** da spec 030. Só ela neste PR.

## Antes de escrever código, leia nesta ordem
1. `docs/produto/raspagem/REGRAS-GROK.md` — as regras deste trabalho. Valem sempre.
2. `docs/specs/030-nm-one-primeiro-modulo.md` — a spec aprovada. Parte A = cenários 1 a 6 (o 5 e o 6 ficam fora).
3. `docs/specs/002-login-e-sessao.md` e as decisões 005, 001, 003 e 004 em `docs/decisoes/`.
4. `AGENTS.md` na raiz.
5. `docs/produto/raspagem/INDICE.md` e o inventário da tela de login (o que ela chama hoje no Supabase).
6. `contrato/openapi.yaml`: `POST /v1/sessao`, `DELETE /v1/sessao`, `GET /v1/eu`.

O código original do NM ONE está em `~/Documents/pedro/nm-one`. Ele é a **referência visual**. Não edite esse repositório.

## Preparação
- `git checkout main && git pull` (o main local está desatualizado).
- Crie o branch `feat/nmone-login` a partir da `main` atualizada.

## O que fazer
- Reescrever a tela de entrar/sair do NM ONE em `web/src/features/<feature>/` (com `api/`, `componentes/` e `index.ts`), seguindo a decisão 005.
- **A tela fica igual ao NM ONE:** layout, textos, cores, ícones e mensagens de erro. Só a camada de dados muda. Diferença visual conta como erro, mesmo que pareça melhoria.
- Login por cookie `__Host-nm_sessao` usando o cliente tipado gerado do contrato. Nada de `@supabase/*`, `SUPABASE_*` nem `fetch` solto em componente.
- Senha errada e usuário inexistente mostram a mesma mensagem (cenário 2).
- Sessão expirada em qualquer tela volta para entrar, sem tela branca (cenário 3).
- Sair chama `DELETE /v1/sessao` e volta para entrar (cenário 4).
- A tela original é `src/components/auth/AuthForm.tsx`, mostrada por `src/pages/Index.tsx` quando não há sessão. Decisão do Thiago (30/10): **esconder** o link "Não tem uma conta? Criar conta" (o modo cadastro inteiro) e o botão "Entrar com Google". Conta nova só por convite (spec 002). O resto da tela fica idêntico.
- **Fora deste PR:** `AlterarSenhaModal.tsx` e "esqueci a senha".
- Trate os 4 estados: carregando, vazio, erro e com dados.

## Limites
- 250 linhas por arquivo e 40 por função (80 em teste). Sem `any`, `as unknown as` ou `@ts-ignore`. Zod só no formulário.
- Até cerca de 400 linhas alteradas no PR.
- Não mexa fora da feature, em `.claude/`, nas travas do CI ou em `contrato/`. Não faça merge nem push na `main`.

## Pare e pergunte se
- Faltar no contrato um endpoint que a tela precise. Não invente rota.
- Não der para manter a tela igual sem mexer fora da feature.
- O inventário da raspagem não bater com o que o código chama.
- A spec não disser o que fazer em algum estado da tela.

## Antes de abrir o PR
Rode e mostre a saída de:
- `pnpm -C web test` (Vitest + MSW, um teste por cenário 1 a 4)
- `pnpm -C web tipos`, `pnpm -C web lint` e `pnpm -C web build`
- `pnpm -C web fronteira`
- `python3 scripts/trava-front.py`

Anexe ao PR capturas lado a lado com o NM ONE original, nos estados vazio, carregando, erro e logado.

Abra o PR **em rascunho** contra a `main`, com o corpo no template: "O que muda e por quê", "Riscos e impactos" e "Como testei". Diga o que foi testado e o que não foi. O Claude Code revisa e faz o merge.

Quando terminar, me mande o link do PR e a lista do que ficou pendente.
