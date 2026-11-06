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
