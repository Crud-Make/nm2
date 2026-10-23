# Referência do front

Documentação oficial das bibliotecas do `web/`, copiada para consulta com `grep`, sem sair do repositório.
Cada arquivo traz a fonte e a data. **Em dúvida, vale a original; a assinatura exata vem dos tipos em
`web/node_modules`.** Para atualizar: `python3 -I scripts/atualiza-referencia-front.py` (lista em [`fontes.txt`](fontes.txt)).

| Pasta | O que é | Para quê |
|---|---|---|
| `react/` | react.dev: API, regras oficiais, guias de estado, efeito, ref e contexto, React Compiler | `rules-*` são as boas práticas oficiais (começar pelo `rules-index`); `ref-*` é a API; `learn-*` é o porquê; `compiler-*` é o React Compiler |
| `typescript/` | Handbook v2, Utility Types, *Do's and Don'ts*, opções do `tsconfig` que usamos, novidades 5.5–5.9 | Tipos, narrowing, genéricos; `boas-praticas-*` é o guia oficial de estilo; `tsconfig-*` explica o `strict` e cia. |
| `tanstack-query/` | Guias do TanStack Query (React) | Query keys, mutations, invalidação, otimista, testes |
| `tanstack-router/` | Guias do TanStack Router | Rotas por arquivo, type-safety, loaders, search params, rota autenticada |
| `openapi-fetch/` | Cliente gerado do contrato | Chamadas, middleware de auth, testes |
| `shadcn/` | shadcn/ui | Tema, Tailwind v4, React 19, `components.json`, CLI, formulário |
| `tailwind/` | Tailwind CSS v4 | Classes, estados, responsivo, tema, dark mode, diretivas |
| `vitest/` e `testing-library/` | Testes do front | Mock, contexto de teste, consultas e boas práticas |

Quem consulta é o agente `consultor-front` (`.claude/agents/`).
