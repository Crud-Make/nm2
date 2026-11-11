---
paths:
  - "back/**"
  - "contrato/**"
---

# API

Consulta antes de escrever: `documentacao-e-mcps.md`: Meta pelo `consultor-meta` e MCPs da Meta.

**Editar o `contrato/openapi.yaml`:** nunca com `sed`, `perl` ou script que troca a linha no arquivo inteiro; a mesma
linha (`canal: ...`, `id: ...`) se repete em vários esquemas. Use o Edit (recusa trecho repetido) ou âncora no bloco
certo, e antes do commit confira `git diff -- contrato/openapi.yaml`: só pode aparecer o que a tarefa pede (31/10: um
`sed` tirou o `enum` do canal da conversa junto com o do esquema novo e quebrou o `tsc` da caixa de entrada).

## API Quality Gate (trava)

Nenhuma API é aprovada sem os quatro níveis, marcados `[x]` com evidência na seção `## API Quality Gate` do PR:

| Nível | Critério |
|---|---|
| **Contrato** | Entradas, saídas, erros e compatibilidade em `contrato/openapi.yaml`; quebrou compatibilidade, é versão nova |
| **Segurança** | Autenticação, autorização e isolamento entre tenants **testados** |
| **Confiabilidade** | Timeouts, duplicações (idempotência) e falhas tratados |
| **Operação** | Testes automatizados, logs, métricas e limites (rate limit, tamanho de payload) |

Cobrada por `scripts/api-gate.sh` no hook do `gh pr create` e no CI. PR em `back/` ou `contrato/` também leva
`## Integração agêntica` (decisão 007).

## Endpoint Inventory

O inventário é o próprio `contrato/openapi.yaml`. Toda operação declara `x-auth` (`sessao` · `assinatura-meta` · `publico`),
`x-papel` (`atendente` · `admin` · `nenhum`), `x-tenant` (`sessao` · `token-url` · `corpo-assinado` · `nenhum`),
`x-limites`, `x-externos` e `x-agente` (`ferramenta`, `autonomia`, `descricao`, `evento`; ou `nao` + motivo).
Rota no router e fora do inventário, ou o contrário, reprova o build (`TestInventarioBateComRouter`).

## API Security Gate

Testes gerados do inventário, para todo endpoint: sem credencial `401`; papel abaixo `403`; tenant A pedindo recurso
do B `404` (nunca `403`); webhook sem assinatura ou errada `401`; corpo acima do limite `413`, JSON inválido `400`;
rajada `429`; nenhum erro devolve stack trace, SQL ou caminho interno.

## Webhook da Meta

Valida `X-Hub-Signature-256` sobre os bytes crus, grava, enfileira e devolve 200 em milissegundos; nada do corpo é lido
antes da assinatura. Tenant: no WhatsApp vem do token na URL; no Instagram, do `entry.id` do corpo assinado, buscando o
canal cadastrado. `UNIQUE(tenant_id, canal, id_externo)`.
