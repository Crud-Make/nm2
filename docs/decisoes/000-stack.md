# 000 — Stack arquitetural

- **Status:** aprovada em 21/10/2026
- **Contexto:** CRM agêntico de atendimento pelo WhatsApp, multi-tenant e multi-nicho, feito para crescer.
  Regra: começar simples, com contratos que não mudam quando a escala muda.

## Decisão

| Camada | Tecnologia / padrão | Responsabilidade |
|---|---|---|
| Backend | Go + monolito modular | Um sistema só, dividido em módulos por domínio (`whatsapp`, `conversa`, `contato`, `funil`, `agente`) |
| Comunicação interna | Porta pública por módulo (comandos e consultas); interface só nas fronteiras externas | Um módulo usa o outro sem conhecer o interior dele; interface onde paga (Meta, LLM, falsos de teste) |
| Comunicação assíncrona | Eventos com contrato versionado, transporte River (outbox no Postgres) | Webhooks, jobs e turno da IA; o evento nasce na mesma transação do dado |
| Tempo real | SSE + LISTEN/NOTIFY | Mensagem nova, status e atribuição na tela na hora (ver [001](001-comunicacao.md)) |
| Contratos externos | REST + OpenAPI versionado (`/v1`) | API pública e integração com sistemas dos clientes |
| Integração de saída | Webhooks assinados (HMAC) com retry | Avisar sistemas dos clientes |
| Persistência | PostgreSQL | Fonte da verdade dos dados e do estado das operações |
| Memória semântica | pgvector | Recuperar informação relevante para os agentes |
| IA | LLM com token budget + prompt caching + eval | Teto de custo, economia segura e qualidade medida |
| Frontend | React + TypeScript + Vite | Telas do atendente e do gestor, tipos gerados do OpenAPI |
| Cache efêmero | Redis, quando houver 2+ instâncias | Rate limit, pub/sub entre instâncias, debounce |
| Observabilidade | OpenTelemetry + `slog` | Traces, logs sem dado pessoal, métricas da fila, DLQ e pool |
| Qualidade | API Quality Gate + GitHub Actions | Barrar mudança que não passa nos testes e controles |
| Segurança | gosec, govulncheck, gitleaks, Semgrep + Security Gate | Barrar código e dependência inseguros antes do merge |
| Borda | Caddy | HTTPS, proxy, deploy sem downtime |
| Infraestrutura | Docker (Compose numa VPS; Kubernetes quando justificar) | Ambiente padronizado e reprodutível |

## Fora da stack, de propósito

| Descartado | Por quê | Rever quando |
|---|---|---|
| Cache semântico de resposta | Semelhança vetorial não garante equivalência; risco de entregar a resposta de um cliente a outro | Só como experimento para FAQ estática por tenant |
| Microserviços | Custo de rede e consistência sem ter vários times | Mais de um time, ou módulo com carga muito diferente |
| GraphQL | N+1 e complexidade sem necessidade | — |
| Supabase / BaaS | Regra de negócio e tempo real viram caixa-preta | — |
| Kafka no dia 1 | Peça a mais antes de haver volume | Ver suplentes em [001](001-comunicacao.md) |

## Evidência de mercado (pesquisa de 21/10/2026)

- PostgreSQL é o banco mais usado (57,9%): https://survey.stackoverflow.co/2026/technology
- OpenTelemetry graduado na CNCF em 05/2026 como padrão de fato: https://www.cncf.io/announcements/2026/05/21/cloud-native-computing-foundation-announces-opentelemetrys-graduation-solidifying-status-as-the-de-facto-observability-standard/
- Monolito modular em escala (Shopify): https://shopify.engineering/shopify-monolith
- Outbox transacional: https://microservices.io/patterns/data/transactional-outbox.html
- River, enfileiramento transacional: https://riverqueue.com/
