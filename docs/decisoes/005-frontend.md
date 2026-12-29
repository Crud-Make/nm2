# 005 — Arquitetura do frontend

- **Status:** aprovada em 21/10/2026; revista em 29/12/2026 (seção "Revisão")
- **Princípio:** o front é uma tela fina sobre a API. Toda regra de negócio mora no Go; o front mostra,
  coleta e chama. Pastas espelham os módulos do backend.

## SPA, sem servidor Node

React + TypeScript (`strict`) + Vite, compilado para arquivos estáticos servidos pelo Caddy.
O sistema todo fica atrás de login: SSR não traz SEO e traria um servidor a mais.

## Pastas (Bulletproof React enxuto)

```
web/src/
├── app/              rotas, providers, router e QueryClient
├── features/         uma pasta por feature, espelhando o módulo do Go
│   ├── caixa-de-entrada/   ↔ conversa
│   │   ├── api/            queries e mutations da feature
│   │   ├── componentes/
│   │   └── index.ts        a única porta de entrada da feature
│   ├── contatos/           ↔ contato
│   ├── funil/              ↔ funil
│   ├── agente/             ↔ agente
│   └── configuracoes/      ↔ tenant, whatsapp
├── ui/               componentes visuais sem regra de negócio (shadcn/ui)
├── api/              cliente gerado do OpenAPI + fetch configurado
└── tempo-real/       a conexão SSE única
```

**Mão única:** `app` → `features` → `ui` / `api` / `tempo-real`. Uma feature não importa outra; quem junta
duas features é a rota. Import de fora pela `index.ts` da feature, nunca pelo interior. Cobrado pelo
**dependency-cruiser** (`pnpm fronteira`), que também gera o grafo.

## Peças

| Peça | Escolha | Descartado |
|---|---|---|
| Rotas | **TanStack Router**: rotas e search params tipados; filtros da caixa de entrada ficam na URL, validados | React Router (params sem tipo) |
| Dado do servidor | **TanStack Query** | Store global para dado do servidor |
| Estado global | **Nenhum**: URL + Query + `useState` | Zustand/Redux "por via das dúvidas" |
| Cliente da API | **openapi-typescript + openapi-fetch**: tipos saem de `contrato/openapi.yaml` | Orval, Hey API (muito código gerado para revisar) |
| Validação | **zod** só na borda: formulários e eventos do SSE | zod em toda resposta da API |
| Tempo real | **Um `EventSource` para o app inteiro**. Mensagem nova: `setQueryData`; o resto: `invalidateQueries`. Ao reconectar, invalida tudo ([001](001-comunicacao.md)) | Conexão por tela; WebSocket |
| UI | **shadcn/ui + Tailwind** (código no repo, Radix por baixo para acessibilidade) | Biblioteca fechada (MUI etc.) |
| Lint e formato | **Oxlint + oxfmt** | ESLint + Prettier |
| Tipos | `tsc --noEmit` em modo `strict` | — |
| Testes | **Vitest + Testing Library + MSW** no PR; **Playwright** na pista noturna ([002](002-devops-e-testes.md)) | E2E em todo PR |
| Login | Cookie de sessão `httpOnly` emitido pelo Go; tenant vem da sessão | Token no `localStorage` |

## Regras

1. Todo dado da API usa o tipo gerado do contrato. Tipo redeclarado à mão é reprovado: contrato mudou e o front não, o build quebra.
2. Componente não chama `fetch`: usa o hook da `api/` da própria feature.
3. Sem `any`, `as unknown as`, `@ts-ignore` (AGENTS.md, regra 7).
4. Toda tela trata os quatro estados: carregando, vazio, erro e com dados.
5. Erro de rota cai num error boundary da rota, nunca em tela branca.
6. Tamanho: limites na skill `arquitetura-front`, medidos por `pnpm arquitetura`; comentário só o porquê, em uma linha.

## Revisão de 29/12/2026

Pedido do Thiago: limite, medidor e padrão do front, conferidos na web e na documentação. O nome é **arquitetura modular por
funcionalidade** (*feature-based*); a estrutura acima fica. O que entrou:

| Assunto | Decisão | Por quê |
|---|---|---|
| Medidor | `pnpm arquitetura` compara o branch com a `main` e avisa só o que passou do limite **e** piorou; as 13 fronteiras já quebradas entraram na lista de conhecidas | Os limites e as fronteiras já existiam e ninguém os rodava: 270 funções, 15 arquivos e 13 imports fora da regra viraram ruído |
| Limite do componente | 60 linhas em `.tsx`; 40 continua em `.ts` | O componente leva a marcação junto; com 40 o aviso pegava 218 componentes, com 60 pega 62 |
| Limites novos | Complexidade 15, 15 imports por arquivo, 40 arquivos por pasta, 5 `useState` por arquivo | Medidos no código, para pegar só o exagero. Martin Fowler aponta tamanho e complexidade como as falhas de código escrito por IA mais fáceis de pegar com linter |
| Porta `index.ts` | **Fica**, só com exportação por nome (subpasta grande pode ter a sua) | Bulletproof React e Vite hoje desaconselham o arquivo que reexporta tudo, por carregar código demais. Aqui a porta tem de 1 a 9 nomes e é a fronteira que o dependency-cruiser cobra; dentro da feature o import é direto |
| Tela sob demanda | Toda rota entra com `lazyRouteComponent`, com o componente em `app/telas/`. No `vite.config.ts`, `moduleSideEffects: false` nas features deixa a `index.ts` servir a busca da rota sem trazer a tela. `defaultPreload: "intent"` baixa a tela quando o mouse passa no menu | A abertura caiu de 3,14 MB para 583 kB (847 para 185 kB comprimido). Deploy com a aba aberta: o arquivo antigo some e o `lazyRouteComponent` recarrega a página uma vez, o que o `.lazy()` da documentação não faz |
| Feature-Sliced Design | Continua suplente | A própria documentação do FSD diz para não trocar uma arquitetura que funciona |
| Peças de `ui/` | São próprias, no estilo do shadcn/ui; o Radix não está instalado | Corrige a tabela "Peças"; foco e teclado de janela e menu são responsabilidade nossa |

## Suplentes

| Suplente | Quando |
|---|---|
| Feature-Sliced Design completo | Mais de um time no front, ou features demais para a mão única simples |
| Store global (Zustand) | Estado de cliente compartilhado entre rotas que não cabe na URL, medido em código real |
| Hey API (hooks gerados) | Os hooks escritos à mão virarem repetição sem regra |

## Evidência (pesquisa de 21/10/2026)

- Bulletproof React, estrutura de projeto: https://github.com/alan2207/bulletproof-react/blob/master/docs/project-structure.md
- TanStack Router × React Router: https://tanstack.com/router/latest/docs/comparison
- Geradores de cliente OpenAPI comparados: https://dev.to/nyaomaru/which-openapi-codegen-should-you-choose-openapi-typescript-vs-hey-api-vs-orval-vs-kubb-100p
- SSE com TanStack Query (invalidação por evento): https://ollioddi.dev/blog/tanstack-sse-guide
- Oxlint × Biome × ESLint em 2026: https://www.pkgpulse.com/guides/biome-vs-eslint-vs-oxlint-2026
- Fronteiras de import com dependency-cruiser: https://xebia.com/blog/taking-frontend-architecture-serious-with-dependency-cruiser/
- Revisão de 29/12/2026, web: [Bulletproof React](https://github.com/alan2207/bulletproof-react/blob/master/docs/project-structure.md),
  [Vite, desempenho](https://vite.dev/guide/performance), [Feature-Sliced Design](https://feature-sliced.design/docs/get-started/overview),
  Martin Fowler ([sensores para agentes de código](https://martinfowler.com/articles/sensors-for-coding-agents.html),
  [React em camadas](https://martinfowler.com/articles/modularizing-react-apps.html)),
  [colocação, Kent C. Dodds](https://kentcdodds.com/blog/colocation), [queryOptions, TkDodo](https://tkdodo.eu/blog/the-query-options-api)
- Revisão de 29/12/2026, documentação salva em `docs/referencia/front/`: `react/learn-choosing-the-state-structure.md:25`,
  `react/learn-you-might-not-need-an-effect.md:28`, `react/learn-passing-data-deeply-with-context.md:845`,
  `react/learn-preserving-and-resetting-state.md:740`, `react/ref-memo.md:115`, `tanstack-query/query-options.md:8`,
  `tanstack-query/query-keys.md:81`, `tanstack-query/prefetching.md:416`, `tanstack-router/search-params.md:24`,
  `tanstack-router/code-splitting.md:324`, `typescript/narrowing.md:660`, `testing-library/intro.md:35`.
  `lazyRouteComponent` não está na documentação salva: conferido nos tipos instalados e no teste acima
