# 089 — Auditoria do acervo do ClickUp no Caco

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)

## Definição do dono

- **Quem usa:** o Thiago (admin) e a equipe que pergunta ao Caco.
- **Por quê:** "251 arquivos Markdown preparados [...] O CACO relata que a conta possui 506 arquivos, sendo 367 indexados,
  mas não consegue identificar quantos pertencem especificamente ao ClickUp."
- **A ideia (palavras do Thiago, 18/12/2026):** "Não precisamos reconstruir o RAG. Precisamos validar e aproveitar a
  infraestrutura que você já implementou." Itens: 1. auditoria dos 251 arquivos (indexados, pendentes, com falha);
  2. indexação recursiva das 25 subpastas; 3. duplicidade e atualização incremental; 4. fonte exata em cada resposta do
  Caco; 5. separação entre conhecimento interno e atendimento externo; 6. restrição das permissões da pasta do Drive;
  7. registro das consultas efetivamente executadas, impedindo que o Caco simule acessos.
- **O que a pessoa vê:** no cartão do Google Drive (Conexões), a auditoria de uma pasta por subpasta, as pastas
  permitidas e as últimas consultas do Caco; no chat, cada resposta do acervo termina com as fontes consultadas e o link.

## O que já existia (verificado no código em 18/12/2026)

| Item | Já existe | Falta |
|---|---|---|
| 2 recursivo | `drive/importar_pasta.go:88` percorre subpastas sem limite de profundidade, pagina e evita ciclo | provar as 25 subpastas: entra na auditoria |
| 3 duplicidade | chave `drive_arquivos(tenant_id, arquivo_id)`; só reimporta se `modifiedTime` mudou (`drive/importar.go:160`); hash de conteúdo não reindexa (`conhecimento/indexar.go:35`) | nada |
| 5 interno/externo | `fontes_conhecimento.interno` (0209), filtro em `conhecimento/queries.sql:88,109,121`, teste `interno_test.go:15` | nada |
| 6 permissões | escopo `drive.readonly`, só admin conecta | a sincronização de 5 min lê **todo** o Drive da conta (por isso 506 > 251) |
| 1, 4, 7 | `VerSituacao` conta todo o Drive e chama de "indexado" o que virou fonte, mesmo falha; a citação é só pedida no prompt; `consultas_conhecimento` não liga a consulta à resposta | tudo abaixo |

## Comportamento esperado

1. **Auditoria (item 1 e 2).** Dado o link ou id de uma pasta do Drive, quando o admin (ou o Caco, pela ferramenta
   `auditar_pasta_drive`) pede a auditoria, então o sistema percorre a pasta **ao vivo** com todas as subpastas e cruza
   cada arquivo com `drive_arquivos` e `fontes_conhecimento`, devolvendo: total no Drive, número de subpastas,
   `indexados` (fonte `pronta` da mesma versão que está no Drive), `pendentes` (fonte `indexando`), `falhas` (fonte
   `falhou|sem_texto|sem_credencial` ou arquivo pulado com motivo), `naoImportados` (no Drive e nunca visto, ou mudado
   depois da importação: "versão nova ainda não importada"), a mesma conta por subpasta de primeiro nível e a lista dos
   problemas (até 200: caminho, situação, motivo, link do Drive).
   Pasta nativa do Google (pasta, atalho) não conta como arquivo.
2. **Reimportar só o que falta.** Dado o resultado com `naoImportados` ou `falhas`, quando o Caco ou o admin chama a
   importação da pasta, então só esses entram (a chave por `arquivo_id` + `modifiedTime` já impede duplicar).
3. **Fonte exata (item 4).** Dada uma resposta do acervo com trechos achados, então o código (não o modelo) acrescenta
   ao fim do texto "Fontes consultadas:" com até 5 fontes distintas, em ordem de nota, cada uma com o caminho e o link
   do Drive quando a fonte veio do Drive (`https://drive.google.com/file/d/<arquivo_id>/view`). Lei e jurisprudência
   saem com o nome fixo delas. Sem trecho achado continua a frase fixa `SemAcervo`, sem rodapé.
4. **Pastas permitidas (item 6).** Dado o admin com uma ou mais pastas permitidas (até 20), quando a sincronização
   periódica roda, então ela percorre só essas pastas (com subpastas) no lugar de ler o Drive inteiro; arquivo fora delas
   não entra. Lista vazia não importa nada (corrigido em 26/12/2026: lia o Drive inteiro). Na auditoria, `foraDasPermitidas` conta as fontes do Drive já
   na base cujo caminho não está em nenhuma pasta permitida (só informa, não arquiva).
   Com pastas permitidas, a importação pedida ao Caco (`importar_pasta_drive`) ou pelo comando `nm drive-importar-pasta`
   só aceita pasta permitida ou dentro de uma (subindo pelas pastas-mãe); fora delas, o Caco responde que a pasta não
   está entre as que ele lê e que o administrador acrescenta em Conexões (Thiago, 18/12/2026: "corrige a importação
   para respeitar as pastas").
   **Desde 28/12/2026** vale também para o que o Caco lê direto do Drive, em qualquer papel, admin incluso: `ler_documento`
   por link ou id só importa arquivo que está numa pasta permitida ou dentro de uma, e `listar_pasta_drive` e
   `auditar_pasta_drive` só abrem essas pastas. Fora delas nada é importado, e a resposta diz que está fora das pastas
   liberadas para o Caco e que a administração pode liberar em Conexões. A conferência sobe pelas pastas-mãe no Google
   (até 30 lidas); item sem pasta-mãe visível para a conta conta como fora. Arquivo já na base segue só o filtro de visão
   de quem pede. Sem pasta escolhida, a sincronização não importa nada e o pedido por link segue aceitando qualquer
   pasta. A auditoria da tela (admin) segue aberta, para avaliar a pasta antes de liberar.
5. **Registro das consultas (item 7).** Toda ferramenta que o agente interno executa grava uma linha em
   `consultas_agente_interno`: quem perguntou, ferramenta, resultado (`ok|erro|recusada`), quantos itens voltaram e as
   fontes devolvidas (nomes), sem o texto da pergunta (spec 022); na jurisprudência, também o tema que saiu (spec 115,
   item 12a). O admin vê as últimas 100 no cartão do Drive.
   O rodapé do item 3 sai só das fontes que o registro mostra que voltaram nesta resposta: o Caco não tem como citar
   fonte que não consultou.
6. **Falhas.** Drive desconectado: 409 "Conecte o Google Drive primeiro." Pasta inexistente ou sem acesso: 404
   "Não achei essa pasta no Drive conectado." Google fora do ar ou limite: 503. A auditoria passa de 20 min: devolve o
   parcial com `parcial: true`.

## Fora do escopo

Reconstruir o RAG, trocar embedding, mudar o escopo OAuth (seguir `drive.readonly`), alterar compartilhamento no
Google (o sistema só lê; restringir quem vê a pasta é no Google), arquivar automaticamente o que está fora das pastas.

## Dados

- `drive_contas.pastas_permitidas jsonb NOT NULL DEFAULT '[]'` (`[{id, nome}]`), módulo drive. Migration 0218.
- `consultas_agente_interno` (módulo orquestrador, migration 0219): `id uuid`, `tenant_id`, `usuario_id`, `ferramenta`,
  `resultado` (`ok|erro|recusada`), `itens int`, `fontes text[]`, `criada_em`. Índice `(tenant_id, criada_em DESC)`.
  Só insert; nunca a pergunta.

## API

- `GET /v1/conexoes/drive/auditoria?pasta=<link ou id>` — admin, `x-agente: auditar_pasta_drive`.
- `GET|PUT /v1/conexoes/drive/pastas` — admin; `x-agente: nao` (quem decide o que o Caco pode ler é pessoa).
- `GET /v1/agente-interno/consultas?limite=` — admin; `x-agente: nao` (é a fiscalização do próprio agente).

## Agente integrado

- **Tipo:** Agentic Feature. O Caco ganha `auditar_pasta_drive` (só leitura) e já tem `importar_pasta_drive` para
  reimportar o que falta. Não pode mudar as pastas permitidas nem apagar fonte.
- A importação pedida ao Caco é um job (fila `demorada`): uma por pasta de cada vez, atravessa o reinício do servidor pulando o que já entrou e avisa o resultado uma vez na conversa.
- **Teste que prova:** a ferramenta devolve a conta por subpasta e o rodapé das fontes vem das consultas gravadas.

## Valor e medição

Elimina a contagem manual "quantos dos 251 entraram". Mede: `naoImportados + falhas` da pasta do ClickUp chega a 0.
