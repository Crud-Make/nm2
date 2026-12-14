---
name: explain-no-postgres-de-teste
description: Como subir um Postgres descartável com as migrations do nm2 para rodar EXPLAIN no QA (goose CLI não roda pelo go.sum)
metadata:
  type: reference
---

Para EXPLAIN de query nova no QA: `docker run -d --rm --name qa-pg -e POSTGRES_PASSWORD=teste -e POSTGRES_DB=nm_teste -p 127.0.0.1:<porta>:5432 pgvector/pgvector:0.8.1-pg18`,
depois em `api/`: `DATABASE_URL=... META_APP_SECRET=x INSTAGRAM_VERIFY_TOKEN=x INSTAGRAM_APP_SECRET=x go run ./cmd/nm migrar`.
`go run .../goose/cmd/goose` falha (faltam entradas no go.sum); o `testa-go.sh` apaga o banco no fim, não serve para EXPLAIN.
Semear com generate_series via `docker exec -i qa-pg psql`, e parar o container no fim.
