# 028 — Estrutura de pastas: contrato, back, banco e web

- **Status:** aprovada pelo Thiago (11/11/2026, "esse desenho, pode fazer")
- **Contexto:** a pasta `api/` guardava o back-end em Go, e "API" também é o contrato (`contrato/openapi.yaml`).
  O banco (migrations, `sqlc.yaml`) ficava solto dentro dela. O Thiago quer ver cada camada na própria pasta.

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Back-end | `api/` vira `back/` (`cmd/`, `internal/<módulo>/`, `nicho/`); módulo Go `github.com/Crud-Make/nm2/back` | Manter `api/` |
| Banco | `back/banco/` com `migrations/` e `sqlc.yaml`; `sqlc generate` roda em `back/banco/` | Pasta `banco/` na raiz |
| API (contrato) | `contrato/openapi.yaml`, igual | — |
| Front | `web/`, igual | — |
| Nicho | Fica em `back/nicho/<nome>/`: é pacote Go do módulo (importado por `cmd/` e `internal/`), na raiz não compilaria | `nicho/` na raiz |

## Consequências

- Todo caminho `api/...` em CI, hooks, scripts, regras e docs passou a `back/...`; `api/migrations` passou a `back/banco/migrations`.
- Branch aberto que mexe em `api/` precisa de rebase com troca de caminho (`git mv` é seguido pelo git na maioria dos casos).
- Migrations já na `main` mudam só de pasta, sem edição de conteúdo (a trava de migration olha o novo caminho).
- Specs e decisões antigas citam o caminho novo (troca mecânica), sem mudar o sentido.
