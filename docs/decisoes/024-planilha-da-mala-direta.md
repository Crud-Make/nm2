# 024 — Planilha da mala direta e da análise em lote

- **Status:** proposta da orquestradora (spec 056, A DEFINIR 5 aprovado: "CSV e XLSX; até 200 linhas; campos `{{coluna}}`
  sem IA"); o Thiago aprovou a 056 com essa proposta e pediu a F em 06/11/2026 ("termina a F+G antes")
- **Contexto:** a mala direta (spec 056, item 27) lê uma planilha CSV ou XLSX; a análise em lote (item 26) exporta a tabela
  em planilha. Nada no NM 2.0 lê ou escreve planilha; é peça nova (AGENTS.md, princípio 7).

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Ler CSV | `encoding/csv` da biblioteca padrão; separador detectado na 1ª linha (`;`, `,` ou tab, o que aparecer mais); BOM UTF-8 tirado; Windows-1252 convertido quando não é UTF-8 válido (como o link da C1) | Dependência de CSV |
| Ler XLSX | `archive/zip` + `encoding/xml` da biblioteca padrão: `xl/workbook.xml` → 1ª aba → `xl/worksheets/sheetN.xml`, com `xl/sharedStrings.xml` e células `inlineStr`; número e data saem como o texto gravado na célula (sem formatar); fórmula vale o último valor salvo (`<v>`) | `excelize` ou outra biblioteca: dependência grande para ler texto de uma aba |
| Limites | arquivo até 2 MB; zip com no máximo 50 MB descompactados no total e 20 MB por parte (zip bomb); até 200 linhas e 50 colunas; célula até 500 caracteres (cortada) | Sem limite |
| Cabeçalho | 1ª linha não vazia = nomes das colunas, sem espaço nas pontas; nome vazio ou repetido (ignorando maiúscula e acento) → 422 | Adivinhar cabeçalho |
| Campos | `{{coluna}}` no texto do .docx do modelo, comparado sem maiúscula e sem acento; trocado pelo mesmo editor de `w:t` do Molde (056-B2), que preserva a formatação e cruza os runs; campo que o editor não troca com segurança, ou coluna que não existe na planilha → a linha sai com erro (cenário 36), as outras seguem | IA para trocar campo (fica para depois, A DEFINIR 5) |
| Exportar | análise em lote → CSV UTF-8 com BOM e `;` (abre no Excel em pt-BR); mala direta → .zip (`archive/zip`) com um .docx por linha | Escrever XLSX |
| Fórmula no CSV exportado | célula que começa com `=`, `+`, `-`, `@`, tab ou CR ganha `'` na frente (injeção de fórmula, OWASP CSV Injection) | Exportar cru |

## Consequências

- Sem dependência nova.
- A planilha fica em `arquivos_minuta` (`tipo = planilha`), deduplicada por sha256 como os outros arquivos.
- Voltar atrás: tirar o `tipo = mala_direta` do pedido; a planilha guardada não é usada por mais nada.
