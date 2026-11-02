# 045 — Tarefas, agente de Tarefas e agente de Processos (decisão 017, item 3)

- **Status:** aprovada pelo Thiago em 31/10/2026 ("aprovado a 045, segue"), com as propostas dos A DEFINIR
- **Base:** decisão 017 (aprovada; item 3), 007 (`x-agente`), 003; specs 043 (barramento), 044 (Orquestrador), 033
  (audiências), 026/042 (processos, prazos, `processo.parado.v1`, `prazo.vencendo.v1`), 031 (pasta), 013 (Central).
- **NM ONE** (`~/Documents/pedro/nm-one`, consultor-nm-one em 31/10): tabela `tarefas`
  (`supabase/migrations/20260801_meu_painel.sql:3-16`), observações (`:32-38`), hook `src/hooks/useTarefas.ts`, cartão
  `src/components/tarefas/TarefaCard.tsx`, prazo fatal em 48 h (`useTarefas.ts:44-49`), tarefa automática na audiência
  com acordo (`src/hooks/useAudiencias.ts:247-259`), tarefa do prazo da movimentação
  (`src/hooks/useMovimentacoesRecebidas.ts:435-475`). Lá a IA **só sugere** (`processo-insights/index.ts:18-20`) e não há
  agente de Processos, notificação de prazo, dedupe nem teste.

## Definição do dono

- **Quem usa:** advogados e equipe do escritório.
- **Por quê (Thiago, 31/10):** "O Task Agent identifica, organiza e acompanha tarefas. O Process Agent acompanha
  processos e seus respectivos estágios." + "zero trabalho manual" (`rules/produto.md`).
- **A ideia:** escolheu o item 3 da 017 como próximo (31/10).
- **O que a pessoa vê:** "Minhas tarefas" no painel, nas pastas e nos processos; tarefas que nascem sozinhas, com o
  motivo e a origem; a Central avisa o que vence.

## Problema

Hoje o NM 2.0 não tem tarefas. No NM ONE elas existem, mas tudo é clique humano: a tarefa do prazo nasce quando alguém
clica "criar prazo", a da audiência só no cadastro, duplica com dois cliques, e prazo fatal é calculado no navegador sem
aviso a ninguém.

## Divisão em partes

| Parte | O que entra |
|---|---|
| **045-A** | Módulo `tarefa`: tabela, criar/listar/editar/concluir, observações, prazo fatal no servidor, vínculos |
| **045-B** | Agente de Tarefas: cria tarefas sozinho por regra (assinante do barramento) e cobra o que vence |
| **045-C** | Agente de Processos: acompanha processo parado e prazo, e abre tarefa ou propõe providência |

## Comportamento esperado

### 045-A. Tarefas

1. Tarefa = descrição (1–500), responsável (opcional), prioridade (baixa, média, alta, urgente; padrão média), prazo
   (opcional), status (pendente, em andamento, concluída), "precisa de ajuda", vínculos opcionais a **cliente,
   processo, audiência, movimentação**, **origem** (`pessoa`, `agente_tarefas`, `agente_processos`, `orquestrador`) e o
   motivo quando a origem é agente. Concluir grava quem e quando.
2. Transição validada: pendente → em andamento → concluída; concluída pode reabrir (volta a pendente). Pular de
   pendente para concluída é permitido (como hoje na prática), registrando quem.
3. **Prazo fatal** calculado no servidor: não concluída e prazo em até 48 h ou vencido (regra do NM ONE), no fuso de
   São Paulo.
4. Listas filtradas no servidor: minhas, por cliente, por processo, por audiência, fatais; até 50 por página.
5. Observações: só inserir e ler (como lá).
6. Criar aceita `Idempotency-Key`; tarefa de agente usa chave por (origem, fato) — **nunca duplica**.
7. Publica `tarefa.criada.v1`, `tarefa.concluida.v1`, `tarefa.atribuida.v1`.

### 045-B. Agente de Tarefas (regras, sem IA)

8. **Audiência com acordo** (`audiencia.cadastrada.v1`, tipo conciliação, mediação ou una): cria "Falar com o cliente
   sobre proposta de acordo — audiência de DD/MM", alta, responsável = advogado da audiência (ou o de preparação),
   prazo = 5 dias úteis antes da audiência.
9. **Prazo da movimentação** (prazo criado na movimentação, spec 026/042): cria a tarefa do prazo com `data_limite`,
   o responsável da movimentação e a providência; liga movimentação ↔ tarefa.
10. **Proposta aprovada da R2** (044): em vez de só aviso, cria a tarefa do prazo para o advogado responsável.
11. **Cobrança:** job diário às 8 h (São Paulo) — tarefa que vira fatal abre aviso na Central para o responsável; se
    ninguém mexer em 24 h e for urgente, avisa o admin. Uma vez por tarefa por dia.
12. O que o agente cria vem marcado "criada pelo agente" com o motivo; a pessoa pode editar, reatribuir ou concluir.

### 045-C. Agente de Processos

13. Escuta `processo.parado.v1` (já existe): cria tarefa "Verificar andamento do processo NNN — parado há X dias" para
    o advogado do processo, uma por processo enquanto aberta.
14. Escuta `prazo.vencendo.v1`: se o prazo não tem tarefa, cria; se tem e não está em andamento, sobe a prioridade.
15. **Sugestões por IA** (como o `processo-insights` do NM ONE, mesmas regras: não dá parecer, não inventa prazo, até 4
    sugestões): ficam como **proposta** (`com-aprovacao`, 044), nunca tarefa direta.

### Cenários de falha (padrão proposto)

16. **Primeira execução:** sem tarefas, a tela mostra o vazio com "Nova tarefa"; os agentes só criam a partir dos
    próximos eventos (sem varrer o passado).
17. **Evento repetido ou retry do job:** a chave (origem, fato) impede duplicata.
18. **Responsável removido da equipe:** a tarefa fica sem responsável e aparece para o admin.
19. **Processo, cliente ou audiência apagado:** vínculo vira nulo (como lá), a tarefa fica.
20. **Dado inválido:** descrição vazia ou acima de 500, prioridade ou status fora da lista → 422 com o campo.
21. **IA fora** (045-C, item 15): sem sugestão, nada mais muda; regras 13 e 14 seguem.

## Fora do escopo

- Tarefas de lead e reunião de venda (`lead_tasks` do NM ONE): vão com o Funil (spec 036).
- Recorrência, subtarefas, tempo gasto.
- Consulta automática a tribunal (DataJud): o NM 2.0 já lê os e-mails dos tribunais (spec 026).
- Telas: pelo Grok depois do backend (cartão e lista iguais ao NM ONE).

## Agente integrado

- **Tipo:** Agentic Workflow (agente de Tarefas) + Agentic Feature (agente de Processos), coordenados pelo barramento e
  pelo Orquestrador → Multi-Agent Feature.
- **Ferramentas `x-agente`:** `criar_tarefa` (executar, só por regra escrita), `concluir_tarefa` (executar, só a
  própria tarefa do agente quando o fato se resolveu, ex.: prazo cumprido), `listar_tarefas` (executar, leitura), `ver_tarefa` (executar, leitura de uma tarefa pelo id; Thiago, 02/11/2026: aprovado). Editar
  e apagar: `nao`.
- **O que não pode:** criar tarefa por IA sem aprovação; apagar tarefa; mudar responsável de tarefa criada por pessoa;
  pôr dado pessoal no evento.
- **Teste que prova:** audiência de conciliação cadastrada → 1 tarefa com prazo certo, repetir o evento → ainda 1;
  `processo.parado.v1` → 1 tarefa; tarefa vira fatal → 1 aviso por dia; sugestão de IA → proposta, 0 tarefa.

## Dados

Módulo dono: `tarefa` (novo).
- `tarefas`: `tenant_id`, `id`, `descricao`, `responsavel_id`, `prioridade`, `prazo`, `status`, `precisa_ajuda`,
  `cliente_id`, `processo_id`, `audiencia_id`, `movimentacao_id` (todos nulos, FK composta com `ON DELETE SET NULL`),
  `origem`, `motivo`, `chave_origem` (nula para pessoa), `criada_por`, `concluida_por`, `concluida_em`, `criada_em`,
  `atualizada_em`. `UNIQUE (tenant_id, origem, chave_origem)`; índices `(tenant_id, responsavel_id, status, prazo)`,
  `(tenant_id, processo_id)`, `(tenant_id, cliente_id)`.
- `tarefas_observacoes`: `tenant_id`, `id`, `tarefa_id` (cascade), `autor_id`, `texto` (1–2.000), `criada_em`.
- Ligação movimentação → tarefa: a movimentação já é do módulo processo; a tarefa guarda `movimentacao_id`.

## API

Todas `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente`, `x-externos: []`; escrita com `Idempotency-Key`.

| Caso de uso | Rota | `x-agente` |
|---|---|---|
| Listar | `GET /v1/tarefas?responsavel&status&clienteId&processoId&audienciaId&fatal&pagina` | `listar_tarefas` |
| Ver uma (Thiago, 02/11/2026: aprovado) | `GET /v1/tarefas/{id}` | `ver_tarefa` |
| Criar | `POST /v1/tarefas` | `criar_tarefa` |
| Editar (descrição, responsável, prioridade, prazo, ajuda) | `PATCH /v1/tarefas/{id}` | `nao` |
| Mudar status | `PUT /v1/tarefas/{id}/status` | `concluir_tarefa` (só concluir) |
| Apagar | `DELETE /v1/tarefas/{id}` | `nao` |
| Observações | `GET`/`POST /v1/tarefas/{id}/observacoes` | `nao` |

`x-limites`: escrita 30/min, leitura 120/min, lista até 50.

## Riscos

- Tarefa demais vira ruído: só regras escritas, uma por fato; medir quantas o agente cria e quantas são apagadas.
- Cobrança diária incomoda: uma por tarefa por dia, só fatal.
- Volta atrás: desligar os assinantes (uma linha cada no `main`); as tarefas criadas ficam.

## Valor e medição

- **Trabalho manual eliminado:** criar tarefa de prazo e de audiência à mão; lembrar de prazo fatal.
- **Hipótese:** se o agente cria a tarefa do prazo e cobra o que vence, nenhum prazo fatal passa sem dono.
- **Métrica principal:** % de prazos com tarefa criada pelo agente antes de virar fatal (meta > 95%).
- **Proteção:** tarefas do agente apagadas ou "não faz sentido" (< 10%); avisos por pessoa por dia.
- **Eventos:** `tarefa.criada.v1` (com `origem`), `tarefa.concluida.v1`, `tarefa.atribuida.v1`.
- **Linha de base:** primeira medição. **Comparar em:** 14 dias.

## Como medir

Contagem em `tarefas` por origem e status; prazos vencidos sem tarefa concluída.

## A DEFINIR (padrão proposto)

1. **O agente cria tarefa sozinho (regra escrita) ou só propõe?** O NM ONE só sugeria. Proposta: regra escrita cria
   sozinha (zero trabalho manual); IA só propõe.
2. Prazo da tarefa de acordo: 5 dias úteis antes da audiência. Proposta: sim.
3. Prazo fatal em 48 h (como lá). Proposta: sim.
4. Cobrança: 8 h, uma por dia, escala ao admin depois de 24 h se urgente. Proposta: sim.
5. Ordem das partes: A, B, C. Proposta: sim; a 045-C item 15 (IA) por último.
