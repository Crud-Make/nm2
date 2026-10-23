# 001 — Webhook da Meta (WhatsApp e Instagram)

- **Status:** aprovada pelo Thiago em 21/10/2026 (PR #12)

Etapa 1 do NM 2.0: a mensagem do cliente entra pelo WhatsApp ou pelo Direct do Instagram e vira contato,
conversa e mensagem, sem perder nada, sem duplicar e sem vazar entre escritórios.
Fonte dos fatos da Meta: [`docs/referencia/meta/`](../referencia/meta/), consultada pelo agente `consultor-meta`.

## Problema

Sem mensagem entrando não existe caixa de entrada, funil nem agente. No nm-connect, a entrada foi onde mais
apareceram bugs caros: mensagem duplicada, efeito que não rodou, tenant lido do corpo, status fora de ordem.

## Como a Meta entrega (o que a spec assume)

| | WhatsApp Cloud API | Instagram (API com Instagram Login) |
|---|---|---|
| Assinatura | `X-Hub-Signature-256` = HMAC-SHA256 do corpo com o app secret | Igual; calculada sobre o corpo com unicode escapado: **HMAC dos bytes crus, nunca de JSON re-serializado** |
| URL de callback | Uma por app, **com override por conta (WABA) ou por número** | **Uma por app só**; não há customização por conta |
| Quem é a conta | `metadata.phone_number_id` | `entry[].id` (ID da conta profissional) |
| Quem é o cliente | `wa_id` (telefone) | IGSID (ID do cliente no Instagram) |
| ID da mensagem | `wamid` | `mid` |
| Lote | Até 1000 atualizações por `POST`, não garantido | Igual |
| Reentrega | Por até **7 dias** | Por até **36 horas**; se falhar por **1 hora**, a Meta **desliga a assinatura** da conta |
| Ordem | Não garantida; vale o `timestamp` | Não garantida; vale o `timestamp` |
| Saída | `statuses`: `sent`, `delivered`, `read`, `failed`; `read` pode vir sem `delivered` | `is_echo` (mensagem enviada pela conta) e `messaging_seen` (lido) |
| Especiais | `type: unsupported` (131051) | `is_deleted`, `is_unsupported`, reação, mídia temporária sem URL |

Fontes: [whatsapp/webhooks-endpoint.md](../referencia/meta/whatsapp/webhooks-endpoint.md),
[whatsapp/webhooks-override.md](../referencia/meta/whatsapp/webhooks-override.md),
[whatsapp/webhook-status.md](../referencia/meta/whatsapp/webhook-status.md),
[instagram/webhooks-setup.md](../referencia/meta/instagram/webhooks-setup.md),
[instagram/messaging-webhooks.md](../referencia/meta/instagram/messaging-webhooks.md),
[instagram/messenger-webhooks-entrega.md](../referencia/meta/instagram/messenger-webhooks-entrega.md).

Nos dois: não existe API para buscar webhook antigo. O que não for gravado na hora se perde.

## De onde vem o tenant

- **WhatsApp:** do token na URL (`/webhooks/whatsapp/{token}`), configurado como override por WABA.
  O `phone_number_id` do corpo é conferido contra o canal do token.
- **Instagram:** a Meta não permite URL por conta, então o tenant vem do `entry[].id` do corpo, **depois** da
  assinatura conferida, buscando o canal cadastrado com aquele ID. Conta sem canal cadastrado não entra.

Nos dois casos, nada do corpo é lido antes da assinatura passar.

## Fluxo

```
Meta ──POST──▶ confere assinatura (bytes crus) ─▶ acha o canal (token ou entry.id)
                    │ sem I/O externo
                    ▼
        1 transação: grava o corpo cru + enfileira `<canal>.processar` ─▶ 200
                    │
worker (River) ◀────┘
  para cada item do lote: contato.Garantir → conversa.Registrar (mensagem ON CONFLICT) → NOTIFY + evento
  para cada status/lido/eco: mensagem.AvancarStatus (só avança) ou registra a saída
```

O `POST` só confere, grava e enfileira. O resto é do worker: se o processamento falhar, o corpo cru já está salvo
e o job tenta de novo sem depender da Meta. No Instagram isso é ainda mais crítico: uma hora fora do ar desliga
a assinatura.

## Comportamento esperado

**Verificação (GET), nos dois canais**

1. **Dado** o `verify_token` cadastrado, **quando** chega `GET` com `hub.mode=subscribe` e o token certo,
   **então** responde `200` com o `hub.challenge` no corpo.
2. **Quando** o `hub.verify_token` está errado (ou, no WhatsApp, o token da URL não existe), **então** responde
   `403` sem o challenge.

**Entrada comum (POST), nos dois canais**

3. **Mensagem normal.** **Dado** o escritório A com o canal conectado, **quando** chega uma mensagem de texto de um
   cliente novo, **então** existem um contato, uma conversa aberta e uma mensagem, todos do A, com o `canal` certo.
4. **Assinatura falsa.** **Quando** o `POST` chega sem assinatura, com assinatura errada ou com o corpo alterado,
   **então** responde `401` e nada é gravado.
5. **Assinatura sobre bytes crus.** **Dado** um corpo com acento e emoji, **quando** a assinatura bate com os bytes
   recebidos, **então** é aceito (o teste usa um corpo com unicode escapado, como a Meta envia).
6. **Repetida.** **Quando** a Meta reenvia o mesmo `wamid`/`mid`, **então** continua uma mensagem só e o processamento
   não roda de novo.
7. **Corrida.** **Quando** o mesmo aviso chega duas vezes ao mesmo tempo, **então** uma mensagem só e um efeito só.
8. **Isolamento.** **Dado** os escritórios A e B, **quando** chega mensagem pelo canal do A, **então** nenhuma consulta
   do B a enxerga; o mesmo telefone ou IGSID em A e em B são contatos separados.
9. **Lote.** **Quando** um `POST` traz itens de vários contatos misturados com status, **então** cada item é processado
   e a falha de um não impede os outros.
10. **Fora de ordem.** **Quando** duas mensagens chegam invertidas, **então** a conversa as mostra pela ordem do
    `timestamp` da Meta, e `ultima_mensagem_em` é a maior.
11. **Tipo desconhecido.** **Quando** chega um tipo não suportado (WhatsApp `unsupported`, Instagram `is_unsupported`)
    ou que ainda não tratamos, **então** grava como "não suportada" com o tipo original, e as próximas seguem.
12. **Envenenada.** **Quando** um corpo derruba o processamento em todas as tentativas, **então** o job vai para a DLQ
    com o corpo cru e alerta, e as mensagens seguintes do mesmo contato não ficam presas.

**Só WhatsApp**

13. **Token desconhecido.** **Quando** o token da URL não existe, **então** responde `404` e nada é gravado.
14. **Número de outro escritório.** **Quando** o `phone_number_id` não pertence ao canal do token, **então** o corpo
    vai para quarentena com alerta e a resposta é `200` (um `4xx` faria a Meta reenviar por 7 dias).
15. **Status.** `sent` → `delivered` → `read` termina `read`; `delivered` atrasado depois de `read` não volta;
    `read` sem `delivered` fica `read`; `failed` é final e guarda o código de erro.
16. **Status de mensagem desconhecida** (enviada por fora do sistema): ignora com log, sem erro.

**Só Instagram**

17. **Conta sem canal.** **Quando** o `entry[].id` não corresponde a nenhum canal cadastrado, **então** o item vai para
    quarentena com alerta, o resto do lote segue, e a resposta é `200`.
18. **Eco.** **Quando** chega `is_echo` de uma mensagem que nós enviamos, **então** não duplica (mesmo `mid`);
    quando é de uma mensagem enviada pelo app do Instagram, **então** grava como saída "enviada fora do sistema".
19. **Lido.** **Quando** chega `messaging_seen`, **então** as mensagens de saída até aquele `mid` ficam lidas.
20. **Apagada.** **Quando** chega `is_deleted`, **então** o conteúdo da mensagem é apagado e fica o registro
    "mensagem apagada pelo cliente" (exigência dos termos da Meta).
21. **Mídia temporária.** **Quando** chega anexo `ephemeral` (sem URL), **então** grava como "mídia temporária".
22. **Reação.** **Quando** chega reação ou remoção de reação, **então** fica registrada na mensagem de destino.

**Tempo real**

23. **Quando** uma mensagem nova é gravada, **então** as telas abertas do escritório recebem o aviso pelo SSE, e as de
    outro escritório não recebem nada.

## Fora do escopo

- Enviar mensagem e respeitar a janela de atendimento (etapa 2). A conversa já guarda `janela_aberta_ate`:
  24 horas após a última mensagem do cliente; no Instagram, até 7 dias quando a conversa veio de anúncio
  ([instagram/politica-mensagens.md](../referencia/meta/instagram/politica-mensagens.md)).
- Baixar mídia: grava o `id`/URL da mídia; o download vem depois.
- Comentários e menções do Instagram (outros campos de webhook).
- Juntar o mesmo cliente do WhatsApp e do Instagram num contato só.
- Agente de IA respondendo: o evento `mensagem.recebida.v1` já sai, mas ninguém escuta ainda.
- mTLS com a Meta (suportado nos dois; entra se a auditoria pedir).

## Dados

| Tabela | Dono | Chaves e índices |
|---|---|---|
| `canais_whatsapp` | `whatsapp` | `tenant_id`, `waba_id`, `phone_number_id` (`UNIQUE`), hash do token da URL (`UNIQUE`), `verify_token` |
| `canais_instagram` | `instagram` | `tenant_id`, `ig_conta_id` (`UNIQUE`), token de acesso cifrado |
| `webhooks_whatsapp` / `webhooks_instagram` | `whatsapp` / `instagram` | corpo cru, `tenant_id`, recebido em; 30 dias para reprocessar e para replay anonimizado |
| `contatos` | `contato` | `UNIQUE(tenant_id, canal, id_externo)` (`wa_id` ou IGSID) |
| `conversas` | `conversa` | `tenant_id`, `contato_id`, `canal`, `status`, `ultima_mensagem_em`, prévia, não lidas, `janela_aberta_ate`; `idx_conversas_tenant_id_ultima_mensagem_em` |
| `mensagens` | `conversa` | `UNIQUE(tenant_id, canal, id_externo)` (`wamid` ou `mid`), `direcao`, `tipo`, conteúdo (`jsonb`), `status`, `enviada_em` (timestamp da Meta) |

- O módulo `instagram` entra na lista da decisão 006, ao lado do `whatsapp`, com a mesma forma.
- Status só avança por update condicional: `UPDATE ... WHERE ordem(status) < ordem($novo) AND status <> 'failed'`.
- O token da URL do WhatsApp nunca fica em claro: só o hash, comparado com `hmac.Equal`.

## API

| Rota | `x-auth` | `x-papel` | `x-tenant` | `x-limites` | `x-externos` | `x-agente` |
|---|---|---|---|---|---|---|
| `GET /webhooks/whatsapp/{token}` | `publico` | `nenhum` | `token-url` | sem rate limit | — | `nao`: quem chama é a Meta |
| `POST /webhooks/whatsapp/{token}` | `assinatura-meta` | `nenhum` | `token-url` | corpo até 3 MB; sem rate limit | — | `nao`: quem chama é a Meta |
| `GET /webhooks/instagram` | `publico` | `nenhum` | `nenhum` | sem rate limit | — | `nao`: quem chama é a Meta |
| `POST /webhooks/instagram` | `assinatura-meta` | `nenhum` | `corpo-assinado` | corpo até 3 MB; sem rate limit | — | `nao`: quem chama é a Meta |

O app secret vem do ambiente (`META_APP_SECRET`). A troca de app secret aceita o antigo e o novo por um período,
como a Meta recomenda.

## Riscos

| Risco | Defesa |
|---|---|
| Perder mensagem | Corpo cru gravado antes do `200`; job na mesma transação; DLQ com alerta |
| Instagram desligar a assinatura (1 hora fora) | Caminho do `POST` sem dependência externa; alerta de `5xx` no webhook em minutos, não em horas |
| Duplicar | `UNIQUE(tenant_id, canal, id_externo)` + `ON CONFLICT`; job aguenta rodar duas vezes |
| Vazar entre escritórios | WhatsApp: token da URL + `phone_number_id` conferido. Instagram: canal achado pelo `entry.id` só depois da assinatura. Teste de isolamento nos dois |
| Assinatura falhar com acento | HMAC sobre os bytes crus; teste com unicode escapado |
| Corpo cru com dado pessoal (LGPD) | Retenção de 30 dias com limpeza por job; acesso só pelo módulo dono; log sem telefone nem IGSID |
| A Meta mudar o payload | Tipo desconhecido não quebra; `consultor-meta` confere a referência; fuzzing no parser |
| Instagram exige app Live, acesso avançado e **verificação do negócio** | O Grupo Novaes Machado ainda não é verificado: pedir a verificação antes do primeiro cliente no Instagram |

Volta atrás: a etapa 1 não substitui nada em produção. Cada canal passa a apontar para o NM 2.0, conta por conta,
quando as métricas estiverem verdes.

## Como medir

- **Zero mensagem perdida:** todo `wamid`/`mid` dos corpos crus existe em `mensagens` (conferência diária por job).
- **Tempo do `POST`:** p95 abaixo de 100 ms no staging com carga (k6), medido pelo OpenTelemetry.
- **Disponibilidade do webhook:** alerta se houver `5xx` por mais de 5 minutos.
- **DLQ:** zero itens parados há mais de 1 hora. **Quarentena:** zero itens sem análise há mais de 1 dia.

## Testes que provam

Cada cenário é um teste, com Postgres de verdade (decisão 006). Os de corrida (7) e de tempo real (23) usam pgtestdb.
Os parsers dos dois canais têm fuzzing. O inventário e o API Security Gate cobrem as quatro rotas.
