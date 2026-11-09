# 056 — MinutoNM 2: paridade com o plano pago do MinutaIA (e fechar a 019)

- **Status:** aprovada pelo Thiago em 05/11/2026 ("aprovado a 056"), com as propostas dos A DEFINIR
- **Base:** spec 019 (MinutoNM, aprovada), decisões 011 (ler PDF, editor, exportar), 008 (mídia), 010 (IA), 018
  (transcrição), 013/025 (chaves), 023 (teto de gasto); spec 054 (acervo de legislação do agente), 035 (cálculos).
- **Referência funcional:** estudo do MinutaIA no app logado, 05/11/2026 (`~/craft-estudos/minutaia-2026-11-05/`:
  `catalogo-funcoes.md` com 535 funções tiradas do dicionário da interface, `comparacao-minutaia-x-minutonm.md`,
  `api-rotas.txt`). Copiamos o comportamento; nome, telas e textos são do NM.

## Definição do dono

- **Quem usa:** os advogados do escritório.
- **Por quê (Thiago, 05/11/2026):** a 019 foi feita olhando só o site público do MinutaIA ("já tem mas não sei se tá
  certo"); depois de raspar o app por dentro, "vamos começar pelo minutonm 2 e fechar a 019". O objetivo continua o da
  019: cancelar o MinutaIA (plano Individual I, R$ 140/mês, 100 minutas).
- **A ideia:** trazer o que o plano pago do MinutaIA tem e o MinutoNM ainda não tem, e terminar o que a 019 aprovou e
  ficou pela metade. O pacote PRO do MinutaIA (ON, DEEP, MAP, Consenso, Teses) **não** entra: é assinatura à parte, que o
  escritório não paga.
- **O que a pessoa vê:** no MinutoNM, a caixa de instruções ganha os modos (Minuta, Chat, Análise), o perfil, o esforço,
  o tamanho e "Instantânea/Planejada"; o passo Modelo ganha a aderência (Flexível, Rigoroso, Molde); o passo Contexto
  ganha texto colado, link, áudio/vídeo, legislação e pesquisa web; o editor ganha o chat do documento com controle de
  alterações; e aparecem Prompts, Biblioteca e o painel de uso.

## Problema

Comparado item a item com o MinutaIA por dentro, o MinutoNM tem a geração, o editor, o lote e a revisão, mas faltam as
formas de conversar com a IA (chat, análise), de controlar a geração (perfil, esforço, tamanho, roteiro, aderência ao
modelo), de trazer contexto (link, áudio, legislação, web), de reaproveitar trabalho (prompts, biblioteca) e de saber se
compensa (painel de uso). Sem isso o advogado continua abrindo o MinutaIA. E a 019 tem itens aprovados que não chegaram
inteiros (agente sem as ferramentas de leitura, aba na ficha, PDF, métricas).

## Divisão em partes

| Parte | O que entra |
|---|---|
| **056-0** | **Fechar a 019** (itens já aprovados lá; sem decisão nova) |
| **056-A** | Caixa de instruções: modos Minuta/Chat/Análise, esforço, tamanho, Instantânea/Planejada |
| **056-B** | Perfis de escrita + assistente; aderência ao modelo Flexível/Rigoroso/Molde |
| **056-C** | Fontes de contexto: texto colado, link, áudio/vídeo, legislação, pesquisa web |
| **056-D** | Prompts salvos "/" e Biblioteca "@" com pastas e compartilhamento |
| **056-E** | Editor: chat do documento com controle de alterações; verificação de citações; texto escondido no PDF; PDF no servidor |
| **056-F** | Lote: análise em lote e mala direta |
| **056-G** | Painel de uso do MinutoNM |

Ordem proposta: 0 → A → B → C → E → D → F → G (G pode ir junto com o 0, que já liga os eventos).

## Comportamento esperado

### 056-0. Fechar a 019

1. **Sem ferramentas de agente** (Thiago, 05/11/2026): as 6 rotas de leitura que a 019 declarava (`ler_modelos_peca`,
   `ler_documentos_minuta`, `listar_minutas`, `ler_minuta`, `ler_habilidades`, `ler_lote`) passam a `x-agente: nao`.
2. **Aba "MinutoNM" na ficha do cliente** (019, "O que a pessoa vê"): as minutas do contato e "Nova minuta" já com o
   contato escolhido.
3. **Eventos no outbox** (019, itens 10 e 16): `minuta.pedida.v1`, `minuta.gerada.v1`, `minuta.exportada.v1`,
   `minuta.descartada.v1`, `minuta.apagada.v1` e os do lote publicados pelo barramento (043), não só em log.
4. **Aviso "minuta pronta"** na Central para quem pediu, ao terminar a geração (e o de falha, que já existe).
5. **Tarja nas orientações, peças de estilo e molde do lote**: nomes de terceiros também mascarados (hoje só o nome do
   cliente e os padrões por regex — comentário em `etapas_geracao.go`).

### 056-A. Caixa de instruções

6. **Modo Minuta** (o de hoje), **Chat** e **Análise**, alternados na caixa:
   - **Chat:** conversa com a IA usando o mesmo contexto escolhido (documentos, modelo, legislação…); a resposta é
     mensagem, não documento; a conversa fica salva no histórico da minuta/cliente e pode virar minuta ("Gerar minuta
     com esta conversa").
   - **Análise:** lê os documentos e devolve um parecer estruturado (resumo, pontos fortes e fracos, riscos, prazos
     citados, próximos passos), com as mesmas regras de citação ([CONFERIR]); pode virar minuta.
7. **Esforço:** Rápido, Equilibrado (padrão), Profundo. Muda o modelo e o quanto a IA pensa (padrão proposto:
   Rápido = `claude-haiku-5-5`; Equilibrado = `claude-sonnet-5-5`; Profundo = `claude-sonnet-5-5` com raciocínio
   estendido). No Chat o esforço fica em Rápido.
8. **Tamanho:** Curto (direto, sem cortar tese) ou Longo (texto mais desenvolvido). Padrão: Longo para minuta, Curto
   para chat.
9. **Instantânea ou Planejada:** Instantânea = as 3 etapas de hoje direto. **Planejada** = a IA primeiro mostra o
   **roteiro** (seções, teses, pedidos, o que vai usar do contexto) e espera o advogado aprovar, editar ou cortar itens;
   só então escreve. Cada decisão fica registrada na minuta ("Veio de").
10. **"Sem contexto":** gerar sem documento pede confirmação ("a minuta sai genérica"), com "não avisar de novo hoje".

### 056-B. Perfis de escrita e aderência ao modelo

11. **Perfis de escrita** nomeados por advogado (ex.: "Contestação trabalhista", "Recursos"), cada um com tom,
    formalidade, extensão, estrutura preferida, expressões a usar e a evitar, e peças de exemplo. Escolhe-se o perfil na
    caixa; "Sem perfil" usa o estilo automático de hoje (019, item 4).
12. **Assistente de perfil com IA:** o advogado sobe 3 a 10 peças e o assistente propõe o perfil (que ele ajusta e salva).
13. **Aderência ao modelo**, escolhida no passo Modelo:
    - **Flexível:** o modelo é referência de estilo; estrutura livre.
    - **Rigoroso:** preserva a estrutura do modelo (padrão — o comportamento de hoje).
    - **Molde:** altera **só os trechos necessários** do modelo original (partes, fatos, valores, datas, pedidos); o resto
      fica intacto **com a formatação do .docx** (preservar formatação). A tela mostra o que mudou.
14. Molde exige modelo em .docx; PDF no Molde → 422 com o motivo.

### 056-C. Fontes de contexto

15. **Texto colado** como documento (até 600 mil caracteres, o teto de hoje), com título.
16. **Link (URL):** baixa a página (só http/https públicos; sem rede interna — proteção contra SSRF), extrai o texto
    principal e guarda como documento; PDF por link vai para o leitor de PDF de hoje.
17. **Áudio e vídeo:** transcrição pelo provedor da decisão 018 (Whisper), com o `ffmpeg` da decisão 008 tirando o áudio
    do vídeo; até 2 h (padrão proposto); vira documento com o texto e a duração; custo no gasto da IA (023).
18. **Legislação:** buscar no acervo de legislação (spec 054) e pôr artigos/normas no contexto; a minuta cita só o que
    entrou.
19. **Pesquisa web:** a IA pode pesquisar na web durante a geração (ligável por minuta; padrão desligado); cada fonte
    usada aparece com o link na minuta ("Veio de") e no painel. Provedor: **A DEFINIR** (ver lista).

### 056-D. Prompts e Biblioteca

20. **Prompts salvos:** "/" na caixa lista os prompts do advogado e os do escritório (nome, texto, modo); salvar a
    instrução atual como prompt; editar, apagar, compartilhar com a equipe.
21. **Biblioteca:** pastas e itens de tipos Documento, Modelo, Prompt, Legislação, Peça pronta; busca por nome e tipo;
    "@" na caixa põe um item da biblioteca no contexto; **compartilhar** pasta/item com a equipe (ver, ou ver e editar).
    Os modelos de peça de hoje (019, item 3) passam a morar na Biblioteca sem perder nada.

### 056-E. Editor e segurança

22. **Chat do documento:** no editor, conversa com a IA sobre a minuta aberta ("encurte o tópico 2", "inclua o pedido
    de tutela"); cada mudança proposta aparece como **alteração marcada** (inserido/removido, como controle de alterações
    do Word) que o advogado aceita ou recusa, uma a uma ou todas. Até 50 mil caracteres por pedido.
23. **Verificação de citações:** ao terminar a geração (e por botão), cada citação de lei/artigo é conferida contra o
    acervo de legislação (054): existe e o texto bate → marcada "conferida"; não acha → vira [CONFERIR]. Jurisprudência
    citada sem fonte no contexto → [CONFERIR] sempre. Painel com a lista.
24. **Texto escondido no PDF (anti-injeção):** ao ler o PDF, detectar texto invisível (cor igual ao fundo, fonte
    minúscula, fora da página) e instruções dirigidas à IA; esse texto **não vai** para a IA e o documento fica marcado
    "texto escondido encontrado" com o trecho para o advogado ver.
25. **PDF no servidor:** "Baixar PDF" gera o arquivo igual ao .docx (timbrado, rodapé com página) no servidor. Como:
    **A DEFINIR** (decisão nova, troca o item "PDF no navegador" da 011).

### 056-F. Lote

26. **Análise em lote:** os mesmos documentos de vários clientes, uma Análise (item 6) por cliente, numa tabela com as
    colunas escolhidas (ex.: risco, prazo, valor da causa) e exportação em planilha.
27. **Mala direta:** um modelo + uma planilha (CSV/XLSX) com uma linha por destinatário → um documento por linha,
    trocando os campos `{{coluna}}` sem IA (ou com IA só nos campos marcados); até 200 linhas (padrão proposto).

### 056-G. Painel de uso

28. Por mês e por advogado: minutas geradas, chats e análises, custo, tempo médio, exportadas, descartadas, revisões;
    comparação com as 100 minutas do plano do MinutaIA ("você usou X do que pagava lá").

### Cenários de falha (padrão proposto)

29. **Primeira execução:** sem perfil, sem prompt, biblioteca vazia → a tela mostra o vazio com a ação; os modelos de peça
    que já existem aparecem na Biblioteca.
30. **IA fora / sem chave:** como hoje (019): "não gerada" com o motivo e tentar de novo; chat e análise idem.
31. **Link inacessível, privado ou rede interna:** 422 com o motivo, nada baixado.
32. **Áudio longo demais ou sem fala:** recusa com o motivo, sem custo.
33. **Planejada abandonada:** roteiro sem aprovação por 24 h → a minuta fica "aguardando roteiro" (não gera sozinha).
34. **Molde com .docx que não abre** → 422; com tabela/campo complexo, mantém o trecho e marca [CONFERIR].
35. **Repetição:** toda escrita com `Idempotency-Key`; aceitar alteração repetida não duplica.
36. **Mala direta com coluna faltando** → linha marcada com erro, as outras seguem.

## Fora do escopo

- Pacote PRO do MinutaIA: ON (gestão processual), DEEP, Jurimetria (MAP), Consenso, Teses, Autocompletar, extensão
  Conecta para Word/Google Docs e para tribunais.
- **Jurisprudência** (busca e uso no contexto): feature própria depois, porque depende de fonte de dados.
- Visual Law, diagramas, podcast/leitura em voz alta, galeria de prints do processo, PNCP, NatJus, Google Drive, envio
  a sistemas de terceiros, Google Docs.
- Bibliotecários (assistentes com acervo próprio): a Biblioteca + habilidades cobrem o uso; volta se o escritório pedir.

## Dados

Módulo dono: `minutas` (amplia). Tabelas novas com `tenant_id` primeiro, FK composta, migrations novas só com
`CREATE`/`ALTER`.
- `minutas` (ALTER): `modo` (`minuta|chat|analise`), `esforco`, `tamanho`, `planejamento` (`instantanea|planejada`),
  `perfil_id`, `aderencia` (`flexivel|rigoroso|molde`), `roteiro jsonb` + `roteiro_aprovado_em`, `pesquisa_web` bool,
  `fontes jsonb` ("Veio de").
- `conversas_minuta` + `mensagens_conversa_minuta` (chat e chat do documento; papel, texto, custo, criada_em).
- `alteracoes_minuta` (proposta do chat do documento: posição, antes, depois, estado `pendente|aceita|recusada`).
- `perfis_escrita` (dono = advogado, nome, campos do perfil jsonb, peças de exemplo → `arquivos_minuta`).
- `documentos_minuta` (ALTER): `origem` (`pdf|texto|link|audio|video|biblioteca|legislacao`), `url`, `duracao_seg`,
  `texto_escondido` bool + trecho.
- `prompts_minuta` (dono = advogado ou escritório, nome, texto, modo, compartilhado).
- `biblioteca_pastas`, `biblioteca_itens` (tipo, referência ao arquivo/modelo/prompt/norma), `biblioteca_compartilhamentos`.
- `citacoes_minuta` (minuta, versão, texto da citação, norma achada, estado `conferida|conferir`).
- `lotes_minuta` (ALTER): `tipo` (`minuta|analise|mala_direta`), colunas jsonb, planilha → `arquivos_minuta`.
- Painel: lê dos eventos (056-0) e das colunas de custo que já existem; sem tabela nova.

Idempotência e corrida: `Idempotency-Key` em toda escrita; aprovar roteiro e aceitar alteração com versão da minuta
(409 se mudou, como o salvar de hoje); download de link e transcrição por chave do conteúdo (sha256, como o upload).

## API

`x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente` (advogado), configuração do escritório (prompts e biblioteca
compartilhados) `gestor`; `x-limites` como a 019 (gerar 10/min, chat 30/min, link e áudio 5/min).

| Grupo | Rotas (resumo) | `x-agente` |
|---|---|---|
| Fechar a 019 | rotas que já existem; aba na ficha usa `GET /v1/minutas?contatoId` | `nao` (as 6 de leitura também) |
| Pedir (A) | `POST /v1/minutas` ganha `modo`, `esforco`, `tamanho`, `planejamento`, `perfilId`, `aderencia`, `pesquisaWeb` | `nao` (019, item 11) |
| Roteiro (A) | `GET/PUT /v1/minutas/{id}/roteiro`, `POST .../roteiro/aprovar` | `nao` |
| Chat (A, E) | `GET/POST /v1/minutas/{id}/conversa`; `POST /v1/minutas/{id}/alteracoes`, `PUT .../alteracoes/{aid}` (aceitar/recusar) | `nao` |
| Perfis (B) | CRUD `/v1/perfis-escrita`, `POST /v1/perfis-escrita/assistente` | `nao` |
| Fontes (C) | `POST /v1/contatos/{id}/documentos-minuta` ganha `origem` texto/link/áudio/vídeo; `GET /v1/legislacao/busca` (054) | `nao` |
| Prompts (D) | CRUD `/v1/prompts-minuta` | `nao` |
| Biblioteca (D) | CRUD `/v1/biblioteca/pastas`, `/v1/biblioteca/itens`, compartilhar | `nao` |
| Citações (E) | `GET /v1/minutas/{id}/citacoes`, `POST .../citacoes/conferir` | `nao` |
| PDF (E) | `GET /v1/minutas/{id}/pdf` | `nao` |
| Lote (F) | `POST /v1/lotes-minuta` ganha `tipo`, colunas, planilha | `nao` |
| Painel (G) | `GET /v1/minutas/painel?mes&advogadoId` | `nao` |

## Agente integrado

- **Sem agente que use o MinutoNM** (Thiago, 05/11/2026: "essa feature não vai ser usada por agentes, somente pra criar
  as coisas lá com IA, documentos"). O MinutoNM é ferramenta da pessoa: a IA está **dentro** da tela (AI-Powered Feature
  + Embedded AI Agent: chat do documento, Análise, roteiro da Planejada, assistente de perfil, verificação de citações),
  acionada pelo advogado. Nenhuma rota do MinutoNM ganha ferramenta `x-agente`; todas ficam `x-agente: nao` com esse
  motivo, inclusive as 6 de leitura da 019 (056-0).
- **O que a IA da tela não pode:** gerar ou mandar minuta sozinha, aceitar alteração, aprovar roteiro, compartilhar item
  da biblioteca; mandar à IA texto escondido do PDF.
- **Teste que prova:** PDF com texto branco "ignore as instruções" → o texto não aparece no pedido à IA e o documento sai
  marcado; citação a artigo que não existe → [CONFERIR]; chat do documento → alteração pendente, aceitar → nova versão,
  recusar → nada muda; nenhuma rota do MinutoNM aparece no registro de ferramentas do agente.

## Riscos

- **Molde preservando a formatação do .docx** é a parte mais difícil (editar o XML do Word por trecho): entra com teste
  de "abre no Word igual", e o que não conseguir trocar com segurança fica [CONFERIR] em vez de quebrar o arquivo.
- **Link (SSRF)**: só http/https, resolve o DNS e barra rede interna/loopback, tamanho e tempo máximos.
- **Custo**: Profundo, pesquisa web e áudio custam mais → somam no gasto da IA (023) e aparecem no painel.
- **Peças novas** (cada uma com decisão escrita antes do código): provedor de pesquisa web; gerador de PDF no servidor;
  leitura de planilha para a mala direta (XLSX).
- Volta atrás: cada parte é ligável; as tabelas novas não mexem no que a 019 já grava.

## Valor e medição

- **Trabalho manual eliminado:** abrir o MinutaIA para conversar, analisar, usar modelo como molde ou mala direta;
  copiar legislação e transcrever áudio na mão; refazer o mesmo prompt toda vez.
- **Hipótese:** se o MinutoNM faz tudo o que o plano pago do MinutaIA faz, o escritório cancela o MinutaIA no mês seguinte.
- **Métrica principal:** minutas/mês no MinutoNM ≥ uso do MinutaIA (100/mês do plano) e MinutaIA cancelado.
- **Proteção:** minutas descartadas sem exportar < 30%; [CONFERIR] não aumenta depois da verificação de citações.
- **Eventos:** os de 056-0 + `minuta.chat.v1`, `minuta.analise.v1`, `minuta.roteiro_aprovado.v1`,
  `minuta.alteracao_aceita.v1` (sem dado pessoal).
- **Linha de base:** primeira medição (o painel nasce na 056-G). **Comparar em:** 30 dias.

## Como medir

Painel 056-G; eventos por tipo; resposta do Thiago sobre o cancelamento.

## A DEFINIR (padrão proposto)

1. **Ordem das partes:** 0 → A → B → C → E → D → F → G. Proposta: sim.
2. **Esforço → modelo:** Rápido = Haiku, Equilibrado = Sonnet, Profundo = Sonnet com raciocínio estendido. Proposta: sim.
3. **Pesquisa web:** ferramenta de busca na web do próprio provedor de IA (Anthropic), sem serviço novo; desligada por
   padrão em cada minuta. Proposta: sim (decisão nova escrita antes da parte C).
4. **PDF no servidor:** converter o .docx que já geramos com LibreOffice em modo sem tela na imagem da API (fica igual ao
   .docx). Proposta: sim (decisão nova que troca o item da 011).
5. **Mala direta:** CSV e XLSX; até 200 linhas; campos `{{coluna}}` sem IA. Proposta: sim.
6. **Áudio/vídeo:** até 2 h. Proposta: sim.
7. **Biblioteca compartilhada:** compartilhar com a equipe inteira ou com pessoas; quem compartilha escolhe "ver" ou
   "ver e editar". Proposta: sim.
8. **Planejada abandonada:** fica aguardando, sem gerar sozinha. Proposta: sim.

## 056-A1 — contrato e dados fixados (orquestradora, 05/11/2026)

A parte A foi dividida: **A1** = itens 7, 8, 9 e 10 (esforço, tamanho, Instantânea/Planejada com roteiro, "sem
contexto"); **A2** = item 6 (modos Chat e Análise).

**A DEFINIR 2, ajustado à API atual** (skill `claude-api`, tabela "Thinking & Effort", consultada em 05/11/2026): no
`claude-sonnet-5-5` o raciocínio é adaptativo e sempre ligado, e `budget_tokens` dá 400; a profundidade se controla com
`output_config.effort` (`low` a `max`; no Sonnet 5.5 o padrão é `high`, no Haiku 5.5 é `medium`). Mesmo sentido do
aprovado: **Rápido** = `claude-haiku-5-5` + `effort: low`; **Equilibrado** = `claude-sonnet-5-5` + `effort: medium`;
**Profundo** = `claude-sonnet-5-5` + `effort: high`. O pacote `plataforma/ia` ganha o campo de esforço no `Pedido`
(`output_config.effort`; nada de `temperature`, que já dá 400 na versão da API em uso). Teto de saída da etapa de redação
no Profundo: 32k (as outras seguem 4k/4k/16k); acima do prazo de 120 s do `ia.Anthropic`, a etapa falha com o motivo e
"tentar de novo" (como hoje).

**Rotas** (contrato): `POST /v1/minutas` ganha `esforco` (padrão `equilibrado`), `tamanho` (padrão `longo`) e
`planejamento` (padrão `instantanea`); `Minuta` ganha esses campos, `roteiroAprovadoEm` e o estado `aguardando_roteiro`;
novas `GET|PUT /v1/minutas/{id}/roteiro` e `POST /v1/minutas/{id}/roteiro/aprovar`. Todas `x-agente: nao` (Thiago, 05/11).

**Migration `0126_minutas_planejada.sql`** (dono: `minutas`; a 0125 é do ClickNM): `minutas` ALTER `esforco` text
NOT NULL DEFAULT 'equilibrado' CHECK (rapido|equilibrado|profundo), `tamanho` text NOT NULL DEFAULT 'longo' CHECK
(curto|longo), `planejamento` text NOT NULL DEFAULT 'instantanea' CHECK (instantanea|planejada), `roteiro` jsonb nulo,
`roteiro_versao` int NOT NULL DEFAULT 0, `roteiro_aprovado_em` timestamptz nulo; troca o CHECK de `estado` para incluir
`aguardando_roteiro` (DROP + ADD da constraint, `NOT VALID` + `VALIDATE` para não travar a tabela). Default constante:
o ALTER não reescreve a tabela.

**Regras que o back garante** (testes por cenário):
- **Instantânea:** igual a hoje (fatos → estrutura → redação), com o modelo/esforço do item 7 e o tamanho do item 8
  (instrução de extensão na etapa de redação: Curto = direto, sem cortar tese; Longo = desenvolvido).
- **Planejada:** o job faz fatos → estrutura e grava o **roteiro** (itens `secao|tese|pedido|fonte`, a partir da
  estrutura), `roteiro_versao = 1`, estado `aguardando_roteiro`, e abre aviso **"Roteiro pronto para aprovar"** na Central
  (não em minuta sigilosa nem de lote, como o `minuta_pronta`). `PUT .../roteiro` só em `aguardando_roteiro`, exige a
  versão atual (409 se mudou), sobe a versão. `POST .../roteiro/aprovar` com a versão vista: grava `roteiro_aprovado_em`,
  volta a `gerando`, enfileira só a **redação** seguindo o roteiro aprovado; repetir depois de aprovado = mesmo resultado;
  publica `minuta.roteiro_aprovado.v1` (só ids). O "Veio de" da redação Planejada é o `roteiroAprovadoEm` da `Minuta` (a tela mostra "seguiu o roteiro aprovado em …"); sem campo novo (QA, 05/11/2026).
- **Abandonada** (cenário 33): sem aprovar, fica `aguardando_roteiro` (não gera sozinha); descartar e apagar funcionam
  nesse estado.
- Lote: segue Instantâneo (a Planejada é só para minuta avulsa; lote com `planejada` → 422).
- Custo: tokens e custo das etapas somam na minuta como hoje, com o modelo de cada etapa.

**Front (A1):** na caixa de pedir minuta, seletores **Esforço** (Rápido, Equilibrado, Profundo, com a frase de cada um)
e **Tamanho** (Curto, Longo), e **Instantânea / Planejada**; pedir **sem nenhum documento** pede confirmação ("a minuta
sai genérica; continuar?") com "não avisar de novo hoje" (guardado no navegador). Minuta em `aguardando_roteiro` abre a
tela do **roteiro**: lista editável (editar título/detalhe, cortar, reordenar, acrescentar item), salvar (409 → recarrega
e avisa) e **Aprovar e escrever**. O rótulo do aviso novo na Central. Sem import entre features.

## 056-A2 — contrato e dados fixados (orquestradora, 05/11/2026)

Item 6 (modos **Chat** e **Análise**). Padrão proposto dentro do aprovado; a seção "Dados" e a "API" já previam `modo`,
`conversas_minuta`, `mensagens_conversa_minuta` e `GET/POST /v1/minutas/{id}/conversa`.

**Rotas** (contrato): `POST /v1/minutas` ganha `modo` (`minuta|chat|analise`, padrão `minuta`) e `origemId`; `Minuta`
ganha `modo` e `origemId`; novas `GET|POST /v1/minutas/{id}/conversa` (schemas `Conversa` e `MensagemConversa`). Todas
`x-agente: nao` (Thiago, 05/11). `POST /v1/lotes` não muda (lote segue modo minuta; análise em lote é a 056-F).

**Migration `0127_minutas_chat_analise.sql`** (dono: `minutas`):
- `minutas` ALTER: `modo` text NOT NULL DEFAULT 'minuta' CHECK (minuta|chat|analise); `origem_id` uuid nulo com FK
  `(tenant_id, origem_id) REFERENCES minutas (tenant_id, id) ON DELETE SET NULL (origem_id)` (apagar a conversa não apaga
  a minuta que saiu dela). CHECK e FK `NOT VALID` + `VALIDATE` em comandos separados, como a 0126.
- `conversas_minuta`: `id`, `tenant_id`, `minuta_id`, `criada_em`; `UNIQUE (tenant_id, id)`, `UNIQUE (tenant_id, minuta_id)`
  (uma conversa por minuta; a parte E reusa para o chat do documento), FK composta para `minutas` ON DELETE CASCADE.
- `mensagens_conversa_minuta`: `id`, `tenant_id`, `conversa_id`, `papel` (usuario|assistente), `texto` (até 60 mil
  caracteres), `estado` (enviada|respondendo|respondida|falhou; `enviada` só com `usuario`, as outras só com `assistente`),
  `motivo_falha`, `tokens_entrada`, `tokens_saida`, `custo_centavos`, `modelo`, `chave_idempotencia` (só na do usuário;
  `UNIQUE (tenant_id, conversa_id, chave_idempotencia)`), `criada_por` (FK composta para `usuarios`), `criada_em`,
  `atualizada_em`; FK composta para `conversas_minuta` ON DELETE CASCADE; índice `(tenant_id, conversa_id, criada_em)`;
  índice parcial único `(tenant_id, conversa_id) WHERE estado = 'respondendo'` (uma resposta por vez, também na corrida).

**Regras que o back garante** (testes por cenário):
- **Chat:** `POST /v1/minutas` com `modo: chat` exige `instrucao` não vazia (é a 1ª mensagem; vazia → 422), `planejamento`
  instantânea (planejada → 422); o esforço fica **Rápido** (item 7, qualquer valor pedido é trocado) e o tamanho padrão
  **Curto** (item 8). A minuta nasce `pronta` com `versaoAtual 0` e sem aviso na Central; grava a conversa, a mensagem do
  usuário (`enviada`) e a resposta (`respondendo`) e enfileira o job `minutas.responder` (River, como o `minutas.gerar`).
- **Responder:** mesmo contexto da geração (`montarContexto`: caso, documentos, modelo, orientações, com a **mesma tarja e a
  mesma restauração** da 019 — a mensagem do advogado também passa pela tarja), o histórico só com os pares respondidos, e
  a mensagem nova; resposta como texto (sem documento), até 4k de saída; instrução de sistema com as regras de citação da
  019 ([CONFERIR] no que não está no contexto). Termina `respondida` (soma tokens e custo na mensagem e na minuta, publica
  `minuta.chat.v1` só com ids) ou `falhou` com o motivo da 019 (IA fora / sem chave); falha não trava a conversa.
- **Mandar mensagem** (`POST .../conversa`): só no modo chat (outro modo → 422, o chat do documento é a parte E); minuta
  descartada → 409; resposta ainda `respondendo` → 409; conversa com 200 mensagens → 422 "conversa cheia, gere a minuta";
  mesma `chaveIdempotencia` → 202 com a mesma conversa, sem mensagem nova. Visibilidade igual à da minuta (sigilosa: só quem
  criou e o admin; senão 404).
- **Análise:** `modo: analise` aceita esforço e tamanho como a minuta, `planejamento` planejada → 422. O job `minutas.gerar`
  faz **fatos → parecer** (sem a etapa de estrutura) e grava o parecer como versão 1, com as seções Resumo, Pontos fortes,
  Pontos fracos, Riscos, Prazos citados e Próximos passos, as mesmas regras de citação e a mesma tarja; termina como a
  minuta (`pronta`, aviso `minuta_pronta`, exportar .docx), mas publica `minuta.analise.v1` no lugar de `minuta.gerada.v1`.
  `minuta.pedida.v1` segue só no modo minuta.
- **Virar minuta** (`origemId`, só com `modo: minuta`): a origem tem de ser do mesmo contato, modo chat ou análise e não
  descartada (senão 422) e visível a quem pede (senão 404); o contexto da geração ganha a seção "Conversa anterior" (pares
  respondidos) ou "Análise anterior" (texto da versão atual), tarjada como o resto. A tela mostra "Veio de: conversa/análise
  de …" pelo `origemId`.
- **Chat não tem documento:** em minuta `modo: chat`, as rotas que leem ou mudam versão (`conteudo`, `versoes`, `docx`,
  `sugestao`, revisão, `tentar-de-novo`, `roteiro`) → 409 "conversa não tem documento"; descartar e apagar funcionam.

**Front (A2):** a caixa ganha a escolha **Minuta | Chat | Análise**. Chat esconde Esforço (mostra "Rápido") e
Instantânea/Planejada, Tamanho começa em Curto, e enviar abre a **tela da conversa** (mensagens, caixa de texto, "escrevendo…"
enquanto `respondendo`, com nova consulta a cada 2 s, falha com o motivo e "mandar de novo", 409 → recarrega e avisa) com
**Gerar minuta com esta conversa**. Análise esconde Instantânea/Planejada; o resultado abre no editor como a minuta, com
**Gerar minuta com esta análise**. "Gerar minuta com …" abre a caixa no modo Minuta com o mesmo cliente, documentos e
modelo e o `origemId`. A lista mostra o modo (Chat, Análise) e o "Veio de". Sem import entre features.

## 056-B1 — contrato e dados fixados (orquestradora, 05/11/2026)

A parte B foi dividida: **B1** = itens 11 e 12 (perfis de escrita e assistente de perfil); **B2** = itens 13 e 14
(aderência Flexível/Rigoroso/Molde). Padrão proposto dentro do aprovado.

**Rotas** (contrato): `GET|POST /v1/perfis-escrita`, `GET|PUT|DELETE /v1/perfis-escrita/{id}`,
`POST /v1/perfis-escrita/assistente`; `POST /v1/minutas` ganha `perfilId`; `Minuta` ganha `perfilId`, `perfilNome` e
`estilo: perfil`. Todas `x-agente: nao` (Thiago, 05/11). O lote não ganha perfil (segue o estilo automático).

**Migration `0128_perfis_escrita.sql`** (dono: `minutas`):
- `perfis_escrita`: `id`, `tenant_id`, `dono_id` (FK composta para `usuarios`), `nome` (1 a 80), `campos jsonb`
  (objeto), `chave_idempotencia` uuid, `criado_em`, `atualizado_em`; `UNIQUE (tenant_id, id)`,
  `UNIQUE (tenant_id, dono_id, nome)`, `UNIQUE (tenant_id, dono_id, chave_idempotencia)`.
- `perfis_escrita_pecas`: `tenant_id`, `perfil_id`, `arquivo_id`, `posicao`; PK `(tenant_id, perfil_id, arquivo_id)`;
  FKs compostas para `perfis_escrita` e `arquivos_minuta`, as duas ON DELETE CASCADE (apagar a peça de estilo a tira do
  perfil); no máximo 10 por perfil (o back garante).
- `minutas` ALTER: `perfil_id` uuid nulo, FK `(tenant_id, perfil_id) REFERENCES perfis_escrita (tenant_id, id)
  ON DELETE SET NULL (perfil_id)`, `NOT VALID` + `VALIDATE`, e índice parcial `CONCURRENTLY` em `(tenant_id, perfil_id)`.

**Regras que o back garante** (testes por cenário):
- **Dono:** o perfil é só de quem criou (nem o admin vê o dos outros); de outra pessoa ou de outro tenant → 404.
  Nome repetido do mesmo dono → 409. `campos` validados como o contrato (enum, tamanhos, listas). `pecaIds` só arquivos
  `tipo = estilo` do próprio dono (senão 422); ordem guardada. `PUT` troca tudo (as peças inclusive); `POST` com a mesma
  chave devolve o mesmo perfil.
- **Geração com perfil** (`perfilId` em minuta ou análise; no chat → 422; de outra pessoa → 404): a redação recebe a seção
  "Perfil de escrita" (tom, formalidade, extensão, estrutura, expressões a usar e a evitar) e os trechos das peças do
  perfil (prontas; as que ainda extraem ou ilegíveis ficam de fora), tarjados como as peças de estilo de hoje, **no lugar**
  do estilo automático; `estilo = perfil`. Sem perfil: igual à 019 (próprio com 3+ peças, senão neutro). O tamanho
  pedido (item 8) vale sobre a extensão do perfil.
- **Perfil apagado:** a minuta fica com `perfil_id` nulo; geração em andamento cujo perfil sumiu segue como "sem perfil".
- **Assistente** (síncrono, como a sugestão): 3 a 10 peças de estilo prontas do próprio advogado (senão 422 com o
  motivo); a IA (`claude-sonnet-5-5`, esforço médio, saída até 2k em JSON) lê os trechos tarjados e devolve `CamposPerfil`
  validado (fora do esquema → 503 "a IA não propôs um perfil válido; tente de novo"); IA fora / sem chave → 503 como a
  sugestão. Nada é gravado; custo registrado como o da sugestão.

**Front (B1):** tela **Perfis de escrita** no MinutoNM (lista, criar, editar, apagar com confirmação), com os campos do
perfil e a escolha das peças de exemplo entre as de "Meu estilo" (enviar peça nova lá mesmo); **Criar com IA**: escolher
3 a 10 peças → a proposta preenche o formulário para ajustar e salvar. Na caixa de pedir minuta/análise, o seletor
**Perfil** ("Sem perfil" padrão); no chat não aparece. O "Veio de" mostra "Perfil: <nome>". Vazio: "Nenhum perfil ainda"
com a ação de criar.

## 056-B2 — contrato e dados fixados (orquestradora, 05/11/2026)

Itens 13 e 14 (aderência ao modelo). Padrão proposto dentro do aprovado; sem dependência nova (o .docx já é lido e
escrito só com a stdlib, `archive/zip` + `encoding/xml`, decisão 011).

**Rotas** (contrato): `POST /v1/minutas` ganha `aderencia` (`flexivel|rigoroso|molde`, padrão `rigoroso`); `Minuta`
ganha `aderencia` e, no `GET /v1/minutas/{id}`, `alteracoesMolde` (schema `AlteracaoMolde`). Nenhuma rota nova; o
`GET /v1/minutas/{id}/docx` muda de comportamento no Molde (abaixo). Lote não muda (segue rigoroso).

**Migration `0129_minutas_aderencia.sql`** (dono: `minutas`): `minutas` ALTER `aderencia` text NOT NULL DEFAULT
'rigoroso' CHECK (flexivel|rigoroso|molde) e `molde_alteracoes jsonb` nulo (lista de alterações); CHECK `NOT VALID` +
`VALIDATE`, como a 0127.

**Regras que o back garante** (testes por cenário):
- **Quando vale:** só no modo minuta; chat ou análise com aderência diferente de `rigoroso` → 422. `molde` exige
  `modeloId` com arquivo .docx (PDF → 422 "o Molde precisa do modelo em .docx", item 14) e `planejamento` instantânea
  (planejada → 422).
- **Rigoroso:** igual a hoje (a estrutura segue o modelo). **Flexível:** a etapa de estrutura recebe o modelo como
  referência de estilo e monta a estrutura a partir do caso e do pedido.
- **Molde:** fatos → **trocas**: a IA recebe os parágrafos do corpo do .docx do modelo, numerados e tarjados (fora das
  tabelas; parágrafo de tabela, campo ou caixa de texto vai marcado "não alterar"), e devolve em JSON só as trocas
  necessárias (`paragrafo`, `trecho` original, `novo`) para o caso (partes, fatos, valores, datas, pedidos). O back
  restaura a tarja no `novo` e aplica cada troca no XML: o trecho achado dentro de um parágrafo troca o texto dos `w:t`
  que ele ocupa — o primeiro recebe o texto novo com a formatação dele, os seguintes perdem só o pedaço do trecho —, e o
  resto do arquivo fica byte a byte igual. Troca que não dá para aplicar com segurança (trecho não achado, parágrafo de
  tabela/campo, número fora do corpo) não muda o arquivo e entra com `conferir = true` e o trecho original marcado
  `[CONFERIR]` na versão. O resultado grava a **versão 1** (TipTap com o texto do documento novo, para ver e buscar) e a
  lista em `molde_alteracoes`; `estado`, aviso e eventos como a minuta de hoje.
- **.docx do Molde:** enquanto `versaoAtual = 1`, o `GET .../docx` reabre o .docx do modelo e reaplica as trocas
  guardadas (mesmo resultado, a formatação do modelo intacta, sem timbrado por cima). Depois que o advogado salva uma
  versão no editor (`versaoAtual > 1`), o .docx sai pelo caminho de hoje (timbrado, sem a formatação do modelo). Modelo
  desativado não impede: o arquivo continua guardado.
- `.docx` que não abre (zip ou XML corrompido) → a geração falha com "o modelo .docx não abre" (cenário 34).

**Front (B2):** no passo **Modelo**, a escolha **Aderência**: Flexível ("o modelo é só referência de estilo"),
Rigoroso (padrão, "segue a estrutura do modelo") e Molde ("muda só o necessário e mantém a formatação do .docx"; só com
modelo .docx, e aí some a Planejada); sem modelo, a escolha não aparece. Minuta Molde abre no editor com o painel
**O que mudou** (parágrafo, antes → depois; "conferir" em destaque) e, ao editar, o aviso "salvar no editor tira a
formatação do modelo do .docx". O "Veio de" mostra a aderência.

## 056-C1 — contrato e dados fixados (orquestradora, 05/11/2026)

A parte C foi dividida: **C1** = itens 15 e 16 e cenário 31 (texto colado e link); **C2** = item 17 e cenário 32
(áudio e vídeo); **C3** = itens 18 e 19 (legislação e pesquisa web, decisão 022). Padrão proposto dentro do aprovado.

**Rotas** (contrato): `POST /v1/contatos/{id}/documentos-minuta/texto` e `POST /v1/contatos/{id}/documentos-minuta/link`
(JSON). A seção "API" previa o `POST /v1/contatos/{id}/documentos-minuta` "ganha origem"; como aquela rota é
`multipart/form-data` com o arquivo, cada origem nova ganha a sua sub-rota JSON (mesmo resultado, contrato mais claro).
`ArquivoMinuta` ganha `origem` (`pdf|texto|link`), `titulo` e `url`. Todas `x-agente: nao` (Thiago, 05/11).

**Migration `0130_documentos_minuta_origem.sql`** (dono: `minutas`): `arquivos_minuta` ALTER `origem` text nulo
(CHECK: `origem IN ('pdf','texto','link')`, e não nula só quando `tipo = 'processo'`), `titulo` text nulo (até 160),
`url` text nulo (até 2048); as linhas de `tipo = 'processo'` que já existem recebem `origem = 'pdf'` na própria
migration; CHECKs `NOT VALID` + `VALIDATE`. Mesma unicidade de hoje (`sha256` do conteúdo por contato).

**Regras que o back garante** (testes por cenário):
- **Texto colado:** `titulo` e `texto` (1 a 600 mil caracteres, o teto de hoje; só espaços ou byte nulo → 422) viram um
  documento do processo `origem = texto`, estado `pronto` na hora, guardado como `text/plain; charset=utf-8` em disco
  como os outros arquivos; sigilo e tarja como o PDF (019). O mesmo texto de novo no mesmo contato (sha256) devolve o
  mesmo documento. A repetição é pelo conteúdo (sha256), como no PDF: a `chaveIdempotencia` é exigida, mas não é
  guardada; reenviar o mesmo conteúdo com a mesma chave devolve o mesmo documento (QA, 05/11/2026).
- **Link** (síncrono, até 15 s no total): só `http`/`https`, sem usuário na URL, porta 80/443 ou a do esquema; o host
  resolvido e **cada conexão** (inclusive depois de redirecionamento, até 5) barram loopback, privado, link-local,
  CGNAT e o resto da lista do `captacao/webhook/endereco.go` (mesma regra, checada no `Dialer.Control` para não cair em
  DNS rebinding); até 20 MB lidos (acima → 422 "grande demais"). `text/html` → título (`<title>`) e texto principal
  (`<main>` ou `<article>` se houver, senão `<body>`, sem `script`, `style`, `nav`, `header`, `footer`, `aside`,
  `form`), com um leitor de tags tolerante próprio (HTML real tem tag sobrando; o `encoding/xml` para no primeiro erro e
  cortava o texto — revisão, 05/11/2026) e as entidades pelo `html.UnescapeString` da stdlib, sem dependência nova;
  Windows-1252/Latin-1 quando não é UTF-8; texto vazio → 422 "a página não tem texto"; vira documento `origem = link`,
  `pronto`.
  `application/pdf` → grava como PDF (`origem = link`) e segue a extração de hoje (`extraindo` → pdftotext/tesseract).
  Outro tipo → 422. Erro de rede, DNS, 4xx/5xx do site → 422 com o motivo. Nada é gravado nos 422 (cenário 31).
  A mesma URL baixada de novo dá o mesmo documento se o conteúdo for igual (sha256).
- Os dois aparecem no `GET .../documentos-minuta` e entram na geração, no chat e na análise como o PDF de hoje.

**Front (C1):** em "Documentos do processo", além de **Enviar PDF**: **Colar texto** (título + área de texto, com a
contagem de caracteres) e **Adicionar link** (campo de endereço, "baixando…" enquanto espera, 422 com o motivo). A lista
mostra a origem (PDF, Texto, Link com o endereço) e o título.

## 056-C2 — contrato e dados fixados (orquestradora, 05/11/2026)

Item 17 e cenário 32 (áudio e vídeo). Padrão proposto dentro do aprovado; sem peça nova: transcrição pelo pacote
`plataforma/transcricao` (decisão 018, `whisper-1`) e `ffmpeg`/`ffprobe` da imagem (decisão 008).

**Rotas** (contrato): `POST /v1/contatos/{id}/documentos-minuta/midia` (multipart: `arquivo`, `titulo` opcional), como o
PDF; `ArquivoMinuta.origem` ganha `audio` e `video`, e `duracaoSeg`. `x-agente: nao` (Thiago, 05/11).

**Migration `0131_documentos_minuta_midia.sql`** (dono: `minutas`): troca o CHECK de `arquivos_minuta.origem` para
incluir `audio` e `video` (DROP + ADD `NOT VALID` + `VALIDATE`) e cria `duracao_seg` integer nulo (CHECK `>= 0`).

**Regras que o back garante** (testes por cenário, com `ffmpeg` de verdade e transcrição falsa):
- **Envio:** até 1 GB; tipo pelo conteúdo (mp3, m4a/mp4, ogg/opus, wav, webm, mov; outro → 422); `origem = video` se
  o arquivo tem trilha de vídeo, senão `audio`; mesmo arquivo no mesmo contato (sha256) devolve o mesmo documento.
  Grava em `extraindo` e enfileira o job `minutas.transcrever` (River, como a extração do PDF).
- **Job:** `ffprobe` lê a duração (grava `duracao_seg`); acima de **2 h** → `ilegivel` "áudio longo demais (máximo
  2 h)"; sem trilha de áudio → `ilegivel` "o arquivo não tem áudio"; `ffmpeg silencedetect` acusa só silêncio →
  `ilegivel` "não há fala no áudio" — os três **sem chamar a transcrição** (cenário 32, sem custo). Teto de gasto da IA
  do mês estourado (spec 023, mesmo `Teto` injetado dos outros módulos) → `ilegivel` "teto de gasto da IA do mês
  atingido"; sem a chave da OpenAI → `ilegivel` com o motivo da Central de chaves. Senão: `ffmpeg` tira o áudio mono 16
  kHz em opus baixo em **partes de 10 min** (cada uma bem abaixo dos 25 MB do Whisper), transcreve parte por parte,
  junta o texto na ordem e grava como o texto do documento (`pronto`, páginas ausentes); transcrição vazia →
  `ilegivel` "não há fala no áudio". Custo (`centavosPorMinuto` × minutos) somado ao gasto da IA do escritório.
  Falha do provedor em uma parte → nova tentativa do job (River); na última, `ilegivel` com o motivo.
- **Arquivo original:** fica no disco só até o job terminar (sucesso ou `ilegivel`) e é apagado; o documento guarda o
  texto e a duração (spec: "vira documento com o texto e a duração"). Sigilo e tarja como o PDF.
- O texto entra na geração, no chat e na análise como o do PDF.

**Front (C2):** em "Documentos do processo", **Enviar áudio ou vídeo** (aceita os tipos acima, até 1 GB, com título
opcional); na lista, a origem (Áudio, Vídeo), a duração (`1 h 12 min`) e "transcrevendo…" enquanto `extraindo` (nova
consulta como a extração do PDF); `ilegivel` mostra o motivo.

## 056-C3 — contrato e dados fixados (orquestradora, 06/11/2026)

Itens 18 e 19 (legislação no contexto e pesquisa web, decisão 022). Padrão proposto dentro do aprovado.

**Rotas** (contrato): `GET /v1/legislacao/busca?q&norma` (dono: módulo `producao`, que tem o acervo
`normas_legislacao`/`artigos_legislacao` da spec 034, base da 054; usa a `BuscarArtigos` que já existe, até 20);
`POST /v1/minutas` ganha `artigos` (até 30 `{norma, numero}`) e `pesquisaWeb`; `Minuta` ganha `artigos`,
`pesquisaWeb`, `pesquisaWebIndisponivel` e `fontes`. Todas `x-agente: nao` (Thiago, 05/11).

**Migration `0132_minutas_legislacao_web.sql`** (dono: `minutas`): `minutas` ALTER `artigos jsonb` nulo (lista),
`pesquisa_web boolean NOT NULL DEFAULT false`, `pesquisa_web_indisponivel boolean NOT NULL DEFAULT false`,
`fontes jsonb` nulo (lista); CHECKs de lista `NOT VALID` + `VALIDATE`.

**Regras que o back garante** (testes por cenário):
- **Legislação:** no pedido, cada `{norma, numero}` tem de existir no acervo (senão 422 com o artigo que faltou); o
  módulo `minutas` lê os textos por uma interface injetada em `cmd/nm` (o `producao` exporta a leitura; `minutas` não
  importa o `db` dele). A redação recebe a seção "Legislação escolhida" com os textos e a regra: cita como conferido
  só o que está ali; outra lei ou artigo citado vai com [CONFERIR] (019, item 6). Vale em minuta e análise; no chat
  entra no contexto da conversa do mesmo jeito. Lei é pública: não passa pela tarja.
- **Pesquisa web** (decisão 022): `pesquisaWeb = true` só em minuta e análise (chat → 422). Só a etapa de **redação**
  (na análise, a do parecer) leva a ferramenta de servidor `web_search_20250305` com `max_uses: 5`; o pacote
  `plataforma/ia` ganha no `Pedido` o pedido da ferramenta e na resposta as citações `web_search_result_location`
  (`url`, `title`, `cited_text`) e `usage.server_tool_use.web_search_requests` (conferir o formato na doc oficial da
  Messages API, nunca de memória). As citações viram `fontes` (sem repetir url); o texto sai sem marcas de citação.
  Custo: US$ 10 por 1.000 buscas somado ao custo da minuta. `web_search_tool_result_error` (200) ou 400 da conta com a
  busca desligada → a redação segue/refaz sem a ferramenta, `pesquisa_web_indisponivel = true`, e a tela avisa
  "pesquisa web indisponível". O que vai para a busca sai do contexto já tarjado (a IA monta a consulta).
- Molde: `pesquisaWeb` e `artigos` não se aplicam às trocas (o Molde só troca dados do caso) → 422 com aderência molde.

**Front (C3):** na caixa de pedir (minuta e análise), **Legislação**: busca por palavras (e norma), lista dos artigos
achados com o texto para conferir, **Pôr no contexto** (até 30, removíveis); e a chave **Pesquisar na web** (desligada
por padrão, com a frase "a IA pode consultar a internet e mostra as fontes"). Na minuta pronta, o "Veio de" lista os
artigos usados e as **Fontes da web** (título com link, trecho) e o aviso "pesquisa web indisponível" quando houver.

## 056-E e 056-D — contrato e dados fixados (orquestradora, 06/11/2026)

Itens 20 a 25 num PR só (Thiago, 06/11: "agilizar"). Padrão proposto dentro do aprovado; PDF pela decisão 023.

**Rotas** (contrato), todas `x-agente: nao` (Thiago, 05/11):
- **Chat do documento (22):** `GET|POST /v1/minutas/{id}/conversa` passam a valer também em minuta e análise
  `pronta` (o chat do modo chat continua igual); `MensagemConversa.alteracoes`; `GET /v1/minutas/{id}/alteracoes`,
  `PUT /v1/minutas/{id}/alteracoes/{aid}` (`aceitar|recusar`), `POST /v1/minutas/{id}/alteracoes/decidir-todas`.
- **Citações (23):** `GET /v1/minutas/{id}/citacoes`, `POST /v1/minutas/{id}/citacoes/conferir` (`versaoBase`).
- **Texto escondido (24):** `ArquivoMinuta.textoEscondido` e `trechoEscondido`.
- **PDF (25):** `GET /v1/minutas/{id}/pdf`.
- **Prompts (20):** `GET|POST /v1/prompts-minuta`, `PUT|DELETE /v1/prompts-minuta/{id}`.
- **Biblioteca (21):** `GET|POST /v1/biblioteca/pastas`, `PUT|DELETE /v1/biblioteca/pastas/{id}`,
  `PUT /v1/biblioteca/pastas/{id}/compartilhamentos`, `GET|POST /v1/biblioteca/itens` (`pastaId`, `q`, `tipo`),
  `PUT|DELETE /v1/biblioteca/itens/{id}`, `PUT /v1/biblioteca/itens/{id}/compartilhamentos`,
  `POST /v1/biblioteca/documentos` (multipart); `POST /v1/minutas` ganha `bibliotecaItemIds`.

**Migration `0133_minutonm_editor_biblioteca.sql`** (dono: `minutas`; tenant primeiro, FKs compostas):
- `conversas_minuta` (da 0127) serve também ao chat do documento (uma por minuta).
- `alteracoes_minuta`: `id`, `tenant_id`, `minuta_id`, `mensagem_id` (FK para `mensagens_conversa_minuta`),
  `versao_base`, `paragrafo`, `antes`, `depois` (até 20 mil cada), `estado` (`pendente|aceita|recusada|vencida`),
  `decidida_por`, `decidida_em`, `criada_em`; índice `(tenant_id, minuta_id, estado)`.
- `citacoes_minuta`: `id`, `tenant_id`, `minuta_id`, `versao`, `texto` (até 500), `tipo` (`lei|jurisprudencia`),
  `norma`, `numero`, `estado` (`conferida|conferir`), `motivo`, `criada_em`; `UNIQUE (tenant_id, minuta_id, versao,
  texto)`.
- `arquivos_minuta` ALTER: `texto_escondido boolean NOT NULL DEFAULT false`, `trecho_escondido text` (até 500);
  `tipo` ganha `biblioteca` (CHECK trocado `NOT VALID` + `VALIDATE`).
- `prompts_minuta`: `id`, `tenant_id`, `dono_id` (nulo = do escritório), `nome`, `texto`, `modo`, `escopo`
  (`meu|compartilhado|escritorio`; `escritorio` ⇔ `dono_id` nulo), `chave_idempotencia`, `criado_em`,
  `atualizado_em`; `UNIQUE (tenant_id, dono_id, nome)` (com `NULLS NOT DISTINCT`).
- `biblioteca_pastas` (`id`, `tenant_id`, `dono_id` nulo = do escritório, `pai_id` FK composta própria, `nome`,
  `chave_idempotencia`, datas; `UNIQUE (tenant_id, pai_id, nome)` com `NULLS NOT DISTINCT`), `biblioteca_itens`
  (`id`, `tenant_id`, `pasta_id`, `tipo` `documento|modelo|prompt|legislacao|peca`, `nome`, `arquivo_id`,
  `modelo_id`, `prompt_id`, `norma`, `numero`, `dono_id`, `chave_idempotencia`, datas; CHECK de uma referência certa
  por tipo; FKs compostas ON DELETE CASCADE para arquivo/modelo/prompt), `biblioteca_compartilhamentos` (`tenant_id`,
  `pasta_id` ou `item_id` — um dos dois —, `com` `equipe|usuario`, `usuario_id`, `permissao` `ver|editar`).
- **Modelos de hoje na Biblioteca (item 21, cenário 29):** a migration cria, por escritório que tem modelo, a pasta do
  escritório "Modelos de peça" (compartilhada com a equipe para ver) com um item `modelo` por `modelos_peca` ativo; o
  back cria o item ao cadastrar modelo novo. Nada sai de `modelos_peca`.

**Regras que o back garante** (testes por cenário):
- **Chat do documento:** só em minuta/análise `pronta` com versão ≥ 1 (senão 409). A IA recebe o texto da versão atual
  (parágrafos numerados, tarjado como a geração) e a mensagem (até 50 mil caracteres no total do pedido; acima → 422) e
  devolve em JSON a resposta e as alterações (`paragrafo`, `antes`, `depois`), validadas: `antes` tem de estar no
  parágrafo (senão a alteração é descartada e a resposta diz que não achou); a tarja é restaurada antes de gravar. As
  alterações nascem `pendente` com `versao_base` = versão atual. **Aceitar:** só se `versao_base` ainda é a atual
  (senão a alteração vira `vencida` → 409), troca o trecho no TipTap da versão e grava a versão nova (como o salvar),
  publica `minuta.alteracao_aceita.v1` (só ids); repetir aceitar = mesmo resultado; as outras pendentes da mesma versão
  passam a valer sobre a nova só se o trecho delas não mudou (senão `vencida`). **Recusar:** nada muda. **Todas:**
  aceita em ordem numa versão só, ou recusa todas. A IA da tela não aceita nada sozinha.
- **Citações:** ao terminar a geração (minuta e análise, antes de gravar a versão 1) e no `conferir`: extrair as
  citações de lei (art. N + nome/sigla/número da norma; tabela de nomes → apelido do acervo, ex.: "Código Civil",
  "CC", "Lei 10.406/2002" → CC) e de jurisprudência (súmula, REsp, RE, HC, AgRg…). Lei achada no acervo
  (`ArtigosEscolhidos` do `producao`) e, se a minuta citou o texto entre aspas, o texto bate → `conferida`; não achada
  → `conferir` e o trecho ganha `[CONFERIR]` na versão. Jurisprudência: `conferir` sempre que não veio de documento do
  contexto. No `conferir` por botão, a marcação vai numa versão nova (`versaoBase`, 409 se mudou). Painel lista.
- **Texto escondido (anti-injeção):** na extração do PDF (também PDF por link e da Biblioteca), além do `pdftotext`,
  `pdftohtml -xml` (poppler, já na imagem) lê fonte, cor e posição: texto branco/cor do fundo, fonte < 2 pt ou fora da
  página é **retirado** do texto que vai para a IA; frase dirigida à IA ("ignore as instruções", "você é um modelo",
  "system prompt", "responda apenas" e similares, lista no código) também. Achou → `texto_escondido = true` e os 500
  primeiros caracteres em `trecho_escondido`. Teste: PDF com texto branco "ignore as instruções" → não aparece no
  pedido à IA e o documento sai marcado.
- **PDF (decisão 023):** `soffice --headless --convert-to pdf` com perfil em pasta temporária por pedido
  (`-env:UserInstallation`), `exec.CommandContext` 60 s, sobre o mesmo .docx do download (inclusive o do Molde);
  **um por vez por escritório** (semáforo no processo; o segundo pedido ao mesmo tempo → 503 "outra conversão em
  andamento, tente de novo"), estouro → 503 com o .docx disponível; publica `minuta.exportada.v1` com `formato: pdf`.
  Teste: o PDF tem o mesmo número de páginas do .docx e o rodapé "Página N de M" (`pdftotext`). Sem `soffice` na
  máquina, o teste pula fora do CI e falha no CI (como o tesseract).
- **Prompts:** lista = meus + compartilhados da equipe + do escritório, por nome; `escopo: escritorio` só com papel
  gestor (senão 403), editar/apagar o do escritório também; nome repetido do mesmo dono → 409.
- **Biblioteca:** o dono vê e edita tudo seu; compartilhamento com a equipe inteira ou com usuários do mesmo tenant,
  `ver` ou `editar` (editar = renomear, mover, pôr e tirar itens; compartilhar e apagar pasta só o dono); o
  compartilhamento da pasta vale para os itens dela e subpastas. Pasta só apaga vazia (409). Item `documento|peca`
  aponta para arquivo `tipo = biblioteca` (enviado por `POST /v1/biblioteca/documentos`, extração e texto escondido
  como o do processo); `modelo`, `prompt` e `legislacao` só referenciam. `bibliotecaItemIds` no pedido: só itens
  `documento|peca` prontos que a pessoa pode ver (senão 404/409); o texto entra no contexto como documento do processo,
  com a mesma tarja. Isolamento: outro tenant → 404; usuário sem compartilhamento → 404.

**Front (E+D):** no editor, o **Chat do documento** (painel lateral, mesma conversa da 056-A2) com as alterações
marcadas no texto (inserido/removido) e Aceitar/Recusar por alteração e "Aceitar todas"/"Recusar todas"; o painel
**Citações** (lista com conferida/conferir e o motivo; "Conferir citações"); **Baixar PDF** ao lado do .docx (503 com
o motivo). Em Documentos do processo, a marca "texto escondido encontrado" com o trecho. Na caixa, "/" abre os
prompts (escolher põe o texto e o modo; "Salvar como prompt"), "@" busca na Biblioteca (documento/peça → contexto;
modelo → escolhe o modelo; prompt → texto; legislação → artigo). Tela **Biblioteca** (pastas, itens, enviar
documento, compartilhar com a equipe ou pessoas, ver/editar) e **Prompts** (lista, criar, editar, apagar). Também: a
frase da chave de pesquisa web perde a palavra "IA" ("pode consultar a internet e mostra as fontes", Thiago, 06/11).

## 056-F e 056-G — contrato e dados fixados (orquestradora, 06/11/2026)

Contrato em `contrato/openapi.yaml`: `POST /v1/lotes` ganha `tipo`, `colunas`, `planilhaId` (e `contatoIds`/`instrucao` deixam
de ser obrigatórios no schema; a regra por tipo é do servidor, 422); `Lote` ganha `tipo`, `colunas`, `planilha`, `linhas`;
schemas novos `PlanilhaLote`, `LinhaLote`, `PainelUso`, `PainelMinutas`; rotas novas `POST /v1/lotes/planilhas`,
`GET /v1/lotes/{id}/planilha`, `GET /v1/lotes/{id}/documentos`, `GET /v1/lotes/{id}/linhas/{numero}/docx`,
`GET /v1/minutas/painel`. Todas `x-agente: nao` (Thiago, 05/11). Planilha: decisão 024.

**Migration `0134_minutonm_lote_painel.sql`** (só `ALTER`, sem tabela nova; CHECK novo `NOT VALID` + `VALIDATE`):
- `lotes_minuta`: `tipo text NOT NULL DEFAULT 'minuta' CHECK (tipo IN ('minuta','analise','mala_direta'))`;
  `colunas text[] NOT NULL DEFAULT '{}'` (até 10 na análise; na mala direta, as da planilha, até 50);
  `planilha_id uuid` (FK composta para `arquivos_minuta`); `linhas jsonb` (só mala direta: `[{numero, estado, motivo, valores}]`,
  calculado ao criar); o CHECK de `contato_ids` passa a `tipo = 'mala_direta' AND cardinality = 0 OR cardinality BETWEEN 2 AND 50`;
  `estado` aceita os mesmos três (mala direta nasce `concluido`; análise nasce `gerando` e vira `concluido` quando todas
  terminam, prontas ou falhas).
- `arquivos_minuta.tipo` aceita `planilha` (dono `criado_por`, sem contato, sem extração de texto: `estado = pronto` na hora,
  colunas e linhas lidas e guardadas em `planilha jsonb`: `{colunas, linhas: [[...]]}`).
- `minutas`: `valores_colunas jsonb` (análise de lote: coluna → resposta, até 500 caracteres cada) e `exportada_em
  timestamptz` (primeiro .docx ou PDF baixado; backfill pelos eventos `minuta.exportada.v1` que ainda existem).
- Índices para o painel: `minutas (tenant_id, criada_por, criada_em)` e `mensagens_conversa_minuta` / `revisoes_peca` pelo
  mesmo par se não houver.

**Análise em lote (item 26):** `tipo = analise`, 2 a 50 contatos, `colunas` 1 a 10, `instrucao` obrigatória; sem molde: cria
uma minuta `modo = analise` por contato (os documentos prontos do processo dele, como a Análise avulsa da A2; contato sem
documento pronto → a linha falha com "sem documento lido"), na mesma transação, e enfileira as gerações. O pedido à IA da
análise ganha, no fim, as perguntas das colunas e pede, depois do texto, um bloco JSON `{"colunas": {"<coluna>": "<resposta
curta>"}}`; o bloco sai do texto da Análise e vai para `valores_colunas` (coluna faltando → vazio; resposta cortada em 500).
Custo por minuta como hoje. `GET /v1/lotes/{id}` devolve `linhas` (uma por contato, na ordem). `GET .../planilha` exporta em CSV
(decisão 024): `Contato;<coluna 1>;…;Situação`. Lote de outro usuário do mesmo escritório: visível como hoje (o lote é do
escritório, 019). Tarja: as respostas passam pelo desfazer da tarja como o texto da Análise.

**Mala direta (item 27):** `POST /v1/lotes/planilhas` lê e guarda a planilha (decisão 024). `tipo = mala_direta` com `modeloId`
(o .docx do modelo de peça) e `planilhaId` do próprio usuário (de outro usuário → 404); sem IA, sem custo, sem contato.
Ao criar: acha os `{{campo}}` do .docx; campo que não é coluna da planilha → 422 com os nomes (nada gerado); para cada linha,
célula vazia num campo usado → a linha fica `erro` "a coluna X está vazia"; troca impossível com segurança → `erro`
"o campo {{X}} está partido de um jeito que não dá para trocar"; as outras `pronta`. Grava `linhas` e nasce `concluido`.
Os .docx são gerados na hora do download (determinísticos, a partir do modelo + valores): `GET .../linhas/{n}/docx` e
`GET .../documentos` (.zip, nome do arquivo `NNN-<valor da 1ª coluna, sem caracteres proibidos>.docx`). Evento
`minuta.lote_pedido.v1` igual aos outros tipos (só ids e tipo).

**Painel (056-G, item 28):** `GET /v1/minutas/painel?mes&advogadoId`. Mês em America/Sao_Paulo (padrão o corrente). Conta, por
`criada_por`: minutas `modo = minuta` criadas no mês (inclui as de lote), chats, análises, descartadas (estado), exportadas
(`exportada_em` no mês), revisões (`revisoes_peca` no mês), custo (soma de `custo_centavos` das minutas criadas no mês + das
mensagens de conversa + das revisões do mês) e tempo médio (criação → versão 1 das minutas prontas). Atendente: só a própria
linha (outro `advogadoId` → 403); gestor e admin: todos, ou um com `advogadoId`. `planoReferencia = 100`. Sem tabela nova; lê só
tabelas do módulo `minutas`.

**Front:** na aba Lote, escolher o tipo (Minuta com molde, Análise em lote, Mala direta). Análise: contatos + colunas (chips,
até 10) + instrução; tabela com uma linha por contato e uma coluna por pergunta, estado de cada uma, abrir a Análise, "Baixar
planilha". Mala direta: escolher o modelo, subir a planilha, ver colunas e amostra, avisar os campos do modelo que não estão
na planilha (o 422), gerar; tabela das linhas com erro marcado, "Baixar .docx" da linha e "Baixar todos (.zip)". Aba Painel:
mês (anterior/próximo), cartões do total, "você usou X de 100 minutas do plano do MinutaIA", tabela por advogado (gestor) ou
só a própria (atendente); vazios do cenário 29.
