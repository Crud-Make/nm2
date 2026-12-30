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

## Busca exata por ID, deduplicação e prova no backend (Thiago, 19/12/2026, 2ª rodada)

"as seis tarefas foram localizadas e o teste com ID fictício não gerou resposta inventada. Entretanto, ainda apareceram
fragmentos de tarefas vizinhas e possíveis duplicidades entre as fontes ClickUp e Drive. Precisamos garantir que, quando
a consulta for por ID, o sistema utilize um filtro exato pelo ID nos metadados do PostgreSQL, e não exclusivamente busca
por similaridade vetorial. Confirme também a deduplicação dos conteúdos e o isolamento dos fragmentos por tarefa. A
validação precisa ocorrer diretamente no backend, pois o CACO não consegue comprovar esses aspectos apenas pelas respostas."
Thiago: "Não vibe code".

**Causa no código (conferida):** a busca por ID fazia `conteudo ILIKE '%<id>%'` (`queries.sql`, `BuscarTrechosLiteral`),
que também acha a parte da tarefa vizinha que cita ou termina com o ID; depois completava a resposta com a busca por
significado (`comLiterais`), trazendo mais vizinhos. A deduplicação comparava o texto exato do trecho.

1. **Busca por ID exata.** Pergunta com ID do ClickUp: `WHERE tarefa_id = ANY(ids)` (índice `(tenant_id, tarefa_id)`
   da 0221), sem embedding e sem busca por significado. Volta só o que é da tarefa, por fonte e parte, até 30 trechos.
   Nenhum trecho com aquele `tarefa_id`: o termo pode não ser ID de tarefa ("covid19", parte de e-mail), então roda a
   busca normal, com os trechos que citam o termo no topo marcados como menção (comportamento anterior; o atendimento
   externo não perde a busca por um falso positivo).
2. **Deduplicação por conteúdo normalizado** (sem o cabeçalho, sem espaços, minúsculas) no resultado de toda busca, e
   não pelo texto exato; o mesmo texto em duas fontes volta uma vez.
3. **Prova no backend, sem o Caco:**
   - `GET /v1/conhecimento/tarefas/{tarefa}`: lê direto do PostgreSQL todos os trechos ativos com aquele `tarefa_id`
     (fonte, parte, título do cabeçalho, primeira e última linha mascaradas, IDs de outras tarefas citados), a tarefa
     importada no NM com o mesmo ID (título e link), as menções em trechos de outras tarefas e os problemas.
   - `GET /v1/conhecimento/validacao?arquivo=`: a validação da rodada anterior mais duplicidades (tarefa em mais de uma
     fonte, trecho repetido entre fontes) e a conferência do título: o título do cabeçalho de cada tarefa tem de ser o
     título da tarefa importada do ClickUp com o mesmo ID (`importacoes_mapa`). Essa conferência não depende do formato
     do Markdown: o JSON do ClickUp é o gabarito.
   - Tela em Conexões > acervo: "Validar acervo" e "Conferir tarefa por ID", com esses dois resultados.
4. **Testes no servidor** provam: pergunta com ID só devolve trechos daquele `tarefa_id`; trecho vizinho que cita o ID
   não volta como trecho da tarefa; mesmo conteúdo em duas fontes volta uma vez; título diferente do importado vira
   problema; tenant isolado.

Agente integrado: `consultar_acervo` usa o filtro exato (1 e 2); `validar_fragmentos` devolve o relatório de 3.

## Recuperação estruturada por ID (equipe, 19/12/2026, 3ª rodada)

Pedido: busca exata pelo ID no PostgreSQL; cada trecho ligado ao ID da sua tarefa, sem comentário ou anexo de tarefa
vizinha; sem duplicidade entre Drive e ClickUp; comentários completos de uma tarefa; metadados (ID, título, espaço,
lista, status, comentários, anexos, link original); ferramenta de consulta estruturada por ID para o Caco, com a busca
semântica mantida para pesquisa ampla; credencial removida antes da indexação. "Não precisamos reconstruir o RAG."

**Causa encontrada (com prova):** o formato do export do ClickUp já está no repo (spec 077,
`controladoria/clickup_ler.go:21`, exemplo em `clickup_ler_test.go:5`): cada tarefa começa com
`<!-- registro-clickup:<ID> -->`, depois `#### Título`, `**Status:**`, `**Prioridade:**`, `**Prazo:**`,
`**Descrição original**` e `Comentário · data · autor`. O corte da spec 091 (fragmentadores 2 e 3) ignora o marcador:
com o exemplo do repo, as duas tarefas caem no mesmo fragmento, sem `tarefa_id`, e o marcador da tarefa seguinte fica no
fim do fragmento da anterior. É o defeito relatado.

1. **Corte pelo marcador (fragmentador 4).** Arquivo com `registro-clickup`: o limite da tarefa é o marcador, a mesma
   regra do `LerClickUp` (spec 077); nada de título ou "ID:". O texto antes do primeiro marcador ("# Lista: …") é
   fragmento sem tarefa, e o nome da lista vai na segunda linha do cabeçalho de cada tarefa. O marcador sai do conteúdo
   (o ID fica no cabeçalho e no `tarefa_id`). Arquivo sem marcador segue o corte atual. O acervo refragmenta sozinho.
2. **Validação pelo marcador.** O validador e o raio-X usam o marcador como gabarito: trecho com marcador de outra
   tarefa é `id_de_outra_tarefa`; toda tarefa marcada no original precisa de trecho.
3. **Ferramenta `ver_tarefa_clickup {id}` do Caco**, determinística, sem embedding:
   - da tarefa importada no NM (`importacoes_mapa` → `tarefas`): título, status, prazo, prioridade, espaço, pasta, lista,
     responsáveis, todos os comentários em ordem, anexos e o histórico gravado no NM;
   - do acervo: todos os trechos com aquele `tarefa_id`, juntos em ordem e sem a sobreposição, com o registro lido pelo
     `LerClickUp` (título, status, prioridade, prazo, descrição e todos os comentários) e o caminho do arquivo no Drive;
   - uma tarefa = um registro: o mesmo texto em duas fontes aparece uma vez, com as duas fontes listadas;
   - link original `https://app.clickup.com/t/<id>` e link da tarefa no NM;
   - todo texto sai mascarado; ID que não existe: "não encontrada", nunca inventado.
   A busca semântica (`consultar_acervo`) continua para pesquisa ampla; pergunta por ID usa o filtro exato.
4. **Histórico de status do ClickUp:** desde a spec 102, cenário 14, o importador grava por quais status a tarefa passou, com a data do
   ClickUp e sem autor. Sem nenhuma passagem (recurso desligado lá), a ferramenta diz isso em vez de inventar.
5. **Credenciais:** já são trocadas antes de fragmentar e embedar (`indexar.go:89`), e o `ler_documento` só lê trechos
   (`drive/ler_documento.go:192`). O dado operacional da tarefa no NM e o arquivo no Drive não são alterados; a
   ferramenta nova mascara na saída. Limite: a máscara é por padrão (`mascarar.go:15,26`, "senha/token/chave/pin: valor").
