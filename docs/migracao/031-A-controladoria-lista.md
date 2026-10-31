# 031-A — Controladoria: a lista `/controladoria` (tela)

**Estado:** a fazer. **Branch:** `feat/nmone-controladoria-lista`. Siga o `docs/migracao/README.md` inteiro.

O backend já está na `main` (PR #169). Você faz **só a tela**, em cima da API pronta. Um PR.

## Leia, além do README

1. `docs/specs/031-nm-one-controladoria.md` — aprovada. Parte **031-A**, cenários **1 a 14**, e as decisões.
2. `contrato/openapi.yaml`: `GET /v1/clientes`, `GET /v1/clientes/resumo`, `POST /v1/clientes` (com `Idempotency-Key`),
   `DELETE /v1/clientes/{id}` (arquiva), `GET /v1/usuarios` (advogado e estagiário). Rode `pnpm -C web gerar:api`.

## A tela original (só ler)

- `~/Documents/pedro/nm-one/src/pages/ControladoriaPage.tsx` (614 linhas): lista e grade, números do topo, filtros,
  busca, paginação de 12, excluir. Entra quebrado.
- `src/components/controladoria/NewClientePastaModal.tsx` (nova pasta) e `StatusDot.tsx` (status).
- `src/hooks/useClientes.ts:10-55` e `src/lib/status-cliente.ts` (cores e ícones de área e status).

## O que fazer

- Feature nova `web/src/features/controladoria/` (`api/`, `componentes/`, `index.ts`), rota `/controladoria`.
- No catálogo do menu (`web/src/app/catalogo-do-menu.ts`), o item **Controladoria** passa a `tela: true` com link para
  `/controladoria` (Jurídico, bloco Casos). É a única mudança fora da feature permitida nesta tarefa.
- Lista e grade iguais ao NM ONE; números do topo clicáveis que filtram; filtros por área, status, advogado e
  estagiário; busca; 12 por página; nova pasta (aparece na hora, sem recarregar; mande `Idempotency-Key`); excluir =
  **arquivar**, com a confirmação do NM ONE.
- Erros 422 da API mostram o campo que falhou, perto do campo, em português.

## O que a API ainda **não** tem (não invente)

- **Documentos recebidos/total, "sem barema" e "documentos pendentes":** são do barema (031-C). Mostre "—" na coluna e
  o número do topo como "ainda não disponível".
- **Audiência marcada e prazos fatais:** dependem de módulos que não existem. Mesmo tratamento.
- **Próxima providência (cenário 7):** depende da documentação completa (barema). Não mostre o botão ainda.
- Total de processos vem na lista (pelos contatos ligados); pasta nova nasce com 0.

## Limites desta tarefa

- Até cerca de 400 linhas alteradas; se não couber, entregue lista, números e filtros neste PR e nova pasta/excluir no
  próximo.
- Nada em `contrato/`, `api/` ou em outras features.

## Pare e pergunte se

- a tela precisar de campo que o contrato não tem;
- alguma cor de status do NM ONE bater no `unslop-scan` (degradê roxo-azul): aí use `unslop-ignore` com o motivo
  "tela igual ao NM ONE (decisão 015)" e avise no PR.
