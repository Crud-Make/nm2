# 022 — Base de conhecimento (RAG) dos agentes

- **Status:** aprovada pelo Thiago em 25/10/2026 ("aprovado")

## Definição do dono

- **Quem usa:** o escritório cadastra o material; o agente de Atendimento (spec 018) consulta.
- **Por quê:** "verifique como é feito RAG pra alimentar a IA"; "vamos criar agora" (Thiago, 25/10/2026).
- **A ideia:** a IA responde áreas de atuação, documentos e honorários de tabela pelo material do escritório, sem inventar
  (estudo `docs/produto/estudos/agentes.md:13,54`, recomendada 5).
- **O que a pessoa vê:** tela "Conhecimento" com FAQ e documentos, status de cada um; no agente, quais materiais ele lê.
- **Provedor do embedding:** OpenAI `text-embedding-3-small` (Thiago, 25/10: "OpenAI"), chave da plataforma em env
  (`OPENAI_API_KEY`), como a decisão 010; a Anthropic não tem embedding.
- **Materiais da 1ª versão:** FAQ e documento (Thiago, 25/10: "FAQ + documento").

## Problema

Sem material, o agente da 018 só tem as instruções: pergunta de fato (documento necessário, área, valor de tabela) ou
vira "vou confirmar" e passa ao humano, ou corre risco de inventar. Isso devolve trabalho manual à equipe.

## Comportamento esperado

Padrão proposto a partir do nm-connect (só a regra; caminhos relativos ao `Crud-Make/nm-connect`).

Material
1. **Dado** um usuário na tela Conhecimento, **quando** cola um FAQ com `## Pergunta:`/`## Resposta:`, **então** cada
   resposta vira um trecho inteiro, e só resposta longa é dividida (`workers/rag-indexer.ts:188-205`).
2. **Dado** um upload de PDF, MD ou TXT de até 20 MB, ou texto colado, **quando** salva, **então** o texto é extraído e
   dividido por parágrafo e depois por frase, em trechos de até 1500 caracteres com 200 de sobreposição (`lib/ai/rag/chunker.ts:23-79`).
3. **Dado** um arquivo acima de 20 MB, **então** 413 com mensagem de gente (`app/api/v1/ai/knowledge/sources/upload/route.ts:45`).
   Desde 16/12/2026 o limite do envio é 200 MB. O arquivo vai aos pedaços para o disco, nunca inteiro para a memória, e o que
   falha não deixa sobra (28/12/2026). A leitura confere o tamanho antes de carregar: texto extraído acima de 20 MB, áudio acima de
   25 MB e foto que não dá para reduzir acima de 20 MB ficam `sem_texto` com o motivo; o arquivo continua guardado.
4. **Dado** um PDF só de imagem, **então** a fonte fica `sem_texto` com "envie a versão com texto selecionável"; sem OCR (`lib/ai/rag/ingest/documento.ts:46-60`).
5. **Dado** `.docx` ou `.xlsx`, **então** recusa ensinando a salvar em PDF ou TXT.
6. **Dado** um PDF que trava a extração, **então** o job para em 60 s e a fonte fica `falhou` (`extractors/pdf.ts:91-106`).

Indexação (job River, na fila `indexacao`, 3 por vez, separada da fila das mensagens)
7. **Dado** uma fonte salva, **quando** o job indexa, **então** cria versão nova e só a ativa se todos os trechos
   gravaram; se falhar, a versão anterior segue no ar; versão vazia nunca é ativada (`rag-indexer.ts:416-491`).
8. **Dado** conteúdo com o mesmo hash e o mesmo modelo de embedding da versão ativa, **então** não reindexa nem gasta chave (`rag-indexer.ts:386-408`).
9. **Dado** a chave de embedding ausente ou inválida, **então** a fonte fica `sem_credencial`, o job tenta de novo em 1 h
   e sai aviso na Central (spec 013) (`rag-indexer.ts:63,595-620`).
10. **Dado** o provedor fora do ar ou timeout, **então** o River repete com backoff; a versão anterior segue valendo.
    Na última tentativa a fonte fica `falhou`, mesmo com o prazo do job vencido, nunca `indexando` para sempre (28/12/2026).
11. **Dado** uma fonte arquivada, **então** sai da busca na hora; nome único por escritório entre as ativas.
    Desde 28/12/2026 o admin também arquiva pela tela a fonte do Drive (o texto dela continua sem edição); a do ClickUp e a
    ligada à pasta de um cliente continuam recusadas (409). O Caco não abre fonte arquivada nem pelo link do arquivo.

Busca no turno do agente
12. **Dado** um agente com materiais escolhidos, **então** o turno recebe a ferramenta `consultar_conhecimento(pergunta)`;
    sem material, a ferramenta não aparece (`lib/agent-engine/agent/inbound-turn.ts:4437-4445`).
13. **Dado** a ferramenta, **então** a instrução dela manda consultar antes de responder dúvida de fato e, sem resultado,
    dizer que vai confirmar, nunca chutar (`inbound-turn.ts:438-446`).
14. **Dado** uma consulta, **então** busca por cosseno só no tenant, só nas fontes do agente, só na versão ativa e só no
    mesmo modelo de embedding; devolve até 5 trechos com nota ≥ 0,40 (`supabase/migrations/..._0181_...sql:437-466`, `search-knowledge.ts:90-120`).
15. **Dado** o resultado, **então** o modelo recebe texto, nota e nome da fonte, nunca id interno (`inbound-turn.ts:3444-3450`).
16. **Dado** falha na busca ou sem chave, **então** a ferramenta devolve "responda com o que já sabe e não invente", sem
    erro ao cliente (`search-knowledge.ts:150-175`).
17. **Dado** cada consulta, **então** grava acertos, melhor nota, limiar, fontes e agente, sem o texto da pergunta (migration 0086).
18. **Dado** a aba Testar do agente (spec 018), **então** a busca roda igual ao atendimento real.
19. **Dado** um escritório, **então** nunca lê trecho de outro (teste de isolamento de tenant).
20. **Dado** o provedor de embedding sem chave, sem crédito ou fora do ar (correção do 503, 27/12/2026), **quando** alguém busca,
    **então** roda só a busca por palavra, com os mesmos filtros de escritório, agente, cliente, direção e área; os itens vêm com
    nota 0, sem `melhorNota` e com `soPorPalavra: true`. Sem trecho por palavra, volta o erro do provedor (503), nunca uma lista
    vazia: a base não foi consultada por inteiro, e "não encontrei" seria falso.

## Fora do escopo

- Conversas antigas como material: exige anonimização e revisão (`lib/ai/rag/ingest/conversations.ts`); fica para depois.
- OCR, site/URL, `.docx`, `.xlsx`, CSV, catálogo de loja (Nuvemshop não serve ao escritório).
- Busca híbrida, rerank, top-k e limiar na tela: padrão fixo 5 / 0,40 até haver medição que peça ajuste.
- Debounce em Redis: o hash do item 8 e a unicidade do job no River cobrem a rajada de edição.
- Veto de promessa por busca textual nos materiais: entra com o veto da 018, não aqui.

## Dados

Módulo dono: `api/internal/conhecimento/`. Extensão `vector` (pgvector, decisão 000).
- `fontes_conhecimento` (`tenant_id`, `id`, `nome`, `tipo` faq|documento, `status`, `hash_conteudo`, `versao_ativa_id`,
  `arquivo_id` da mídia, decisão 008); único `(tenant_id, lower(nome))` entre as ativas.
- `versoes_conhecimento` (`tenant_id`, `fonte_id`, `numero`, `modelo_embedding`, `status` montando|pronta|falhou).
- `trechos_conhecimento` (`tenant_id`, `versao_id`, `fonte_id`, `posicao`, `conteudo`, `embedding vector(1536)`);
  índice HNSW `vector_cosine_ops` (o nm-connect não tinha; busca linear).
- `consultas_conhecimento` (telemetria do item 17).
- `fontes_agente` (`tenant_id`, `agente_id`, `fonte_id`): materiais de cada agente. Fica por agente, não na versão,
  porque a tela de rascunho e publicação da 018 (parte 2) ainda não existe; vai para a versão quando ela existir.
- Corrida: ativação da versão em transação com `UPDATE ... WHERE versao_ativa_id = <anterior>`; job único por fonte no River.

## API

Fixada em `contrato/openapi.yaml` (`/v1/conhecimento/*` e `/v1/agentes/{papel}/fontes-conhecimento`):
- `GET/POST /v1/conhecimento/fontes`, `POST /v1/conhecimento/fontes/arquivo`, `PATCH/DELETE /v1/conhecimento/fontes/{id}`,
  `POST /v1/conhecimento/fontes/{id}/reindexar`: sessão, escrita só `admin`, tenant da sessão, 20 MB no arquivo, `x-externos: [openai]`.
- `POST /v1/conhecimento/busca`: a mesma busca do agente (`x-agente: consultar_conhecimento`); pergunta até 1000 caracteres,
  até 10 resultados, 12/min por sessão; 503 sem chave.
- `GET/PUT /v1/agentes/atendimento/fontes-conhecimento`: os materiais do agente.
- Infra: a imagem do Postgres passa a `pgvector/pgvector:pg18` em `compose.yaml` e no CI (precisa do ok do Thiago no PR).

## Riscos

- Peça nova: provedor de embedding (decisão 012 a escrever). Trocar de modelo refaz a base inteira (item 8 detecta).
- Material desatualizado faz o agente responder errado com confiança: status e data visíveis na tela.
- Custo de embedding na conta da plataforma: gravar tokens por indexação.
- Volta atrás: tirar os materiais do agente remove a ferramenta (item 12).

## Valor e medição

- **Loop de valor:** cliente pergunta → agente consulta o material → responde com a regra do escritório → equipe não é chamada.
- **Hipótese:** com FAQ e documentos, cai a passagem ao humano por dúvida de fato, porque o agente tem a resposta.
- **Métrica principal:** % de consultas com acerto (nota ≥ limiar).
- **Métricas de proteção:** passagens ao humano por "não sei"; respostas vetadas por fato sem fonte (018).
- **Eventos:** `conhecimento.indexado.v1`, `conhecimento.consultado.v1` (sem texto da pergunta).
- **Linha de base:** primeira medição.
- **Comparar em:** 14 dias de uso → manter, ajustar limiar ou rever material.

## Como medir

`consultas_conhecimento`: taxa de acerto e melhor nota média por agente; consultas sem acerto mostram o que falta no material.
