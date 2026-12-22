# Spec 094 — anexo de design dos cálculos

- **Status:** aprovada pelo Thiago (ordem de 22/12/2026: "Começar o design", depois das 4 etapas técnicas)
- **Regras:** `.claude/rules/telas.md` (paleta de 5 azuis, laranja pastel só para fonte oficial/atalho), `.interface-design/system.md`.
- **Não muda:** contrato, motores, cálculo, nomes de campo. Só aparência, organização e texto de interface.

## Quem usa e para quê

Advogado ou assistente do escritório, no computador, montando a memória de cálculo que vai anexada ao processo.
Precisa: achar o tipo rápido, preencher sem se perder num formulário longo (o trabalhista tem dezenas de campos),
conferir o resultado antes de protocolar e baixar um documento que o juiz e o contador da outra parte leem sem estranhar.

## 1. Início de Cálculos

- Some o cartão de texto por aba. A página abre num **catálogo denso por área** (Previdenciário, Cível, Família,
  Trabalhista, Criminal): uma linha por tipo, com nome, o que calcula em uma linha e, quando houver, a marca
  "em conferência" (âmbar, com texto). Clique na linha abre a planilha do tipo.
- Abaixo, **Cálculos recentes**: processo, cliente, tipo, total (R$, à direita, `tabular-nums`), data, e as ações de baixar.
  Vazio: "Nenhum cálculo feito ainda".
- A calculadora de prazos e as telas antigas continuam acessíveis (nada perde função).

## 2. Formulário (barema)

- Computador: duas colunas. À esquerda o formulário em **seções numeradas** (1 Processo, 2 Contrato, 3 Pedidos,
  4 Liquidação, 5 Observações — os grupos que o catálogo do tipo devolve, na ordem dele), título de seção em
  Royal Deep Blue, divisor fino, sem cartão dentro de cartão. À direita um **painel fixo** (sticky): tipo, processo
  escolhido, lista das seções com o que falta preencher (obrigatórios vazios) e o botão "Calcular".
- Celular: uma coluna; barra fixa no rodapé com "Calcular" e quantos obrigatórios faltam.
- Pedido ligado abre o bloco embaixo, recuado com linha fina Electric Blue à esquerda.
- Erro 422 aparece no campo e a seção dele vira "falta corrigir" no painel; o foco vai ao campo.

## 3. Resultado na tela

- Faixa de cabeçalho: título do tipo, processo e cliente, data base e versão das regras; à direita as ações
  (Baixar PDF, Baixar Word, Baixar Excel, Refazer).
- Avisos uma vez só, num bloco âmbar com texto.
- **Total** em destaque (número grande Royal Deep Blue sobre Ice Blue 15%); os demais itens do resumo numa grade
  de rótulo e valor.
- Tabelas: cabeçalho fixo, números à direita, zebra muito leve, linha de total em negrito com fundo Ice Blue,
  linha prescrita em cinza com a palavra "prescrita", rolagem dentro do bloco com a primeira coluna parada.
- **Critérios adotados** como tabela de três colunas (Critério, Escolha, Fonte); link de fonte oficial no laranja pastel.

## 4. Documento (Word e PDF)

- Mantém o timbrado e o rodapé numerado do escritório (pacote das minutas).
- Bloco de título: "Memória de cálculo" e o nome do tipo; grade de identificação em duas colunas (Processo, Vara,
  autor/reclamante, réu/reclamada, Data base, Calculado em, Versão das regras) — só o que veio preenchido.
- Quadro-resumo com o total destacado; tabelas com cabeçalho Royal Deep Blue e texto branco, zebra Ice Blue clara,
  bordas finas cinza, total em negrito com borda superior, colunas numéricas à direita, cabeçalho repetido a cada página,
  linha que não quebra entre páginas; tabela larga em página paisagem.
- Critérios adotados (Critério, Escolha, Fonte), índices usados e avisos no fim; nenhum selo "IA".

## 5. Excel

- Aba Resumo com identificação e resumo; uma aba por tabela.
- Cabeçalho Royal Deep Blue com texto branco, painel congelado na linha do cabeçalho e na primeira coluna, filtro,
  largura de coluna pelo conteúdo, formato R$ (`"R$" #.##0,00`), data dd/mm/aaaa, percentual e fator com as casas do motor,
  linha de total em negrito; aba Critérios. Os valores continuam os gravados (sem fórmula que possa divergir do motor).

## Critérios de aceitação

1. Nenhum campo, tipo, valor ou função some; os testes de calculos continuam passando.
2. Claro e escuro, computador (1280) e celular (390) conferidos em screenshot.
3. `scripts/unslop-scan.py web/src` (se existir) sem achado alto.
4. PDF de exemplo renderizado e olhado página por página; Excel aberto e conferido.
