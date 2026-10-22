# 005 — Arquitetura do frontend

- **Status:** aprovada em 21/10/2026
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
**dependency-cruiser** no CI, que também gera o grafo.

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
6. Tamanho e estilo iguais ao Go (AGENTS.md, regras 2 a 4): Oxlint com `max-lines-per-function` 40 (teste 80), `max-lines` 250 (teste 400) e os plugins `typescript`, `react` e `react-hooks`; comentário só o porquê, em uma linha.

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
