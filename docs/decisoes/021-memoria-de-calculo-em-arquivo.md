# 021 — Memória de cálculo em arquivo (PDF, Excel, Word) no navegador

- **Status:** migração do NM ONE, autorizada pelo Thiago em 05/11/2026 ("precisamos entregar logo"; lote P18 da migração do NM ONE, spec `docs/specs/035-nm-one-calculos.md`, item 13)
- **Data:** 05/11/2026

## O que resolve

A memória de cálculo dos atrasados previdenciários vai anexada à petição inicial. O advogado precisa dela em
PDF (para protocolar), Excel (para conferir as somas) e Word (para ajustar o texto). O NM ONE já gera os três no
navegador (`src/lib/calculos/memoriaDeCalculo.ts:55`, `:196`, `:248`); a spec 035 manda manter assim, a partir do
resultado que o Go devolve.

## Por que o navegador sozinho não serve

O navegador não escreve `.xlsx`, `.docx` nem PDF com tabela: imprimir a página (`window.print`) não dá arquivo com
nome, não pagina a tabela mês a mês com cabeçalho repetido e não serve para Excel nem Word. Montar o OOXML (zip + XML)
e o PDF à mão seria reescrever biblioteca, sem teste de terceiro.

## Escolha

As mesmas do NM ONE, para o arquivo sair igual: `jspdf` 4.2.1 + `jspdf-autotable` 5.0.8, `xlsx` 0.18.5 e `docx` 9.7.1.
Todas carregam por `import()` dinâmico só no clique do botão; o bundle inicial não as leva.

Medido com `vite build` (gzip): bundle inicial +3 kB (o código da tela); sob demanda, PDF ~130 kB (+ autotable 10 kB;
`html2canvas` e `purify` só se o jspdf pedir), Excel ~141 kB, Word ~114 kB.

## Alternativas descartadas

- **Gerar no Go:** a spec 035 decidiu deixar no navegador; mudar exigiria contrato novo e bibliotecas Go equivalentes.
- **`exceljs`:** maior que o `xlsx` e diferente do NM ONE.
- **Só PDF (decisão 019 lê PDF, não escreve):** o escritório usa o Excel e o Word hoje.

## Riscos

- `xlsx` 0.18.5 (última no npm) tem avisos conhecidos de leitura de planilha (prototype pollution, ReDoS). Aqui só
  **escrevemos** a partir de dados do nosso servidor; nenhum arquivo de terceiro é lido por ela. Se aparecer leitura
  de planilha, a biblioteca é revista antes.
- Volta atrás: tirar o componente `baixar-memoria.tsx` e as quatro dependências.
