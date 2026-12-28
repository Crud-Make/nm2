# Privacidade de pasta, lista e tarefa (API v3, só leitura)

Resumo de developer.clickup.com/reference/publicgetacl e /publicgeteffectiveacl, lido em 28/12/2026. A API v2 não traz essa informação.

- `GET /api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls`; `entity_type`: customField, dashboard, folder, goal, goalFolder,
  list, space, task, view. Resposta em `data`: `private` ("se o objeto é privado"), `parent_private` ("se os pais são privados"),
  `owner`, `links.entries` (com quem está compartilhado). **`private` e `parent_private` são opcionais no contrato.**
- `GET .../acls/effective`: `effective_private` (obrigatório), privado ele mesmo **ou pelos pais**.
- 400 tipo inválido; 401 token não autorizado no workspace; 404 não existe ou sem acesso. Mesmo header `Authorization` da v2.
- A página não cita plano mínimo.
- **Doc não está entre os tipos.** `GET /api/v3/workspaces/{workspace_id}/docs` só devolve os Docs que o usuário do token abre, e do Doc só
  diz `public` ("se está publicado na web"), nunca se é privado (developer.clickup.com/openapi/ClickUp_PUBLIC_API_V3.yaml, lida em 28/12/2026).
