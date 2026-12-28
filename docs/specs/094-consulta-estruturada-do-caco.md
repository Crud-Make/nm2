# 094 — Consulta estruturada do Caco (v1: fotografia histórica do ClickUp)

- **Status:** aprovada pelo Thiago (conceito e Fase 0 em 20/12/2026; Fase 1 autorizada em 20/12/2026). Fase 2 espera
  autorização expressa.
- **Decisão ligada:** [034 — fotografia histórica imutável](../decisoes/034-fotografia-historica-imutavel.md).

## Definição do dono

- **Quem usa:** a equipe que pergunta ao Caco; a direção (admin) carrega e valida a fotografia e as permissões.
- **Por quê (Thiago, 20/12/2026):** o Caco não tem ferramenta para "consultas estruturadas, contagem, filtragem e
  agrupamento de registros". A busca do acervo (RAG, spec 022 e 091) acha trechos parecidos; não conta nem agrupa.
- **A ideia:** "A solução deverá complementar o RAG, sem substituí-lo, e permitir futuramente consultas integradas sobre
  processos, prazos, tarefas, clientes, recebimentos e comercial. Para a primeira implementação, priorize exclusivamente
  os registros históricos do ClickUp."
- **Requisitos (palavras do Thiago):** contagem determinística e deduplicação por ID; filtros por espaço, lista, status,
  responsável e prazo; agrupamento e paginação; separação entre dados históricos e atuais; rastreabilidade até a fonte
  original; isolamento por tenant e respeito às permissões existentes; ferramentas de leitura com parâmetros validados,
  sem SQL livre; registro de auditoria das consultas; classificador que distingue busca semântica de consulta estruturada.
- **Fonte histórica oficial (Thiago):** o arquivo `base_historica_573_metadados.jsonl` (Drive, fileId
  `17rxJnLHNzwG1P-UgsUrDHqAWTudqKl25`). "Não utilize os dados atuais da API do ClickUp para substituir o histórico."
  O arquivo real **nunca** entra no repositório.
- **Conferência independente do Thiago (Python, 20/12/2026):** 573 registros; 573 IDs únicos; zero duplicidades;
  15 campos; 293.849 bytes; MD5 `fab299ff885076cb2d3b852a6bedc4a2`; SHA256
  `024fa73496ff946a8e969bb19605cc2aec3e67f39c385b24bb3a079fddd5d425`; todos os 573 pendentes de validação operacional;
  nenhuma credencial achada por padrão ("isso não dispensa a sanitização").
- **O que a pessoa vê:** no chat do Caco, a contagem exata, os grupos e a lista paginada, cada número com a fotografia e
  a assinatura; em Conexões > acervo, o relatório da fotografia, a validação e as permissões pendentes.

## Problema

Pergunta como "quantas tarefas da lista X estavam abertas", "por responsável" ou "com prazo em novembro" hoje cai no
acervo (o classificador manda tudo que diz "ClickUp" para lá, `orquestrador/interno_classificar.go`), que devolve trechos
por semelhança e não sabe contar. O número que sai é estimativa apresentada como resposta. As ferramentas estruturadas
que existem (`buscar_processos`, `listar_tarefas_da_lista`, painéis) não filtram nem agrupam livremente, e nenhuma lê o
histórico do ClickUp como ele era: `tarefas` é o estado de hoje (a equipe edita; reimportar sobrescreve pelo mapa,
`tarefa/clicknm_importar_tarefas.go:100`; status sem par vira o primeiro do grupo, `:165-168`).

## Estrutura real do arquivo (conferida pelo Thiago)

Um JSON por linha (JSONL), 15 chaves. Valores nulos, listas vazias e o texto `não retornado pela origem.` aparecem e são
**distintos entre si**; nada é convertido nem preenchido.

| Chave | Tipo aceito | Coluna (cópia sanitizada) |
|---|---|---|
| `clickup_id` | texto não vazio, obrigatório | `id_externo` |
| `titulo` | texto ou nulo | `titulo` |
| `espaco` · `pasta` · `lista` | texto ou nulo | `espaco` · `pasta` · `lista` |
| `status_historico` | texto ou nulo | `status_historico` |
| `prioridade_historica` | texto ou nulo | `prioridade_historica` |
| `inicio_historico` · `prazo_historico` | texto ou nulo | `inicio_texto` + `inicio_em` · `prazo_texto` + `prazo_em` |
| `arquivada_historico` | **texto ou nulo** (nunca booleano) | `arquivada_historico` |
| `metadados_parciais` | qualquer JSON, como veio | `metadados_parciais jsonb` |
| `link_original` | texto ou nulo | `link_original` (não recalculado do ID) |
| `fonte` | texto ou nulo | `fonte_origem` |
| `validacao_operacional` | texto ou nulo | `validacao_operacional` (dado histórico, separado da permissão no NM) |
| `responsaveis_historicos` | **lista de textos ou nulo** | `responsaveis text[]`: nulo fica `NULL`, lista vazia fica `'{}'` |

**Datas.** Formato americano, 12 horas, com o fuso escrito: `04/07/2026 04:00 AM (America/Sao_Paulo)` é 7 de abril de
2026, 04:00 em São Paulo. Exemplos reais (Thiago): `10/18/2025 04:00 AM`, `02/23/2026 11:45 PM`, `01/19/2026 12:15 PM`,
todos com ` (America/Sao_Paulo)`. O texto fica sempre em `*_texto`; `*_em` (`timestamptz`) só é preenchido quando o texto
bate **exatamente** com o layout `01/02/2006 03:04 PM` seguido do sufixo literal ` (America/Sao_Paulo)`, lido com
`time.ParseInLocation` no fuso `America/Sao_Paulo`. Qualquer outro texto (inclusive `não retornado pela origem.`) deixa
`*_em` nulo e entra no relatório; nunca há conversão por aproximação, troca de dia e mês nem fuso suposto.

**Situação de cada lacuna** (filtros e agrupamentos as distinguem; "vazio" não é um valor só):

| Campo | Valores da situação |
|---|---|
| prazo, início | `valido` · `nulo` · `texto_nao_data` (o texto aparece como veio) |
| responsáveis | `com_responsavel` · `lista_vazia` · `nulo` |
| textos (espaço, lista, status...) | o valor como veio, `não retornado pela origem.` incluído, ou `nulo` |

## Comportamento esperado

### Carga e integridade (só admin)

1. **Dado** o arquivo enviado pelo admin (multipart, até 32 MB) com os valores esperados que ele informa (tamanho, md5
   e sha256 da conferência independente) e, opcional, o fileId do Drive como referência de origem, **quando** carrega,
   **então** o servidor calcula sha256 e md5 sobre os bytes crus e confere os três; qualquer diferença rejeita a carga e
   nada é gravado. Baixar direto do Drive fica fora da v1: o `Baixar` de hoje (`minutas/drive/rest.go:57`) não lê o
   `md5Checksum`, recusa tipo que não é Docs, PDF ou texto (`:64-71`) e usa a sessão Google de uma pessoa.
2. **Dado** um arquivo com linha que não é JSON, UTF-8 inválido, linha vazia, `clickup_id` ausente ou vazio, chave fora
   das 15, ou valor com tipo fora da tabela, **então** a versão é rejeitada inteira, com o número da linha e a chave;
   nada é carregado pela metade.
3. **Dado** o mesmo `clickup_id` em duas linhas: conteúdo idêntico conta uma vez e entra no relatório; conteúdo
   diferente rejeita a versão (histórico ambíguo, o admin decide).
4. **Dado** um arquivo íntegro, **então** o relatório traz linhas, IDs distintos, repetidos, as 15 chaves com frequência,
   tipo, nulos e ausentes, as datas lidas e as que ficaram em texto, e as linhas com campo sanitizado (só linha e
   caminho, nunca o valor). Para o arquivo oficial o esperado é 573 · 573 · 0 · 15 chaves · 293.849 bytes e os hashes
   da conferência do Thiago; diferença em qualquer um rejeita.
5. **Dado** o mesmo arquivo carregado de novo (mesmo sha256), **então** volta a fotografia que já existe (idempotente).
   Arquivo diferente cria versão nova e não toca nas anteriores.
6. **Dado** a versão `carregada`, **quando** o admin valida, **então** ela vira `validada` e passa a poder ser consultada;
   `rejeitada` nunca é consultada. Uma versão validada por escritório, fonte e entidade é a `referencia` (padrão das
   consultas); as outras são consultadas pelo id da fotografia.

### Credenciais: original restrito, Caco só vê a cópia sanitizada

7. O arquivo original é guardado cifrado em disco, num diretório restrito, no padrão da mídia (decisão 008), com
   `plataforma/cifra` e o tenant como dado associado. Nenhuma rota, ferramenta ou tela lê o original; só o job de carga,
   para reconferir o sha256. O banco guarda só metadados (fileId, md5, sha256, tamanho, caminho).
8. Toda linha passa pela sanitização antes de gravar: cada texto do JSON (inclusive dentro de listas e de
   `metadados_parciais`) é conferido contra os padrões de `conhecimento/mascarar.go` mais JWT, `Bearer`, chaves com
   prefixo conhecido (`sk-`, `AKIA`, `ghp_`), usuário e senha em URL e parâmetros `token=`, `key=`, `senha=`. O valor
   achado é trocado pela máscara; o caminho vai para `campos_sanitizados`. Texto longo e de alta entropia fora dos
   padrões é trocado por precaução e a linha vai para "a revisar", restrita até o admin decidir.
9. Grava-se `hmac_linha_original` (HMAC-SHA256 dos bytes crus da linha, antes do parse, com a chave própria
   `HISTORICO_HMAC_CHAVE`, separada da `CHAVE_CIFRA`, e `chave_hmac_versao`; migration 0241, Fase 2 complementar) e
   `hash_linha` (sha256 da cópia sanitizada). Sem a chave, a carga recusa (500, falha fechada). A sanitização roda mesmo sem nada achado (Thiago: a verificação
   preliminar "não dispensa a sanitização").
10. O Caco e as ferramentas leem só a cópia sanitizada. Os registros históricos **não são indexados** no RAG. Logs só
    com contagens, número de linha e caminho do campo; erro de leitura de JSON é reescrito sem o trecho da linha.

### Permissões (cumulativas; não identificada = restrita)

11. Um registro só aparece para uma pessoa que não é admin se valerem **todas**: escritório (`tenant_id` da sessão);
    espaço; área; cliente; direção. Cada dimensão tem um de três estados: `identificada`, `liberada_admin` (o admin
    registrou "sem restrição") ou `nao_identificada`. **Uma dimensão `nao_identificada` torna o registro restrito**
    (só admin). Registro sem linha de permissão é restrito.
12. **Espaço:** identificado só quando o espaço do registro tem par único no NM pelo mapa da importação
    (`importacoes_mapa`, tipo `espaco`) — o nome do arquivo não basta para adivinhar; vale a regra do espaço privado
    (`tarefa/clicknm_no.go:50-52`: não privado, ou membro, ou papel que vê privado).
13. **Área:** só o admin identifica ou libera; vale `usuarios.areas` em comum com as áreas do registro (a mesma regra das
    fontes, `conhecimento/queries.sql:144`), lida do banco a cada pedido (`usuario/queries.sql:23`).
14. **Cliente:** o NM não tem hoje restrição de leitura por cliente (controladoria, processos e pasta do cliente exigem só
    `atendente`, `controladoria/rotas.go:22-44`; spec 077:38). A dimensão fica `identificada` só quando o `clickup_id`
    está no mapa como `tarefa` e essa tarefa tem `cliente_id` do mesmo tenant; caso contrário `nao_identificada`.
    Ligação por nome, CPF, CNPJ ou CNJ achado no texto **não** é usada. **Decidido (Thiago, 20/12/2026):** cliente
    com `processamento_autorizado = false` (a trava da 0213) deixa o registro restrito aos admins do próprio escritório.
15. **Direção:** registro marcado restrito à direção só aparece para admin (mesma regra de `restrita_direcao`).
16. O sistema propõe sozinho só o que é determinístico (espaço e cliente pelo mapa); área e direção dependem do admin.
    Consequência: no começo, os 573 registros ficam visíveis só ao admin, até a validação em lote. Toda validação sobe o
    contador de versão das permissões do escritório e entra na auditoria.
17. **Nada vaza por agregação:** o filtro de permissão é aplicado antes de contar, agrupar, paginar e montar os candidatos
    de filtro. Quem não é admin não recebe o total da versão nem o número de ocultos; nome inexistente ou sem acesso
    responde igual ("não encontrado"). Fontes do acervo citadas num registro passam pelos filtros de `BuscarTrechos`
    (interno, área, direção); fonte barrada não aparece nem pelo nome. Inventário e reconciliação são só do admin.

### Consulta (ferramentas do Caco e rotas)

18. **Dado** a consulta estruturada ligada, **quando** a pessoa pede contagem, lista, filtro ou agrupamento, **então** a
    resposta vem de `contar_registros` ou `listar_registros`, com o total, a fotografia e a assinatura; o Caco não cita
    número que não veio da ferramenta.
19. Filtros: espaço, pasta, lista, status, prioridade, responsável (texto do arquivo, igual sem acento e sem caixa), a
    situação de cada lacuna, prazo e início `de`/`ate` (fuso de Brasília, inclusive), arquivada (texto como veio),
    validação operacional e IDs. Nome ambíguo devolve erro com os candidatos permitidos; nada por aproximação.
20. Agrupamento por uma dimensão: espaço, pasta, lista, status, prioridade, responsável, situação do prazo, mês do
    prazo ou validação operacional. Agrupar por responsável marca `multiValor` (uma tarefa conta em cada responsável);
    o total continua sendo de IDs distintos.
21. Bases: `historico` (padrão: a fotografia de referência, ou a indicada) e `atual` (tarefas de hoje no NM, só as que
    vieram do ClickUp pelo mapa). As duas nunca se misturam numa resposta.
22. **Determinismo:** cada resposta roda numa transação só de leitura (`REPEATABLE READ`); a contagem usa IDs distintos e
    confere com o número de linhas — diferente, erro sem número. Ordem sempre por chave estável.
23. **Assinatura:** sha256 da fotografia (id e sha256 do arquivo), da consulta normalizada (entidade, base, filtros
    resolvidos em ids, agrupamento, ordem), do hash do escopo de quem consultou (papel, espaços, áreas; sem nomes) e do
    **conteúdo consultado** (os pares `id_externo:hash_linha` ordenados de todos os registros contados; na lista, os da
    página e o total). Mesmo total com registros diferentes dá assinatura diferente. Na base `atual` a assinatura usa
    `(id, atualizada_em)` e a resposta avisa que não é reproduzível com o tempo.
24. **Cursor:** paginação por chave (`linha`), cursor opaco assinado por HMAC com a fotografia, o hash da consulta, a
    última chave, o hash do escopo de quem pergunta e o contador de versão das permissões. Cada página reaplica a
    permissão lida naquele momento; registro revogado entre páginas não aparece. Mudou o escopo da pessoa ou o
    contador: **409 "as permissões mudaram; refaça a consulta"**. Cursor de outra fotografia, outro filtro, outro
    tenant ou adulterado: 400.
25. Cada item traz a origem: `idExterno`, `link_original` como veio, a fotografia (sha256 e fileId) e a linha do arquivo,
    `hash_linha`, `campos_ausentes` e, quando houver e for permitido, a tarefa no NM (`/tarefas/<id>`) e as fontes do
    acervo com o mesmo `tarefa_id`.
26. Enquanto houver `validacao_operacional` pendente no resultado, a resposta traz o aviso "registros pendentes de
    validação operacional".

### Reconciliação por ID (só admin, só leitura)

27. `reconciliar_fotografia` cruza a fotografia com as tarefas importadas (mapa `tarefa` → `tarefas`) e com o acervo
    (`trechos_conhecimento.tarefa_id` e o registro Markdown de `LerClickUp`). Categorias por ID: `em_todos`,
    `so_historico`, `fora_do_historico`, `metadado_divergente` (campo e os dois valores). Os 573 **não precisam**
    coincidir com o NM nem com o RAG.
28. A causa só é dita quando há registro dela (tarefa apagada ou arquivada no NM, falha da importação para o ID em
    `importacoes.relatorio`, status sem par, fonte arquivada); sem registro, "sem causa registrada". Nenhuma tabela é
    alterada para forçar correspondência (o teste confere antes e depois).

### Auditoria

29. Toda chamada das ferramentas e das rotas grava em `consultas_agente_interno`: ferramenta, resultado (`ok`, `erro`,
    `recusada`, `negada` + motivo), itens, fontes (IDs do ClickUp), `origem` (`caco` ou `http`), `fotografia_id`,
    `parametros` (filtros normalizados, só ids), `base`, `total` e `assinatura`. Carga, validação, troca de referência,
    validação de permissão e troca da chave também são auditadas. Nada de conteúdo vai para log.

### Classificador e RAG

30. Domínio novo `registros`: contar, listar, filtrar, agrupar ou totalizar ("quantas", "quais", "por responsável",
    "inventário", "total"). O `acervo` continua para conteúdo e significado e para um ID específico
    (`ver_tarefa_clickup`). A regra "se diz ClickUp, é acervo, mesmo para contar" passa a valer só para conteúdo.
31. Pergunta mista ("quantas tarefas da lista X falam de INSS") vai para `registros`, que avisa que não filtra por texto
    na v1 e sugere perguntar o conteúdo ao acervo.
32. **Decisão do Thiago:** com a consulta estruturada desligada, o RAG não apresenta estimativa como contagem exata.
    O mecanismo é a frase fixa no prompt do acervo, ligada ou desligada: número tirado dos trechos é "nos trechos
    encontrados", uma amostra, nunca o total de tarefas do escritório; as contagens de `auditar_acervo` e `estado_drive`
    são de arquivos e trechos, não de tarefas. Desligada, no mais o Caco é o de antes desta spec: o classificador não
    conhece `registros`, nenhuma resposta leva prefixo e nada sugere a consulta estruturada. Ligada, o acervo sugere a
    ela a pergunta de contagem.
    *Mudou em 28/12/2026, só o mecanismo:* antes o código punha um aviso no início de toda resposta a pergunta com
    "quantos", em qualquer domínio, e desligada a consulta isso marcava como não exato o número certo do financeiro, da
    agenda e do painel, e mandava "quais tarefas" ao acervo.

### Chave liga/desliga

33. `caco_config.consulta_estruturada` por escritório, padrão desligada, lida a cada chamada. Desligada: as ferramentas
    saem da lista do agente, o domínio `registros` sai do classificador (cenário 32) e as rotas de consulta
    respondem 404. O admin liga e desliga pela rota; a troca é auditada. O RAG nunca é tocado.

## Fora do escopo

- Filtro por texto do conteúdo das tarefas (fica com o acervo).
- Ligar registro a cliente por nome, CPF, CNPJ ou CNJ do texto.
- Histórico de mudança de status (o arquivo traz um status por registro).
- Agrupamento em dois níveis; exportar planilha.
- Outras entidades (processos, prazos, clientes, financeiro, comercial, atendimento, indicadores): o contrato e o
  catálogo já as preveem, a implementação entra em spec própria.
- Alterar o importador do ClickUp, `tarefas`, o mapa ou o acervo.

## Dados

Módulo dono novo: `api/internal/historico/` (fotografias, registros, permissões). As colunas novas de
`consultas_agente_interno` e `pedidos_agente_interno` ficam com o `orquestrador`; a chave em `caco_config`, com o `caco`
(decisão 003:19: o módulo `historico` só toca nas suas tabelas). Números conferidos em 28/12/2026: a última migration da
main é a 0235, a 0243 e a 0244 são dos PRs #732 e #733 e a 0245 é do PR #749; esta spec usa 0236–0242
(`migrations.go:50-52` aceita fora de ordem).

**Regra comum (decisão 034):** Up idempotente (`IF NOT EXISTS`; gatilho com `DROP TRIGGER IF EXISTS` + `CREATE`; CHECK
com `DROP CONSTRAINT IF EXISTS` + `ADD ... NOT VALID` + `VALIDATE`). Down roda sem erro e **não apaga nada**
(`SELECT 1;` com o comentário do porquê): `rules/banco.md:14` e decisão 003:25, "só para frente". Desfazer é migration
nova mais a chave desligada.

- **0236 `cria_fotografias_historicas`:**
  - `fotografias_historicas`: `tenant_id`, `id uuid DEFAULT uuidv7()`, `fonte` (`clickup`), `entidade` (`tarefa`),
    `nome_arquivo`, `drive_arquivo_id`, `md5` (`^[0-9a-f]{32}$`), `sha256` (`^[0-9a-f]{64}$`), `tamanho_bytes > 0`,
    `linhas`, `ids_distintos <= linhas`, `inventario jsonb`, `caminho_original` (disco cifrado), `estado`
    (`carregada`, `validada`, `rejeitada`), `referencia boolean`, `motivo`, carregada/validada por e em (FK `usuarios`
    com `ON DELETE SET NULL (coluna)`), `chave_idempotencia uuid`. PK `(tenant_id, id)`; `UNIQUE (tenant_id, sha256)`;
    índice único parcial `(tenant_id, fonte, entidade) WHERE referencia`. Troca de referência num só `UPDATE ... SET
    referencia = (id = $novo) WHERE ... AND (referencia OR id = $novo)` (a unicidade é conferida por comando).
  - `registros_historicos_clickup`: PK `(tenant_id, fotografia_id, id_externo)`; `UNIQUE (tenant_id, fotografia_id,
    linha)` (paginação por chave); FK `(tenant_id, fotografia_id)`; `dados jsonb` sanitizado; `hmac_linha_original` e
    `chave_hmac_versao` (0241), `hash_linha`, `campos_sanitizados text[]`, `campos_ausentes text[]`, `a_revisar boolean`; as colunas da tabela de
    estrutura, todas aceitando nulo. Sem índices de filtro nem GIN: 573 linhas por versão, a varredura ganha (decisão
    003:20, "índice só com medição").
  - Gatilhos `BEFORE UPDATE OR DELETE` (linha) e `BEFORE TRUNCATE` (comando) em `registros_historicos_clickup` que
    levantam exceção (decisão 034). `fotografias_historicas` não ganha gatilho (estado e referência mudam).
- **0237 `cria_permissoes_registros_historicos`:** `permissoes_registros_historicos` (PK `(tenant_id, fotografia_id,
  id_externo)`; por dimensão espaço, área, cliente e direção: estado `identificada | liberada_admin | nao_identificada`,
  padrão `nao_identificada`, mais o valor — `espaco_id`, `areas text[]`, `cliente_id`, `restrita_direcao`; validada por
  e em) e `versoes_permissoes_historicas` (PK `tenant_id`, `versao bigint`, sobe com `UPDATE ... SET versao = versao + 1
  RETURNING`). A consulta usa `LEFT JOIN` com `COALESCE` para `nao_identificada`.
- **0238 `consultas_agente_interno_rastreio`** (dono `orquestrador`): um só `ALTER TABLE ... ADD COLUMN IF NOT EXISTS`
  de `origem`, `fotografia_id`, `parametros jsonb`, `base`, `total`, `assinatura`, todas nulas (sem reescrita,
  `sql-altertable.md:308`; `lock_timeout` de 5 s em `migrations.go:23`).
- **0239 `caco_consulta_estruturada`:** `caco_config ADD COLUMN IF NOT EXISTS consulta_estruturada boolean NOT NULL
  DEFAULT false` (dono `caco`) e o CHECK de `pedidos_agente_interno.dominio` (dono `orquestrador`) com a lista da 0198
  mais `'registros'`: `financeiro, analise, tarefas, agenda, processos, comercial, atendimento, ensino, acervo, email,
  registros, nenhum`.

**Original cifrado em disco**, não `bytea` (decisão 008:12 descarta `bytea`): `<HISTORICO_DIR>/<tenant_id>/<fotografia_id>`
(ver "Cifra do original"). O diretório entra no backup; o hash é conferido a cada leitura.

**Idempotência e corrida:** carga pelo `UNIQUE (tenant_id, sha256)` e `Idempotency-Key`; inserção dos registros numa só
transação com a fotografia; uma carga ativa por escritório (advisory lock da transação); contador de permissões atômico.

## Cifra do original

Conferido pelo `consultor-go` (20/12/2026):

- `plataforma/cifra` é AES-256-GCM, chave de 32 bytes (`CHAVE_CIFRA`), nonce aleatório de 12 bytes, saída
  `nonce || cifrado || tag` (`cifra.go:19-44`). Uma chamada `Cifrar` em memória basta para o arquivo (294 KB; teto de
  32 MB), sem chunking; o repo já aceita 100 MB em memória (`minutas/biblioteca_documento.go:14`).
- Mesma `CHAVE_CIFRA` do resto do repo (padrão de `ligacao/audio.go:80-83` e `audiencia/pauta.go:77-91`); chave
  separada pediria env e decisão nova. Separação de finalidade pelo dado associado:
  `historico-original|<tenant_id>|<fotografia_id>` — arquivo trocado de lugar ou de finalidade falha ao decifrar.
- Hashes (`crypto/sha256`, `crypto/md5`) sobre o `[]byte` antes de cifrar; o md5 só confere com a conferência
  independente (`//nolint:gosec` com o motivo).
- Disco: `disco.go` próprio em `historico/`, sem interface, no padrão de `conhecimento/disco.go` e `midia/disco.go`
  (`os.Root`, pasta `0o700`, arquivo `0o600`, temporário com `O_EXCL`, `Sync`, rename). Caminho
  `<MIDIA_DIR>/<tenant_id>/historico-original/<fotografia_id>`.
- O `MIDIA_DIR` é servido por rotas de mídia: o isolamento do original é garantia de **código** (nenhuma rota lê
  `historico-original`; teste prova que a rota de mídia não serve esse caminho), não de permissão de diretório.
- **Rotação:** o `cifra` não tem versão de chave; trocar a `CHAVE_CIFRA` quebra todos os segredos do repo (decisão 013:16
  deixa a chave fora da central). Rotação é recifrar em lote, fora desta spec.
- Datas: `time.ParseInLocation("01/02/2006 03:04 PM", resto, loc)` depois de `strings.CutSuffix(s,
  " (America/Sao_Paulo)")`; o pacote `historico` importa `_ "time/tzdata"` (como `agenda/agenda.go:9`). Testado pelo
  consultor: os quatro exemplos reais e `12:15 AM` = 00:15; `02/30/2026` dá erro.

## API

Proposta final do contrato no apêndice A. A orquestradora a aplica em `contrato/openapi.yaml` no início da Fase 1, antes
de lançar os agentes; nenhuma rota é escrita antes disso. Rotas novas num arquivo próprio,
`api/cmd/nm/rotas_historico.go` (decisão 020).

## Agente integrado

- **Tipo:** Agentic Feature. O Caco consulta e responde sozinho; a tela supervisiona (fotografia, permissões, chave).
- **Ferramentas (`x-agente`, nível 1, só leitura, autonomia `executar`):** `contar_registros`, `listar_registros`,
  `valores_dos_filtros` (todos com permissão) e `reconciliar_fotografia` (só admin). Genéricas por `entidade`; na v1 o
  enum tem só `clickup_tarefa`. Pacote novo `api/internal/agente/registros/`, domínio `registros` no classificador.
- **O que não pode:** gravar, apagar, carregar ou validar fotografia, mudar permissão, chamar a API do ClickUp, ler o
  original, responder número que não veio da ferramenta.
- **Teste que prova:** pergunta "quantas tarefas por status na lista X" é classificada `registros`, chama
  `contar_registros` e a resposta cita total e assinatura iguais aos do teste de banco; com a chave desligada, o
  classificador não conhece `registros` e o prompt do acervo diz que número de trecho é amostra, nunca total.

## Escalabilidade

O contrato das ferramentas (`entidade` como enum), a assinatura, o cursor, a auditoria, a chave e o cabeçalho
`fotografias_historicas (fonte, entidade)` já são genéricos. Cada entidade é uma entrada num catálogo em Go (base,
filtros, agrupamentos, regra de permissão, queries fixas do módulo dono); dados atuais usam as tabelas que já existem e
só entidade com histórico ganha tabela de registros. Na v1 o catálogo é estrutura de dados; a interface de entidade
entra com a segunda (`rules/go.md`: sem abstração com uma implementação só). O contrato não muda quando isso acontecer.

## Testes (cada cenário vira teste; arquivo sintético com as 15 chaves e os casos de borda, nunca o arquivo real)

1. Carga íntegra reproduz o inventário e bate com a contagem independente em Go sobre o mesmo arquivo.
2. md5 diferente, linha inválida, sem ID, chave estranha ou tipo errado: rejeitada, nada gravado.
3. ID repetido idêntico conta uma vez; ID repetido diferente rejeita.
4. Mesmo arquivo duas vezes = mesma versão; arquivo novo = versão 2 e a 1 idêntica hash por hash.
5. `UPDATE`, `DELETE` e `TRUNCATE` em registro falham.
6. Nulo, lista vazia e `não retornado pela origem.` voltam idênticos e distintos; `arquivada_historico` continua texto.
7. Datas: os quatro exemplos reais viram o instante certo em São Paulo (`04/07/2026` = 7 de abril; `12:15 PM` = 12:15;
   `11:45 PM` = 23:45); texto fora do layout fica sem data e no relatório.
8. Linha com credencial: o valor não aparece em `dados`, log, auditoria nem resposta; registros nunca indexados.
9. Isolamento: o escritório B não lê fotografia, registro, permissão nem auditoria do A; FK recusa fotografia de outro
   tenant; mesmo sha256 em dois tenants; uma referência por escritório; contador de B não sobe com A.
10. Cada dimensão de permissão, sozinha, esconde o registro; as cinco valem juntas; sem linha = restrito.
11. Registro restrito invisível a quem não é admin em contagem, grupos, candidatos, lista e fontes; sem total da versão
    nem ocultos.
12. Cliente: ligado pelo mapa a tarefa com `cliente_id` = identificado; sem ligação = restrito; `processamento_autorizado
    = false` = restrito aos admins do escritório.
13. Assinatura: duas versões com o mesmo total e IDs diferentes dão assinaturas diferentes; repetir dá a mesma.
14. Paginação: soma das páginas = total, sem repetição; revogar acesso entre páginas esconde o registro; mudar escopo
    ou contador = 409; cursor adulterado, de outra versão, filtro ou tenant = 400.
15. Cada filtro e agrupamento bate com o oráculo independente (contagem em Go sobre o arquivo sintético).
16. Reconciliação: as quatro categorias com a causa certa ou "sem causa registrada"; nenhuma tabela muda.
17. Classificador: frases rotuladas (padrão `legislacao_eval_test.go`) acertam `registros` e `acervo`.
18. Chave desligada: ferramentas e domínio fora, rotas 404, respostas sem prefixo; religada, volta igual.
19. Migrations: subir, gravar, `DownTo` da 0239 à 0236, conferir linhas, hashes, auditoria e versão do goose, `UpTo` de
    novo sem erro (padrão de `migrations/clicknm_importacoes_test.go`).
20. Auditoria: cada chamada e cada ação do admin gera linha com versão, parâmetros, total e assinatura.
21. Contrato: `TestInventarioBateComRouter` e os testes do Security Gate (401, 403, 404, 400, 413, 429).

## Validação com o arquivo real (Fase 3, ambiente local, nunca no repositório)

A carga reproduz a conferência do Thiago (573 · 573 · 0 · 15 · 293.849 bytes · MD5 · SHA256); os 573 ficam visíveis só
ao admin; a reconciliação por ID é gerada sem alterar nada; cerca de 10 combinações de filtro, fixadas antes, são
comparadas com a contagem em Python do Thiago.

## Riscos

| Risco | Tratamento |
|---|---|
| Quase tudo restrito no começo | Relatório de pendentes ao admin, validação em lote |
| Inferir dado oculto por contagem | Permissão antes de qualquer agregação; testes 10 e 11 |
| Credencial fora dos padrões | Alta entropia = trocado e "a revisar"; original só cifrado |
| Classificador desvia pergunta do acervo | Teste com frases rotuladas; acompanhar as consultas de `registros` |
| Agrupar por responsável lido como total | `multiValor` e regra no prompt |
| Imutabilidade barra apagamento futuro (LGPD) | Correção vira fotografia nova; eliminação por procedimento manual autorizado, fora desta spec |
| Gatilho não protege contra o dono da tabela | Dito na decisão 034; só a role da aplicação acessa o banco |
| Disco do original fora do backup do banco | Diretório no backup; hash conferido na leitura |

**Reversão:** desligar a chave (imediato, sem deploy); reverter o código no PR; desfazer banco só por migration nova.
Nenhum Down apaga fotografia, permissão ou auditoria.

## Plano de execução

- **Fase 0 (autorizada):** esta spec, a decisão 034, consultas (banco, Go, cliente), proposta do contrato, conflitos de
  migrations e dependências.
- **Fase 1 (espera autorização):** a orquestradora aplica o contrato; agentes em paralelo, cada um no próprio worktree:
  `agente-banco` (0236–0239, queries do sqlc em cada dono, testes de migration e isolamento); `agente-back` histórico
  (carga, integridade, sanitização, original cifrado, permissões, reconciliação, rotas); `agente-back` Caco
  (`agente/registros`, cursor, assinatura, classificador, aviso do acervo, auditoria); `agente-front` (Conexões >
  acervo: relatório, validação, permissões pendentes, chave). Ordem: banco → back (avisado com as queries) → front
  (avisado com as rotas); o contrato fixado antes permite os três começarem juntos.
- **Fase 2:** integração local (`go build ./...`, `scripts/testa-go.sh`, `pnpm tipos && pnpm build`), `agente-qa`.
- **Fase 3:** validação local com o arquivo real.
- **Fase 4 (autorização à parte):** deploy com a chave desligada, carga, conferência, validação das permissões, chave
  ligada para o escritório.

### Dependências entre agentes e conflitos (conferido em 20/12/2026)

- **Migrations:** última da main 0230; nenhum PR aberto; dos três branches à frente da main (`docs/spec-contatos`,
  `feat/caco-aurora-viva`, `feat/077-banco`), nenhum cria 0229 ou acima (o `feat/077-banco` tem só a 0202, antiga) nem
  toca arquivo desta spec. Números finais, depois de juntar a main: 0236–0242.
- **Nomes:** nenhuma das rotas, `operationId`, schemas ou ferramentas do apêndice A existe no contrato ou no código.
- **Um dono por arquivo:**

| Arquivo | Dono |
|---|---|
| `contrato/openapi.yaml`, `api/cmd/nm/rotas_historico.go`, ligação no `main.go` (`chore/nucleo-*`) | orquestradora |
| `api/migrations/0236`–`0239` e testes de migration; `historico/queries.sql` + `internal/db/`; queries novas em `orquestrador/queries.sql` e `caco` | `agente-banco` |
| `api/internal/historico/*.go` (carga, sanitização, disco, permissões, reconciliação, rotas) | `agente-back` histórico |
| `api/internal/agente/registros/`, `orquestrador/interno_classificar.go`, roteamento, aviso do acervo em `agente/acervo/acervo.go`, `agente/equipe/registro.go` | `agente-back` Caco |
| `web/src/features/historico/` (nova) | `agente-front` |

- **Ordem de aviso:** banco → os dois back com as queries geradas; back histórico → back Caco com a função de consulta
  e a regra de permissão; back histórico → front com as rotas. O contrato fixado antes deixa os quatro começarem juntos
  (mock só na fronteira).
- **Ponto de atrito:** `agente/acervo/acervo.go` (aviso de contagem) e `orquestrador/interno_classificar.go` são de um só
  agente (back Caco).

## Decisões do Thiago (20/12/2026, Fase 1 autorizada)

1. **Trava de cliente:** cliente com processamento travado tem o histórico restrito aos administradores, respeitando o
   isolamento entre escritórios (cenário 14).
2. **Drive direto:** fica para uma especificação futura; a v1 carrega por envio do arquivo (cenário 1).
3. **Rotação da `CHAVE_CIFRA`:** pendência técnica prioritária, registrada em
   [`docs/produto/pendencias-tecnicas.md`](../produto/pendencias-tecnicas.md). A chave atual não muda e nenhum dado
   existente é tocado por esta spec.

## Valor e medição

- **Trabalho manual que elimina:** contar e filtrar à mão (ou no ClickUp antigo) o histórico do escritório.
- **Hipótese:** com contagem exata e rastreável, a equipe deixa de conferir números do Caco por fora.
- **Métrica principal:** consultas `registros` com resultado `ok` por semana.
- **Métricas de proteção:** 0 respostas de contagem sem assinatura; 0 registros restritos vistos por quem não é admin;
  taxa de `recusada` por chave desligada.
- **Eventos:** os da auditoria (`consultas_agente_interno`), sem conteúdo.
- **Linha de base:** primeira medição. **Comparar em:** 14 dias de uso.

## Apêndice A — proposta do contrato (OpenAPI)

Trecho a acrescentar em `contrato/openapi.yaml` (paths e schemas). Erros pelo `Problema` de sempre; tenant de outro
escritório e registro sem permissão dão 404, nunca 403. Rotas de consulta respondem 404 com a chave desligada.

```yaml
paths:
  /v1/historico/fotografias:
    get:
      operationId: listarFotografiasHistoricas
      summary: Fotografias históricas do escritório, a mais nova primeiro (spec 094)
      security: [{ sessao: [] }]
      x-auth: sessao
      x-papel: admin
      x-tenant: sessao
      x-limites: { rate-limit: "60/min por sessao", corpo-max: 0 }
      x-externos: []
      x-agente: nao
      x-agente-motivo: "administração da fonte histórica; o Caco consulta, não administra (spec 094)"
      responses:
        "200": { description: Fotografias, content: { application/json: { schema: { type: object, required: [itens], properties: { itens: { type: array, items: { $ref: "#/components/schemas/FotografiaHistorica" } } } } } } }
        "401": { $ref: "#/components/responses/Problema" }
        "403": { $ref: "#/components/responses/Problema" }
        "429": { $ref: "#/components/responses/MuitasTentativas" }
    post:
      operationId: carregarFotografiaHistorica
      summary: "Carrega o JSONL, confere tamanho, md5 e sha256 esperados, sanitiza e grava versão nova; mesmo sha256 devolve a existente (spec 094, cenários 1 a 10)"
      security: [{ sessao: [] }]
      x-auth: sessao
      x-papel: admin
      x-tenant: sessao
      x-limites: { rate-limit: "6/hora por sessao", corpo-max: 33554432 }
      x-externos: []
      x-agente: nao
      x-agente-motivo: "carga da fonte histórica é ato da direção (spec 094)"
      parameters:
        - { name: Idempotency-Key, in: header, schema: { type: string, format: uuid } }
      requestBody:
        required: true
        content:
          multipart/form-data:
            schema:
              type: object
              required: [arquivo, fonte, entidade, tamanhoEsperado, md5Esperado, sha256Esperado]
              properties:
                arquivo: { type: string, format: binary }
                fonte: { type: string, enum: [clickup] }
                entidade: { type: string, enum: [tarefa] }
                tamanhoEsperado: { type: integer, minimum: 1 }
                md5Esperado: { type: string, pattern: "^[0-9a-f]{32}$" }
                sha256Esperado: { type: string, pattern: "^[0-9a-f]{64}$" }
                driveArquivoId: { type: string, maxLength: 200, description: "só referência de origem; o servidor não baixa do Drive na v1" }
      responses:
        "201": { description: Versão nova, carregada, content: { application/json: { schema: { $ref: "#/components/schemas/FotografiaHistorica" } } } }
        "200": { description: Mesmo arquivo; a versão que já existe, content: { application/json: { schema: { $ref: "#/components/schemas/FotografiaHistorica" } } } }
        "400": { $ref: "#/components/responses/Problema" }
        "401": { $ref: "#/components/responses/Problema" }
        "403": { $ref: "#/components/responses/Problema" }
        "409": { $ref: "#/components/responses/Problema" }
        "413": { $ref: "#/components/responses/Problema" }
        "422": { description: "Rejeitada: hash, tamanho, linha, chave ou tipo fora do esperado; relatório por linha", content: { application/json: { schema: { $ref: "#/components/schemas/RelatorioFotografia" } } } }
        "429": { $ref: "#/components/responses/MuitasTentativas" }
  /v1/historico/fotografias/{id}:
    parameters:
      - { name: id, in: path, required: true, schema: { type: string, format: uuid } }
    get:
      operationId: verFotografiaHistorica
      summary: A fotografia e o relatório de integridade e estrutura (spec 094, cenário 4)
      security: [{ sessao: [] }]
      x-auth: sessao
      x-papel: admin
      x-tenant: sessao
      x-limites: { rate-limit: "60/min por sessao", corpo-max: 0 }
      x-externos: []
      x-agente: nao
      x-agente-motivo: "relatório da direção (spec 094)"
      responses:
        "200": { description: Fotografia e relatório, content: { application/json: { schema: { $ref: "#/components/schemas/RelatorioFotografia" } } } }
        "401": { $ref: "#/components/responses/Problema" }
        "403": { $ref: "#/components/responses/Problema" }
        "404": { $ref: "#/components/responses/Problema" }
        "429": { $ref: "#/components/responses/MuitasTentativas" }
  /v1/historico/fotografias/{id}/decisao:
    parameters:
      - { name: id, in: path, required: true, schema: { type: string, format: uuid } }
    post:
      operationId: decidirFotografiaHistorica
      summary: "Valida ou rejeita a versão carregada; validada pode virar a referência (spec 094, cenário 6)"
      security: [{ sessao: [] }]
      x-auth: sessao
      x-papel: admin
      x-tenant: sessao
      x-limites: { rate-limit: "30/min por sessao", corpo-max: 4096 }
      x-externos: []
      x-agente: nao
      x-agente-motivo: "decisão da direção (spec 094)"
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              additionalProperties: false
              required: [decisao]
              properties:
                decisao: { type: string, enum: [validar, rejeitar, tornar_referencia] }
                motivo: { type: string, maxLength: 500 }
      responses:
        "200": { description: Fotografia atualizada, content: { application/json: { schema: { $ref: "#/components/schemas/FotografiaHistorica" } } } }
        "400": { $ref: "#/components/responses/Problema" }
        "401": { $ref: "#/components/responses/Problema" }
        "403": { $ref: "#/components/responses/Problema" }
        "404": { $ref: "#/components/responses/Problema" }
        "409": { $ref: "#/components/responses/Problema" }
        "429": { $ref: "#/components/responses/MuitasTentativas" }
  /v1/historico/fotografias/{id}/permissoes:
    parameters:
      - { name: id, in: path, required: true, schema: { type: string, format: uuid } }
    get:
      operationId: listarPermissoesRegistrosHistoricos
      summary: "Permissão de cada registro por dimensão; filtro por situação, paginado (spec 094, cenários 11 a 16)"
      security: [{ sessao: [] }]
      x-auth: sessao
      x-papel: admin
      x-tenant: sessao
      x-limites: { rate-limit: "60/min por sessao", corpo-max: 0 }
      x-externos: []
      x-agente: nao
      x-agente-motivo: "administração de permissão é da direção (spec 094)"
      parameters:
        - { name: situacao, in: query, required: false, schema: { type: string, enum: [restrito, liberado, a_revisar] } }
        - { name: cursor, in: query, required: false, schema: { type: string, maxLength: 1000 } }
        - { name: tamanho, in: query, required: false, schema: { type: integer, minimum: 1, maximum: 100, default: 50 } }
      responses:
        "200": { description: Permissões, content: { application/json: { schema: { type: object, required: [itens, versaoPermissoes], properties: { itens: { type: array, items: { $ref: "#/components/schemas/PermissaoRegistroHistorico" } }, versaoPermissoes: { type: integer }, proximoCursor: { type: string } } } } } }
        "400": { $ref: "#/components/responses/Problema" }
        "401": { $ref: "#/components/responses/Problema" }
        "403": { $ref: "#/components/responses/Problema" }
        "404": { $ref: "#/components/responses/Problema" }
        "429": { $ref: "#/components/responses/MuitasTentativas" }
    put:
      operationId: validarPermissoesRegistrosHistoricos
      summary: "Valida em lote as dimensões de permissão de até 600 registros; sobe a versão das permissões (spec 094, cenário 16)"
      security: [{ sessao: [] }]
      x-auth: sessao
      x-papel: admin
      x-tenant: sessao
      x-limites: { rate-limit: "30/min por sessao", corpo-max: 65536 }
      x-externos: []
      x-agente: nao
      x-agente-motivo: "decisão da direção (spec 094)"
      parameters:
        - { name: Idempotency-Key, in: header, schema: { type: string, format: uuid } }
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              additionalProperties: false
              required: [idsExternos, versaoPermissoes]
              properties:
                idsExternos: { type: array, minItems: 1, maxItems: 600, items: { type: string, minLength: 1, maxLength: 40 } }
                versaoPermissoes: { type: integer, description: "a lida antes; diferente = 409 (outra pessoa mudou)" }
                espaco: { $ref: "#/components/schemas/DimensaoPermissao" }
                area: { $ref: "#/components/schemas/DimensaoPermissao" }
                cliente: { $ref: "#/components/schemas/DimensaoPermissao" }
                direcao: { $ref: "#/components/schemas/DimensaoPermissao" }
      responses:
        "200": { description: Lote validado, content: { application/json: { schema: { type: object, required: [atualizados, versaoPermissoes], properties: { atualizados: { type: integer }, versaoPermissoes: { type: integer } } } } } }
        "400": { $ref: "#/components/responses/Problema" }
        "401": { $ref: "#/components/responses/Problema" }
        "403": { $ref: "#/components/responses/Problema" }
        "404": { $ref: "#/components/responses/Problema" }
        "409": { $ref: "#/components/responses/Problema" }
        "413": { $ref: "#/components/responses/Problema" }
        "429": { $ref: "#/components/responses/MuitasTentativas" }
  /v1/historico/fotografias/{id}/reconciliacao:
    parameters:
      - { name: id, in: path, required: true, schema: { type: string, format: uuid } }
    get:
      operationId: reconciliarFotografiaHistorica
      summary: "Cruza por ID a fotografia com as tarefas importadas e o acervo, sem alterar nada (spec 094, cenários 27 e 28)"
      security: [{ sessao: [] }]
      x-auth: sessao
      x-papel: admin
      x-tenant: sessao
      x-limites: { rate-limit: "12/min por sessao", corpo-max: 0 }
      x-externos: []
      x-agente: { ferramenta: reconciliar_fotografia, autonomia: executar, descricao: "Cruza por ID a fotografia histórica do ClickUp com as tarefas importadas no NM e o acervo e explica cada divergência pela causa registrada; só leitura, só direção", evento: nenhum }
      parameters:
        - { name: categoria, in: query, required: false, schema: { type: string, enum: [em_todos, so_historico, fora_do_historico, metadado_divergente] } }
        - { name: cursor, in: query, required: false, schema: { type: string, maxLength: 1000 } }
        - { name: tamanho, in: query, required: false, schema: { type: integer, minimum: 1, maximum: 100, default: 50 } }
      responses:
        "200": { description: Reconciliação, content: { application/json: { schema: { $ref: "#/components/schemas/Reconciliacao" } } } }
        "400": { $ref: "#/components/responses/Problema" }
        "401": { $ref: "#/components/responses/Problema" }
        "403": { $ref: "#/components/responses/Problema" }
        "404": { $ref: "#/components/responses/Problema" }
        "429": { $ref: "#/components/responses/MuitasTentativas" }
  /v1/historico/registros/contagem:
    post:
      operationId: contarRegistrosHistoricos
      summary: "Contagem exata por IDs distintos, com agrupamento opcional, só no que a pessoa pode ver; só leitura (spec 094, cenários 18 a 23)"
      security: [{ sessao: [] }]
      x-auth: sessao
      x-papel: atendente
      x-tenant: sessao
      x-limites: { rate-limit: "120/min por sessao", corpo-max: 16384 }
      x-externos: []
      x-agente: { ferramenta: contar_registros, autonomia: executar, descricao: "Conta registros por IDs distintos, com filtros validados e agrupamento opcional, só no que a pessoa pode ver; devolve fotografia e assinatura; só leitura", evento: nenhum }
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: "#/components/schemas/ConsultaRegistros" }
      responses:
        "200": { description: Contagem, content: { application/json: { schema: { $ref: "#/components/schemas/ContagemRegistros" } } } }
        "400": { $ref: "#/components/responses/Problema" }
        "401": { $ref: "#/components/responses/Problema" }
        "404": { $ref: "#/components/responses/Problema" }
        "413": { $ref: "#/components/responses/Problema" }
        "422": { description: "Nome ambíguo ou inexistente; candidatos só do conjunto permitido", content: { application/problem+json: { schema: { $ref: "#/components/schemas/FiltroAmbiguo" } } } }
        "429": { $ref: "#/components/responses/MuitasTentativas" }
  /v1/historico/registros/lista:
    post:
      operationId: listarRegistrosHistoricos
      summary: "Lista paginada por chave, com a origem de cada item; cursor preso à fotografia e às permissões (spec 094, cenários 24 e 25)"
      security: [{ sessao: [] }]
      x-auth: sessao
      x-papel: atendente
      x-tenant: sessao
      x-limites: { rate-limit: "120/min por sessao", corpo-max: 16384 }
      x-externos: []
      x-agente: { ferramenta: listar_registros, autonomia: executar, descricao: "Lista registros com filtros validados, até 50 por página, com a origem de cada um; só leitura", evento: nenhum }
      requestBody:
        required: true
        content:
          application/json:
            schema:
              allOf:
                - { $ref: "#/components/schemas/ConsultaRegistros" }
                - type: object
                  properties:
                    ordenar: { type: string, enum: [linha, prazo, id] }
                    cursor: { type: string, maxLength: 1000 }
                    tamanho: { type: integer, minimum: 1, maximum: 50, default: 50 }
      responses:
        "200": { description: Página, content: { application/json: { schema: { $ref: "#/components/schemas/PaginaRegistros" } } } }
        "400": { $ref: "#/components/responses/Problema" }
        "401": { $ref: "#/components/responses/Problema" }
        "404": { $ref: "#/components/responses/Problema" }
        "409": { description: "As permissões mudaram; refaça a consulta", content: { application/problem+json: { schema: { $ref: "#/components/schemas/Problema" } } } }
        "413": { $ref: "#/components/responses/Problema" }
        "422": { description: Nome ambíguo ou inexistente, content: { application/problem+json: { schema: { $ref: "#/components/schemas/FiltroAmbiguo" } } } }
        "429": { $ref: "#/components/responses/MuitasTentativas" }
  /v1/historico/registros/valores-dos-filtros:
    get:
      operationId: valoresDosFiltrosHistoricos
      summary: "Valores existentes de cada filtro, com contagem, só do conjunto permitido (spec 094, cenário 17)"
      security: [{ sessao: [] }]
      x-auth: sessao
      x-papel: atendente
      x-tenant: sessao
      x-limites: { rate-limit: "120/min por sessao", corpo-max: 0 }
      x-externos: []
      x-agente: { ferramenta: valores_dos_filtros, autonomia: executar, descricao: "Valores de espaço, lista, status, prioridade e responsável que a pessoa pode ver, com contagem, para resolver nomes sem chute; só leitura", evento: nenhum }
      parameters:
        - { name: entidade, in: query, required: true, schema: { type: string, enum: [clickup_tarefa] } }
        - { name: base, in: query, required: false, schema: { type: string, enum: [historico, atual], default: historico } }
        - { name: fotografiaId, in: query, required: false, schema: { type: string, format: uuid } }
      responses:
        "200": { description: Valores, content: { application/json: { schema: { $ref: "#/components/schemas/ValoresDosFiltros" } } } }
        "400": { $ref: "#/components/responses/Problema" }
        "401": { $ref: "#/components/responses/Problema" }
        "404": { $ref: "#/components/responses/Problema" }
        "429": { $ref: "#/components/responses/MuitasTentativas" }
  /v1/caco/consulta-estruturada:
    get:
      operationId: verConsultaEstruturadaCaco
      summary: Se a consulta estruturada do Caco está ligada no escritório (spec 094, cenário 33)
      security: [{ sessao: [] }]
      x-auth: sessao
      x-papel: admin
      x-tenant: sessao
      x-limites: { rate-limit: "60/min por sessao", corpo-max: 0 }
      x-externos: []
      x-agente: nao
      x-agente-motivo: "chave de operação da direção (spec 094)"
      responses:
        "200": { description: Estado, content: { application/json: { schema: { type: object, required: [ligada], properties: { ligada: { type: boolean } } } } } }
        "401": { $ref: "#/components/responses/Problema" }
        "403": { $ref: "#/components/responses/Problema" }
        "429": { $ref: "#/components/responses/MuitasTentativas" }
    put:
      operationId: trocarConsultaEstruturadaCaco
      summary: Liga ou desliga a consulta estruturada do Caco no escritório, sem deploy; auditado (spec 094, cenário 33)
      security: [{ sessao: [] }]
      x-auth: sessao
      x-papel: admin
      x-tenant: sessao
      x-limites: { rate-limit: "30/min por sessao", corpo-max: 1024 }
      x-externos: []
      x-agente: nao
      x-agente-motivo: "o agente não liga nem desliga a si mesmo (spec 094)"
      requestBody:
        required: true
        content:
          application/json:
            schema: { type: object, additionalProperties: false, required: [ligada], properties: { ligada: { type: boolean } } }
      responses:
        "200": { description: Estado novo, content: { application/json: { schema: { type: object, required: [ligada], properties: { ligada: { type: boolean } } } } } }
        "400": { $ref: "#/components/responses/Problema" }
        "401": { $ref: "#/components/responses/Problema" }
        "403": { $ref: "#/components/responses/Problema" }
        "429": { $ref: "#/components/responses/MuitasTentativas" }

components:
  schemas:
    ConsultaRegistros:
      type: object
      additionalProperties: false
      required: [entidade]
      properties:
        entidade: { type: string, enum: [clickup_tarefa] }
        base: { type: string, enum: [historico, atual], default: historico }
        fotografiaId: { type: string, format: uuid, description: "vazio: a referência" }
        filtros:
          type: object
          additionalProperties: false
          properties:
            espacos: { type: array, maxItems: 20, items: { type: string, maxLength: 200 } }
            pastas: { type: array, maxItems: 20, items: { type: string, maxLength: 200 } }
            listas: { type: array, maxItems: 20, items: { type: string, maxLength: 200 } }
            status: { type: array, maxItems: 20, items: { type: string, maxLength: 200 } }
            prioridades: { type: array, maxItems: 20, items: { type: string, maxLength: 200 } }
            responsaveis: { type: array, maxItems: 20, items: { type: string, maxLength: 200 } }
            situacaoResponsaveis: { type: array, items: { type: string, enum: [com_responsavel, lista_vazia, nulo] } }
            situacaoPrazo: { type: array, items: { type: string, enum: [valido, nulo, texto_nao_data] } }
            prazo: { $ref: "#/components/schemas/IntervaloDeDatas" }
            inicio: { $ref: "#/components/schemas/IntervaloDeDatas" }
            arquivada: { type: array, maxItems: 20, items: { type: string, maxLength: 200 } }
            validacaoOperacional: { type: array, maxItems: 20, items: { type: string, maxLength: 200 } }
            ids: { type: array, maxItems: 100, items: { type: string, minLength: 1, maxLength: 40 } }
        agruparPor: { type: string, enum: [espaco, pasta, lista, status, prioridade, responsavel, situacao_prazo, mes_prazo, validacao_operacional] }
    IntervaloDeDatas:
      type: object
      additionalProperties: false
      properties:
        de: { type: string, format: date, description: "inclusive, fuso de Brasília" }
        ate: { type: string, format: date, description: "inclusive, fuso de Brasília" }
    ContagemRegistros:
      type: object
      required: [total, base, assinatura, filtrosAplicados, avisos]
      properties:
        total: { type: integer, description: "IDs distintos que a pessoa pode ver" }
        grupos: { type: array, items: { type: object, required: [rotulo, total], properties: { chave: { type: [string, "null"] }, rotulo: { type: string }, total: { type: integer } } } }
        multiValor: { type: boolean }
        base: { type: string, enum: [historico, atual] }
        fotografia: { $ref: "#/components/schemas/FotografiaResumo" }
        assinatura: { type: string, pattern: "^[0-9a-f]{64}$" }
        filtrosAplicados: { type: object, additionalProperties: true }
        avisos: { type: array, items: { type: string } }
    PaginaRegistros:
      type: object
      required: [itens, total, base, assinatura, avisos]
      properties:
        itens: { type: array, items: { $ref: "#/components/schemas/RegistroHistorico" } }
        total: { type: integer }
        proximoCursor: { type: string }
        base: { type: string, enum: [historico, atual] }
        fotografia: { $ref: "#/components/schemas/FotografiaResumo" }
        assinatura: { type: string, pattern: "^[0-9a-f]{64}$" }
        avisos: { type: array, items: { type: string } }
    RegistroHistorico:
      type: object
      required: [idExterno, linha, hashLinha, camposAusentes]
      description: "Valores como vieram na cópia sanitizada; nulo continua nulo, lista vazia continua vazia"
      properties:
        idExterno: { type: string }
        titulo: { type: [string, "null"] }
        espaco: { type: [string, "null"] }
        pasta: { type: [string, "null"] }
        lista: { type: [string, "null"] }
        statusHistorico: { type: [string, "null"] }
        prioridadeHistorica: { type: [string, "null"] }
        inicioTexto: { type: [string, "null"] }
        inicioEm: { type: [string, "null"], format: date-time }
        prazoTexto: { type: [string, "null"] }
        prazoEm: { type: [string, "null"], format: date-time }
        arquivadaHistorico: { type: [string, "null"] }
        responsaveis: { type: [array, "null"], items: { type: string } }
        validacaoOperacional: { type: [string, "null"] }
        linkOriginal: { type: [string, "null"] }
        fonteOrigem: { type: [string, "null"] }
        linha: { type: integer }
        hashLinha: { type: string }
        camposAusentes: { type: array, items: { type: string } }
        tarefaNm: { type: [string, "null"], format: uuid }
        fontesAcervo: { type: array, items: { type: object, required: [nome], properties: { nome: { type: string }, caminho: { type: string } } } }
    FotografiaResumo:
      type: object
      required: [id, sha256, estado, referencia]
      properties:
        id: { type: string, format: uuid }
        sha256: { type: string }
        driveArquivoId: { type: [string, "null"] }
        estado: { type: string, enum: [carregada, validada, rejeitada] }
        referencia: { type: boolean }
    FotografiaHistorica:
      allOf:
        - { $ref: "#/components/schemas/FotografiaResumo" }
        - type: object
          required: [fonte, entidade, nomeArquivo, md5, tamanhoBytes, linhas, idsDistintos, criadaEm]
          properties:
            fonte: { type: string, enum: [clickup] }
            entidade: { type: string, enum: [tarefa] }
            nomeArquivo: { type: string }
            md5: { type: string }
            tamanhoBytes: { type: integer }
            linhas: { type: integer }
            idsDistintos: { type: integer }
            motivo: { type: [string, "null"] }
            carregadaPor: { type: [string, "null"] }
            validadaPor: { type: [string, "null"] }
            criadaEm: { type: string, format: date-time }
            validadaEm: { type: [string, "null"], format: date-time }
    RelatorioFotografia:
      type: object
      required: [fotografia, chaves, problemas]
      properties:
        fotografia: { $ref: "#/components/schemas/FotografiaHistorica" }
        repetidosIdenticos: { type: integer }
        chaves: { type: array, items: { type: object, required: [nome, presentes, nulos, tipos], properties: { nome: { type: string }, presentes: { type: integer }, nulos: { type: integer }, tipos: { type: object, additionalProperties: { type: integer } } } } }
        datas: { type: object, properties: { lidas: { type: integer }, emTexto: { type: integer } } }
        sanitizados: { type: array, items: { type: object, required: [linha, campo], properties: { linha: { type: integer }, campo: { type: string } } } }
        aRevisar: { type: integer }
        problemas: { type: array, maxItems: 200, items: { type: object, required: [linha, motivo], properties: { linha: { type: integer }, campo: { type: string }, motivo: { type: string } } } }
    DimensaoPermissao:
      type: object
      additionalProperties: false
      required: [estado]
      properties:
        estado: { type: string, enum: [identificada, liberada_admin, nao_identificada] }
        espacoId: { type: string, format: uuid }
        areas: { type: array, items: { type: string, enum: [juridico, comercial, marketing, financeiro, atendimento] } }
        clienteId: { type: string, format: uuid }
        restritaDirecao: { type: boolean }
    PermissaoRegistroHistorico:
      type: object
      required: [idExterno, espaco, area, cliente, direcao, visivelAEquipe]
      properties:
        idExterno: { type: string }
        espaco: { $ref: "#/components/schemas/DimensaoPermissao" }
        area: { $ref: "#/components/schemas/DimensaoPermissao" }
        cliente: { $ref: "#/components/schemas/DimensaoPermissao" }
        direcao: { $ref: "#/components/schemas/DimensaoPermissao" }
        visivelAEquipe: { type: boolean, description: "falso se alguma dimensão está nao_identificada" }
        aRevisar: { type: boolean }
        validadaPor: { type: [string, "null"] }
        validadaEm: { type: [string, "null"], format: date-time }
    Reconciliacao:
      type: object
      required: [resumo, itens, assinatura]
      properties:
        resumo: { type: object, additionalProperties: { type: integer } }
        itens:
          type: array
          items:
            type: object
            required: [idExterno, categoria]
            properties:
              idExterno: { type: string }
              categoria: { type: string, enum: [em_todos, so_historico, fora_do_historico, metadado_divergente] }
              causa: { type: string, description: "a causa registrada, ou 'sem causa registrada'" }
              divergencias: { type: array, items: { type: object, required: [campo], properties: { campo: { type: string }, historico: {}, atual: {} } } }
        proximoCursor: { type: string }
        assinatura: { type: string }
    ValoresDosFiltros:
      type: object
      required: [dimensoes]
      properties:
        dimensoes: { type: object, additionalProperties: { type: array, items: { type: object, required: [valor, total], properties: { valor: { type: [string, "null"] }, total: { type: integer } } } } }
    FiltroAmbiguo:
      allOf:
        - { $ref: "#/components/schemas/Problema" }
        - type: object
          properties:
            campo: { type: string }
            candidatos: { type: array, maxItems: 20, items: { type: string } }
```

A chave tem rota própria em vez de um campo novo no `PUT /v1/caco/config` (spec 078): o `PUT` de hoje troca a config
inteira, e a tela atual, que não manda o campo, desligaria a consulta a cada salvamento.

`x-papel: atendente` nas consultas é o mínimo; a regra cumulativa da seção "Permissões" decide o que cada pessoa vê.
`Problema` (schema, linha 143, e response, linha 5032) e `MuitasTentativas` (linha 5037) são os que o contrato já usa; nulo segue o padrão 3.1 do contrato (`type: [string, "null"]`).

## Fase 2 — integração, correções e validação (Thiago, 20/12/2026)

Autorizada pelo Thiago em 20/12/2026. Decisões e padrão proposto (a orquestradora fixa; o que mudar vira correção):

1. **Cliente ou espaço inválido restringe.** Cliente excluído, inexistente ou de outro escritório, e espaço apagado,
   inexistente ou de outro escritório, tornam o registro restrito (só admin) na hora da consulta, sem depender de FK.
   O PUT de permissões recusa (400) espaço ou cliente que não existe no escritório.
2. **Trava do cliente invalida a paginação.** O escopo do cursor passa a incluir a lista de clientes travados e a de
   clientes válidos; travar ou destravar um cliente, ou excluí-lo, no meio da paginação dá 409, como as demais mudanças.
3. **Todos os caminhos com o mesmo predicado.** Contagem, agrupamento, valores dos filtros, lista, `fontesAcervo`,
   `tarefaNm` e reconciliação (só admin) provados por uma matriz de teste: registro restrito nunca aparece para quem
   não é admin, nem como número, grupo, candidato, item, fonte ou tarefa.
4. **Revisão dos sanitizados** (`GET/POST /v1/historico/fotografias/{id}/revisao`): o admin vê só a cópia mascarada e
   os caminhos dos campos; decide `liberar` (tira o `a_revisar`) ou `manter_restrito`, sempre com motivo. Cada decisão
   fica numa tabela que não aceita UPDATE, DELETE nem TRUNCATE (`revisoes_registros_historicos`, migration 0240),
   audita em `consultas_agente_interno` e sobe a versão das permissões. O original cifrado nunca é lido por rota.
   Sem `x-agente`: liberar o que teve credencial mascarada é decisão humana de segurança.
5. **422 sem fotografia.** O arquivo recusado devolve `RelatorioRejeitado` (o que foi calculado sobre os bytes e os
   problemas), sem id, estado nem fotografia.
6. **Seletores** de espaço e cliente na tela de permissões pelas rotas que já existem (`/v1/clicknm/espacos`,
   `/v1/clientes`), do escritório da sessão; o servidor confere de novo.
7. **O Caco não inventa.** Toda resposta do agente `registros` passa por uma conferência no código: número, data e
   responsável citados têm de estar no resultado das ferramentas daquele pedido; se não estiverem, a resposta é
   trocada pela versão montada pelo código a partir do resultado (total, grupos, itens e assinatura).
8. **Testes com o modelo real** preparados atrás de variável de ambiente com chave de teste (nunca a de produção),
   com dados sintéticos; não rodam no CI nem sem a variável.
9. **Qualidade:** os 13 apontamentos de lint da 094 corrigidos; as 4 falhas que já existiam na suíte e o panic
   "closed pool" do gate de segurança investigados, com causa e impacto escritos; o gate de segurança tem de passar
   para as rotas da 094.
10. **Auditoria independente:** `agente-qa` e um revisor de segurança que não participaram da implementação.

A Fase 3 (importar os 573 registros reais) espera autorização expressa do Thiago.

### Correções da auditoria independente (20/12/2026)

QA e revisão de segurança independentes acharam falhas; todas corrigidas no branch, cada uma com o teste que a reproduz:

| Achado | Correção |
|---|---|
| Sanitização deixava passar `senha Abc@1`, `metadados.senha`, `Bearer`, `sk_live_`, número JSON sob chave sensível | Máscara olha o nome da chave e mascara o valor inteiro; padrões novos; palavra sensível sem valor reconhecido manda o registro para a revisão; `clickup_id` com cara de segredo recusa a carga (não vira ID falso) |
| `manter_restrito` depois de `liberar` não escondia de novo | `manter_restrito` volta `a_revisar=true` e sobe a versão (cursor 409) |
| Cliente `liberada_admin` furava a trava do cliente | O `cliente_id` do mapa fica gravado em `liberada_admin`; a trava vale sempre |
| Base `atual` ignorava a trava do cliente | Tarefa de hoje de cliente travado sai para quem não é admin (`tarefas.cliente_id`) |
| Tela de permissões dizia "visível à equipe" para registro de cliente travado | Leitura dos travados na listagem do admin |
| Conferência do Caco aceitava responsável de uma palavra, número no papel errado, por extenso, prazo relativo | Números por papel, responsáveis contra os devolvidos, extenso 0–999, prazos relativos no fuso de Brasília |
| Conteúdo do registro entrava no modelo como texto confiável | Resultado da ferramenta marcado como dado não confiável; número que só existe em texto livre não prova contagem |
| Chave desligada: aviso só saía se o classificador escolhesse `registros` | Pergunta de contagem em qualquer domínio sai com o aviso de que não é contagem exata (trocado em 28/12/2026, ver cenário 32) |

Ficam para decisão do Thiago: hash sem sal da linha original no banco; trilha histórica das permissões (hoje só a auditoria);
critério de área na base atual (a tarefa de hoje não tem área); cursor que invalida ao criar qualquer cliente (seguro, incômodo).

## Fase 2 complementar (Thiago, 20/12/2026)

Autorizada pelo Thiago depois do ponto de controle; a Fase 3 continua sem autorização.

| Item | O que ficou |
|---|---|
| 1. HMAC da linha original | Migration 0241 renomeia `hash_linha_original` para `hmac_linha_original` e cria `chave_hmac_versao` (1). Chave `HISTORICO_HMAC_CHAVE` (base64, ≥ 32 bytes, diferente da `CHAVE_CIFRA`, conferida em tempo constante). Sem a chave as rotas sobem e só a carga recusa |
| 2. Histórico imutável das permissões | Migration 0242 cria `eventos_permissoes_historicas` (gatilhos recusam UPDATE, DELETE e TRUNCATE; FK composta com o tenant). Validar em lote, liberar e manter restrito gravam o evento no mesmo comando SQL da mudança, com antes, depois, versão, quem e quando. Rota `GET /v1/historico/fotografias/{id}/permissoes/eventos`, só admin |
| 3. Área não identificada na base atual | Tarefa de hoje não tem área (tarefas, listas e espaços sem coluna de área; `clientes.area` usa outro vocabulário). Por isso a base atual inteira fica só do admin: a equipe recebe 403 nas rotas e o Caco diz que só administradores consultam, sem número. A área é conferida antes da trava, para nunca sair "0". Telas do ClickNM e `agente/tarefas` não usam esse caminho. Liberar à equipe exige a fonte de área por tarefa (decisão do Thiago, com migration) |
| 4. Invalidação preventiva | Mantida: qualquer mudança no escopo (papel, espaços, áreas, travados, válidos) dá 409 no cursor |
| 5. Precisão do Caco | Conta derivada, aproximação ("umas 30"), extenso até 999.999, prazo por dia da semana e responsável só contra os responsáveis devolvidos (nome do título ou da lista não serve). O que ainda escapa está em `docs/produto/094-validacao-ia.md` |
| 6. Nomes e trava | Contrato e telas trazem nomes de usuário, espaço e cliente em vez de IDs; id sem nome mostra "nome indisponível". Cliente travado tem selo na tabela e no seletor (a lista de clientes passou a trazer `processamentoAutorizado`) |
| 7. Teste com o modelo real | `scripts/eval-caco-registros.sh`: a chave de teste vem só de um arquivo fora do repositório (`NM_EVAL_CHAVE_ARQUIVO`) e entra só no ambiente do `go test`; chave em variável é recusada; o banco tem de ser local (URL com `host=`/`dbname=` na query e variáveis `PG*` recusadas). A Anthropic não aceita segredo de rede da nuvem, então roda na máquina do Thiago: `scripts/windows/avaliar-caco.ps1` (Docker Desktop, banco em memória, chave apagada no fim). Roteiro de 10 categorias com relatório em `NM_EVAL_RELATORIO` |


## Revisão proposta P2 (aguarda aprovação)

- **Status:** proposta, aguarda aprovação expressa do Thiago. Nada desta seção está implementado; o que está acima
  continua valendo até a aprovação.
- **Decisão:** [036 — fatos pelo código, interpretação pela IA](../decisoes/036-fatos-pelo-codigo-interpretacao-pela-ia.md),
  que revisa a [035](../decisoes/035-caco-rastreio-pelo-codigo.md).
- **Por quê:** a rodada 3 deu 78/95 críticas na resposta final, com seis ausências falsas, cinco delas escritas pelo
  próprio código. A conferência textual (1.750 linhas, 67 regex) não converge (`PONTO_DE_CONTROLE_SPEC_094.md`,
  seção 23). O Thiago: "Não quero continuar indefinidamente acrescentando expressões regulares".

**O que muda no comportamento (resumo da 036):**
1. O modelo escolhe ferramentas, base e filtros, e termina pela ferramenta interna `responder` (ato, fontes, campos e,
   se quiser, uma interpretação). Ele não escreve mais número, nome, data, prazo, ausência, recusa nem fonte.
2. O módulo devolve evidência estruturada: total, grupos, itens com o estado de cada campo (preenchido, nulo, lista
   vazia, texto que não é data, inexistente), lacunas, recusa com escopo, candidatos, fotografia e assinatura.
3. O código escreve os fatos com templates em pt-BR, com variação controlada e determinística. A ausência só sai de
   uma lacuna da evidência.
4. A interpretação vem depois dos fatos, rotulada "Leitura:" ou "Sugestão:", sem algarismo, data, nome novo nem
   ausência. Reprovada, sai só ela.
5. Cada consulta é uma parte: a recusa de uma não apaga o resultado da outra; histórico e atual podem aparecer na mesma
   resposta, em partes separadas, nunca somadas (o item 21 fica: as bases não se misturam).
6. Permissão no módulo, tenant pela identidade e rodapé "Fontes:" do código continuam iguais. `valores_dos_filtros`
   entra no rodapé marcado "só nomes", sem contagem.
7. O núcleo (`api/internal/agente/fatos/`) serve aos outros domínios (jurídico, comercial, financeiro, atendimento,
   gestão) por adaptador e vocabulário.

**O que não muda:** contrato (`responder` é interna), migrations (nenhuma; a chave é `NM_CACO_FATOS` por tenant), o
orquestrador, o módulo `historico`, as regras de permissão, cursor, assinatura e auditoria desta spec.

**Migração:** em oito etapas com critério de saída (contrato da evidência, formatador, `responder`, caminho novo por
chave com o antigo de fallback, replay das 66 e das 107, adversariais, rodada paga 4, desligar o antigo). Meta: 95/95
críticas na resposta final, zero ausência falsa escrita pelo código, zero troca do certo, zero vazamento, sem
flexibilizar a régua. Detalhes, exemplos, riscos, impacto por arquivo e critérios de aceitação na 036.
