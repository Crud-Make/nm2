#!/usr/bin/env bash
# Cria (ou atualiza) o papel nm_app da API: LOGIN, sem superuser, sem ser dono, só DML (spec 092, regra 6).
# As migrations seguem com o dono (DATABASE_URL_MIGRACAO). Pode rodar de novo.
# Uso: NM_APP_SENHA=... scripts/cria-papel-app.sh   (PG_CONTAINER e PG_DB, padrão nm2-postgres-1 e nm; roda como o dono nm)
set -euo pipefail
: "${NM_APP_SENHA:?defina NM_APP_SENHA}"

docker exec -i "${PG_CONTAINER:-nm2-postgres-1}" psql -U nm -d "${PG_DB:-nm}" -v ON_ERROR_STOP=1 -v senha="$NM_APP_SENHA" -q <<'SQL'
SELECT 'CREATE ROLE nm_app LOGIN' WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'nm_app') \gexec
ALTER ROLE nm_app LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS PASSWORD :'senha';
GRANT CONNECT ON DATABASE :"DBNAME" TO nm_app;
GRANT USAGE ON SCHEMA public TO nm_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO nm_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO nm_app;
-- tabelas futuras criadas pelo dono (quem roda este script) já nascem com DML para a API
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO nm_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO nm_app;
SQL
echo "papel nm_app pronto"
