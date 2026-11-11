# 001 — Comunicação

- **Status:** aprovada em 21/10/2026
- **Princípio:** larga escala não é usar a infraestrutura final no dia 1. É fixar os contratos que não mudam
  e deixar a troca do transporte barata, feita quando um número medido pedir.

## Presidente: Postgres com outbox (River)

Toda comunicação importante passa por ele: o dado é gravado e o aviso ou job nasce **na mesma transação**.
Ou acontecem os dois, ou nenhum. É o que garante que nenhuma mensagem se perde.

**Vice: o contrato de eventos.** Nome versionado (`mensagem.recebida.v1`), `tenant_id`, chave de idempotência
e chave de ordenação. Se o transporte mudar, o contrato não muda e os módulos não são reescritos.

## Senadores: os 4 canais

| Canal | Direção | Uso |
|---|---|---|
| REST + OpenAPI | Tela → servidor | Enviar mensagem, abrir conversa, mover lead |
| SSE | Servidor → tela | Tempo real (seção abaixo) |
| Webhook de entrada | Meta → nós | Valida assinatura, grava, enfileira, responde 200 |
| Webhook de saída + API pública | Nós → sistemas dos clientes | Integrações, assinadas com HMAC |

## Deputados: regras do dia a dia

1. **Idempotência:** `UNIQUE` + `ON CONFLICT`; a chave é o ID do remetente (ex.: `wamid`), nunca hash do corpo.
2. **Ordem por conversa:** mensagens do mesmo contato em sequência; contatos diferentes em paralelo.
3. **Justiça por tenant:** limite de concorrência e vazão por tenant na fila, na API e no LLM.
4. **Timeout** em toda chamada externa.
5. **Retry com backoff**; no envio, timeout não reenvia (na dúvida, não duplica).
6. **DLQ** com tela, botão de reprocessar e alerta quando cresce.
7. **Assinatura HMAC** comparada com `hmac.Equal`, na entrada e na saída.
8. **Rate limit** na API pública, nunca no webhook da Meta.
9. **Sem chamada externa com transação aberta.**

## Tempo real

```
mensagem gravada ──(mesma transação)──▶ NOTIFY conversas '{tenantId, conversaId, tipo}'
                                           │
servidor: 1 conexão dedicada faz LISTEN ◀──┘
          filtra por tenantId em memória ──SSE──▶ telas abertas daquele tenant
```

- **Emenda de 25/10/2026 (spec 003, parte B):** um canal só (`conversas`) com o `tenantId` no aviso, no lugar de
  um canal por tenant. Com um canal por tenant, o hub teria de fazer `LISTEN`/`UNLISTEN` a cada primeira e última
  tela de cada escritório; com um canal só, a conexão escuta uma vez. Custo: toda instância recebe o aviso de todos
  os tenants. O isolamento é o filtro do hub por `tenantId` (`back/internal/plataforma/temporeal/hub.go`, teste do
  cenário 17); o aviso não leva texto de cliente, e a tela relê pela API com a sessão dela.
- Quando a conexão do `LISTEN` cai e volta, o hub fecha os streams abertos: o navegador reconecta e relê, e o aviso
  emitido durante a queda não se perde em silêncio.

- **SSE**, não WebSocket: o fluxo é de mão única; o atendente envia por REST. HTTP puro, reconexão
  automática, passa por proxy corporativo.
- **Uma conexão do banco só para o LISTEN**, distribuindo para todas as telas. Tela aberta nunca segura
  conexão do pool.
- O aviso pode se perder sem dano: ao reconectar, a tela busca o estado atual por REST.
- Reconexão com variação aleatória (campo `retry`), para um deploy não virar rajada.
- Funciona com várias instâncias: todas escutam o mesmo Postgres.

## Suplentes (assumem quando o número pedir)

| Suplente | Substitui | Gatilho |
|---|---|---|
| Redis pub/sub ou NATS | LISTEN/NOTIFY | Vazão de avisos perto do limite do NOTIFY, medido |
| NATS JetStream ou Kafka | River nos eventos entre módulos | Um módulo precisar escalar separado, ou a fila pesar no banco |
| WebSocket | Parte do SSE | Caso real de mão dupla contínua |

## Não eleitos

GraphQL, gRPC no navegador, microserviços, Supabase Realtime (caixa-preta) e polling.

## Evidência

- SSE vs WebSocket, critérios de escolha: https://ably.com/blog/websockets-vs-sse
- Webhook do WhatsApp: 200 rápido, processamento assíncrono, duplicatas por retry: https://hookdeck.com/webhooks/platforms/guide-to-whatsapp-webhooks-features-and-best-practices
- Limite do enfileiramento transacional em escala (motivo dos suplentes): https://www.reddit.com/r/golang/comments/1ucwr85/queues_background_jobs_dags_just_use_pg/
