# 044 — Orquestrador por regra (decisão 017, item 2)

- **Status:** aprovada pelo Thiago em 31/10/2026 ("aprovado a 044, segue"), com as propostas dos A DEFINIR
- **Base:** decisão 017 (aprovada: Orquestrador começa por regra escrita; `com-aprovacao` cria pendência, nunca
  executa), 007 (`x-agente`, autonomia), 001; spec 043 (barramento, `Entregador` em job pronto para este assinante);
  specs 031-B (pasta e contatos ligados), 033 (audiências), 026/042 (processos e prazos), 013 (Central de avisos).

## Definição do dono

- **Quem usa:** a equipe do escritório, na Central e na conversa.
- **Por quê (Thiago, 31/10):** "Um cliente envia uma mensagem pelo WhatsApp. O Communication Agent identifica o
  cliente. O Customer Agent recupera o contexto autorizado. O sistema identifica que existe uma oportunidade comercial
  ou uma pendência. O Task Agent pode propor a criação de uma tarefa. O Orchestrator coordena as próximas ações. O
  usuário acompanha tudo dentro da mesma plataforma."
- **A ideia:** "aprovado a 017, segue a ordem" — o Orquestrador é o item 2.
- **O que a pessoa vê:** na Central de avisos e no topo da conversa, "Proposta do agente" com o motivo e os botões
  Aprovar e Recusar.

## Problema

Hoje, quando o cliente escreve, o agente de atendimento só vê a conversa. Se ele tem audiência chegando sem confirmação
ou um prazo vencendo, ninguém junta as pontas: a equipe precisa abrir a pasta, as audiências e os prazos para perceber.

## Comportamento esperado

1. **Dado** o Orquestrador assinando `mensagem.recebida.v1` em job (043, `eventos.Assinar`), **quando** chega uma
   mensagem, **então** ele acha o cliente pela ligação contato → pasta (031-B). Contato sem pasta: nada acontece.
2. Com o cliente, ele confere as **regras escritas** (tabela no código, uma função por regra, testável):
   - **R1 — Audiência sem confirmação:** audiência agendada nos próximos 15 dias com o item "Cliente ciente" em aberto
     → propõe "Confirmar a audiência de DD/MM com o cliente".
   - **R2 — Prazo vencendo:** prazo em aberto de processo do cliente vencendo em até 5 dias úteis → propõe "Avisar a
     equipe do prazo de DD/MM do processo NNN".
3. Cada regra que bate cria **uma proposta** (`com-aprovacao`): motivo, a ação proposta (nome da ferramenta `x-agente`
   e os ids), a conversa e o cliente. **Nada é executado sem aprovação.**
4. A proposta aparece na Central (tipo de aviso novo `proposta_do_agente`) e no topo da conversa.
5. **Aprovar** executa a ação pela mesma ferramenta do contrato, com a sessão de quem aprovou (sem porta dos fundos,
   decisão 007): R1 → o agente de atendimento pergunta ao cliente se confirma a audiência (o item é marcado quando ele
   responder, ferramenta da 033); R2 → abre aviso de prazo para o advogado responsável.
6. **Recusar** fecha a proposta com o motivo opcional; a mesma regra não propõe de novo para o mesmo fato (mesma
   audiência, mesmo prazo).
7. **Auditoria:** cada decisão do Orquestrador grava evento de origem, regra, resultado (propôs, nada a fazer) e, na
   proposta, quem aprovou ou recusou e quando. Visível na proposta.
8. Publica `proposta.criada.v1`, `proposta.aprovada.v1`, `proposta.recusada.v1` no barramento.

### Cenários de falha (padrão proposto)

9. **Primeira execução:** escritório sem pasta ligada a contato → o Orquestrador não propõe nada.
10. **Módulo dono fora (erro de banco):** o job tenta de novo (River); a mensagem do cliente segue normal para o agente
    de atendimento, que não depende do Orquestrador.
11. **Repetição:** a mesma mensagem duas vezes ou várias mensagens seguidas → uma proposta por fato
    (`UNIQUE (tenant_id, regra, fato_id)` enquanto aberta).
12. **Aprovação concorrente:** dois aprovam ao mesmo tempo → só um executa (UPDATE condicional `status = 'aberta'`).
13. **Fato mudou antes da aprovação** (audiência remarcada, prazo cumprido): aprovar confere o fato de novo; se não vale
    mais, fecha como "não se aplica" sem executar.

## Fora do escopo

- Orquestrador com IA (a 017 começa por regra).
- Agentes de Tarefas, Processos, Vendas e Análise (itens 3 e 5) e o módulo de tarefas.
- Oportunidade comercial (depende do funil, spec 036).
- Memória persistente (item 4).

## Agente integrado

- **Tipo:** Multi-Agent Feature + Agentic Workflow. O Orquestrador escuta o barramento e coordena: propõe, e na
  aprovação aciona o agente de atendimento (R1) ou a Central (R2).
- **Ferramentas `x-agente`:** usa as que já existem (033: `marcar_item_preparo_audiencia`; atendimento:
  `responder_cliente`). As rotas novas de aprovar e recusar são `x-agente: nao` (decisão humana por definição).
- **O que não pode:** executar sem aprovação; ler ou escrever em tabela de outro módulo fora das funções exportadas;
  pôr dado pessoal no evento ou no log; propor fora das regras escritas.
- **Teste que prova:** mensagem de cliente com audiência sem confirmação → 1 proposta, 0 execução; aprovar → a ação
  roda uma vez; recusar → não volta a propor; tenant B não vê proposta de A.

## Dados

Módulo dono: `proposta` (`api/internal/proposta`; até 29/12/2026 ficava em `orquestrador`, que hoje é só o Caco).

- `propostas`: `tenant_id`, `id`, `regra` (CHECK na lista), `fato_id` (audiência ou prazo), `cliente_id`,
  `conversa_id`, `ferramenta`, `motivo` (texto montado pela regra, sem CPF), `status` (`aberta`, `aprovada`,
  `recusada`, `nao_se_aplica`), `decidida_por`, `decidida_em`, `motivo_recusa`, `criada_em`.
  `PRIMARY KEY (tenant_id, id)`; `UNIQUE (tenant_id, regra, fato_id) WHERE status = 'aberta'`; índice
  `(tenant_id, status, criada_em)`.
- `decisoes_orquestrador`: `tenant_id`, `id`, `evento_id`, `regra`, `resultado`, `proposta_id` nulo, `criada_em`
  (auditoria; mesma retenção dos eventos, 30 dias, quando não leva a proposta).

## API

Todas `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente`, `x-externos: []`, `x-agente: nao` (decisão humana).

| Caso de uso | Rota |
|---|---|
| Listar propostas (abertas por padrão, filtro por conversa) | `GET /v1/propostas?status&conversaId` |
| Aprovar | `POST /v1/propostas/{id}/aprovar` (`Idempotency-Key`) |
| Recusar | `POST /v1/propostas/{id}/recusar` (`motivo?` até 300) |

`x-limites`: 30/min nas escritas, 120/min na leitura, lista até 50.

## Riscos

- Proposta demais vira ruído: só 2 regras e uma por fato; medir recusas.
- Aprovar com o fato mudado: cenário 13.
- Volta atrás: desligar o assinante no `main` (uma linha); as propostas abertas ficam visíveis até alguém fechar.

## Valor e medição

- **Loop:** mensagem do cliente → pendência achada sozinha → proposta → aprovar com um clique → feito → fica na pasta.
- **Hipótese:** se o Orquestrador juntar mensagem e pendência, a equipe confirma audiência e vê prazo sem abrir 3 telas.
- **Métrica principal:** % de propostas aprovadas (meta > 60%).
- **Proteção:** propostas recusadas por "não faz sentido"; tempo entre mensagem e proposta (p95 < 30 s).
- **Eventos:** `proposta.criada.v1`, `.aprovada.v1`, `.recusada.v1` (só ids).
- **Linha de base:** primeira medição. **Comparar em:** 14 dias de uso.

## Como medir

Contagem em `propostas` por status e regra; tempo `criada_em - evento.criado_em`.

## Front

Tela pelo Grok depois do backend: cartão "Proposta do agente" na Central e no topo da conversa (caixa de entrada do
NM 2.0), com motivo, Aprovar e Recusar.

## A DEFINIR (padrão proposto)

1. As duas regras (audiência sem confirmação em 15 dias; prazo em 5 dias úteis) e esses prazos. Proposta: sim.
2. Aprovar R1 manda o agente perguntar ao cliente; ou a equipe só marca como confirmado? Proposta: o agente pergunta.
3. Quem pode aprovar: qualquer atendente ou só o advogado responsável? Proposta: qualquer atendente.
