# 051 — Migração do NM ONE: Agenda

- **Status:** migração do NM ONE
- **Base:** decisão 015 (NM ONE vira o front), decisão 005 (front), decisão 003 (dados), decisão 007 (integração
  agêntica); specs 006 (agenda Google), 032 (menu lateral, item Agenda escondido), 045 (tarefas), 047 (link de
  agendamento), 049 (Meu Painel, `MiniAgendaCard` adiado para esta spec).
- **Tela original:** `src/pages/AgendaPage.tsx` (304 linhas) e `src/components/agenda/` (`CalendarView` 266,
  `WeekView` 312, `ListView` 165, `EventModal` 395, `HorariosDisponiveis` 312, `AvailabilitySettings` 144,
  `AgendaExportDialog` 204, `PersonCombobox` 83). Dados em `src/hooks/useCalendar.ts` (tabelas `lead_tasks` e
  `user_availability`).

Todo `arquivo:linha` sem pasta é do clone do NM ONE (só leitura). Regra, não código: nada do NM ONE é copiado.

## O que fica de fora

O NM ONE tinha e **não** entra nesta spec:

- Envio do PDF da agenda e dos horários livres pela **uazapi** (`HorariosDisponiveis.tsx:108,141`,
  `AgendaExportDialog.tsx:90-106`) e o bucket público `agenda-exports` (`HorariosDisponiveis.tsx:135-139`): no NM 2.0
  só se envia pela API oficial da Meta, e arquivo público por URL não existe. O PDF só **baixa**; mandar ao colaborador
  pelo WhatsApp vira spec própria com o `consultor-meta` (precisa de template).
- Disponibilidade **por pessoa** (`user_availability`, `AvailabilitySettings.tsx:16-53`): o NM 2.0 já tem o horário de
  atendimento do escritório em `/v1/agenda/config` (spec 047). A tela "Configurar disponibilidade" edita esse; por
  pessoa vira spec se o escritório pedir.

## Definição do dono

- **Quem usa:** o escritório (Pedro e a equipe), no bloco "Começo do dia" dos dois ambientes (spec 032).
- **Por quê:** "o sistema tem que ficar igualzinho, lembre de só mexer nos fundos" (Thiago, 29/10, decisão 015).
- **A ideia:** a Agenda do NM ONE no NM 2.0: o que cada um tem marcado na semana, criar e editar evento clicando no
  horário, achar horário livre para o cliente.
- **O que a pessoa vê:** a tela do NM ONE, igual: título, faixa de números, uma barra de controles e a grade.

## Problema

O item Agenda está escondido no menu (spec 032, decisão 4) e `/agenda` só redireciona para `/conexoes`
(`web/src/app/router.tsx:216-224`). A equipe não tem onde ver o dia e a semana; as tarefas da spec 045 só aparecem em
lista, sem hora nem duração.

## Comportamento esperado

1. **Dado** a pessoa logada, **quando** abre `/agenda`, **então** vê a visão **Semana** (`AgendaPage.tsx:28`) da
   semana atual, começando no domingo (`startOfWeek` com `ptBR`, `:50`), com o período no topo
   ("2 – 8 de novembro de 2026"; mês diferente: "30 de nov – 6 de dez de 2026", `:95-99`).
2. **Quando** troca para **Mês** ou **Lista**, **então** Mês mostra o mês corrente e Lista o mês corrente mais o
   seguinte (`:57-60`). As setas andam 7 dias na Semana e um mês nas outras (`:102-103`); "Hoje" volta à data atual.
3. **Faixa de números** (`:254-266`): eventos hoje; reuniões na semana; tarefas atrasadas (vermelho quando > 0);
   próxima reunião (`dd/MM HH:mm` e o título na dica; sem reunião, "sem reunião marcada" e "—").
4. **Filtros** num botão só, com a contagem dos ligados (`:120-121`): Tipo (todos, tarefa, reunião, ligação),
   Responsável (toda a equipe ou um usuário), Situação (pendentes e concluídas, só pendentes, só concluídas) e
   "Limpar filtros" quando há algum ligado. O filtro vai para a consulta, não filtra no navegador.
5. **Dado** a grade da semana, **quando** clico num horário vazio, **então** o formulário de evento abre com a data e
   a hora do clique (`:85-89`). No Mês, clicar no dia abre com a data. "Novo evento" abre com agora.
6. **Formulário de evento** (`EventModal.tsx`): Tipo (Tarefa, Ligação, Reunião, Compromisso, Audiência, `:40-44`),
   Responsável, Com quem vai ser (contato, `PersonCombobox`), Título (obrigatório), Data, Hora, Duração (15, 30, 45,
   60, 90 ou 120 min, `:48-53`), link da reunião e observação. Salvar cria ou edita; Excluir pede confirmação.
7. **Dado** um evento na grade ou na lista, **quando** clico, **então** o formulário abre com os dados dele.
8. **Horários livres** (`HorariosDisponiveis.tsx`): ícone que abre a lista de até 3 horários livres de
   `GET /v1/agenda/horarios-livres` com botão "Copiar" do texto pronto para colar na conversa. Agenda Google não
   conectada (409): mostra "Conecte a agenda do Google em Conexões" com o link.
9. **Configurar disponibilidade:** painel lateral que lê e salva `/v1/agenda/config` (spec 047), sem tela nova de
   regra.
10. **Baixar agenda** (`AgendaExportDialog.tsx`): período (semana ou mês da data da tela) e colaborador (todos ou um);
    gera o PDF no navegador e baixa com o nome "agenda-<período>-<colaborador>.pdf" (`:65-72`).
11. **Estados:** carregando (esqueleto da grade), vazio ("Nada marcado neste período" com "Novo evento"), erro
    ("Não foi possível carregar a agenda" e "Tentar de novo"), pronto.
12. **Menu:** o item Agenda passa a `tela: true` no catálogo (spec 032, cenário 4) e `/agenda` deixa de redirecionar;
    a volta do Google que ainda cair em `/agenda?conexao=` continua indo para `/conexoes`.

## Cenários de falha

- **Primeira execução:** escritório sem nenhum evento → estado vazio do cenário 11; números em 0 e "—".
- **Serviço fora do ar ou timeout:** erro da lista → estado de erro; erro só dos números → números mostram "—".
- **Credencial do Google expirada:** horários livres respondem 409 → cenário 8; o resto da agenda funciona (os
  eventos são do NM 2.0, não do Google).
- **Repetição:** criar evento usa `Idempotency-Key` (como `criarTarefa`); clique duplo cria um só.
- **Dado inválido:** sem título ou sem data → o formulário não envia e aponta o campo; servidor devolve 422 igual.
- **Evento de outro escritório:** 404 (isolamento de tenant, spec 045).

## Decisões técnicas (padrão proposto, migração não espera o "aprovado")

1. **Evento é tarefa.** No NM ONE a agenda lê `lead_tasks` (`useCalendar.ts:28`); no NM 2.0 o equivalente é a tarefa
   da spec 045. Proposta: a agenda lista tarefas com hora, não cria entidade nova. Reunião marcada pelo agente
   (`/v1/conversas/{id}/reunioes`, spec 006) também aparece, como tipo Reunião.
2. **O que falta na tarefa** para virar evento (o contrato de hoje não tem, `contrato/openapi.yaml` schema `Tarefa`):
   `tipo` (tarefa, ligacao, reuniao, compromisso, audiencia; padrão `tarefa`), `inicio` (date-time; hoje só `prazo`),
   `duracaoMin` (15–120, padrão 30), `contatoId`, `linkReuniao` e os filtros `de`, `ate` e `tipo` em `listarTarefas`.
   Proposta: migration nova somando essas colunas em `tarefas` e o contrato ganhando os campos.
3. **Números** num `GET /v1/agenda/numeros` (hoje, semana, atrasadas, próxima reunião) calculado no servidor, fuso de
   São Paulo, para não somar no navegador.
4. **PDF** no navegador, como no NM ONE; sem rota nova.

## Dados

- `tarefas`: colunas novas `tipo text not null default 'tarefa'` (check nos 5 valores), `inicio timestamptz`,
  `duracao_min int` (check 15–120), `contato_id uuid` (FK composta com `tenant_id`), `link_reuniao text`; índice
  `(tenant_id, inicio)`. Migration nova, nunca editar as que já estão na `main`.
- Nenhuma tabela nova. A disponibilidade continua em `/v1/agenda/config` (spec 047).

## Contrato

- `GET /v1/tarefas`: novos `de`, `ate` (date-time) e `tipo`.
- `POST /v1/tarefas` e `PATCH /v1/tarefas/{id}`: novos `tipo`, `inicio`, `duracaoMin`, `contatoId`, `linkReuniao`.
- `GET /v1/agenda/numeros` (novo, `x-agente: sim`): `{ hoje, reunioesSemana, atrasadas, proximaReuniao? }`.
- Já existem e são só usados: `/v1/agenda/horarios-livres`, `/v1/agenda/config`, `/v1/tarefas/{id}` (excluir).

## Front

- `web/src/features/agenda/componentes/`: página, barra de controles, faixa de números, grade da semana, mês, lista,
  formulário de evento, horários livres, disponibilidade e baixar PDF; arquivos do NM ONE acima de 250 linhas entram
  quebrados (`EventModal`, `WeekView`, `HorariosDisponiveis`, `CalendarView`) sem mudar o visual.
- `web/src/features/agenda/api/`: cliente gerado do contrato (openapi-fetch); a agenda não importa a feature tarefas
  (fronteira): usa o próprio cliente das rotas de tarefa.
- `web/src/app/router.tsx` e `catalogo-do-menu.ts`: cenário 12.
- Teste: um por cenário (Vitest + Testing Library), MSW na fronteira.

## Agente integrado

- **Tipo:** Agentic Workflow.
- **O que faz:** o agente interno (spec 045) já cria tarefa; com `tipo`, `inicio` e `duracaoMin` ele marca ligação ou
  compromisso na agenda de um responsável e consulta os números do dia (`GET /v1/agenda/numeros`, `x-agente: sim`).
  O agente de atendimento continua marcando reunião pelo fluxo da spec 006; ela aparece na agenda sem ninguém digitar.
- **Não pode:** marcar audiência (vem do processo), excluir evento de pessoa, nem marcar em horário fora do
  atendimento do escritório.
- **Teste:** agente cria uma ligação para amanhã às 10h → aparece na grade da semana no horário; agente tenta marcar
  fora do horário → 422 e nada criado.

## Riscos e impactos

- Muda o schema de `tarefas` (colunas novas, todas opcionais ou com padrão): a tela de Tarefas da spec 045 não muda.
- Reverter: reverte o PR do front e o item volta a `tela: false`; as colunas ficam sem uso.

## Valor e medição

- **Que trabalho manual elimina:** a reunião marcada pelo agente cai na agenda sozinha; achar horário livre para o
  cliente é um clique em vez de olhar o Google.
- **Hipótese:** com a agenda igual à do NM ONE, a equipe abre o dia por ela sem treinamento.
- **Métrica principal:** eventos criados por semana na agenda (contagem de tarefas com `inicio`).
- **Métrica de proteção:** nenhuma reunião marcada pelo agente fora da agenda.
- **Eventos:** os de tarefa da spec 045; nenhum novo.

## Critérios de aceitação

- Cada cenário de 1 a 12 e cada cenário de falha vira teste.
- Captura lado a lado com o NM ONE nas três visões.
- `pnpm -C web fronteira`, lint, tipos e build passam; Go com lint e teste contra Postgres no CI.

## Partes

- **051-A (banco + back):** migration das colunas, contrato, filtros, `GET /v1/agenda/numeros`, ferramenta do agente.
- **051-B (front):** a tela, depois da 051-A na `main` (lote N19 do plano).
