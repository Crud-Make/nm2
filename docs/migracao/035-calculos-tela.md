# 035 — Cálculos: a tela `/calculos` (prazo e atrasados)

**Estado:** a fazer. **Branch:** `feat/nmone-calculos-tela`. Siga o `docs/migracao/README.md` inteiro.

O backend já está na `main` (PR #171). Você faz **só a tela**, em cima da API pronta. Toda conta é do servidor: a tela
**não calcula nada**.

## Leia, além do README

1. `docs/specs/035-nm-one-calculos.md` — aprovada. Seções "Comportamento esperado", "Cenários de falha" e "Front".
2. `contrato/openapi.yaml`: `POST /v1/calculos/prazo`, `POST /v1/calculos/atrasados-previdenciarios`,
   `GET /v1/calculos/indices`. Rode `pnpm -C web gerar:api`. Valores em **centavos**, datas `AAAA-MM-DD`.

## A tela original (só ler)

`~/Documents/pedro/nm-one/src/pages/CalculosPage.tsx` (abas) e `src/components/calculos/`:
- `CalculadoraDePrazos.tsx` (272): formulário e passo a passo. Entra quebrado.
- `AtrasadosPrevidenciarios.tsx` (401): formulário, resumo e tabela de parcelas. Entra quebrado.
- Abas Cível e Família: iguais ao NM ONE, com o aviso de que ainda não foram feitas.

**Fora deste PR:** `LerDocumentoDoInss.tsx` (leitura por IA é a parte 2, sem rota ainda: o botão não aparece),
`memoriaDeCalculo.ts` (exportar PDF/Excel/Word: PR seguinte se não couber), e nada de `previdenciario.ts`, `prazos.ts`
ou `feriados.ts` (a regra está no Go).

## O que fazer

- Feature `web/src/features/calculos/` (`api/`, `componentes/`, `index.ts`), rota `/calculos`.
- No catálogo do menu (`web/src/app/catalogo-do-menu.ts`), o item **Cálculos** passa a `tela: true` (Jurídico, Trabalho
  técnico). Única mudança fora da feature.
- Prazo: mostra a data final e o passo a passo que a API devolve (dias pulados e avisos).
- Atrasados: mostra resumo e parcelas da API, em R$ 1.234,56 (`tabular-nums`, à direita), datas dd/mm/aaaa.
- **422 com `faltando`:** mostre quais meses e índices faltam (ex.: "Faltam os índices de INPC de mar/2026"), nunca zero.
- **422 com `campo`:** o erro fica perto do campo, em português.
- **503:** "Os índices ainda não foram importados. Tente de novo em alguns minutos."
- Mostre, na tela de atrasados, a data do último índice de cada série (`GET /v1/calculos/indices`).

## Limites desta tarefa

- Até cerca de 400 linhas alteradas: prazo num PR e atrasados em outro, se preciso.
- Nada em `contrato/`, `api/` ou em outras features.

## Pare e pergunte se

- algum campo do formulário do NM ONE não existir no contrato;
- a API devolver algo que a tela do NM ONE não sabe mostrar.
