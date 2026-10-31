# 044 — Propostas do agente: aprovar e recusar (tela)

**Estado:** a fazer. **Branch:** `feat/tela-propostas`. Siga o `docs/migracao/README.md` inteiro.

O backend já está na `main` (PR #195). Esta tela **não vem do NM ONE** (lá não existia): é nova, no padrão visual das
telas do NM 2.0 (`.claude/rules/telas.md`). Você faz **só a tela**. Um PR.

## Leia, além do README

1. `docs/specs/044-orquestrador.md` — aprovada. Cenários **3 a 7, 12 e 13**, e a seção Front.
2. `contrato/openapi.yaml`: `GET /v1/propostas?status&conversaId` (`listarPropostas`), `POST /v1/propostas/{id}/aprovar`
   (`aprovarProposta`, mande `Idempotency-Key`), `POST /v1/propostas/{id}/recusar` (`recusarProposta`, `motivo?` até
   300), esquema `Proposta` (status `aberta`, `executando`, `aprovada`, `recusada`, `nao_se_aplica`) e o aviso
   `proposta_do_agente`. Rode `pnpm -C web gerar:api`.

## O que fazer

- **Na Central** (`web/src/features/avisos/`): o aviso `proposta_do_agente` mostra o motivo e os botões **Aprovar** e
  **Recusar** ali mesmo (o `refId` do aviso é o id da proposta).
- **No topo da conversa** (`web/src/features/caixa-de-entrada/`): faixa "Proposta do agente" com as propostas abertas
  daquela conversa (`GET /v1/propostas?conversaId=`), motivo e os mesmos botões.
- **Recusar** abre um campo opcional de motivo (até 300).
- **Depois de decidir:** a proposta some da lista de abertas e aparece o resultado: "Aprovada — pergunta enviada ao
  cliente", "Não se aplica — <motivo da API>", "Recusada".
- **409** (já decidida por outra pessoa): "Outra pessoa já decidiu esta proposta" e recarrega.
- `executando`: botões desabilitados e "Enviando…".
- Componente da proposta num lugar só, usado pelas duas telas pela `index.ts` (uma feature não importa outra: a
  rota junta).

## Limites desta tarefa

- Até cerca de 300 linhas alteradas. Nada em `contrato/` ou `api/`.
- Vocabulário da tela sem termos internos ("Orquestrador", "regra", "x-agente"): é "proposta do agente".

## Pare e pergunte se

- a tela precisar de campo que o contrato não tem.
