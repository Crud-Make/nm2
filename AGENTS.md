# NM 2.0 — regras para quem escreve código aqui (gente ou agente)

CRM agêntico de atendimento pelo WhatsApp e Instagram (API oficial da Meta), multi-tenant e multi-nicho:
um núcleo igual para todos, uma camada fina por nicho, integração com os sistemas que o cliente já usa.

## Princípio central

A documentação orienta. A spec define o comportamento. Os testes verificam. Os hooks fiscalizam ações.
O CI valida o resultado integrado. **Nenhum agente declara sucesso só porque gerou código ou porque se avaliou.**

## Princípios obrigatórios

1. Respeitar a arquitetura (`docs/decisoes/`), as specs (`docs/specs/`) e os contratos (`contrato/openapi.yaml`).
2. **Nada de dedução:** não inventar requisito, rota, tabela ou comportamento. Feature começa pela ideia do
   Thiago escrita na spec; a spec orienta, sem esperar "aprovado" (Thiago, 09/12/2026: "remova todas as travas"). Exceção (Thiago, 01/11/2026):
   spec de **migração do NM ONE** (`- **Status:** migração do NM ONE`) não espera o "aprovado": copia o que o NM ONE já faz,
   os A DEFINIR seguem a proposta padrão.
   **Feature nova pedida pelo Thiago também não espera o "aprovado"** (Thiago, 02/12/2026: "corte esse negócio aí de aprova";
   "tudo tem que ser rápido"): a orquestradora escreve a spec, os A DEFINIR seguem a proposta padrão, o status sai
   `aprovada pelo Thiago (ordem de 02/12/2026)` e os agentes são lançados na hora. Ele lê quando quiser; o que mudar vira correção.
3. Consultar o MCP da camada, a regra e a referência antes de escrever, nunca de memória (tabela abaixo). O lugar e o tamanho do
   código seguem a skill `arquitetura` (Go e banco) ou `arquitetura-front` (web), e o PR diz o que foi consultado.
4. Solução simples, consistente, testável e segura; cada linha se justifica, nada "para o futuro".
5. Não mexer fora do escopo da tarefa sem dizer por quê.
6. Não declarar comando, teste ou verificação que não rodou; o que não rodou é dito.
7. Peça nova (fila, cache, WebSocket, dependência, padrão) exige decisão nova escrita.

## Stack

- **Backend:** Go, biblioteca padrão primeiro. `net/http` + oapi-codegen, `pgx` + `sqlc` (sem ORM), River, `goose`, `slog` + OpenTelemetry ([006](docs/decisoes/006-backend.md)).
- **Front:** React + TypeScript (`strict`) + Vite, TanStack Router e Query, openapi-fetch, zod na borda, shadcn/ui ([005](docs/decisoes/005-frontend.md)).
- **Banco:** PostgreSQL (fonte da verdade) + pgvector quando houver busca semântica. Sem Supabase/BaaS.
- **Redis:** só o efêmero. **Infra:** Docker, GitHub Actions; `/healthz`, `/readyz`, SIGTERM gracioso, config por env.

Pastas: `api/internal/<módulo>/` (Go; queries do sqlc em `<módulo>/internal/db/`, só o dono importa; rotas registradas em
`api/cmd/nm/rotas_<modulo>.go`, nunca no `main.go`, [020](docs/decisoes/020-registro-de-rotas-por-arquivo.md)),
`web/src/features/<feature>/` (uma feature não importa outra), `contrato/` (OpenAPI), `nicho/<nome>/` por nicho.
Nomes: domínio em pt-BR sem acento, tabela no plural em `snake_case`, JSON em `camelCase`, evento `entidade.fato.vN`,
um arquivo por caso de uso ([004](docs/decisoes/004-padroes-de-escrita.md)).

## Onde está cada regra

| Arquivo | Assunto | Carrega |
|---|---|---|
| [`.claude/rules/produto.md`](.claude/rules/produto.md) | Zero trabalho manual: a IA atende, a tela supervisiona | sempre |
| [`.claude/rules/documentacao-e-mcps.md`](.claude/rules/documentacao-e-mcps.md) | Documentação, referência local e MCPs: consultar antes, nunca de memória | sempre |
| [`.claude/rules/spec.md`](.claude/rules/spec.md) | Spec, critérios de aceitação e cenários de falha | sempre |
| [`.claude/rules/orquestracao.md`](.claude/rules/orquestracao.md) | Agentes em paralelo, papéis, coordenação, velocidade | sempre |
| [`.claude/rules/qualidade.md`](.claude/rules/qualidade.md) | Verificação antes da entrega, definição de pronto (relatório e teste: skill `entregar-feature`) | sempre |
| [`.claude/rules/seguranca.md`](.claude/rules/seguranca.md) | Segredos, autenticação, dado pessoal | sempre |
| [`.claude/rules/travas.md`](.claude/rules/travas.md) | Fluxo de PR, hooks e CI | sempre |
| [`.claude/rules/go.md`](.claude/rules/go.md) | Go idiomático, tamanho, erro, contexto, lint | `api/**/*.go` |
| [`.claude/rules/banco.md`](.claude/rules/banco.md) | Tenant, migration, consistência | `api/migrations/**`, `api/**/queries.sql` |
| [`.claude/rules/api.md`](.claude/rules/api.md) | API Quality Gate, inventário, Security Gate, webhook | `api/**`, `contrato/**` |
| [`.claude/rules/front.md`](.claude/rules/front.md) | React e TypeScript | `web/**` |
| [`.claude/rules/telas.md`](.claude/rules/telas.md) | Tela sem cara de IA: vocabulário, cores, densidade, estados, checklist | `web/**` |
| [`docs/produto/raspagem/REGRAS-GROK.md`](docs/produto/raspagem/REGRAS-GROK.md) | Migração do NM ONE para `web/src/features/`: o que fica igual, comunicação entre pastas, fora de escopo | ao migrar o NM ONE |

Agente que não abre a sessão dentro do repo (worktree irmão, subagente) lê os arquivos que o seu papel usa.
