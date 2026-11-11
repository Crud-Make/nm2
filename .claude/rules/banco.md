---
paths:
  - "back/banco/migrations/**"
  - "back/**/queries.sql"
  - "back/banco/sqlc.yaml"
---

# Banco

Consulta antes de escrever: `documentacao-e-mcps.md`: `consultor-banco`.

- **Toda tabela de cliente tem `tenant_id` e toda query filtra por ele**, com índice começando por ele; existe teste
  provando que o tenant A nunca lê o B. Exceção (ex.: lista para um job) é declarada no comentário da query e não devolve segredo.
- Migration só para frente; nunca editar, apagar ou renomear migration que já está na `main` (trava).
- **Consistência (decisão 003):** idempotência por `UNIQUE` + `ON CONFLICT`, nunca "consulta e depois insere";
  update condicional, nunca ler-decidir-gravar; job nasce na transação do dado e aguenta rodar duas vezes;
  nenhuma chamada externa com transação aberta; cada tabela tem um módulo dono; sem query dentro de `for`.
- Sintaxe, índice, lock e tipo pelo `consultor-banco` (`docs/referencia/postgres/`), começando pelo *Don't Do This*.
