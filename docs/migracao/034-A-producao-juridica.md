# 034-A — Produção Jurídica: Petições, Documentos, modelos e editor (tela)

**Estado:** a fazer. **Branch:** `feat/nmone-producao-juridica`. Siga o `docs/migracao/README.md` inteiro.

O backend já está na `main` (PR #179). Você faz **só a tela**, em cima da API pronta. Os `{{marcadores}}` são
preenchidos **no servidor**: a tela não preenche nada.

## Leia, além do README

1. `docs/specs/034-nm-one-producao-juridica.md` — aprovada. Parte **034-A** e as decisões.
2. `contrato/openapi.yaml`: `GET/POST /v1/modelos-producao`, `GET /v1/modelos-producao/marcadores`,
   `PATCH/DELETE /v1/modelos-producao/{id}`, `PUT/DELETE /v1/modelos-producao/{id}/favorito`,
   `GET/POST /v1/documentos-producao`, `GET/PUT/DELETE /v1/documentos-producao/{id}`, `GET /v1/clientes`,
   `GET /v1/processos`. Rode `pnpm -C web gerar:api`.

## A tela original (só ler)

`~/Documents/pedro/nm-one/src/pages/ProducaoJuridicaPage.tsx` (523 linhas, entra quebrado) e
`src/components/producao/`: `NewModeloModal.tsx`, `UsarModeloModal.tsx`, `DocumentoEditorModal.tsx`.

**Fora deste PR:** aba **Fundamentação** (`FundamentacaoTab.tsx`, 034-B), aba **IA Jurídica** (`IaJuridicaTab.tsx`, 034-C),
`AvisoQualificacao.tsx` (034-D), `NewBibliotecaItemModal.tsx` (a Biblioteca não entra). As abas Fundamentação e IA
Jurídica aparecem como no NM ONE, com "ainda não disponível".

## O que fazer

- Feature `web/src/features/producao-juridica/` (`api/`, `componentes/`, `index.ts`), rota `/producao-juridica`.
- No catálogo do menu (`web/src/app/catalogo-do-menu.ts`), **Produção Jurídica** passa a `tela: true` (Jurídico,
  Trabalho técnico). Única mudança fora da feature.
- Abas **Petições** e **Documentos** iguais ao NM ONE: lista de modelos (favoritos primeiro, busca), novo modelo,
  editar, apagar (o 403 diz "Só quem criou o modelo ou um admin pode apagar"), favoritar.
- **Usar modelo:** escolhe cliente e processo (opcionais), manda `Idempotency-Key`, abre o editor com o texto que a API
  devolveu; os `[campos]` que faltaram ficam visíveis e a lista `marcadoresFaltando` aparece como aviso.
- **Editor:** salva com a `versao`; no **409** mostra "O documento mudou, recarregue" e o botão de recarregar. Finalizar e
  continuar editando. Imprimir como no NM ONE. **Exportar .docx não entra.**
- Documentos gerados: lista dos recentes com cliente e número do processo.

## Limites desta tarefa

- Até cerca de 400 linhas por PR: modelos num PR, usar modelo + editor + documentos em outro, se preciso.
- Nada em `contrato/`, `api/` ou em outras features.

## Pare e pergunte se

- algum campo do NM ONE não existir no contrato;
- o editor do NM ONE usar biblioteca que o NM 2.0 não tem (o MinutoNM já usa Tiptap: reaproveitar só se for pela API
  da própria feature, sem importar de `features/minutonm`).
