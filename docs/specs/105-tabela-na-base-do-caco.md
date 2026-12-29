# 105 — Tabela na base do Caco: o valor nunca se separa do nome

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); pedido de 28/12/2026: "vamos finalizar essa lista"
- **Continua:** 022 (base), 091 (precisão). Fase 2.3 da skill `caco-7`.

## Definição do dono

- **Quem usa:** a equipe que pergunta ao Caco sobre algo que está numa tabela.
- **Por quê:** "Precisamos avaliar [...] relevância dos resultados e qualidade da indexação."
- **O que a pessoa vê:** o valor certo do item certo; se a tabela não pôde ser lida, o Caco diz isso em vez de arriscar um valor.

## Problema (28/12/2026)

Numa tabela em PDF, o texto saiu com a coluna de valores num bloco e sem o nome dos itens. O trecho só com valores é achado pela
busca e o Caco pode ligar o valor ao item errado. Em tabela longa, o corte por tamanho separa a linha do cabeçalho e do título.

## Comportamento esperado

1. Dado PDF com tabela, então cada linha da tabela vira uma linha de texto com o nome e os valores juntos, na ordem da página.
2. Dado texto corrido em colunas ou parágrafos, então a leitura continua como era: frase não se mistura com a da coluna do lado.
3. Dado PDF em que os nomes não estão no texto (são imagem ou desenho), então a página é lida pela leitura de imagem que já existe;
   sem ela, a fonte fica marcada como lida em parte, com o motivo na tela, e o trecho só de valores não entra na busca.
4. Dada tabela (Markdown, CSV, planilha ou a do PDF) maior que um trecho, então cada trecho começa com o título da seção e o cabeçalho
   da tabela, e nenhuma linha é cortada no meio.
5. As fontes prontas que têm tabela são refeitas sozinhas pelo caminho que já existe, aos poucos, e respondem pela versão antiga até
   a nova ficar pronta. Fonte sem tabela não gasta embedding de novo.
   Nessa refeita automática, só página do material institucional (spec 103) vai à leitura de imagem; o resto espera alguém pedir
   "Indexar de novo". O institucional é refeito primeiro.
6. Documento de tarefas do ClickUp segue com o corte próprio dele.

## Agente integrado

Sem ferramenta nova: melhora o que o Caco já lê.

## Fora do escopo

Reordenar os resultados: só entra se a bateria mostrar o trecho certo fora do topo.
