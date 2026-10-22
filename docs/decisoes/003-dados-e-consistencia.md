# 003 — Dados e consistência

- **Status:** aprovada em 21/10/2026
- **Princípio:** quase todo bug de dado em escala é o mesmo problema visto de ângulos diferentes:
  duas coisas acontecendo ao mesmo tempo, ou uma acontecendo duas vezes. A defesa se repete:
  o **banco garante** (constraint, update condicional, transação), **nada externo é atômico** com o banco,
  e a concorrência é **testada de propósito**.

## Regras

| Assunto | Decisão | Descartado |
|---|---|---|
| **Idempotência** | `UNIQUE` + `INSERT ... ON CONFLICT DO NOTHING`, conferindo se a linha entrou. O efeito nasce na mesma transação do registro. A chave é o ID do remetente (`wamid`, ID do evento do gateway), nunca hash do corpo | "Consulta e depois insere" (duas entregas simultâneas duplicam) |
| **Race condition** | Update condicional atômico: `UPDATE ... WHERE id = $1 AND atribuido IS NULL RETURNING`. Sem linha de volta, perdeu a corrida. Turno da IA: um job por contato (chave única no River) | Ler, decidir no Go e depois gravar |
| **Dual write** | Gravar + enfileirar: mesma transação (River). Gravar + Meta: máquina de estados `na_fila` → `enviando` → `enviada`/`falhou`, reconciliada pelo webhook de status. Gravar + aviso na tela: o aviso pode se perder; a tela relê ao reconectar | Esperar que banco e serviço externo aconteçam juntos |
| **Transação** | Curta, só banco. **Nunca chamar Meta, LLM ou HTTP externo com transação aberta** (segura a conexão e esgota o pool) | — |
| **Poison message** | Tipo de mensagem desconhecido grava como "não suportado" e segue. Após N tentativas, DLQ com o corpo cru arquivado. Uma mensagem envenenada não trava as próximas do mesmo contato | Erro que derruba o worker em loop |
| **CQRS** | Leve, no código: comandos (validam, transação, regra, gravam, enfileiram) e consultas (só leem, formato da tela) separados no pacote, num banco só. Sem mediator ou bus | Bancos separados de leitura e escrita |
| **Modelo de leitura** | A conversa guarda `ultima_mensagem_em`, prévia e não lidas, atualizados na transação da mensagem. Relatórios em tabelas de resumo atualizadas por job | Agregar `mensagens` a cada abertura da caixa de entrada |
| **Dono da tabela** | Cada tabela tem um módulo dono; as queries `sqlc` de um módulo só citam as tabelas dele. Script no CI confere os `.sql` | `SELECT` direto na tabela de outro módulo |
| **Índices** | Compostos começando por `tenant_id`, parciais onde couber, `EXPLAIN` na revisão de query nova | Índice "por via das dúvidas" |
| **N+1** | Uma query com `JOIN`. Query dentro de `for` é reprovada na revisão; o trace do OpenTelemetry mostra a contagem por requisição | Buscar o relacionado um a um |
| **Busca** | Full-text do Postgres (`portuguese` + `unaccent` + `pg_trgm`) | Elasticsearch |
| **Cache** | Nenhum no começo. Quando um gargalo medido pedir: `singleflight` + TTL com variação aleatória (contra stampede). Na IA, prompt caching | Cache semântico de resposta (ver [000](000-stack.md)) |
| **Pool** | `pgxpool`; a soma dos pools de todas as instâncias fica abaixo do `max_connections`, com folga. Uma conexão dedicada ao `LISTEN` do SSE. Métricas do pool (em uso, ociosas, esperando) no painel | Uma conexão por tela aberta; PgBouncer antes de haver muitas instâncias |
| **Migrations** | `goose`, só para frente. Expandir e depois contrair (a remoção vem num deploy seguinte). `CREATE INDEX CONCURRENTLY`, `lock_timeout` curto. Rodam num passo único antes do deploy | Migrar na subida de cada instância (corrida entre instâncias); editar migration aplicada |

## Como vira trava

- `go test -race` no CI.
- Teste de idempotência em cada ponto de entrada: a mesma entrada duas vezes, inclusive ao mesmo tempo → uma linha e um efeito.
- Teste de corrida: dois atendentes assumem a mesma conversa ao mesmo tempo → um vence, o outro recebe "já foi assumida".
- Regra do Semgrep: chamada externa dentro de transação.
- Script do dono da tabela sobre os `.sql` do `sqlc`.

## Escada de escala (cada degrau só com número medido)

| Sintoma | Passo |
|---|---|
| Leitura lenta | Índice certo e consulta revisada (`EXPLAIN`) |
| Relatório pesando no banco | Tabela de resumo ou view materializada |
| Leitura ainda pesada | Réplica de leitura do Postgres |
| `mensagens` muito grande | Particionar por tempo |
| Pool no limite com várias instâncias | PgBouncer |
| Depois de tudo isso | Pensar em banco separado para leitura |

## Evidência

- Idempotência no Postgres com `ON CONFLICT`: https://www.postgresql.org/docs/current/sql-insert.html#SQL-ON-CONFLICT
- Outbox transacional: https://microservices.io/patterns/data/transactional-outbox.html
- Detector de corrida do Go: https://go.dev/doc/articles/race_detector
- Migrations sem downtime (expandir e contrair): https://martinfowler.com/bliki/ParallelChange.html
