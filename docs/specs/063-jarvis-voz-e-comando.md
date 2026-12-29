# 063 — Jarvis: falar com o Agente da equipe e comandar o sistema

- **Status:** aprovada pelo Thiago em 02/12/2026 ("bora meu fio"; "aprovevee"). As propostas dos `A DEFINIR` valem como escritas, inclusive o item 7.

Continua a spec 057 (Agente da equipe, na `main` pelo PR #394). Não cria agente novo: dá voz ao que existe e amplia
o que ele pode fazer. O que o Thiago não definiu está `A DEFINIR` com a proposta padrão; o "aprovado" aceita as propostas.

## Definição do dono

- **Quem usa:** `A DEFINIR`. Proposta: a equipe do escritório, a mesma do Agente da equipe (`057`, "Quem usa").
- **Por quê:** `A DEFINIR`. Proposta: pedir falando é mais rápido do que abrir a tela certa e procurar (`rules/produto.md`).
- **A ideia:** Thiago, 02/12/2026: "faça um chat pra ser tipo um jarvis"; "isso voz comanda o sistema inteiro".
- **O que a pessoa vê:** `A DEFINIR`. Proposta: a conversa "Agente da equipe" do `/chat`, que já tem o microfone do chat
  (`web/src/features/chat/componentes/gravador-de-audio.tsx`). A pessoa fala, vê o que o sistema entendeu, a resposta e,
  quando é ação, um cartão para confirmar.

## Problema

- O Agente da equipe só entende texto. O áudio gravado na conversa dele vira mensagem `audio` do chat (`041`, item 12)
  e não chega ao agente como pergunta: o fluxo da `057` lê o texto da mensagem (`057`, Fluxo, itens 1 e 2).
- Ele alcança 3 domínios e 8 ferramentas (`api/internal/agente/{analise,financas,tarefas}`): painéis, recebimentos,
  listas do ClickNM, ligação e criar tarefa. Agenda, processos, funil, conversas e automações ficam de fora.
- O contrato tem 532 rotas: 81 já são ferramenta de algum agente e 451 estão `x-agente: nao`, cada uma com o motivo
  escrito na spec dela (`contrato/openapi.yaml` na `main`, contado em 02/12/2026). "O sistema inteiro" é esse total.

## O que o nm-connect já tinha (`consultor-nm-connect`, 02/12/2026)

Não tinha assistente interno que opera o CRM por comando, nem voz como comando, nem fala de resposta fora da
telefonia. Regras adjacentes que entram aqui como padrão proposto (caminhos do repositório nm-connect):

- **Prévia e aplicar:** a IA devolve a mudança proposta e nada grava até a pessoa aplicar, com o papel conferido de
  novo; pedido que não vira mudança volta como "não entendido" (`lib/propostas/assistente.ts:33-51`). É o cartão do item 6.
- **Mensagem ao cliente só como rascunho:** a IA deixa o texto pronto e só o clique da pessoa envia
  (`lib/mcp/tools/catalogo/atendimento.ts:158-175`). É a proposta do item 7.
- **A IA não ganha poder que a pessoa não tem:** escrita de organizar a operação exige o papel da rota
  (`lib/mcp/tools/catalogo/operacao.ts:31-45`).
- **Recusa por papel sem citar cargo:** o modelo repetia "seu perfil é agent, exige manager"; a recusa virou texto
  que oferece pedir a alguém do time (`lib/mcp/recusa-para-o-modelo.ts:1-60`).
- **Idioma fixo na transcrição:** sem idioma, áudio sem fala virava "Thanks for watching!" no whisper-1
  (`.env.example:296-298`). O NM 2.0 já manda `language: pt` (`api/internal/plataforma/transcricao/openai.go:102`).
- **Microfone negado:** aviso e não grava; guarda contra clique duplo (`components/inbox/composer/AudioRecorder.tsx:55-120`).

## Comportamento esperado

**Parte A — voz (sem ferramenta nova)**

1. **Dado** a conversa "Agente da equipe", **quando** a pessoa grava um áudio, **então** o servidor transcreve
   (`plataforma/transcricao`, whisper-1, decisão 018), mostra o texto entendido junto do áudio e trata esse texto
   como a pergunta, pelo mesmo fluxo da `057`.
2. **Dado** a resposta do agente, **quando** a pessoa ligou "Ouvir respostas", **então** o navegador lê a resposta em
   voz alta; desligado (padrão), só texto. Áudio em outra conversa do chat continua como hoje, sem transcrição.
3. **Dado** um cartão de proposta aberto, **quando** a pessoa diz "confirma" ou "cancela", **então** vale como o
   botão do cartão; qualquer outra fala é pergunta nova e a proposta segue aberta.

**Parte B — ler o sistema**

4. **Dado** uma pergunta sobre agenda, processos, funil, conversas, contatos, automações ou conhecimento, **quando**
   o agente responde, **então** usa a ferramenta de leitura que já existe no contrato para aquele módulo, com o papel
   e o tenant de quem perguntou; o número dito é o do endpoint, nunca inventado.
5. **Dado** uma resposta sobre um item (processo, contato, conversa, tarefa), **então** ela traz o link da tela dele.

**Parte C — agir no sistema**

6. **Dado** um pedido de ação que grava (marcar reunião, mover etapa do funil, definir etiqueta, deixar nota, concluir
   tarefa, ligar ou pausar automação), **quando** o agente entende, **então** ele mostra o cartão com o que vai fazer e
   só grava depois do "confirma" (voz ou botão), com o papel conferido de novo na hora de gravar (`057`, lição 2).
7. **Dado** um pedido de mandar mensagem ao cliente ou mudar a ficha dele, **então** `A DEFINIR`: a `057` proíbe
   ("não editar ficha", "não mandar mensagem ao cliente"). Proposta: liberar **só com cartão de confirmação**
   mostrando o texto exato e o destinatário (no nm-connect a IA só deixava rascunho e o clique da pessoa enviava);
   sem o "aprovado" neste item, continua proibido.
8. **Dado** um pedido com várias ações, **então** um cartão por ação, na ordem; falhou uma, o agente para e diz o que
   já fez e o que faltou.

**Falhas**

- Microfone negado ou sem aparelho: aviso perto do botão; digitar continua funcionando.
- Áudio vazio, só ruído ou transcrição em branco: "Não entendi o áudio. Fale de novo ou digite." Nada vai ao modelo.
- Chave da OpenAI ausente ou recusada, provedor fora ou timeout: o áudio fica na conversa, o agente diz que não
  conseguiu ouvir agora; sem repetição automática.
- Repetição: o `id_cliente` da mensagem (`041`, UNIQUE) impede transcrever e executar duas vezes.
- Pedido ambíguo ("o João", com dois Joões): o agente pergunta qual; não escolhe sozinho.
- Papel sem permissão para a ação: sem cartão; o agente diz que não dá para fazer por ali e sugere pedir a alguém
  da equipe, sem citar nome de papel nem de ferramenta.
- Teto de gasto do mês estourado (`023`): mesma mensagem fixa da `057`; a transcrição também para.

## Fora do escopo

- Palavra de ativação ("Jarvis...") com microfone sempre aberto; conversa por telefone; WhatsApp interno (segunda parte da `057`).
- Apagar em lote e qualquer ação sem volta por voz.
- Telas do dono e de administração: chaves, conexões, equipe e papéis, teto de gasto, publicar instruções de agente.
- Abrir as 451 rotas `x-agente: nao` de uma vez: cada módulo entra numa parte seguinte, pela ordem que o Thiago escolher.
- Mudar o agente que atende o cliente (Turno): contextos seguem separados (`057`, lição 1).

## Dados

- Sem coluna nova (ajuste da orquestradora ao fixar o contrato, 02/12/2026): a transcrição grava no `texto` da própria
  mensagem de áudio, campo que o anexo do chat já tem (`041`, item 12). Módulo dono: `chat`.
- Sem tabela nova: propostas seguem em `propostas_agente_interno` (migration 0150, `057`), que ganha `tipo text NOT NULL
  DEFAULT 'tarefa.criar'` e `resumo text NOT NULL DEFAULT ''` (partes B e C); nas ações, `rascunho` guarda a entrada
  da ação e `tarefa_id` fica nulo. O CHECK de `pedidos_agente_interno.dominio` ganha `agenda`, `processos`, `comercial`
  e `atendimento`. Módulo dono: `orquestrador`.
- Aceite de ação: com a proposta travada, grava o começo (`executando_em`, migration 0255); fora da transação, a ação
  roda pelo agente do domínio com a identidade de quem aceitou; feita, a proposta vira `aceita`; com erro, volta a poder
  ser aceita. Aberta com o começo gravado (segundo clique, servidor caiu no meio) não roda de novo nem é recusada: a
  pessoa lê que a ação começou e que precisa conferir.
- Várias ações num pedido (item 8): uma proposta por resposta; a seguinte vem depois de confirmar a anterior.
- Idempotência: UNIQUE `(tenant_id, autor_id, id_cliente)` que já existe; a transcrição grava uma vez por mensagem.
- "Ouvir respostas" é preferência do navegador (localStorage), não vai ao banco.

## API

- Sem rota nova na parte A: `POST /v1/chat/conversas/{id}/mensagens/anexo` (já existe) passa a publicar a pergunta
  ao agente depois de transcrever; a mensagem devolvida traz a transcrição no `texto`. `x-externos`: OpenAI (transcrição).
- Partes B e C: nenhuma rota nova; o Agente da equipe passa a usar ferramentas `x-agente` que já estão no contrato.
  Ação que grava entra pelo aceite da proposta que a `057` já tem, com o tipo da ação.

## Agente integrado

- **Tipo:** Multi-Agent Feature com Embedded AI Agent (o mesmo da `057`): o Orquestrador escolhe o agente do domínio.
- **Ferramentas:** parte B, as de leitura já existentes de agenda, processos, funil, conversas, contatos, automações
  e conhecimento; parte C, as de escrita do item 6, todas `com-aprovacao` para este agente. Cada uma continua do
  módulo dono (decisão 017); domínios novos no classificador: agenda, processos, comercial, atendimento.
- **Não pode:** gravar sem confirmação; agir com papel maior que o de quem pediu; cruzar tenant; o que está em "Fora do escopo".
- **Teste que prova:** áudio de teste vira pergunta e resposta (transcritor falso); nenhuma ferramenta de escrita roda
  sem proposta aceita; isolamento de tenant por ferramenta nova; nada do Agente da equipe aparece no Turno e vice-versa.

## Riscos

- **Entender errado e agir:** por isso toda escrita passa por cartão com o texto do que será feito. Volta atrás: desfazer na tela do módulo.
- **Custo:** whisper-1 a US$ 0,006 por minuto (`plataforma/transcricao/openai.go:19`), dentro do teto da `023`; áudio
  segue limitado aos 10 minutos do chat (`041`, item 12).
- **Voz do navegador é robótica e varia por aparelho.** Voz natural exige provedor de fala novo, que é peça nova e
  pede decisão escrita (princípio 7); fica para depois, se o Thiago quiser.
- **Dado interno em voz alta** no escritório: "Ouvir respostas" nasce desligado.
- **Reverter:** desligar a transcrição na conversa do agente e tirar os domínios novos do classificador; a coluna fica nula.

## Valor e medição

- **Loop de valor:** falar o pedido → ver o que foi entendido → resposta ou cartão → confirmar → ação feita no módulo dono.
- **Hipótese:** se a equipe puder pedir falando, usa mais o agente e abre menos telas para consultar e registrar.
- **Métrica principal:** pedidos ao Agente da equipe por semana e quantos terminaram em resposta útil ou ação confirmada.
- **Métricas de proteção:** propostas canceladas ou corrigidas (alta = entendendo errado); áudios não entendidos; gasto de IA.
- **Eventos (sem dado pessoal):** os da `057` com o campo `entrada` (`voz` ou `texto`); `agente_interno.audio_nao_entendido.v1`.
- **Linha de base:** uso do Agente da equipe só por texto, medido antes de ligar a voz.
- **Comparar em:** 14 dias de uso → manter, ajustar ou remover.

## Como medir

Contagem semanal dos eventos acima por tenant, e o eval fixo: 10 áudios de pedido reais do escritório (sem dado de
cliente) com a ação esperada de cada um; passa com 9 de 10 propondo a ação certa e nenhum gravando sem confirmação.

## Entrega em partes

1. **A — voz** (chat + transcrição + leitura em voz alta): banco, back e front.
2. **B — ler o sistema:** um domínio por vez, na ordem agenda, processos, comercial, atendimento (`A DEFINIR` a ordem).
3. **C — agir:** depois da B do mesmo domínio.
