# 033-A — Audiências: lista, mês, nova audiência e aba Preparação (tela)

**Estado:** a fazer. **Branch:** `feat/nmone-audiencias`. Siga o `docs/migracao/README.md` inteiro.

O backend já está na `main` (PR #177). Você faz **só a tela**, em cima da API pronta. O semáforo e o % de preparo vêm
prontos da API: a tela **não calcula** nada disso.

## Leia, além do README

1. `docs/specs/033-nm-one-audiencias.md` — aprovada. Parte **033-A** e as decisões.
2. `contrato/openapi.yaml`: `GET/POST /v1/audiencias`, `GET /v1/audiencias/resumo`, `GET/PATCH /v1/audiencias/{id}`,
   `POST /v1/audiencias/{id}/barema`, `PATCH/DELETE /v1/itens-barema-audiencia/{id}`, `GET /v1/clientes`,
   `GET /v1/usuarios`. Rode `pnpm -C web gerar:api`.

## A tela original (só ler)

- `~/Documents/pedro/nm-one/src/pages/AudienciasPage.tsx` (270): lista por dia, vista de mês, 6 números, filtros, busca.
- `src/pages/AudienciaDetailPage.tsx` (216): cabeçalho e abas.
- `src/components/audiencias/`: `AudienciaListCard.tsx`, `AudienciaMonthView.tsx`, `NewAudienciaModal.tsx`,
  `BaremaChecklist.tsx`.

**Fora deste PR:** `TestemunhasTab`, `TestemunhaCard`, `NewTestemunhaModal` (033-B), `AcordoConciliacaoCard`,
`PosAudienciaCard` (033-C), `DocumentosAudienciaTab`, `ImportarPautaModal`, `AnaliseIaTab` (033-D). No detalhe, as abas
dessas partes aparecem como no NM ONE, com o estado "ainda não disponível".

## O que fazer

- Feature `web/src/features/audiencias/` (`api/`, `componentes/`, `index.ts`), rotas `/audiencias` e `/audiencias/$id`.
- No catálogo do menu (`web/src/app/catalogo-do-menu.ts`), **Audiências** passa a `tela: true` (Jurídico, Casos). Única
  mudança fora da feature.
- Lista por dia e vista de mês iguais ao NM ONE; números do topo do `resumo`; filtros e busca da API.
- Nova audiência: cliente (busca em `/v1/clientes`), processo opcional ou número digitado, tipo, data e hora, local ou
  link, advogado e colaborador (`/v1/usuarios`). Mande `Idempotency-Key`. Os 422 aparecem perto do campo.
- Detalhe: cabeçalho com semáforo e % de preparo da API; aba **Preparação** com o barema (marcar, desmarcar, adicionar,
  remover item); status só pelo seletor do cabeçalho.
- **Sem selo "IA"** em nenhum item do barema (decisão aprovada; `rules/telas.md`). O nome da aba "Análise & IA" fica igual.

## O que a API ainda **não** tem

- `testemunhasPendentes` vem 0 até a 033-B: mostre o número como "ainda não disponível", não zero.

## Limites desta tarefa

- Até cerca de 400 linhas por PR: lista e mês num PR, nova audiência e detalhe em outro, se preciso.
- Nada em `contrato/`, `api/` ou em outras features.

## Pare e pergunte se

- algum campo do formulário do NM ONE não existir no contrato;
- a cor de algum semáforo do NM ONE bater no `unslop-scan`.
