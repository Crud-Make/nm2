# 100 — Importação do ClickUp ligada à pasta do cliente

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); pedido de 21/12/2026
- **Base:** spec 055-K (importador do ClickUp pela API, `importacoes` e `importacoes_mapa`), 077 (pasta do cliente
  central: `clientes`, `anexos_cliente`, `fontes_conhecimento.cliente_id`), 092 (segurança do Caco), decisão 003
  (idempotência), 007 (`x-agente`).
- **Reaproveita sem reconstruir:** o job `tarefa.importar_clickup` e as suas fases; `importacoes_mapa`; as tabelas
  `tarefas`, `tarefas_comentarios` e `tarefas_anexos`, todas com `midias`; `anexos_cliente` e a deduplicação por hash
  (0202); `pastaExistente`, `CriarPasta` e `ErrPastaHomonima` (controladoria); e `Memoria.EnviarDoCliente`
  (conhecimento).

## Definição do dono

- **Quem usa:** a equipe interna, ao abrir a pasta de um cliente; e o Caco, quando consulta o histórico do cliente.
- **Por quê:** "abrir a pasta de determinado cliente no NM One e encontrar todo o histórico e os documentos
  correspondentes que estavam no ClickUp, inclusive para consulta pelo CACO" (Thiago, 21/12/2026).
- **A ideia:** "vincular automaticamente as tarefas, documentos e anexos importados às respectivas pastas dos
  clientes [...] Aproveite integralmente o importador existente. Não reconstrua o que já funciona. Preserve os nomes
  originais, evite duplicidades e não associe documentos a clientes quando houver dúvida sobre sua identidade.
  Apresente também uma solução para os anexos superiores a 25 MB e os Docs do ClickUp."
- **Sigilo:** "Não autorizo, neste momento, o envio de dados reais de clientes ao modelo externo." Por isso a cópia do
  histórico para a memória do Caco (que calcula vetores na OpenAI) fica **desligada por padrão**. Ela só é ligada por
  uma escolha explícita na tela, quando o fundador autorizar.
- **O que a pessoa vê:**
  - Na pasta do cliente: as tarefas vindas do ClickUp, cada uma com os seus comentários e histórico, e os anexos e Docs
    como documentos da pasta, com os nomes originais.
  - No relatório da importação: quantas tarefas foram ligadas e por qual regra, e a lista das que ficaram sem cliente,
    com o motivo.

## Problema

- O importador 055-K traz o workspace inteiro para o ClickNM, mas grava `tarefas.cliente_id` nulo e deixa os anexos só
  em `tarefas_anexos` (`clicknm_importar_anexos.go:90-99`, `queries.sql:2114`). A pasta do cliente fica vazia.
- O importador por arquivo da 077 liga à pasta, mas recebe o pacote de um cliente por vez e não traz anexos nem
  checklists.
- Números do ClickUp em 21/12/2026: 29 espaços, 229 listas, 580 tarefas e 6.622 comentários. Pelo inventário de 18/12,
  são 5.011 anexos, com cerca de 19 GB.
- Anexos acima de 25 MB viram falha no relatório (`clickup/clickup.go:19`), embora `midias` aceite até 100 MB
  (`midia/midia.go:7`).
- Docs do ClickUp não são importados.

## Comportamento esperado

### A. Fase nova "vinculos" no job (depois de `metas`)

1. A fase percorre as tarefas do mapa (`importacoes_mapa`, fonte `clickup`, tipo `tarefa`) do escritório, também as que não
   mudaram no ClickUp, e só mexe no que é da rodada (junção com a spec 102, 28/12/2026):
   - Com espaços escolhidos, só as tarefas desses espaços; sem escolha, as de todos.
   - Nunca a tarefa que a rodada deixou de fora: a que tem bloqueio em `importacoes_bloqueios` desta importação, por ela
     mesma, pela tarefa de cima, pela lista, pela pasta ou pelo espaço. Ela não é ligada, não passa o cliente às subtarefas,
     não cria pasta, não leva anexo e não vai à memória do Caco. Aberta de novo no ClickUp, é ligada na rodada seguinte.
   - A tarefa em conflito pode ser ligada: o cliente não é campo comparado, e gravá-lo não conta como mudança no NM.
   - Enquanto a prévia espera a confirmação (`aguardando`), a fase não roda: nada é ligado, criado, anexado nem memorizado.

   Para cada tarefa com `cliente_id` nulo, procura o cliente na ordem abaixo, entre os clientes não arquivados; o que está
   sem `processamento_autorizado` também é procurado, mas nunca ligado (item 19):
   1. **Documento:** um CPF (11 dígitos) ou CNPJ (14 dígitos), formatado ou não, no nome, na descrição ou num campo
      personalizado de texto da tarefa, igual ao `cpf_cnpj` de **exatamente um** cliente. CPF e CNPJ têm o dígito
      verificador conferido; número inválido é ignorado.
   2. **Nome da tarefa:** o nome normalizado (sem acento, minúsculo, espaços simples), com pelo menos 2 palavras,
      **igual** ao nome normalizado de exatamente um cliente.
   3. **Nome da lista:** a mesma regra do item 2, aplicada ao nome da lista dona da tarefa.
   4. **Tarefa pai:** a subtarefa herda o cliente da tarefa pai já ligada.
2. **Dúvida não liga.** Se a regra acha dois ou mais clientes, ou documento e nome apontam clientes diferentes, a
   tarefa fica sem cliente. Ela entra no relatório com o motivo ("2 clientes com o mesmo nome", "documento e nome
   apontam clientes diferentes") e com o número de candidatos. O relatório não traz o nome dos candidatos.
3. **Pasta nova só pelo tipo Cliente.**
   - Tarefa do tipo de tarefa do ClickUp chamado "Cliente" ou "Client", sem cliente achado, com nome de 2 ou mais
     palavras e sem homônimo: cria a pasta pelo `CriarPasta` da controladoria, com o nome original da tarefa. A pasta
     nasce com origem `importacao` e entra no relatório como `pastaCriada`.
   - Se houver homônimo, vale `ErrPastaHomonima`: não cria e a tarefa vai para o relatório.
4. **Nunca sobrescreve.** A fase só liga tarefa com `cliente_id` nulo. Tarefa ligada à mão ou pelo Caco fica como
   está.
5. **Anexos vão para a pasta.**
   - Cada anexo da tarefa ligada (`tarefas_anexos`, inclusive os de comentário) ganha uma linha em `anexos_cliente`
     com o **mesmo `midia_id`** (sem copiar bytes), `origem = 'importacao'`, o nome original e `hash_arquivo` igual ao
     `midias.sha256`.
   - O mesmo hash na mesma pasta não duplica (índice único da 0202). O mesmo arquivo em duas tarefas do cliente fica
     uma vez só.
   - A tarefa e a pasta dividem o arquivo: apagar o anexo de um lado o deixa para o outro; apagado dos dois, ele sai.
   - O anexo de tarefa em espaço fechado no NM fica só na tarefa (parte E). Como todo espaço importado nasce fechado, na
     primeira rodada nenhum anexo vai à pasta.
6. **Histórico na pasta.** Comentários e histórico já pertencem à tarefa, e a pasta os mostra pela própria tarefa
   (`tarefas.cliente_id`). Nada é copiado.
7. **Memória do Caco, só com autorização.**
   - Com `indexarNoCaco = true` na importação e o cliente com `processamento_autorizado`, a fase manda à memória do
     cliente (`EnviarDoCliente`, com `cliente_id`):
     - cada anexo legível;
     - um texto por tarefa, com nome, lista, status, datas, descrição e comentários com autor e data. O nome é
       `ClickUp · <lista> / <tarefa>`, e repetir gera nova versão, sem duplicar.
   - Com `indexarNoCaco = false`, que é o padrão, nada vai para a memória. O Caco consulta a pasta pelas ferramentas
     que já leem tarefas e anexos do cliente.
   - O job que lê sozinho o documento novo da pasta e manda o texto ao modelo (084) segue a mesma autorização: o anexo de
     tarefa e o Doc só entram nele se já estão na memória do cliente. O que o Caco guardou e a mídia de conversa seguem
     como antes.
8. **Idempotente e retomável.**
   - Rodar de novo (`retomarImportacao` numa importação concluída) refaz a fase e liga o que antes estava em dúvida,
     se a pasta certa tiver sido criada ou corrigida nesse meio-tempo.
   - O cursor grava a última tarefa processada. Se o job cair, retoma dali.

### B. Docs do ClickUp (fase nova "docs", depois de "vinculos")

9. Lê os Docs do workspace pela API v3 do ClickUp: `GET /api/v3/workspaces/{id}/docs` e as páginas de cada Doc, com o
   conteúdo em markdown. O endereço e a forma da resposta saem da documentação oficial em developer.clickup.com,
   consultada antes de escrever. Só são lidas as páginas do Doc cujo lugar no ClickUp pode entrar (spec 102, cenários 2 e 9).
10. Cada página vira um arquivo `.md` (`text/plain`) com o nome original `<Doc> · <página>`, guardado em `midias` e no
    mapa (tipos novos `doc` e `pagina_doc`, para não duplicar). Página sem texto não vira arquivo.
11. **Destino de cada página:**
    - Doc cujo pai (lista, pasta ou tarefa) pertence a um único cliente ligado: a página vai para `anexos_cliente`
      daquele cliente.
    - Doc de espaço, ou de lista sem cliente: fica guardado e entra no relatório como "doc sem cliente". Não vai para
      pasta nenhuma, até o lugar dele ganhar um cliente só: aí a rodada seguinte o leva.
    - Doc solto no workspace: não há como saber se é privado. Não é lido nem guardado, só conta como "doc sem cliente".
    - A memória do Caco só recebe a página com `indexarNoCaco = true`: com cliente, na memória do cliente; sem cliente,
      como material interno.
12. Uma página que muda no ClickUp é atualizada na próxima rodada pelo mapa: o mesmo id externo sobrescreve, sem
    duplicar.
    - Na pasta do cliente, o conteúdo novo entra no mesmo arquivo: as ligações dele (item do barema, cálculo) continuam, e
      o histórico da pasta registra quantos foram atualizados. A versão velha sai de `midias`, se nada mais a usa.
    - O nome acompanha o do ClickUp só enquanto ninguém o mudou no NM.
    - Se o Doc passou a outro cliente, o arquivo da pasta antiga fica como está e a versão nova vai para a pasta do outro.
      Se ficou sem um cliente só (a lista ganhou um segundo), o arquivo também fica como está: na dúvida, o texto de um
      cliente não entra na pasta do outro. Quando voltar a ter um só, a versão nova entra como outro arquivo.
    - A página que alguém apagou da pasta volta quando muda no ClickUp.

### C. Anexos grandes

13. O limite do importador passa de 25 MB para o limite de `midias`: `clickup.MaxAnexo = midia.MaximoUpload`, ou seja,
    100 MB. O download continua com leitura limitada (`clickup/anexo.go:120`).
14. **Acima de 100 MB, o arquivo não é baixado.**
    - A falha do relatório passa a trazer `tarefaIdExterno` e `tamanho`. A tela mostra o link da tarefa no ClickUp para
      a pessoa abrir.
    - O anexo continua fora do mapa, então uma rodada futura tenta de novo, se o limite subir.
    - Subir o limite depende de guardar mídia fora do disco do servidor (decisão 008, S3) e fica para outra spec.

### D. Ligar à mão pelo Caco

15. **Ferramenta `vincular_tarefa_a_pasta`** (`x-agente`).
    - Quando a pessoa diz a qual cliente pertence uma tarefa que ficou sem cliente, o Caco liga a tarefa a essa pasta.
      Os anexos vão junto (item 5), e as subtarefas sem cliente herdam a ligação.
    - Ela só age a pedido da pessoa, e o Caco nunca escolhe o cliente sozinho.
    - A rota recusa tarefa já ligada a outro cliente (409) e cliente sem `processamento_autorizado` (422).
    - A ação fica em Ações do Caco, com Desfazer.

### E. Espaço privado (055-A1)

A pasta do cliente e a memória do Caco são de toda a equipe; a tarefa de espaço privado é só de admin, gestor e membro do
espaço. Por isso (padrão proposto em 28/12/2026):

- A tarefa privada é ligada ao cliente, mas só aparece na aba Tarefas para quem a vê, inclusive no total e na paginação.
- O anexo dela não vai para a pasta. O relatório só soma quantos ficaram (`anexosRetidos`), cada anexo uma vez e também os
  das subtarefas importadas; não é falha. O gestor abre o espaço no NM e a rodada seguinte leva cada anexo à pasta uma vez,
  mesmo sem mudança no ClickUp, e a soma volta a zero.
- A tarefa privada do tipo Cliente não cria pasta, porque o nome dela ficaria à vista de todos. Aberto o espaço, a rodada
  seguinte cria.
- O Doc de espaço fechado no NM não entra: nada é guardado, e ele só conta em `docsRetidos`, sem virar falha, porque todo
  espaço importado nasce fechado (spec 102, cenário 6). Aberto o espaço, a próxima rodada o traz.
- O Doc de lugar que não está no NM não entra e vai para o relatório como falha, sem o nome.
- Nada disso vai para a memória do Caco, mesmo com `indexarNoCaco = true`.
- Na rota, na ferramenta `vincular_tarefa_a_pasta`, na proposta e no Desfazer, a tarefa que a pessoa não vê é o mesmo 404
  da que não existe. A subtarefa que ela não vê não é ligada, solta nem contada.
- Ao criar uma pasta, a busca de arquivos que citam o cliente também deixa de fora o anexo de tarefa privada.

### Cenários de falha (padrão proposto)

16. **Primeira execução sem clientes cadastrados:** só as tarefas do tipo Cliente criam pasta. O resto fica sem cliente
    no relatório e é ligado na próxima rodada.
17. **ClickUp fora ou token expirado na fase de Docs:** o job para como as outras fases (`clickup_fora` ou
    `token_invalido`) e retoma do cursor.
18. **API v3 de Docs indisponível para o plano:** a fase registra uma falha `doc` com o motivo e termina. As outras fases
    não mudam.
19. **Cliente arquivado ou sem `processamento_autorizado`:** nunca é ligado. O arquivado não entra como candidato. O sem
    `processamento_autorizado` (travado), arquivado ou não, entra: se é o achado, ou um dos candidatos em dúvida, a tarefa
    fica sem cliente (a subtarefa nem herda o da tarefa pai), com o motivo "cliente com o processamento travado", e o Doc do
    lugar dela não vai à memória do Caco (spec 102, cenário 25).
20. **Repetição:** nenhuma linha duplica em `anexos_cliente` (índice por hash), nem em `fontes_conhecimento` (nome
    repetido gera versão), nem no mapa.

## Fora do escopo

- Automações e visualizações do ClickUp: seguem a 055-K.
- Chat do ClickUp.
- Anexos acima de 100 MB (item 14).
- Apagar ou alterar qualquer coisa no ClickUp. O importador só lê.
- Criar pasta para tarefa que não seja do tipo Cliente.
- Casar por telefone ou por nome parcial: dá dúvida demais.

## Dados

- **Migration nova (módulo tarefa):**
  - `importacoes.indexar_no_caco boolean not null default false`.
  - O CHECK de `importacoes_mapa.tipo` ganha `doc` e `pagina_doc`.
  - O CHECK do cursor ou fase ganha `vinculos` e `docs`, se houver CHECK.
- **Sem tabela nova.** `tarefas.cliente_id` já existe (0075). `anexos_cliente` já tem `origem 'importacao'` e
  `hash_arquivo` com índice único por cliente (0202).
- **Idempotência:**
  - `UPDATE tarefas SET cliente_id = $c WHERE tenant_id = $t AND id = $id AND cliente_id IS NULL`.
  - `INSERT INTO anexos_cliente ... ON CONFLICT (tenant_id, cliente_id, hash_arquivo) DO NOTHING`.
  - As páginas de Doc ficam no mapa, pelo id externo.
- **Fronteira:** a fase mora no módulo `tarefa`, mas quem decide o cliente e grava na pasta é a controladoria, por uma
  porta (interface) do `tarefa` implementada pela controladoria e ligada em `cmd/nm`.

## API

- `criarImportacao` e `retomarImportacao`: o corpo ganha `indexarNoCaco` (boolean, padrão false).
- `Importacao`: ganha `indexarNoCaco`.
- `ProgressoImportacao.fase`: ganha `vinculos` e `docs`.
- `FalhaImportacao`: ganha `tarefaIdExterno` e `tamanho`, ambos opcionais.
- `RelatorioImportacao`: ganha `vinculos`, com:
  - `porRegra`: documento, nomeTarefa, nomeLista, tarefaPai e pastaCriada;
  - `anexosNaPasta`, `anexosRetidos`, `docsNaPasta`, `docsSemCliente` e `docsRetidos`;
  - `semCliente`, com até 1000 itens de idExterno, nome, motivo e candidatos;
  - `semClienteTotal`.
- Nova rota `POST /v1/clicknm/tarefas/{id}/pasta`, com corpo `{ clienteId }`:
  - `x-auth` sessão, `x-papel` equipe, `x-tenant` sessão;
  - `x-agente` com a ferramenta `vincular_tarefa_a_pasta`, autonomia executar a pedido e o evento
    `tarefa.vinculada_pasta.v1`;
  - respostas 200, 404, 409 e 422.

## Agente integrado

- **Tipo:** Agentic Workflow.
- **O que o agente faz:**
  - A fase "vinculos" liga sozinha, sem ninguém pedir, o que tem identificação exata.
  - O Caco ganha `vincular_tarefa_a_pasta` para o que ficou em dúvida, sempre a pedido da pessoa.
- **O que ele não pode fazer:**
  - escolher o cliente quando há dúvida;
  - sobrescrever um vínculo;
  - ligar a um cliente sem `processamento_autorizado`;
  - indexar na memória com `indexarNoCaco = false`;
  - alterar o ClickUp.
- **Teste que prova:**
  - Com o servidor falso do ClickUp, uma tarefa com CPF válido de um cliente é ligada.
  - Uma tarefa com nome de 2 homônimos fica sem cliente, com o motivo.
  - Uma subtarefa herda o cliente da tarefa pai.
  - Um anexo aparece em `anexos_cliente` uma vez só, mesmo depois de rodar de novo.
  - Com `indexarNoCaco = false`, nada é gravado em `fontes_conhecimento`.
  - A ferramenta recusa tarefa já ligada a outro cliente.

## Riscos

- **Ligar ao cliente errado.** A proteção são as regras só de igualdade exata, com dúvida resultando em sem cliente, e o
  Desfazer da ferramenta. Para voltar atrás em lote: `UPDATE tarefas SET cliente_id = NULL` nas tarefas com origem
  `importacao`, e apagar as linhas `anexos_cliente` com origem `importacao`. Os bytes ficam em `midias`.
- **Memória do Caco com dado de cliente sem autorização.** A proteção é a opção desligada por padrão e o filtro por
  `processamento_autorizado`.
- **Espaço em disco.** Até cerca de 19 GB de anexos em `midias` no servidor. É preciso conferir o espaço livre antes de
  rodar.

## Valor e medição

- **Trabalho manual que elimina:** ligar à mão, cliente por cliente, as 580 tarefas e os 5.011 anexos, e reenviar os
  pacotes por cliente pela 077.
- **Métrica principal:** tarefas importadas com cliente ÷ tarefas importadas.
- **Métricas de proteção:** vínculos desfeitos pela pessoa (ligação errada); anexos sem pasta.
- **Linha de base:** 0% ligado (hoje). Comparar depois da primeira rodada completa.
