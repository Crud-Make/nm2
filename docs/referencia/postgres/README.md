# Referência do Postgres

Documentação oficial do PostgreSQL 18 e do pgvector, copiada para consulta com `grep`, sem sair do repositório.
Cada arquivo traz a fonte e a data. **Em dúvida, vale a original.** Para atualizar:
`python3 -I scripts/atualiza-referencia-postgres.py` (lista em [`fontes.txt`](fontes.txt)).

| Arquivo | Para quê |
|---|---|
| `boas-praticas-dont-do-this.md` | O que não fazer no Postgres (wiki oficial): tipos, `timestamp` sem fuso, `serial`, `NOT IN`... Comece por ele |
| `sql-*.md` | Comandos: `INSERT ... ON CONFLICT`, `UPDATE`, `SELECT ... FOR UPDATE SKIP LOCKED`, `CREATE INDEX CONCURRENTLY`, `NOTIFY`/`LISTEN` |
| `ddl-*.md` | Constraints, RLS, particionamento |
| `indexes-*.md` | Tipos de índice, multicoluna, único, parcial, por expressão, index-only scan |
| `transaction-iso.md`, `explicit-locking.md`, `mvcc-intro.md`, `applevel-consistency.md` | Concorrência e consistência (base da decisão 003) |
| `datatype-*.md`, `functions-*.md` | JSONB, data e hora, UUID, numérico, texto, enum |
| `using-explain.md`, `performance-tips.md`, `populate.md` | Plano de consulta e desempenho |
| `textsearch-*.md`, `queries-with.md`, `plpgsql-trigger.md` | Busca textual, CTE, trigger |
| `pgvector.md` | Extensão de busca semântica, para quando entrar (decisão 000) |

Quem consulta é o agente `consultor-banco` (`.claude/agents/`).
