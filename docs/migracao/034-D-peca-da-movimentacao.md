# 034-D — Produção Jurídica: "Fazer peça" a partir da movimentação (tela)

**Estado:** a fazer, **depois da 034-A** (usa a tela da Produção Jurídica). **Branch:** `feat/nmone-peca-movimentacao`.
Siga o `docs/migracao/README.md` inteiro.

O backend já está na `main` (PR #184). Você faz **só a tela**, em cima da API pronta. Um PR.

## Leia, além do README

1. `docs/specs/034-nm-one-producao-juridica.md` — aprovada. Parte **034-D**, cenários **25 a 27**.
2. `contrato/openapi.yaml`: `POST /v1/documentos-producao` (`gerarDocumentoProducao`) com os campos novos
   `movimentacaoId` e `preencherQualificacao` (padrão `true`); `movimentacaoId` no esquema `DocumentoProducao`;
   `GET /v1/clientes/{id}` (`verCliente`, para saber quais dados de qualificação a pasta tem). Rode `pnpm -C web gerar:api`.

## A tela original (só ler)

- `~/Documents/pedro/nm-one/src/components/processos/PainelDeProcessos.tsx:130-140`: o botão "Fazer peça" e o
  `enderecoDaPeca(m)`.
- `src/pages/ProducaoJuridicaPage.tsx:360-373` (lê `cliente`, `processo`, `movimentacao`, `assunto`, `numero` do
  endereço) e `:505` (passa a movimentação ao "Usar modelo").
- `src/components/producao/AvisoQualificacao.tsx` (104): o aviso e o interruptor.

## O que fazer

- **Botão "Fazer peça"** em cada movimentação da feature `movimentacoes` (ou `processos`, onde a movimentação aparece),
  igual ao NM ONE: leva a `/producao-juridica?cliente&processo&movimentacao&assunto&numero`. Sem importar a feature
  `producao-juridica`: só o link.
- Na rota `/producao-juridica`, `validateSearch` para os 5 parâmetros; com `movimentacao`, aparece a **faixa "peça a
  partir de uma movimentação"** (assunto e número), e o "Usar modelo" já vem com cliente e processo e manda
  `movimentacaoId` (cenário 25).
- **Aviso de qualificação** (cenário 26): com cliente escolhido, lê a pasta (`GET /v1/clientes/{id}`) e mostra quais de
  CPF/CNPJ, RG, endereço, CEP, estado civil e profissão a pasta tem e quais faltam. Interruptor ligado manda
  `preencherQualificacao: true`; desligado, `false`. **Nunca preenche escondido.**
- 404 "Movimentação não encontrada" (cenário 27): a faixa some e aparece o aviso da API, em português.

## O que a API ainda **não** tem (não invente)

- Nada além do que está acima. Se a tela de Processos/Movimentações não mostrar cliente da movimentação, mande só
  `processo` e `movimentacao` no endereço; o cliente a pessoa escolhe no "Usar modelo".

## Limites desta tarefa

- Até cerca de 300 linhas alteradas.
- Nada em `contrato/` ou `api/`. Fora da feature `producao-juridica`, só o botão na lista de movimentações.

## Pare e pergunte se

- a 034-A ainda não estiver na `main`;
- a tela precisar de campo que o contrato não tem.
