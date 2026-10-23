# NM 2.0 — regras para quem escreve código aqui (gente ou agente)

CRM agêntico de atendimento pelo WhatsApp (API oficial da Meta), multi-tenant e multi-nicho:
um núcleo igual para todos, uma camada fina por nicho, integração com os sistemas que o cliente já usa.

## Stack

- **Backend:** Go, biblioteca padrão primeiro. `net/http` + oapi-codegen (strict server), `pgx` + `sqlc` (sem ORM), River, `goose`, `slog` + OpenTelemetry. Detalhes em [006](docs/decisoes/006-backend.md).
- **Front:** SPA React + TypeScript (`strict`) + Vite, TanStack Router e Query, openapi-fetch, zod na borda, shadcn/ui. Detalhes em [005](docs/decisoes/005-frontend.md).
- **Banco:** PostgreSQL (fonte da verdade) + pgvector quando houver busca semântica. Sem Supabase/BaaS.
- **Redis:** só o efêmero (cache, rate limit, debounce, pub/sub). Nunca dado que não pode sumir.
- **Infra:** Docker, GitHub Actions; Kubernetes só quando justificado. `/healthz`, `/readyz`, SIGTERM gracioso, config por env.

Pastas: `api/internal/<módulo>/` (Go: `plataforma`, `tenant`, `whatsapp`, `instagram`, `contato`, `conversa`, `funil`, `agente`; queries do sqlc em `<módulo>/internal/db/`, só o dono importa), `web/src/features/<feature>/` (React, uma feature não importa outra), `contrato/` (OpenAPI), `nicho/<nome>/` por nicho.

Nomes: domínio em pt-BR sem acento, tabela no plural em `snake_case`, JSON em `camelCase`, evento `entidade.fato.vN`, um arquivo por caso de uso ([004](docs/decisoes/004-padroes-de-escrita.md)).

## Antes de implementar

1. Leia as decisões em `docs/decisoes/`. Peça nova (fila, cache, WebSocket, dependência, padrão) exige decisão nova escrita.
2. **Nada de dedução.** Feature, tela ou fluxo novo começa pela definição do Thiago (skill `definir-feature`): quem usa, por quê, a ideia e o que a pessoa vê, gravados na spec (`docs/specs/_modelo.md`). Código de feature só com a spec marcada `aprovada pelo Thiago`; a trava do PR cobra. O que ele não definiu fica `A DEFINIR`, nunca suposto.
   Integração com a Meta (WhatsApp, Instagram): a fonte é `docs/referencia/meta/`, consultada pelo agente `consultor-meta`. Nada de responder de memória.
   Front (React, TypeScript, TanStack, shadcn, Tailwind, Vitest): a fonte é `docs/referencia/front/`, pelo agente `consultor-front`. Nada de internet para doc que já está salva.
   Banco (PostgreSQL 18, pgvector): a fonte é `docs/referencia/postgres/`, pelo agente `consultor-banco`.
3. **Antes de escrever Go, consulte as boas práticas:** a API de qualquer pacote vem do MCP do gopls (`go_package_api`) ou de `go doc`, nunca de memória; o padrão vem de `docs/referencia/go/` (Effective Go, Go Code Review Comments, guia do Google), pelo agente `consultor-go` quando houver dúvida. Depois de editar, `go_diagnostics` sem erro antes do commit.
4. Analise o que já existe e escreva no PR os **riscos e impactos** da mudança. Sem isso, não comece.

## Regras inegociáveis

1. Cada linha se justifica: sem código "para o futuro", sem abstração com uma implementação só, sem código morto ou comentado.
2. **Tamanho, cobrado no CI (Go e TypeScript/React):** função até **40 linhas** (teste até 80); arquivo até **250 linhas** (teste até 400), sem contar linha em branco nem código gerado. Estourou: divida em função ou arquivo com nome próprio. PR até ~400 linhas, um assunto.
3. **Comentário só o porquê, em uma linha:** nada de repetir o que o código diz, de bloco explicativo nem de código comentado. Doc de pacote: uma linha.
4. **Código idiomático:** Go segue *Effective Go* e *Go Code Review Comments* (cobrado pelo `revive`); TypeScript/React segue as regras `typescript`, `react` e `react-hooks` do Oxlint.
5. Dependência nova exige justificativa no PR (o que resolve, por que a stdlib não serve).
6. Go: erro sempre tratado e embrulhado (`fmt.Errorf("...: %w", err)`); `context.Context` primeiro parâmetro em todo I/O; timeout em toda chamada externa; goroutine sempre com dono.
7. Proibido `utils/`, `helpers/`, `common/`. TS: sem `any`, `as unknown as`, `@ts-ignore`.
8. **Toda tabela de cliente tem `tenant_id` e toda query filtra por ele.** Existe teste provando que o tenant A nunca lê o B.
9. Migration só para frente; nunca editar migration aplicada.
10. **Webhook da Meta:** valida `X-Hub-Signature-256` sobre os bytes crus, grava, enfileira e devolve 200 em milissegundos. Nada do corpo é lido antes da assinatura. Tenant: no WhatsApp vem do token na URL; no Instagram (que não aceita URL por conta) vem do `entry.id` do corpo assinado, buscando o canal cadastrado. `UNIQUE(tenant_id, canal, id_externo)`.
11. IA com limites: timeout, teto de tokens, ferramentas tipadas, log de cada decisão, passagem para humano explícita.
12. Segredo só em env; log sem dado pessoal (telefone e nome mascarados).
13. Regra de negócio nasce com teste; bug corrigido nasce com o teste que o reproduz. Integração contra Postgres de verdade.
14. **Consistência (decisão 003):** idempotência por `UNIQUE` + `ON CONFLICT`, nunca "consulta e depois insere";
    update condicional, nunca ler-decidir-gravar; job nasce na transação do dado e aguenta rodar duas vezes;
    nenhuma chamada externa com transação aberta; cada tabela tem um módulo dono; sem query dentro de `for`.

## API Quality Gate (trava)

Nenhuma API é aprovada nem versão publicada sem os quatro níveis:

| Nível | Critério para aprovação |
|---|---|
| **Contrato** | Entradas, saídas, erros e compatibilidade documentados em `contrato/openapi.yaml`. Quebrou compatibilidade, é versão nova |
| **Segurança** | Autenticação, autorização e isolamento entre tenants **testados** |
| **Confiabilidade** | Timeouts, duplicações (idempotência) e falhas tratados |
| **Operação** | Testes automatizados, logs, métricas e limites (rate limit, tamanho de payload) configurados |

PR que mexe em `api/` ou `contrato/` (fora de teste) leva a seção `## API Quality Gate` do modelo
`.github/pull_request_template.md`, com cada nível marcado `[x]` e a evidência (teste, `arquivo:linha`, métrica).

A regra mora em `scripts/api-gate.sh` (chamado por `scripts/trava-pr.sh`) e é cobrada em dois lugares:
- **Claude Code:** `.claude/hooks/trava-pr.sh` nega `gh pr create` que não passa.
- **CI:** `.github/workflows/ci.yml` reprova o PR, para gente e agente.

## Superfície de ataque da API

Dois controles. Os dois nascem junto com o primeiro endpoint (etapa 1), porque dependem do router.

### Endpoint Inventory

O inventário é o próprio `contrato/openapi.yaml`, para não existir uma segunda lista que fica desatualizada.
Toda operação declara:

| Campo | Valores |
|---|---|
| `x-auth` | `sessao` · `assinatura-meta` · `publico` |
| `x-papel` | papel mínimo: `atendente` · `admin` · `nenhum` |
| `x-tenant` | de onde vem o tenant: `sessao` · `token-url` · `corpo-assinado` (só depois da assinatura conferida) · `nenhum` |
| `x-limites` | rate limit e tamanho máximo do corpo |
| `x-externos` | serviços chamados: `meta`, `llm`, ... (ou vazio) |
| `x-agente` | `ferramenta`, `autonomia` (`sugerir` · `com-aprovacao` · `executar`), `descricao`, `evento`; ou `nao` + motivo ([007](docs/decisoes/007-integracao-agentica.md)) |

Rota registrada no router e ausente do inventário, ou o contrário, **reprova o build**
(`TestInventarioBateComRouter`). Endpoint novo sem os campos acima não entra.

### API Security Gate

Testes gerados a partir do inventário: rodam sozinhos para **todo** endpoint, inclusive os que ainda vão ser criados.
Qualquer falha reprova o PR.

| Ataque | Esperado |
|---|---|
| Sem credencial | `401` (exceto `x-auth: publico`) |
| Papel abaixo de `x-papel` | `403` |
| Tenant A pedindo recurso do tenant B | `404`, nunca `403`, para não revelar que o recurso existe |
| Webhook sem assinatura ou com assinatura errada | `401` |
| Corpo acima de `x-limites` | `413`; JSON inválido: `400` |
| Rajada acima do rate limit | `429` |
| Qualquer erro | resposta sem stack trace, SQL ou caminho interno |

## Da spec aprovada à entrega (orquestração multiagente)

Spec aprovada pelo Thiago, a sessão principal vira orquestradora: analisa o que existe, fixa o **contrato**
(`contrato/openapi.yaml`, dela) e as **tabelas** (seção "Dados" da spec), e lança na mesma mensagem, cada um no
próprio worktree (`isolation: worktree`):

| Agente | Faz | Consulta antes de escrever |
|---|---|---|
| `agente-banco` | migration (goose), queries do sqlc, `sqlc generate`, teste de isolamento de tenant | `consultor-banco` (`docs/referencia/postgres/`); decisão 003; regras 8, 9 e 14 |
| `agente-back` | casos de uso, handlers do contrato, jobs, logs; incorpora o branch do banco quando ele termina | MCP do gopls (`go_package_api`, `go_diagnostics`) e `consultor-go`; decisão 006 |
| `agente-front` | tela com dados reais pelo cliente gerado do contrato; carregando, vazio, erro e sucesso | `consultor-front` (`docs/referencia/front/` e tipos em `node_modules`), `pnpm tipos` e `pnpm lint`; decisão 005 |

Meta (WhatsApp, Instagram) em qualquer camada: `consultor-meta`. Feature que não toca uma camada não lança o agente dela.
Parte de agente que passa de ~10 min (medido em 22/10: o back levou 13) vira duas, por fronteira (ex.: cliente externo e caso de uso).
A orquestradora avisa o back (SendMessage) quando o banco termina, integra os três e lança o `agente-qa`
(testes, lint, análise estática, segurança, regressão e aceitação da spec). Reprovado, devolve a falha ao agente
da camada e roda o QA de novo; só com o QA aprovado declara pronto. Teste proporcional à feature (ver "Velocidade"), nunca enfraquecido para passar.

**Pronto é:** front, back e banco ligados de verdade; lint, tipos e testes do que mudou rodados com saída real;
nenhum botão sem função, dado fictício, stub ou TODO fingindo estar pronto. Bloqueio externo (credencial,
App Review, dependência) é escrito com impacto e ação necessária, nunca escondido. A entrega diz, em poucas
linhas: o que funciona, o que foi testado (com o comando), o que depende de fora e o que ficou pendente.
**Feature pronta:** no merge, a orquestradora avisa o Thiago na hora (notificação e mensagem), começando por
`✅ Feature pronta: <nome>`, com o tempo do ciclo (spec aprovada → merge) e o número de voltas de retrabalho.

## Fluxo e travas

**Trabalho em paralelo, por orquestração.** Tarefa com partes independentes nunca fica com um agente só: a sessão
principal divide em partes que não mexem nos mesmos arquivos, lança um agente por parte, cada um no próprio
worktree e branch (`isolation: worktree`), e cuida de integrar, revisar e abrir os PRs. Um agente só quando a
tarefa não se divide. Ninguém fica esperando o CI: o PR mescla sozinho quando fica verde.

**Velocidade é regra.** Parte de agente cabe em ~10 minutos; maior que isso, divide em mais agentes. A sessão
principal nunca fica parada esperando: enquanto os agentes rodam, ela integra, revisa e lança a próxima parte.
Verificação local só a rápida (lint e testes do pacote mexido); a suíte completa é do CI. Nada de pesquisa,
checagem ou relatório que não muda a decisão. Cada entrega termina com algo que dá para ver funcionando.

Tudo chega na `main` por PR: branch → PR → CI verde → auto-merge (decisão 002). Testes rodam no CI, não na máquina local.
Antes de abrir PR de código, rode o agente `revisor-brigador` (`.claude/agents/`) e trate o que ele apontar.

| Trava | Onde | Barra |
|---|---|---|
| Trava do PR | hook + CI (`scripts/trava-pr.sh`) | PR sem "Riscos e impactos"; código de feature sem spec aprovada pelo Thiago; PR na API sem "Integração agêntica" ou sem os 4 níveis do gate |
| Trava da main | hook (`trava-git.sh`) | `git push` para a `main` |
| Trava de segredo | hook (`trava-segredo.sh`) + gitleaks no CI | Token, chave ou certificado gravado em arquivo |
| Trava de migration | hook + CI (`scripts/trava-migration.sh`) | Editar, apagar ou renomear migration que já está na `main` |
| Tamanho de arquivo | CI (`scripts/limite-linhas.sh`) | Arquivo acima de 250 linhas (teste: 400), em Go e TypeScript |
| Lint e vulnerabilidade | CI (job `go-lint`, `api/.golangci.yml`) | Go fora do `gofmt`, erro ignorado, I/O sem contexto, `fmt.Print`, função acima de 40 linhas (teste: 80), Go fora do idiomático, complexidade acima de 15, achado do gosec; dependência com vulnerabilidade conhecida (govulncheck) |
| Inventário e Security Gate | CI (`go test`) | Rota fora do contrato ou o contrário; campo do inventário faltando; `x-agente` ausente; 401, 413 ou vazamento de detalhe interno |
| Ok humano | CI (`scripts/pode-mesclar.sh`) | Mescla sozinho PR que mexe nas regras do projeto (CI, hooks, scripts, `AGENTS.md`) |

## Antes de entregar

- [ ] Eu explicaria cada linha numa revisão ao vivo?
- [ ] Erros tratados, timeouts colocados, tenant filtrado?
- [ ] Repetir a operação ou rodá-la duas vezes ao mesmo tempo dá o mesmo resultado?
- [ ] Teste junto, rodando contra o Postgres de verdade?
- [ ] Front, back e banco ligados de verdade, sem mock, botão morto nem pendência escondida?
- [ ] Mexeu na API? Os 4 níveis do gate estão no PR com evidência?
- [ ] Endpoint novo está no inventário com `x-auth`, `x-papel`, `x-tenant`, `x-limites`, `x-externos`, `x-agente`?
