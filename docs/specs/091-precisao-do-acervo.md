# 091 — Precisão da busca no acervo do Caco (IDs do ClickUp)

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)

## Definição do dono

- **Quem usa:** a equipe que pergunta ao Caco.
- **Por quê (18/12/2026):** "A auditoria confirmou 251 arquivos indexados, sem falhas ou pendências [...] buscas pelos
  IDs 17tkhj545cb, 86adx58y4, 86akgu78y. A ferramenta consultar_acervo não localizou nenhum dos três. [...] ler_documento
  [...] encontrou todos os registros". "Não precisamos reconstruir o RAG."
- **Itens:** 1 busca exata pelo ID do ClickUp; 2 busca híbrida textual + semântica; 3 fragmentação respeitando a tarefa
  e os comentários; 4 fragmentos ligados ao ID da tarefa; 5 fontes = documentos efetivamente consultados; 6 ligar os
  573 registros do JSON histórico do NM One ao RAG; 7 anexos armazenados e recuperados por inteiro; 8 credenciais
  residuais e isolamento interno/externo.

## Causa achada (código, 18/12/2026)

A busca já é híbrida (vetor + `tsvector`, RRF), mas o trecho achado por palavra recebe a nota do cosseno e é cortado
pelo limiar 0,40 (`conhecimento/conhecimento.go:79`). Um ID não tem significado: cosseno baixo, trecho descartado.
A fragmentação é por parágrafo, 1.500 caracteres, sem olhar a tarefa (`conhecimento/trechos.go`).

## Comportamento esperado

1. **ID exato.** Pergunta com termo no formato de ID do ClickUp (letras minúsculas e dígitos, 7 a 12, com ao menos um
   dígito e uma letra) busca primeiro o termo literal no texto e no `tarefa_id` dos trechos; o que achar entra no topo,
   sem limiar.
2. **Híbrida de verdade.** Trecho achado por palavra entra pela posição no RRF, não pelo cosseno; o limiar só corta o
   que veio apenas da busca por significado.
3. **Fragmento por tarefa.** Markdown importado do ClickUp é dividido nos títulos de tarefa: cada fragmento traz o
   título e o ID da tarefa no início, e os comentários ficam com a tarefa deles; tarefa longa vira mais de um fragmento,
   todos com o mesmo cabeçalho.
4. **`tarefa_id` no trecho** (coluna nova) e na resposta.
5. **Fontes.** O rodapé "Fontes consultadas" (spec 089) passa a trazer o ID da tarefa quando houver.
6. **Ligação com o NM One.** Trecho com `tarefa_id` que bate com `clicknm_importacoes`/tarefa importada mostra o link da
   tarefa no NM (`/tarefas/<id>`).
7. **Anexos.** Conferir que o anexo listado no Markdown vira fonte e é lido por inteiro por `ler_documento`; o que não
   for, aparece na auditoria (spec 089) com o motivo.
8. **Credenciais e isolamento.** Ferramenta `auditar_acervo` do Caco: quantos trechos ainda têm padrão de credencial
   (nunca o valor), quantas fontes internas estão ligadas a agente externo (tem de ser 0). Os trechos com credencial
   passam a ser gravados já mascarados na indexação.
9. **Reindexar** as fontes do Drive para aplicar 3, 4 e 8, sem duplicar (hash e versão).

## Dados

Migration 0221, módulo conhecimento: `trechos_conhecimento.tarefa_id text` + índice `(tenant_id, tarefa_id)`.

## Agente integrado

Agentic Feature: `consultar_acervo` passa a achar por ID; `auditar_acervo` (só leitura). Teste: busca por
"86adx58y4" acha o trecho da tarefa mesmo com cosseno baixo.

## Correção e validação (Thiago, 19/12/2026)

"Alguns fragmentos terminam com o ID da tarefa seguinte, além de apresentarem cabeçalhos repetidos. A quantidade de
partes também mudou de 49 para 55. [...] comparar o Markdown bruto do Drive com os fragmentos armazenados no PostgreSQL
e verificar se cada fragmento possui o ID correto [...] de forma automatizada em todo o acervo [...] garantir que
informações de clientes diferentes não sejam associadas incorretamente."

- Cabeçalho repetido é esperado (tarefa longa repete `[Tarefa <id>] título` em cada parte); mais partes também.
- **Defeito:** subtarefa com título abaixo do nível da primeira tarefa e o ID na linha de baixo ("ID: …") ficava dentro
  da tarefa anterior. Correção: ID rotulado ("ID:", "**ID:**", "id: `…`") ou no próprio título abre tarefa em qualquer
  nível; link, `(id)` e `[id]` só no nível da primeira tarefa ou acima. Fragmentador passa a 3 e o acervo refragmenta.
- **Validação automática** (ferramenta `validar_fragmentos` do Caco, só leitura), para cada fonte com tarefas: o ID do
  cabeçalho bate com `tarefa_id`; o texto do fragmento existe no original da fonte; nenhum fragmento traz o ID rotulado
  de outra tarefa (mistura de tarefas, e portanto de clientes); toda tarefa rotulada do original tem fragmento. Devolve o
  resumo do acervo e até 50 problemas (fonte, parte, tarefa, IDs estranhos, última linha mascarada), nunca credencial.
