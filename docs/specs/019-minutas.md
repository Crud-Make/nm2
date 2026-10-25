# 019 — MinutoNM: o NM 2.0 escreve a peça a partir do caso, no lugar do MinutaIA

- **Status:** aprovada pelo Thiago em 25/10/2026 ("aporvado", com os padrões propostos nos `A DEFINIR`)

## Definição do dono

- **Quem usa:** os advogados do escritório.
- **Por quê:** o Thiago (25/10/2026): "ele paga esse valor de 140 ai pra usar essas coisas vamos incrementar aqui
  tudas as funcoes". O escritório paga o MinutaIA (jAI, cobrança "MINUTAIAJAI", plano Individual I, R$ 140/mês,
  100 minutas) e quer cancelar.
- **A ideia:** o que o plano entrega passa a existir no NM 2.0, ligado ao cliente que já conversa pelo WhatsApp.
- **O que a pessoa vê:** item "MinutoNM" no menu lateral, num grupo novo **Jurídico** (spec 014; Thiago, 25/10/2026: "no grupo jurídico e a aba fica"), e aba "MinutoNM" na ficha do cliente com as minutas dele.
- **Nome:** MinutoNM (Thiago, 25/10/2026: "troque o nome pra minutonm"); o documento gerado continua sendo "minuta".
- **Que peças o escritório gera hoje:** não informado; o escritório sobe os próprios modelos (item 3), nenhum vem pronto.

## Problema

O advogado copia os fatos da conversa e os documentos do cliente para outro sistema pago, que não conhece o caso,
para receber a minuta. Fonte das funções: `minutaia.com.br` e `minutaia.com.br/lancamento` (lidos em 25/10/2026);
o MinutaIA não tem API pública (`jai.com.br`), então integrar não é possível, só substituir.

## Comportamento esperado

Funções do plano Individual I trazidas como padrão proposto (o Thiago corta o que não quiser):

1. **Contexto sai do caso** (MinutaIA: "Contexto + Modelo = Minuta"). **Dado** um cliente com conversa e documentos,
   **quando** o advogado pede uma minuta, **então** o contexto já vem montado da ficha, do resumo da conversa e dos
   anexos; ninguém copia e cola.
2. **Processo inteiro** (MinutaIA: "Processamento Completo", até 6 mil páginas). **Dado** um PDF do processo anexado,
   **quando** a minuta é pedida, **então** o texto é extraído (OCR se for imagem) e usado; PDF acima do limite
   (2.000 páginas) avisa e não gera pela metade.
3. **Modelos do escritório.** **Dado** peças antigas enviadas como modelo (`.docx`/PDF), **quando** a minuta usa um
   modelo, **então** segue a estrutura dele (seções, pedidos, fecho).
4. **Estilo do advogado** (MinutaIA: "Aprendizado de Estilo"). **Dado** ao menos 3 peças do advogado, **quando** ele
   gera, **então** o texto segue o vocabulário e a forma dele; sem peças, estilo neutro, dito na tela.
5. **Habilidades legíveis** (MinutaIA: "Habilidades"). **Dado** uma geração, **então** a tela mostra quais orientações
   (do escritório ou do modelo de peça) entraram; o escritório escreve e edita as suas.
6. **Citação nunca inventada** (MinutaIA confere em 91 tribunais; o NM 2.0 não tem base de jurisprudência).
   **Dado** uma minuta, **então** só cita lei, súmula ou julgado que veio do usuário ou do modelo; o resto vira marcação
   `[CONFERIR: tema]` para o advogado pesquisar (JurisprudênciaIA da jAI é gratuita).
7. **Anonimização antes da IA** (MinutaIA: "tarja-1"). **Dado** o contexto, **quando** sai para o provedor de IA
   (decisão 010), **então** nome, CPF, RG, endereço, telefone e e-mail viram `[NOME_0001]` etc. no servidor do NM 2.0,
   e voltam ao texto real na resposta. Processo em segredo de justiça: `A DEFINIR`.
8. **Editor** (MinutaIA: "novo editor"). A minuta abre num editor com timbrado do escritório, histórico de versões e
   exportação para `.docx` e PDF.
9. **Geração em lote em etapas** (MinutaIA: "Geração em Lote"). **Dado** vários clientes com o mesmo pedido,
   **quando** o advogado aprova a minuta do primeiro, **então** ela vira molde dos demais.
10. **Cota e custo.** Cada geração grava tokens e custo (decisão 010); limite por mês `A DEFINIR` (padrão: sem limite,
    só medido).
11. **Zero trabalho manual** (`rules/produto.md`). **Dado** um lead que vira cliente com tipo de caso conhecido,
    **quando** o agente fecha o atendimento (spec 018), **então** a minuta inicial já fica pronta para revisão,
    sem ninguém pedir. Gerar é também ferramenta do agente (`x-agente`, decisão 007).

Cenários de falha (padrão proposto):
- **Provedor fora ou sem chave:** a minuta fica "não gerada" com o motivo e o botão de tentar de novo; aviso na Central (spec 013).
- **Repetição:** pedir duas vezes a mesma minuta não gera duas (chave de idempotência por pedido).
- **PDF ilegível ou protegido:** avisa qual arquivo e não gera com contexto faltando.
- **Falha parcial no lote:** os que geraram ficam; os que falharam mostram o motivo e podem ser refeitos.

## Fora do escopo

- **Extensão para o tribunal** (MinutaIA Conecta: PJe, eproc, e-SAJ…): um conector por tribunal, manutenção contínua.
- **Busca e conferência de jurisprudência** em tribunais: sem base própria; fica a JurisprudênciaIA gratuita.
- **Recursos do plano PRO** (monitorar processo, jurimetria, pesquisa profunda, revisão por vários modelos, extensão
  para Word): o escritório não paga por eles hoje.
- **Prints do processo como imagem na peça:** fase seguinte, se o Thiago quiser.
- **Transcrição de audiência** (TranscreveIA): outro produto.

## Dados

`A DEFINIR` com o `agente-banco` depois do aprovado. Padrão proposto, módulo `minutas`: `modelos_de_peca`,
`habilidades`, `minutas` (com versões) e `pedidos_de_minuta` (idempotência, estado, custo), todas com `tenant_id`
primeiro no índice; arquivos pela decisão 008.

## API

`A DEFINIR` no contrato depois do aprovado (gerar, listar, versões, exportar, modelos, habilidades, lote), com
`x-agente` em gerar.

## Riscos

- Peça errada assinada sem revisão: a minuta nasce como "rascunho para revisão" e nunca é enviada sozinha ao cliente.
- Dado pessoal no provedor de IA: anonimização (item 7) e termos da decisão 010.
- Tamanho: a feature é grande; padrão proposto é entregar em 3 partes — (a) itens 1, 2, 3, 6, 7, 8 e 10;
  (b) 4, 5 e 9; (c) 11.
- Voltar atrás: o escritório mantém o MinutaIA até a parte (a) estar em uso.

## Valor e medição

- **Loop de valor:** cliente fecha → contexto pronto → minuta gerada → advogado revisa e exporta → peça protocolada.
- **Hipótese:** se a minuta nasce do caso que já está no NM 2.0, o advogado deixa de copiar dados para outro sistema e
  o escritório cancela os R$ 140/mês.
- **Métrica principal:** minutas exportadas por mês (comparar com as 100 do plano).
- **Métricas de proteção:** minutas descartadas sem exportar; tempo entre gerar e exportar; custo por minuta.
- **Eventos (sem dado pessoal):** `minuta.pedida.v1`, `minuta.gerada.v1`, `minuta.exportada.v1`, `minuta.descartada.v1`.
- **Linha de base:** primeira medição.
- **Comparar em:** 30 dias de uso → cancelar o MinutaIA, ajustar ou remover.

## Como medir

Minutas exportadas e custo por minuta no mês, contra os R$ 140 e as 100 minutas do plano.
