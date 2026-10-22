# 001 — Webhook do WhatsApp

Etapa 1 do NM 2.0: a mensagem do cliente entra pela Meta e vira contato, conversa e mensagem, sem perder
nada, sem duplicar e sem vazar entre escritórios. Fonte dos fatos da Meta: [`docs/referencia/meta/whatsapp/`](../referencia/meta/whatsapp/).

## Problema

Sem mensagem entrando não existe caixa de entrada, funil nem agente. No nm-connect, a entrada foi onde mais
apareceram bugs caros: mensagem duplicada, efeito que não rodou, tenant lido do corpo, status fora de ordem.

## Como a Meta entrega (o que a spec assume)

- Toda notificação é um `POST` com `X-Hub-Signature-256: sha256=<HMAC-SHA256 do corpo com o app secret>`
  ([webhooks-endpoint.md](../referencia/meta/whatsapp/webhooks-endpoint.md)).
- Um `POST` pode trazer até 1000 atualizações, de números e contatos diferentes; o lote não é garantido.
- Qualquer resposta diferente de `200` faz a Meta reenviar com frequência decrescente por **até 7 dias**;
  reentregas geram duplicatas ([webhooks-visao-geral.md](../referencia/meta/whatsapp/webhooks-visao-geral.md)).
- Não existe API para buscar webhook antigo: o que não for gravado na hora se perde.
- A URL de callback pode ser própria **por conta (WABA) ou por número** (`override_callback_uri`),
  e é isso que permite o tenant vir do token na URL ([webhooks-override.md](../referencia/meta/whatsapp/webhooks-override.md)).
- Status de mensagem enviada: `sent`, `delivered`, `read`, `failed`; `read` pode chegar sem `delivered`
  ([webhook-status.md](../referencia/meta/whatsapp/webhook-status.md)).
- Tipo que a Cloud API não suporta chega como `type: unsupported` (erro 131051)
  ([webhook-nao-suportado.md](../referencia/meta/whatsapp/webhook-nao-suportado.md)).

## Fluxo

```
Meta ──POST /webhooks/whatsapp/{token}──▶ confere assinatura ─▶ acha o canal pelo token
                                            │ (sem I/O externo)
                                            ▼
                         1 transação: grava o corpo cru + enfileira `whatsapp.processar` ─▶ 200
                                            │
worker (River) ◀────────────────────────────┘
  para cada mensagem do lote: contato.Garantir → conversa.Registrar (mensagem ON CONFLICT) → NOTIFY + evento
  para cada status: mensagem.AvancarStatus (só avança)
```

O webhook só confere, grava e enfileira. Todo o resto é do worker: se o processamento falhar, o corpo cru
já está salvo e o job tenta de novo, sem depender da Meta reenviar.

## Comportamento esperado

**Verificação (GET)**

1. **Dado** um canal com `verify_token` cadastrado, **quando** chega `GET` com `hub.mode=subscribe` e o
   `hub.verify_token` certo, **então** responde `200` com o `hub.challenge` no corpo.
2. **Dado** um canal, **quando** o `hub.verify_token` está errado ou o token da URL não existe, **então**
   responde `403` e não devolve o challenge.

**Entrada (POST)**

3. **Mensagem normal.** **Dado** o escritório A com o número conectado, **quando** chega uma mensagem de texto
   de um cliente novo, **então** existem um contato, uma conversa aberta e uma mensagem, todos do A, e a
   resposta foi `200`.
4. **Assinatura falsa.** **Dado** qualquer canal, **quando** o `POST` chega sem `X-Hub-Signature-256`, com
   assinatura errada ou com o corpo alterado, **então** responde `401` e nada é gravado.
5. **Token desconhecido.** **Quando** o token da URL não corresponde a nenhum canal, **então** responde `404`
   e nada é gravado.
6. **Repetida.** **Dado** uma mensagem já gravada, **quando** a Meta reenvia o mesmo `wamid`, **então** continua
   existindo uma mensagem só, o processamento não roda de novo e a resposta é `200`.
7. **Corrida.** **Quando** o mesmo aviso chega duas vezes ao mesmo tempo, **então** uma mensagem só e um efeito só.
8. **Isolamento.** **Dado** os escritórios A e B, **quando** chega mensagem pelo canal do A, **então** nenhuma
   consulta do B a enxerga, e o contato do A com o mesmo telefone de um contato do B continua separado.
9. **Número de outro escritório.** **Quando** o `phone_number_id` do corpo não pertence ao canal do token,
   **então** o corpo vai para quarentena com alerta, nada entra na caixa de entrada e a resposta é `200`
   (um `4xx` faria a Meta reenviar por 7 dias).
10. **Lote.** **Quando** um `POST` traz mensagens de vários contatos e status misturados, **então** cada item
    é processado, e a falha de um item não impede os outros.
11. **Tipo desconhecido.** **Quando** chega `type: unsupported` ou um tipo que ainda não tratamos, **então** a
    mensagem é gravada como "não suportada" com o tipo original, e as próximas do mesmo contato seguem normais.
12. **Envenenada.** **Quando** um corpo derruba o processamento em todas as tentativas, **então** o job vai para
    a DLQ com o corpo cru, dispara alerta, e as mensagens seguintes do mesmo contato não ficam presas atrás dele.

**Status**

13. **Avança.** **Dado** uma mensagem `sent`, **quando** chegam `delivered` e depois `read`, **então** termina `read`.
14. **Fora de ordem.** **Dado** uma mensagem `read`, **quando** chega `delivered` atrasado, **então** continua `read`.
15. **Pula etapa.** **Dado** uma mensagem `sent`, **quando** chega `read` sem `delivered`, **então** fica `read`.
16. **Falha é final.** **Dado** uma mensagem `failed`, **quando** chega qualquer outro status, **então** continua `failed`,
    com o código de erro da Meta guardado.
17. **Status de mensagem que não conhecemos** (enviada por fora do sistema): ignora e registra em log, sem erro.

**Tempo real**

18. **Quando** uma mensagem nova é gravada, **então** as telas abertas do escritório recebem o aviso pelo SSE
    e as de outro escritório não recebem nada.

## Fora do escopo

- Enviar mensagem (etapa 2). Baixar mídia: a mensagem de mídia é gravada com o `id` da mídia; o download vem depois.
- Instagram. O modelo já guarda `canal` (`whatsapp`) para o Instagram entrar como outro adaptador; lá a reentrega
  é de até 36 horas e o payload é outro ([instagram/messaging-webhooks.md](../referencia/meta/instagram/messaging-webhooks.md)).
- Agente de IA respondendo: o evento `mensagem.recebida.v1` já sai, mas ninguém escuta ainda.
- mTLS com a Meta (suportado por ela; entra se a auditoria pedir).

## Dados

| Tabela | Dono | Chaves e índices |
|---|---|---|
| `canais_whatsapp` | `whatsapp` | `tenant_id`, `waba_id`, `phone_number_id` (`UNIQUE`), hash do token da URL (`UNIQUE`), `verify_token` |
| `webhooks_recebidos` | `whatsapp` | corpo cru, `tenant_id`, recebido em; guardado por 30 dias para reprocessar e para replay anonimizado |
| `contatos` | `contato` | `UNIQUE(tenant_id, wa_id)` |
| `conversas` | `conversa` | `tenant_id`, `contato_id`, `canal`, `status`, `ultima_mensagem_em`, prévia, não lidas; `idx_conversas_tenant_id_ultima_mensagem_em` |
| `mensagens` | `conversa` | `UNIQUE(tenant_id, wamid)`, `direcao`, `tipo`, conteúdo (`jsonb`), `status`, `enviada_em` (timestamp da Meta) |

- A ordem da conversa segue o timestamp da Meta, não a ordem de chegada: `ultima_mensagem_em = max(...)`.
- Status só avança por update condicional: `UPDATE ... WHERE ordem(status) < ordem($novo) AND status <> 'failed'`.
- O token da URL nunca é guardado em claro: só o hash, comparado com `hmac.Equal`.

## API

| Rota | `x-auth` | `x-papel` | `x-tenant` | `x-limites` | `x-externos` | `x-agente` |
|---|---|---|---|---|---|---|
| `GET /webhooks/whatsapp/{token}` | `publico` | `nenhum` | `token-url` | sem rate limit | — | `nao`: quem chama é a Meta |
| `POST /webhooks/whatsapp/{token}` | `assinatura-meta` | `nenhum` | `token-url` | corpo até 3 MB; **sem rate limit** (decisão 001) | — | `nao`: quem chama é a Meta |

O app secret vem do ambiente (`META_APP_SECRET`). A troca de app secret aceita o antigo e o novo por um período,
como a Meta recomenda.

## Riscos

| Risco | Defesa |
|---|---|
| Perder mensagem | Corpo cru gravado antes do `200`; job na mesma transação; DLQ com alerta |
| Duplicar | `UNIQUE(tenant_id, wamid)` + `ON CONFLICT`; job aguenta rodar duas vezes |
| Vazar entre escritórios | Tenant do token da URL; `phone_number_id` conferido contra o canal; teste de isolamento |
| Webhook lento faz a Meta reenviar | Nenhuma chamada externa no caminho do `POST`; meta de tempo medida |
| Corpo cru com dado pessoal (LGPD) | Retenção de 30 dias com limpeza por job; acesso só pelo módulo `whatsapp`; log sem telefone |
| A Meta mudar o payload | Tipo desconhecido não quebra; `consultor-meta` confere a referência; fuzzing no parser |

Volta atrás: a etapa 1 não substitui nada em produção. O webhook só passa a apontar para o NM 2.0, por número,
quando estas métricas estiverem verdes.

## Como medir

- **Zero mensagem perdida:** todo `wamid` recebido nos corpos crus existe em `mensagens` (job de conferência diário).
- **Tempo do `POST`:** p95 abaixo de 100 ms no staging com carga (k6), medido pelo OpenTelemetry.
- **DLQ:** zero itens parados há mais de 1 hora.
- **Duplicatas:** zero `wamid` repetido (garantido pela constraint; o teste prova).

## Testes que provam

Cada cenário acima é um teste, com Postgres de verdade (decisão 006). Os de corrida (7) e de tempo real (18)
usam pgtestdb. O parser do corpo tem fuzzing. O inventário e o API Security Gate cobrem as duas rotas.
