# NM 2.0 — regras para quem escreve código aqui (gente ou agente)

CRM agêntico de atendimento pelo WhatsApp e Instagram (API oficial da Meta), multi-tenant e multi-nicho:
um núcleo igual para todos, uma camada fina por nicho, integração com os sistemas que o cliente já usa.

## 1. Ordem de trabalho

Cada passo só termina com a prova na mão (Thiago, 30/12/2026: "vamos organizar o fluxo do desenvolvimento, muitos erros de jr").

| Passo | O que se faz | Só avança com |
|---|---|---|
| **1. Entender** | Achar a causa ou a ideia, abrir a skill do assunto (seção 5) | Falha repetida aqui, causa em uma frase e lista fechada; o que aparecer depois vai para a próxima |
| **2. Planejar** | Consultar o MCP da camada, a regra e a referência, nunca a memória | Quais arquivos mudam, quem usa, o que pode quebrar e como voltar atrás |
| **3. Construir** | Um agente por mudança, do começo ao fim; dois só para servidor e tela da mesma mudança (`orquestracao.md`) | Teste que falha antes e passa depois, e o caso errado: sem dado, sem permissão, serviço fora do ar |
| **4. Conferir** | O `supervisor`, que não escreveu nada, tenta derrubar | "Aprovado" dele, com a prova |
| **5. Publicar** | Uma mudança, uma branch, um PR, uma publicação; a próxima parte da `main` já atualizada | "Aprovado" do passo 4 e o "como voltar atrás" copiado para o PR |
| **6. Olhar no ar** | Usar o que mudou no sistema publicado e olhar os erros no log | Funcionou lá |

- **"Pronto" é depois do passo 6.** Antes disso, diga em que passo está. Todo relatório diz o que não foi testado.
- **Erro que escapou vira teste,** para não voltar.
- **A prova segue o risco:** ajuste de poucas linhas que não toca Caco, permissão nem dado de cliente vai direto, sem os passos 3 e 4. Caco, permissão e dado de cliente passam por
  todos, sempre. Mudança só de regra ou documento não tem passo 6.

**Mexeu no Caco, abra a skill `caco-7` antes.** Sem medição com o modelo real, o Caco não está pronto: diga "falta medir" e não publique.

## 2. Princípios

1. Respeitar a arquitetura (`docs/decisoes/`), as specs (`docs/specs/`) e os contratos (`contrato/openapi.yaml`).
2. **Nada de dedução:** não inventar requisito, rota, tabela ou comportamento. Feature começa pela ideia do Thiago escrita na spec.
   **O que ele pediu não espera "aprovado"** (ordens de 01/11, 02/12 e 09/12/2026), migração do NM ONE inclusive: os A DEFINIR seguem a
   proposta padrão, os agentes são lançados na hora e o que ele mudar depois vira correção.
3. O lugar e o tamanho do código seguem a skill `arquitetura` (Go e banco) ou `arquitetura-front` (web), e o PR diz o que foi consultado.
4. Solução simples, consistente, testável e segura; cada linha se justifica, nada "para o futuro".
5. Não mexer fora do escopo da tarefa sem dizer por quê.
6. **Ninguém declara sucesso só porque gerou código ou porque se avaliou.** O que não rodou é dito.
7. Peça nova (fila, cache, WebSocket, dependência, padrão) exige decisão nova escrita.

## 3. Stack e pastas

- **Backend:** Go, biblioteca padrão primeiro. `net/http` + oapi-codegen, `pgx` + `sqlc` (sem ORM), River, `goose`, `slog` + OpenTelemetry ([006](docs/decisoes/006-backend.md)).
- **Front:** React + TypeScript (`strict`) + Vite, TanStack Router e Query, openapi-fetch, zod na borda, shadcn/ui ([005](docs/decisoes/005-frontend.md)).
- **Banco:** PostgreSQL (fonte da verdade) + pgvector quando houver busca semântica. Sem Supabase/BaaS.
- **Redis:** só o efêmero. **Infra:** Docker, CI na máquina ([041](docs/decisoes/041-ci-na-maquina.md)); `/healthz`, `/readyz`, SIGTERM gracioso, config por env.

Pastas: `api/internal/<módulo>/` (Go; queries do sqlc em `<módulo>/internal/db/`, só o dono importa; rotas registradas em
`api/cmd/nm/rotas_<modulo>.go`, nunca no `main.go`, [020](docs/decisoes/020-registro-de-rotas-por-arquivo.md)),
`web/src/features/<feature>/` (uma feature não importa outra), `contrato/` (OpenAPI), `nicho/<nome>/` por nicho.
Nomes: domínio em pt-BR sem acento, tabela no plural em `snake_case`, JSON em `camelCase`, evento `entidade.fato.vN`,
um arquivo por caso de uso ([004](docs/decisoes/004-padroes-de-escrita.md)).

## 4. Onde está cada regra

| Arquivo | Assunto | Carrega |
|---|---|---|
| [`.claude/rules/produto.md`](.claude/rules/produto.md) | Zero trabalho manual: a IA atende, a tela supervisiona | sempre |
| [`.claude/rules/documentacao-e-mcps.md`](.claude/rules/documentacao-e-mcps.md) | Documentação, referência local e MCPs: consultar antes, nunca de memória | sempre |
| [`.claude/rules/spec.md`](.claude/rules/spec.md) | Spec, critérios de aceitação e cenários de falha | sempre |
| [`.claude/rules/orquestracao.md`](.claude/rules/orquestracao.md) | Quem constrói, quem confere, papéis, coordenação | sempre |
| [`.claude/rules/qualidade.md`](.claude/rules/qualidade.md) | Verificação antes da entrega, definição de pronto (relatório e teste: skill `entregar-feature`) | sempre |
| [`.claude/rules/seguranca.md`](.claude/rules/seguranca.md) | Segredos, autenticação, dado pessoal | sempre |
| [`.claude/rules/travas.md`](.claude/rules/travas.md) | Fluxo de PR, hooks e CI na máquina | sempre |
| [`.claude/rules/go.md`](.claude/rules/go.md) | Go idiomático, tamanho, erro, contexto, lint | `api/**/*.go` |
| [`.claude/rules/banco.md`](.claude/rules/banco.md) | Tenant, migration, consistência | `api/migrations/**`, `api/**/queries.sql` |
| [`.claude/rules/api.md`](.claude/rules/api.md) | API Quality Gate, inventário, Security Gate, webhook | `api/**`, `contrato/**` |
| [`.claude/rules/front.md`](.claude/rules/front.md) | React e TypeScript | `web/**` |
| [`.claude/rules/telas.md`](.claude/rules/telas.md) | Tela sem cara de IA: vocabulário, cores, densidade, estados, checklist | `web/**` |
| [`docs/produto/raspagem/REGRAS-GROK.md`](docs/produto/raspagem/REGRAS-GROK.md) | Migração do NM ONE para `web/src/features/`: o que fica igual, comunicação entre pastas, fora de escopo | ao migrar o NM ONE |

Agente que não abre a sessão dentro do repo (worktree irmão, subagente) lê os arquivos que o seu papel usa.

## 5. Qual skill abrir

| Situação | Skill |
|---|---|
| Começo de sessão, "onde paramos" | `onde-paramos` |
| Qualquer trabalho no Caco | `caco-7` |
| Escrever ou mudar Go ou banco | `arquitetura` |
| Escrever ou mudar tela | `arquitetura-front` |
| Entregar feature | `entregar-feature` |
| "O que falta em X?" | `melhorar-feature` |
| Dividir código que passou do limite | `refatorar` |
| Desenhar tela ou fluxo de uso | `engenharia-de-engajamento` |
