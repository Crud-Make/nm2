# 053 — Modo assistido do agente (autonomia `sugerir`)

- **Status:** aprovada pelo Thiago em 05/11/2026 ("aprovado as 3, lança já"); os `A DEFINIR` seguem a proposta padrão

## Definição do dono

- **Quem usa:** o escritório que ainda não confia o atendimento inteiro ao agente (cliente novo da plataforma, ou
  área sensível) — ativa um interruptor por agente.
- **Por quê:** a decisão 007 já prevê três níveis de autonomia (`sugerir · com-aprovacao · executar`), mas nenhuma
  ferramenta usa `sugerir` hoje; todo agente responde ao cliente sozinho (`responder_cliente` é `executar`) ou não
  responde nada. Falta o meio-termo: o agente escreve, uma pessoa aprova antes de o cliente ver.
- **A ideia (padrão proposto, A DEFINIR):** um interruptor "Modo assistido" na tela Agente (`web/src/features/agente`).
  Ligado, a ferramenta `responder_cliente` passa de `executar` para `sugerir`: a resposta do agente fica como
  rascunho pendente na conversa, com os botões Enviar e Editar (reaproveita o padrão "Proposta do agente" da spec
  044 — motivo, ação proposta, Aprovar/Recusar — só que aqui a "ação" é o texto da resposta em si). As outras
  ferramentas do turno (`ler_mensagens`, `consultar_processos`, etc., que não falam com o cliente) continuam
  `executar`: o agente pode olhar e decidir, só não pode falar sozinho.
- **O que a pessoa vê:** na conversa, em vez da mensagem já enviada pelo agente, um balão marcado "rascunho do
  agente" com o texto, e os botões Enviar (manda como está) e Editar (abre para mudar antes de mandar). Sem ação em
  até X horas (A DEFINIR — padrão proposto: 2 horas), aviso na Central "resposta do agente esperando aprovação".

## Problema

Hoje a escolha é tudo ou nada: ligar o agente de atendimento (ele fala sozinho com o cliente) ou desligar (ninguém
responde pela IA, volta ao humano). Escritório que quer testar o agente com clientes de verdade, mas sem risco de
uma resposta errada saindo sem revisão, não tem meio-termo. `decisoes/007-integracao-agentica.md:18` já desenhou a
autonomia `sugerir` para isso, mas ela nunca foi usada (`contrato/openapi.yaml`: só `executar` e `com-aprovacao`
aparecem; nenhuma ocorrência de `sugerir` em `back/internal/agente/`).

## Comportamento esperado

1. **Dado** o interruptor "Modo assistido" ligado para o agente do tenant, **quando** o turno chama
   `responder_cliente`, **então** a mensagem não é enviada: grava-se como rascunho pendente, vinculado ao turno e à
   conversa, e o cliente não recebe nada ainda.
2. **Dado** um rascunho pendente, **quando** alguém da equipe clica Enviar, **então** o texto é enviado exatamente
   como o agente escreveu, pela mesma rota de envio da conversa (sem porta dos fundos, decisão 007), e o turno é
   marcado como respondido.
3. **Dado** um rascunho pendente, **quando** alguém clica Editar, **então** pode mudar o texto antes de enviar; o
   texto final enviado é o editado, não o original (registra os dois, para medir quanto a equipe corrige — ver
   "Valor e medição").
4. **Dado** um rascunho pendente, **quando** alguém clica Descartar, **então** nada é enviado e o turno fica sem
   resposta; o cliente segue sem retorno (comportamento igual a hoje quando o agente está desligado — não inventa
   um texto substituto).
5. **Dado** um rascunho pendente por mais de 2 horas (A DEFINIR: prazo), **então** abre aviso na Central citando a
   conversa, para não ficar esquecido.
6. **Dado** o cliente escreve de novo enquanto o rascunho anterior ainda está pendente, **então** o turno novo
   recomeça considerando a mensagem nova (mesma regra do cenário 6 da spec 018); o rascunho antigo, se ainda não
   enviado, é descartado automaticamente (não acumula dois rascunhos pendentes por conversa).
7. **Dado** até 3 mensagens que o agente geraria num turno (regra da spec 018), **então** todas as 3 entram no
   mesmo rascunho pendente, na ordem, para a equipe revisar e enviar juntas ou editar cada uma.
8. O modo assistido é por agente/tenant, não por conversa individual — liga ou desliga para todo o atendimento
   daquele papel (A DEFINIR: se o Thiago quiser por conversa específica, é outra spec).

## Fora do escopo

Aprovação parcial (enviar 2 das 3 mensagens e editar a 3ª) — vira tudo ou nada por rascunho nesta versão; modo
assistido para ferramentas que não falam com o cliente (continuam `executar`); treinar o agente com as edições da
equipe (fica só registrado para medir, não alimenta o modelo nesta versão).

## Dados

Tabela nova `respostas_pendentes` (schema do módulo `agente`, índice por `tenant_id, conversa_id`): turno, texto
original do agente, texto editado (nulo até editar), estado (`pendente`, `enviada`, `editada_e_enviada`,
`descartada`), quem decidiu e quando. Ponto de corrida: dois cliques simultâneos em Enviar no mesmo rascunho —
resolvido com a mesma trava otimista que `retorno.go` já usa para "um retorno vivo por conversa" (decisão 003).

## API

- `PATCH /v1/conversas/{id}/rascunho-do-agente/enviar` — `x-agente: nao` (ação humana, não do agente),
  `x-papel: atendente`, `x-tenant`, `x-limites: padrão`.
- `PATCH /v1/conversas/{id}/rascunho-do-agente/editar` — mesmo padrão, corpo com o texto novo.
- `DELETE /v1/conversas/{id}/rascunho-do-agente` — descarta.
- `PATCH /v1/agentes/{id}/modo-assistido` — liga/desliga o interruptor, `x-papel: admin`.

## Agente integrado

**Embedded AI Agent** com autonomia rebaixada: o agente continua decidindo o quê responder (mesmo motor do turno,
spec 018), mas a ferramenta `responder_cliente` ganha `autonomia: sugerir` quando o modo está ligado — ela grava o
rascunho em vez de chamar a API de envio da Meta. O agente **não pode**: enviar sem o clique de Enviar; decidir por
conta própria sair do modo assistido. Teste que prova: cenário 1 (rascunho não envia sozinho) e cenário 2
(Enviar manda exatamente o texto do rascunho, pela mesma rota da tela).

## Riscos

Médio: é a primeira vez que `responder_cliente` não executa direto — qualquer bug no estado `pendente` trava a
conversa sem resposta nem rascunho visível. Mitigação: cenário 4 (Descartar) sempre disponível, e aviso na Central
(cenário 5) evita esquecimento. Volta atrás: desligar o interruptor volta ao comportamento de hoje (autonomia
`executar`), sem precisar migrar dado.

## Valor e medição

- **Loop de valor:** agente escreve o rascunho → equipe revisa (envia, edita ou descarta) → cliente recebe →
  confiança cresce → escritório liga o atendimento automático de verdade.
- **Hipótese:** se o escritório vir o agente escrevendo bem antes de deixá-lo falar sozinho, ele liga o atendimento
  automático (spec 018) mais rápido do que ligando direto sem período assistido.
- **Métrica principal:** % de rascunhos enviados sem edição (mostra o quanto o agente já acerta) e tempo entre
  ativar o modo assistido e desligá-lo para `executar` (mostra o ganho de confiança).
- **Métricas de proteção:** tempo médio até alguém decidir o rascunho (não pode virar um gargalo pior que o humano
  respondendo direto).
- **Eventos:** `agente.rascunho.criado.v1`, `agente.rascunho.decidido.v1` (motivo: enviado/editado/descartado), sem
  dado pessoal (sem o texto da mensagem no evento).
- **Linha de base:** primeira medição, no tenant que ativar primeiro.
- **Comparar em:** 15 dias de uso assistido antes de perguntar ao escritório se já confia em `executar`.

## Como medir

Teste automatizado para cada cenário (1 a 7); em produção, a % de rascunhos enviados sem edição e o aviso de
rascunho esquecido (cenário 5) nunca disparando fora do esperado.
