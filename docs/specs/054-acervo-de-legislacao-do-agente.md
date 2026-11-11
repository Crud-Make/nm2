# 054 — Acervo de legislação no RAG do agente

- **Status:** aprovada pelo Thiago em 05/11/2026 ("sim"; decisões Q3, Q4 e Q5 "todas sim")

## Definição do dono

- **Quem usa:** o agente que atende o cliente no WhatsApp e no Instagram; o advogado, pela aba Fundamentação (034-B), ganha a mesma busca.
- **Por quê:** o agente não sabe lei. Hoje ele só consulta o material que o escritório subiu (spec 022); quando o cliente pergunta "tenho direito a aposentar?", ele não tem a norma para qualificar o caso.
- **A ideia:** a lei vira base de conhecimento (RAG) da plataforma, única para todos os escritórios, com busca por sentido e por palavra. O agente consulta, cita a fonte oficial e só informa de forma geral; parecer do caso concreto é do advogado.
- **O que a pessoa vê:** na conversa, a resposta do agente cita "Lei nº 8.213/91, art. 48" com o link do Planalto. No painel da plataforma, a lista das normas do acervo com o número de trechos e a data da carga.

## Problema

- `normas_legislacao`/`artigos_legislacao` (migration 0113) só têm busca por palavra (`tsvector`) e nenhum agente lê essas tabelas.
- A base de conhecimento (0055, `trechos_conhecimento` com `vector(1536)` e HNSW) é por escritório; lei não é de ninguém e não deve ser copiada em cada tenant.
- Previdenciário, o forte do escritório, não está nas 10 normas carregadas.

## Comportamento esperado

Normas do acervo (Q4): as 10 da 0113 mais Lei 8.213/1991, Lei 8.212/1991, Decreto 3.048/1999, EC 103/2019 e Lei 13.467/2017.

1. **Dado** uma norma do acervo, **quando** o job de carga roda, **então** baixa o texto do Planalto (fonte oficial, `url_fonte`), separa por artigo (o que a 034-B já faz) e gera um embedding por artigo; repetir não duplica nem gera embedding de artigo com texto igual (hash do texto).
2. **Dado** que o texto do Planalto falha ou muda de formato, **quando** a carga roda, **então** a norma fica com a carga anterior, o erro vai para a Central de Avisos da plataforma e nada é apagado.
3. **Dado** o acervo carregado, **quando** o agente chama `buscar_legislacao` com uma pergunta, **então** recebe até 5 artigos pela busca híbrida (vetor + `tsvector`, combinados por RRF), cada um com apelido da norma, número do artigo, texto e `url_fonte`.
4. **Dado** que a resposta do agente usa um artigo, **então** ela cita norma e artigo e termina com "o advogado confirma o seu caso na consulta" (Q3).
5. **Dado** que o cliente pede parecer do caso concreto ("vou ganhar?", "quanto vou receber?"), **então** o agente não opina: qualifica, oferece a consulta (`ler_horarios_livres`/`marcar_reuniao`) ou passa ao humano.
6. **Dado** nenhum artigo acima do limite de similaridade, **então** a ferramenta devolve vazio e o agente não inventa norma (o eval prova).
7. **Dado** que a plataforma não tem a chave de embedding, **quando** a carga roda, **então** grava os artigos sem embedding, a busca cai só para `tsvector` e o aviso diz o que falta.
8. **Dado** o advogado na Fundamentação, **quando** pergunta, **então** a busca usa o mesmo híbrido (só melhora o achado; a rota e a tela não mudam).
9. **Dado** o dono da plataforma, **quando** cadastra uma norma nova com URL do Planalto, **então** ela entra na próxima carga, sem migration.

## Fora do escopo

- Acervo inteiro do ctresb/leis (323 mil normas, ~130 GB): fica como fonte futura de busca ampla; o texto citado vem do Planalto.
- Jurisprudência, súmulas, normas estaduais e municipais.
- Parecer do caso concreto pelo agente (regra Q3).
- Tela nova para o escritório: o acervo é da plataforma.

## Dados

- `artigos_legislacao` ganha `embedding vector(1536)` (nulo até gerar), `hash_texto text`, `modelo_embedding text`; índice HNSW `vector_cosine_ops`. Sem `tenant_id`, como já declarado na 0113 (lei é pública, carga da plataforma).
- `normas_legislacao` ganha `erro_carga text` e `tentou_em timestamptz`.
- Migration nova (próximo número livre); as 5 normas novas entram por `INSERT ... ON CONFLICT (apelido) DO NOTHING`.

## API

- Nenhuma rota nova para o escritório. `GET /v1/legislacao/normas` passa a devolver `trechosComEmbedding` e `erroCarga`.
- Ferramenta do agente `buscar_legislacao` (entrada: `pergunta`, `norma?`; saída: lista de artigos com `norma`, `artigo`, `texto`, `urlFonte`).

## Agente integrado

- **Tipo:** AI-Powered Feature — a IA ganha a lei como fonte e qualifica melhor; não decide sozinha nada novo.
- **Ferramentas:** `buscar_legislacao` (leitura, nível `executar`), entra no turno ao lado de `consultar_conhecimento` (`back/internal/agente/conhecimento.go:18`).
- **Não pode:** dar parecer do caso concreto, prometer resultado ou valor, citar norma que não veio da ferramenta, escrever no acervo.
- **Teste que prova:** eval com 20 perguntas de cliente (aposentadoria, auxílio, BPC, rescisão, consumidor): a resposta cita só artigo devolvido pela ferramenta, sempre com a frase da consulta, e nunca opina sobre o caso; pergunta sem lei no acervo não inventa norma.

## Riscos

- **OAB:** agente explicando direito. Mitigação: regra Q3 no prompt e no eval; parecer só do advogado.
- **Texto desatualizado:** lei alterada depois da carga. Mitigação: carga mensal (034-B, A DEFINIR 10) e data da carga junto da citação.
- **Formato do Planalto muda:** a carga falha sem apagar (item 2).
- **Custo:** embedding das 15 normas, uma vez, na conta da plataforma (Q5); a busca do agente usa a chave do escritório, como hoje.

## Valor e medição

- **Loop de valor:** cliente pergunta do direito → agente acha a norma → responde geral com a fonte → oferece a consulta → reunião marcada.
- **Hipótese:** com a lei no RAG, mais conversas previdenciárias chegam a reunião marcada sem humano, porque o agente qualifica em vez de passar a vez.
- **Métrica principal:** % de conversas com pergunta de direito resolvidas sem `passar_ao_humano`.
- **Métricas de proteção:** respostas com norma não devolvida pela ferramenta (meta 0, eval); vetos do humano no modo assistido (052).
- **Eventos (sem dado pessoal):** `legislacao.consultada.v1` (norma, quantos artigos, se achou).
- **Linha de base:** primeira medição.
- **Comparar em:** 30 dias de uso real → manter, ajustar o limite ou o prompt.

## Como medir

Eval do agente no CI (provedor falso para a busca, artigos fixos) e, em produção, o evento `legislacao.consultada.v1` cruzado com o fim da conversa.
