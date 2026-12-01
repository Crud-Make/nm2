# Esqueleto do NM 2.0

Mapa do sistema por domínio e por módulo, para quem chega (gente ou agente) achar onde cada coisa mora.
Não cria regra: a spec define o comportamento, as decisões definem a arquitetura e o contrato define a API.
Este esqueleto só aponta para eles e mostra o que foi medido no código.

Conferido com a `main` em 01/12/2026 (commit `764812ca`). Testes não rodados nesta conferência.

## Onde está cada assunto

| Assunto | Fonte da verdade | Aqui |
|---|---|---|
| O que o produto é e a ordem de construção | [`docs/produto/features.md`](../produto/features.md), `.claude/rules/produto.md` | — |
| Arquitetura e stack | [`docs/decisoes/`](../decisoes/), `AGENTS.md` | — |
| Modelo de dados | `api/migrations/`, `.claude/rules/banco.md`, decisão 003 | [módulos](modulos.md): quem escreve e quem lê cada tabela |
| API | `contrato/openapi.yaml`, `.claude/rules/api.md` | [módulos](modulos.md): que tela chama que prefixo |
| Telas | `web/src/features/`, `.claude/rules/telas.md`, decisão 005 | [módulos](modulos.md) |
| Fluxos e eventos | specs 001, 005, 043, 044; decisão 001 | [fluxos](fluxos.md) em Mermaid |
| Agentes de IA do produto | specs 018, 020, 022, 023, 027, 028, 029; decisões 007, 010, 017 | [fluxos](fluxos.md) |
| Segurança | `.claude/rules/seguranca.md`, `.claude/rules/api.md` (Security Gate) | — |
| Como uma mudança entra | `.claude/rules/orquestracao.md`, `.claude/rules/travas.md`, skill `entregar-feature` | — |
| O que aproveitar do nm-connect | [`docs/produto/nm-connect-mapa.md`](../produto/nm-connect-mapa.md), `consultor-nm-connect` | — |

## Domínios

| Domínio | Módulos (`api/internal/`) | Consultor |
|---|---|---|
| Atendimento | `whatsapp`, `instagram`, `conversa`, `midia`, `chat`, `aviso`, `ligacao` | `consultor-atendimento` |
| Comercial | `contato`, `funil`, `captacao`, `marketing` | `consultor-comercial` |
| Agentes de IA | `agente`, `orquestrador`, `conhecimento`, `automacao` | `consultor-agentes` |
| Jurídico | `processo`, `audiencia`, `controladoria`, `producao`, `minutas`, `calculo` | `consultor-juridico` |
| Operação | `tarefa`, `agenda`, `painel`, `bi`, `busca` | `consultor-operacao` |
| Escritório | `financeiro`, `recrutamento` | `consultor-escritorio` |
| Plataforma | `plataforma`, `usuario`, `conexao` | `consultor-plataforma` |

O agrupamento é editorial. Os consultores de domínio só leem: dizem onde mexer, que tabela é de quem e o que pode
quebrar. Quem escreve continua sendo `agente-banco`, `agente-back` e `agente-front` (`.claude/rules/orquestracao.md`).

## Comparar com outro sistema

Já existe, não precisa de skill nova: `melhorar-feature` (o que falta numa feature, cruzando com o nm-connect),
`estudar-nm-connect` e `trazer-do-nm-connect`. O nm-connect é o fork do DeskcommCRM.
