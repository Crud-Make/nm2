# 018 — Agentes de atendimento e operação: o turno, a passagem, os vetos, a ficha e a configuração

- **Status:** aprovada pelo Thiago em 25/10/2026 ("SIM", ao resumo com papéis prontos, motor, passagem, vetos, ficha e tela "Agente")

## Definição do dono

- **Quem usa:** o cliente do escritório, que conversa com o agente; a equipe só supervisiona pela caixa (spec 003).
- **Por quê:** "vamos entender o fluxo dos agentes que é o coração do sistema" (Thiago, 25/10/2026).
- **A ideia:** trazer do nm-connect as 4 partes escolhidas no estudo (`docs/produto/estudos/agentes.md`): motor do turno,
  passagem ao humano, vetos antes de enviar, ficha e resumo pela IA. É a parte C da spec 003.
- **O que a pessoa vê:** o cliente recebe resposta sem ninguém do escritório digitar; quando pede pessoa ou o assunto
  exige advogado, recebe um aviso e a conversa cai em "Precisa de você" com o motivo; o resumo aparece na ficha.
- **Provedor de IA:** Anthropic (Claude), um provedor só (Thiago, 25/10). Padrão proposto: Sonnet conversa, Haiku
  faz o fechamento. Peça nova: decisão 010 escrita antes do código.
- **Horário:** 24 horas (Thiago, 25/10); o que precisa de advogado fora do expediente espera em "Precisa de você".
- **Apresentar-se como assistente virtual:** não; só se o cliente perguntar, e então com honestidade (Thiago, 25/10).
- **Agentes por parte do sistema:** "como é um sistema agêntico, então teremos agents para diferentes partes do
  sistema" (Thiago, 25/10). **Papéis prontos, o escritório ajusta** (Thiago, 25/10): o sistema traz os papéis, o
  escritório escreve as instruções e liga ou desliga cada um. Esta spec traz dois: **Atendimento** e **Operador**.
- **Da tela de criação** (Thiago, 25/10): instruções com versões, testar antes de publicar, publicar só se pode
  atender, palavras que passam ao advogado (estudo, parte 2).

## Problema

Hoje toda conversa nasce `atendimento = ia` (migration 0031), mas nenhuma IA responde: o cliente fica sem resposta
até alguém abrir a caixa, o contrário de `rules/produto.md`. No nm-connect o motor existe e funciona, mas custou
bugs medidos: 39% das respostas saíam a menos de 3 min de outra ao mesmo cliente (`turno-ja-respondido.ts:66`),
agente pausado gastava ~2 centavos por mensagem (`drain.ts:334`), 30% de vazamento de termo interno quando quem
fala também opera (`docs/doctrine/separacao-fala-e-operacao.md:6-8`), 7 h de silêncio por rajada presa (`debounce.ts:21-34`).

## Comportamento esperado

Padrão proposto: as regras do nm-connect (`arquivo:linha` relativo ao `Crud-Make/nm-connect`). Cada cenário vira teste.

**A. Motor do turno**

1. **Pedir turno.** **Dado** mensagem de entrada gravada (001) em conversa com `atendimento = ia`, **quando** a
   transação da entrada fecha, **então** um job do River `agente.turno` nasce na mesma transação (`pos-entrada.ts:464`).
2. **Agrupar a rajada.** **Dado** job agendado da mesma conversa, **quando** chega outra mensagem em até 8 s,
   **então** ela vai junto no mesmo turno; a janela conta do 1º job e não desliza (`debounce.ts:76-96`).
3. **Filtro antes de gastar.** O turno termina sem chamar o modelo, e registra o motivo, quando: agente desligado no
   tenant, canal desconectado (007), `atendimento ≠ ia`, contato bloqueado (008), ou a mensagem não é mais a última
   de entrada da conversa (`drain.ts:245-423`, `gate.ts:127`).
   No WhatsApp por QR code (068), canal desconectado é a instância não conectada, e a equipe no celular com o cliente
   nas últimas 24 h também para o turno.
4. **Um turno por conversa.** Dois workers nunca rodam a mesma conversa ao mesmo tempo (`0050_agent_harness.sql:62`).
5. **Uma resposta por mensagem.** **Dado** a última mensagem de entrada já respondida, **então** o turno não responde
   de novo (`turno-ja-respondido.ts:66`).
   Respondida é a que teve depois dela uma mensagem de pessoa da equipe, ou a de um turno da IA aberto por ela ou por
   uma mais nova; mensagem automática não conta. O turno responde tudo o que o cliente escreveu e ainda não teve
   resposta, inclusive o que chegou entre dois envios do turno anterior (28/12/2026).
6. **Resposta velha.** **Dado** que o cliente escreveu de novo enquanto o modelo pensava e nada saiu ainda, **então**
   o turno recomeça com a mensagem nova; depois de 120 s responde mesmo assim (`turno-ja-respondido.ts:100-163`).
7. **Contexto.** O modelo recebe: instruções da plataforma, do nicho (`nicho/advocacia/`) e do escritório; as
   últimas 20 mensagens até 8000 tokens; o resumo e os compromissos da conversa; as notas internas (009); a hora no
   fuso do escritório no fim do prompt, para não quebrar o cache (`playbook.ts:1-40`, `inbound-turn.ts:2453`, `stable-prefix.ts`).
8. **Ferramentas.** As rotas do contrato com `x-agente` e autonomia `executar`, chamadas com as mesmas travas da tela
   (decisão 007): `responder_cliente`, `ler_mensagens`, `ler_notas`, `ler_horarios_livres`, `marcar_reuniao`, `passar_ao_humano`.
   Até 10 passos por turno (`0023:~170`). Com autonomia `com-aprovacao` (ex.: `enviar_template`) o turno não executa.
9. **Só fala por ferramenta.** **Dado** que o modelo escreveu texto sem chamar `responder_cliente`, **então** o
   turno pede uma correção, uma vez (`turno-mudo.ts:21-42`).
10. **Até 3 mensagens por turno** (`inbound-turn.ts:619`). Com "digitando" oficial da Meta enquanto pensa.
11. **Envio idempotente.** Cada envio usa `chave_idempotencia = <turno>:<n>` (migration 0034); retry depois de queda
    não duplica (`send-message.ts:14-26`).
   A mensagem que falhou e é reenviada com a mesma chave recomeça do zero: sai o id da tentativa anterior, e a hora é a
   de agora; um aviso atrasado daquela tentativa não derruba a nova (28/12/2026).
12. **Falha.** Erro do modelo repete com espera crescente, até 5 tentativas; estourou, aviso crítico na Central (013)
    e a conversa passa ao humano com motivo "O atendimento automático falhou" (`queue.ts:307-345`). Sem credencial:
    aviso, nunca silêncio (`env.ts:50-58`).
    Chave da IA recusada pelo provedor (401/403): não repete; aviso crítico "A chave da IA foi recusada" na Central e a
    conversa passa ao humano. Limite do provedor (429) ou fora do ar (5xx, timeout de 120 s): repete como acima.
   Se o canal recusou todos os envios do turno, a conversa passa ao humano com o motivo na fila, sem tentar avisar o
   cliente pelo canal que acabou de recusar; se ao menos um saiu, segue com a IA (Thiago, 28/12/2026).

**B. Passagem ao humano**

13. **Pedido de pessoa, sem modelo.** **Dado** mensagem como "quero falar com o advogado" ou "uma pessoa, por favor"
    (lista conservadora em pt-BR, `human-handoff.ts:70-90`), **então**, antes de qualquer modelo: envia o aviso ao
    cliente, **depois** grava `atendimento = aguardando_humano` com motivo "Pediu para falar com uma pessoa"
    (ordem obrigatória, `inbound-turn.ts:2573-2580`).
14. **Lê a rajada toda.** A detecção olha todas as mensagens agrupadas no turno, não só a última (`inbound-turn.ts:2575-2590`).
15. **Opt-out provável** segue a spec 008 (pausa e passa); este turno não responde.
16. **O agente passa.** **Dado** assunto que exige advogado (caso novo com fatos, prazo, valor de honorário fora da
    tabela, reclamação), **quando** o modelo chama `passar_ao_humano` com o motivo, **então** o mesmo caminho do 13.
17. **Aviso com variação.** O aviso ao cliente tem 3 variantes por motivo e não promete prazo (`aviso-ao-lead.ts:50-170`).
18. **Devolver.** O "Devolver" da spec 003 (cenário 27) volta a conversa ao agente; nada a mais.

**C. Vetos antes de enviar** (versão advocacia de `before-send.ts:966-980`)

19. **Ordem fixa,** cada tentativa registrada com o veto que barrou. O veto volta ao modelo como correção:
    1. contato bloqueado ou `atendimento ≠ ia` (irrevogável);
    2. janela de 24 h fechada (`janela_aberta_ate`, spec 005);
    3. **promessa jurídica:** resultado ("vamos ganhar"), prazo de processo ou valor de honorário fora da tabela do escritório;
    4. termo interno (nome de ferramenta, de tabela, de etapa) para o cliente;
    5. repetição: 3ª mensagem quase igual na conversa (`spinning/engine.ts`);
    6. negar ser automático: perguntado se é robô, o agente nunca diz que é pessoa (`playbooks/platform.md`, "Transparência").
20. **Nunca sem resposta.** **Dado** o mesmo veto 3 vezes no turno, **então** a conversa passa ao humano com o motivo
    do veto (`before-send.ts:3690-3740`).

**D. Ficha e resumo pela IA** (fala separada da operação, `docs/doctrine/separacao-fala-e-operacao.md`)

21. **Quem fala não opera.** O turno que conversa não altera ficha nem resumo.
22. **Fechamento.** Depois do turno, um job `agente.fechamento` (enfileirado pelo sistema, nunca pelo modelo) grava na
    conversa o resumo, os compromissos ("enviar procuração até sexta") e o nome do contato quando ele disse e a ficha
    está vazia (`inbound-turn.ts:5140-5260`). Esse job não tem `responder_cliente`.
23. **Compactação.** Conversa acima de 20 mensagens entra no prompt como resumo + as últimas (`compaction.ts:234`).
24. **Na tela.** A ficha da conversa mostra o resumo e os compromissos, atualizados a cada turno.

**Registro**

25. Cada turno grava: gatilho, resultado (respondeu, passou, filtrado, falhou), vetos, ferramentas chamadas, modelo,
    tokens e custo em centavos. Log sem dado pessoal (`rules/seguranca.md`).

**E. Configurar o agente** (tela "Agente", só admin; atendente vê; `_actions.ts:48-57`, `[id]/page.tsx:57-72`)

26. **Papéis prontos.** **Dado** um escritório novo, **então** existem os papéis Atendimento e Operador, desligados,
    cada um com a versão 1 publicada com as instruções do nicho (`nicho/advocacia/`) (`createDefaultAgent.ts:40-220`).
27. **Instruções em rascunho.** **Quando** o admin edita as instruções (10 a 20.000 caracteres, mesma régua na tela e
    no servidor, `validation.ts:114`), **então** salva num rascunho; há um só rascunho por papel; a versão publicada
    continua atendendo (`_actions.ts:226-253`).
28. **Publicar.** **Quando** publica, **então**, numa transação, a versão anterior vira `superada`, o rascunho vira
    `publicada` e o próximo turno já usa a nova (`0592:32-180`). Versão publicada ou superada nunca muda (`0051:13-47`).
29. **Publicar só se pode atender.** O botão mostra o primeiro motivo que impede: sem rascunho, rascunho igual ao
    publicado, nenhum canal conectado (007) (`bloqueio-de-publicacao.ts:99-125`). O servidor confere de novo (`409`).
30. **Histórico e reverter.** A tela lista as versões com quem publicou e quando; reverter cria um rascunho igual à
    versão escolhida e publica (`_actions.ts:477-711`).
31. **Testar antes.** **Quando** o admin escreve uma mensagem de teste, **então** o motor real roda com o rascunho
    (ou a publicada), passa pelos vetos e mostra a resposta, os vetos que barraram, tokens e custo; nada é enviado,
    nenhuma conversa ou contato é tocado (`test/route.ts:25-26`). A tela avisa que o teste gasta (`TestPanel.tsx:212`);
    lá tokens e custo ficavam zerados (`test/route.ts:205-210`): aqui vêm do turno.
32. **Palavras que passam ao advogado.** O papel Atendimento traz a lista do nicho (cenário 13) e o escritório
    acrescenta até 20 palavras de até 60 caracteres, que entram no detector sem modelo (`AgentForm.tsx:1302-1352`).
33. **Ligar e desligar** cada papel vale no próximo turno; desligar não apaga versão (`operation.ts:36-45`).


## Entregas (em partes)

- **Parte 1 — motor:** seções A, B, C, D, o registro, os papéis prontos (26) e ligar/desligar (33), com a tela mínima
  de ligar e o resumo na ficha (24).
- **Parte 2 — tela "Agente":** cenários 27 a 32 (rascunho, publicar, histórico, testar, palavras).

**Parte 2: padrões propostos** (25/10, o Thiago muda se quiser):

- **Palavras:** a lista do nicho (`api/nicho/advocacia/palavras.txt`) aparece fixa, sem remover; a versão guarda só as
  do escritório (até 20, de 1 a 60 caracteres, sem repetir nem duplicar as do nicho). O detector junta as duas.
  A versão 1 já gravada com as do nicho mostra só o que não é do nicho; nada é regravado. O Operador não tem palavras.
- **Rascunho:** salvar cria o rascunho (número seguinte) ou troca o que existe; dois admins salvando, vale o último.
- **Reverter:** copia a versão escolhida para o rascunho, descartando o rascunho atual (a tela avisa), e publica.
  Reverter para a versão publicada é "igual ao publicado" (`409`).
- **Testar:** só o Atendimento (o Operador não fala com o cliente). A mensagem de teste é a primeira de uma conversa
  vazia de WhatsApp com a janela aberta; o pedido de pessoa e as palavras rodam antes do modelo; os vetos rodam de
  verdade; `responder_cliente` guarda a resposta em vez de enviar, `passar_ao_humano` devolve o motivo, `ler_horarios_livres`
  lê a agenda de verdade e `marcar_reuniao` responde como se marcasse, sem gravar. O teste não grava turno.
- **Histórico:** as 50 versões mais novas.
- **Falhas:** primeira execução: os papéis nascem na leitura, como na parte 1. Sem chave da IA: testar dá `409` e a tela
  diz "O atendimento automático ainda não foi configurado no servidor"; editar e publicar seguem. IA recusou a chave, passou do limite ou
  não respondeu em 120 s: `503`, a tela mostra o erro e nada é gravado. Texto fora da régua: `400` com o campo.
  Canal: o servidor confere de novo ao publicar (`409`), antes da transação, porque ler o canal pode chamar a Meta
  (decisão 003); o canal que cair entre a leitura e o commit não é pego. Dois publicando ao mesmo tempo: a linha do agente travada na transação; o segundo vê "rascunho igual ao publicado" ou "sem rascunho".

## Fora do escopo

- Etapa do funil pela IA: o funil (feature 6) não existe.
- Hostilidade passando ao humano, follow-up pelo agente, modo rascunho (`sugerir`), teto de gasto, base de
  conhecimento, multiagente, resposta em áudio: estudo, `depois do motor`.
- Esperar áudio virar texto: depende da transcrição (fase 2); até lá, áudio sem texto passa ao humano com o motivo.
- Silêncio quando a equipe responde pelo celular e `#on/#off`: na API oficial a equipe responde pela caixa (vira `humano`).
- Pacing, warm-up e atraso artificial: anti-ban do WAHA (`capabilities.ts:25-60`).
- Escritório criar agente livre, vários agentes por papel, roteador, escolher modelo ou ferramentas na tela: papéis
  prontos (Thiago, 25/10); as ferramentas vêm do contrato. Freios (passos, tokens, histórico) são padrão no servidor.
- Controles sem leitor no nm-connect (`ignore_groups`, `keyword_regex`, `concurrency`, `events`): decorativos lá
  (`cron/agent-dispatcher/route.ts:2-9`).
- Outros papéis (Follow-up, Agenda, Processos, Captação por IA, Supervisor): cada um com a sua spec.

## Dados

Módulo novo `agente` (`api/internal/agente/`), migration `0050`. Padrão proposto:

- `agentes`: `tenant_id`, `papel` (`atendimento | operador`), `ligado bool default false`, `versao_publicada_id`;
  único `(tenant_id, papel)`.
- `versoes_agente`: `tenant_id`, `agente_id`, `numero` (único por agente), `status` (`rascunho | publicada | superada`),
  `instrucoes text`, `palavras_passagem text[]`, `criada_por`, `criada_em`, `publicada_por`, `publicada_em`.
  Um rascunho por agente (índice único parcial); só `rascunho` aceita UPDATE (a query filtra o status e um teste prova).
- `turnos_agente`: `tenant_id`, `conversa_id`, `mensagem_gatilho_id` (**único** por tenant: uma resposta por mensagem),
  `resultado`, `motivo`, `vetos jsonb`, `ferramentas jsonb`, `modelo`, `tokens_entrada`, `tokens_saida`,
  `custo_centavos`, `iniciado_em`, `terminado_em`. Índice `(tenant_id, conversa_id, iniciado_em)`.
- `conversas`: `resumo text`, `compromissos jsonb`, `resumo_em timestamptz` (dono: módulo conversa).
- Corrida: o job do River é único por conversa enquanto agendado ou rodando (agrupar e um turno por vez);
  `turnos_agente` único pelo gatilho; envio pela `chave_idempotencia` existente.

## API

- `POST /v1/conversas/{id}/passar` — `x-agente: { ferramenta: passar_ao_humano, autonomia: executar, evento: conversa.passada.v1 }`;
  corpo `{ motivo }`; papel atendente ou agente; `409` se já não está com a IA.
- `GET /v1/conversas/{id}/resumo` — `x-agente: nao` (o agente já recebe no contexto); a tela da ficha lê.
- `GET /v1/agentes` — papéis, ligado, versão publicada e rascunho; `x-agente: nao` (o agente não se reconfigura) em todas as rotas abaixo.
- `PUT /v1/agentes/{papel}/rascunho` — instruções e palavras; admin.
- `POST /v1/agentes/{papel}/publicar` e `POST /v1/agentes/{papel}/versoes/{numero}/reverter` — admin; `409` com o motivo.
- `GET /v1/agentes/{papel}/versoes` — histórico.
- `POST /v1/agentes/{papel}/testar` — `{ mensagem, versao: rascunho | publicada }` → resposta, vetos, tokens, custo; admin; limite por minuto.
- `PUT /v1/agentes/{papel}/ligado` — admin; evento `agente.ligado.v1` / `agente.desligado.v1`.
- Externo: o provedor de IA (`x-externos`), timeout 120 s por passo (`inbound-turn.ts:1845`).

## Riscos

- **Política da Meta:** a regra de 15/01/2026 proíbe IA de uso geral como produto; atendimento do escritório é uso
  incidental (leitura do texto, a Meta decide). Dados do WhatsApp não podem treinar modelo: exigir isso do provedor.
  https://www.whatsapp.com/legal/business-solution-terms/
- **Custo:** resposta na janela voltou a ser cobrada em 01/10/2026 (1.000 grátis/mês por número) mais o custo do modelo.
- **Promessa jurídica que escapa do veto:** o veto 3 é por modelo, pode falhar; o registro de cada turno permite auditar.
- **Volta atrás:** `agentes.ligado = false` desliga na hora, por escritório; nasce desligado.

## Valor e medição

- **Loop de valor:** cliente escreve → agente responde em segundos → passa só o que precisa de advogado → equipe vê o
  motivo e o resumo → assume já sabendo do caso.
- **Hipótese:** se o agente responder as conversas com `atendimento = ia`, o tempo da primeira resposta cai de horas
  para segundos, porque ninguém precisa abrir a caixa.
- **Métrica principal:** tempo da primeira resposta ao cliente (mediana), por escritório.
- **Métricas de proteção:** % de turnos que passaram ao humano; % vetados por promessa; respostas duplicadas (meta: 0);
  custo por conversa em centavos.
- **Eventos:** `agente.turno.concluido.v1` (resultado, motivo, sem texto), `conversa.passada.v1` (motivo).
- **Linha de base:** primeira medição (hoje nenhuma conversa é respondida sem humano).
- **Comparar em:** 7 dias com o agente ligado no escritório piloto.

## Como medir

`turnos_agente` agregado por dia: tempo entre a mensagem gatilho e o 1º envio, resultado e custo.
