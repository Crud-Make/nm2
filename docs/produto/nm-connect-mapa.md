# O que aproveitar do nm-connect

Levantado em 23/10/2026 no `Crud-Make/nm-connect` (merge #43). O NM 2.0 leva a **regra**, não o código (outra stack).
Detalhe por feature: agente `consultor-nm-connect`. Caminhos relativos ao repositório do nm-connect.

## Ordem sugerida (o que mais economiza)

| Feature do NM 2.0 | No nm-connect | Maturidade | Levar |
|---|---|---|---|
| Opt-out (spec 008) | `lib/opt-out/deteccao.ts`, `lib/channels/pos-entrada.ts:288`, `tests/unit/opt-out-deteccao.test.ts` | pronto, medido | regra por intenção (0 falso positivo em 79, 33/33 pedidos), dois níveis (bloqueia × só pausa), o corpus de teste |
| Templates da Meta (spec 009) | `lib/channels/meta/template-*`, `send-template*`, `erros-da-graph.ts` | pronto, WABA real | contrato derivado dos `components` (evita 132000/132012), chave nome+idioma, sumiu = desativado, ordem de checagem antes de enviar |
| Contatos | `lib/channels/phone-variants.ts:34`, `lib/contacts/{busca-regex,tag-normalizada,duplicados}.ts` | pronto | celular BR guardado **com** o 9 e busca nas duas grafias; tag minúscula até 40; duplicata 12×13 dígitos |
| Atribuição e transferência | migrations 0031/0032, `app/api/v1/conversations/[id]/{claim,transfer,release}` | pronto | assumir atômico (409), transferir valida destino ativo da mesma org, motivo na conversa, evento append-only |
| Funil kanban | `lib/leads/*`, `lib/kanban/fractional-indexing.ts` | pronto | posição fracionária, status vem da etapa, motivos de perda canônicos, uma decisão de motivo para todo caminho |
| Notas internas | migration 0063, `conversations/[id]/notes` | pronto | nunca sai pelo canal, a IA lê ao reassumir |
| Respostas rápidas | migration 0060, `lib/inbox/template-vars.ts:49` | pronto | `/atalho`, pessoal × compartilhada, variável sem valor mantém o literal e avisa |
| Usuários e permissões | `lib/auth/require-role.ts`, `app/api/v1/team/*` | pronto | 4 papéis, nunca tirar o último admin, convite como registro |
| Distribuição | `lib/routing/*` | pronto | rodízio e por carga, elegível = disponível + horário + capacidade, reenfileira com espera |
| Agente de IA e passagem ao humano | `lib/agent-engine/*`, `lib/escalacao/*` | pronto, enorme (estudo: `estudos/agentes.md`) | gatilhos vivos: pedido explícito e opt-out antes do modelo, hostilidade < 0,3, ferramenta de passagem, teto de gasto (incerteza só no legado morto), aviso antes do silêncio, 3 travas para devolver, cadeia de vetos antes de enviar |
| Follow-up | `lib/followup/*` | motor pronto | um por contato, intervalo mínimo antes de reinscrever (sem ele, 32 reinscrições em 9 h), dois horários, template na janela fechada |
| Relatório básico | migration 0037, `lib/metrics/*` | parcial | janela semiaberta, 1ª resposta só humana, sem amostra = "—", moeda não soma |
| Gmail | não existe | — | só o OAuth do Google da agenda (armadilhas: `offline`+`consent`, renovação não repete o refresh token) |

## Vale também (fora do mapa do produto)

Janela de 24 h mostrada ao atendente ("fecha em 23h40m"); mensagem presa em "enviando" vira falhou em 5 min e não
reenvia; IA cala por 60 min quando a equipe responde pelo celular; rascunho de resposta pela IA; lembrete
"me avise se não responder em X h".

## Não trazer

WAHA e o anti-banimento dele, Nuvemshop, MCP, marketplace de skills, white-label, `inbound-turn.ts` (5,7 mil linhas).
