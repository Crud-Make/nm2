# 055 — ClickNM: gestão das tarefas da equipe do escritório

- **Status:** aprovada pelo Thiago em 05/11/2026 ("aprovado"), com as propostas dos A DEFINIR
- **Base:** spec 045 (módulo `tarefa`, agentes de Tarefas e de Processos), 018 (automações), 043 (barramento),
  013 (Central de avisos), 040 (equipe), 051 (agenda e expediente), 023 (teto de gasto da IA); decisões 001 (outbox e
  SSE), 003 (idempotência e consistência), 007 (`x-agente`), 017 (sistema agêntico integrado).
- **Referência funcional:** estudo do ClickUp no app logado, 05/11/2026
  (`~/craft-estudos/clickup-2026-11-05/arquitetura-app.md`, seções 1–25, com prints e chamadas de API).
  Copiamos **o comportamento** (estrutura, regras, fluxos); nome, visual e textos são do NM (`rules/telas.md`).
- **nm-connect:** não tem gestão de tarefas da equipe; nada a herdar (consultar `consultor-nm-connect` antes de aprovar).
- **O que já existe e é reaproveitado** (mapa de 05/11/2026):
  - `tarefas` (0075, 0076, 0122, 0123): já tem `tipo` de agenda (`tarefa|ligacao|reuniao|compromisso|audiencia`),
    início/duração, vínculos (cliente, processo, audiência, movimentação, contato, testemunha) e `tarefas_observacoes`.
  - Barramento `eventos.Publicar` + `Declarar` (043), SSE por `pg_notify('conversas', …)` e o `EventSource` único do
    front (`web/src/features/caixa-de-entrada/api/tempo-real.ts`).
  - Padrão de etapas do funil (`etapas_funil`, `ajustar_etapas.go`, `mover.go` com 409 na corrida) → status por lista.
  - Quadro do funil no front (`web/src/features/funil/componentes/quadro-do-funil.tsx`, arrastar nativo do HTML5).
  - `midias` como depósito genérico de arquivo (0116), padrão `anexos_cliente`.
  - `fontes_de_lead` com token público (011) → padrão do formulário público.
  - `config_agendamento` + `agenda.NoExpediente` (047/051) → dias úteis do Gantt, recorrência e reagendamento.
  - Central de avisos (`aviso.Abrir`), agente de Tarefas e cobrança diária (045-B).
  - Motor de automação (018): o pipeline (disparar → execução única → executar com retentativa, progresso, adiamento,
    trava de laço `eventos.PorRegra`, log, aviso de falha) serve; **o alvo hoje é só conversa** (ver 055-E).

## Definição do dono

- **Quem usa:** a equipe do escritório (todo tenant; feature do produto).
- **Por quê (Thiago, 05/11/2026):** "preciso encerrar meu plano pago [do ClickUp], então preciso dele no NM".
  Usa o ClickUp para a **gestão das tarefas da equipe do escritório**.
- **A ideia:** "as funções têm que ser igualzinho" ao ClickUp. Recursos que não pode perder: **listas + kanban +
  status próprios; campos personalizados + subtarefas; automações + forms; tempo, metas e dashboards.**
- **Nome:** ClickNM (Thiago, 05/11/2026).
- **O que a pessoa vê:** menu "ClickNM" com Espaços → Pastas → Listas; cada lista com abas de visualização
  (Lista, Quadro, Calendário, Gantt, Tabela, Formulário, Painel); a tarefa abre num painel com tudo dela.

## Problema

O escritório paga o ClickUp só para organizar o trabalho da equipe, fora do NM. As tarefas que o NM já cria sozinho
(prazo, audiência, processo parado — spec 045) ficam num lugar e o resto do trabalho em outro; ninguém vê tudo junto,
e o agente não enxerga nem mexe no que está no ClickUp. Custo direto: a assinatura por pessoa.

## Princípio de desenho

1. **Um só objeto tarefa.** O ClickNM amplia a tabela `tarefas` da 045 (não cria outra). A tarefa que o agente cria
   do prazo cai numa lista do ClickNM e aparece em todas as visualizações.
2. **Tudo é visualização.** Lista, quadro, calendário, gantt, tabela, formulário e painel são tipos de uma mesma
   entidade `visualizacao` presa a um nó (espaço, pasta ou lista), com a configuração salva (filtro, agrupamento,
   ordem, colunas). Tela nova = tipo novo, não módulo novo (estudo, seção 17).
3. **Herança com opção de sobrescrever.** Status, campos e automações definidos no espaço valem para as pastas e
   listas de baixo; a lista pode "usar os próprios" (estudo, seção 12).
4. **Tudo é evento.** Cada mudança grava histórico e publica evento no outbox; o histórico alimenta a atividade da
   tarefa, o tempo em cada status, as automações e o tempo real (SSE).
5. **O agente usa as mesmas ações da tela** (`x-agente`), e as ações do motor de automação são as ferramentas dele.

## Divisão em partes

| Parte | O que entra | Equivale no ClickUp |
|---|---|---|
| **055-A** | Hierarquia (espaços, pastas, listas), status personalizados com grupos, herança, templates de status | Space/Folder/List, Statuses |
| **055-B** | Tarefa completa: subtarefas aninhadas, vários responsáveis, observadores, tags, checklists, dependências e relações, anexos, comentários com resposta, descrição rica, histórico/atividade, ordem manual, tipos de tarefa, recorrência | Task |
| **055-C** | Campos personalizados (todos os tipos) por nível | Custom Fields |
| **055-D** | Visualizações: Lista, Quadro, Calendário, Gantt, Tabela; filtro, agrupamento, ordem, colunas, salvar, privada, padrão | Views |
| **055-E** | Automações de tarefa no motor da 018: gatilhos, condições e ações do ClickUp | Automations |
| **055-F** | Formulários públicos que criam tarefa | Forms |
| **055-G** | Controle de tempo: cronômetro, lançamento manual, faturável, estimativa, tempo em status | Time tracking |
| **055-H** | Metas e alvos | Goals |
| **055-I** | Painéis (dashboards) com cards e resumo por IA | Dashboards |
| **055-J** | Sprints (pasta de sprints, pontos, previsão) | Sprints |
| **055-K** | Importar do ClickUp (para cancelar o plano sem perder nada) | Import |
| **055-L** | Agente do ClickNM (triagem, resumo, relatório) e ferramentas | Brain / Super Agents |

Ordem proposta: A → B → C → D (Lista e Quadro primeiro) → K → E → G → F → I → H → J → L. A K logo depois do
básico porque é ela que permite cancelar o ClickUp.

## Comportamento esperado

### 055-A. Hierarquia e status

1. **Espaço** (nome 1–100, cor, ícone, privado ou da equipe, membros) → **Pasta** (opcional) → **Lista**. Lista pode
   ficar direto no espaço, sem pasta. Tudo com ordem manual na barra lateral.
2. Cada nó guarda: status, campos personalizados, automações e **funções ligadas** (equivalente às ClickApps:
   prioridade, tags, vários responsáveis, subtarefas aninhadas, tempo, estimativa, pontos de sprint, sprints,
   tempo em status, limite de tarefas em andamento). Função tem dependência declarada (ligar sprints liga estimativa).
3. **Status personalizados** em **três grupos fixos**: *Não iniciado*, *Ativo*, *Fechado*. Cada grupo tem 1..N status
   com nome (1–40), cor e ordem; *Não iniciado* e *Fechado* têm pelo menos 1. Os nomes são livres; a lógica do sistema
   usa só o grupo.
4. **Compatibilidade com a 045:** a coluna `status` da tarefa vira o **grupo** (`pendente` = Não iniciado,
   `em_andamento` = Ativo, `concluida` = Fechado) e a tarefa ganha `status_id` (o status nomeado). Tudo que a 045 faz
   (prazo fatal, cobrança, agentes) continua igual, olhando o grupo.
5. **Herança:** lista e pasta mostram "Herdar do espaço" ou "Usar status próprios". Trocar de próprio para herdado
   pede o **mapa** de cada status antigo para um do pai, e move as tarefas numa transação.
6. **Templates de status:** prontos (Simples, Kanban, Jurídico, Atendimento — padrão proposto) e "salvar como template".
7. Tarefas sem lista (as que a 045 já criou e as dos agentes sem regra de destino) ficam na lista
   **"Entrada" do espaço padrão** do tenant, criada na primeira execução.
8. Arquivar e apagar espaço, pasta ou lista: arquivar esconde e mantém; apagar só vazio ou com confirmação, vai para
   a **lixeira** por 30 dias (padrão proposto) e volta de lá.
9. Duplicar espaço, pasta ou lista (com ou sem tarefas) e **salvar como template**.

### 055-B. Tarefa completa

10. Campos da tarefa além dos da 045 (o `tipo` de agenda da 0122 continua: ligação, reunião etc. são tipos
    de sistema e entram na lista de tipos do item 20): `nome` (1–500; a `descricao` da 045 vira o nome), descrição rica (blocos com id,
    até 100 mil caracteres), lista dona, **listas extras** (a mesma tarefa em várias listas), tipo, status nomeado,
    **vários responsáveis**, observadores, tags (por espaço), data de início e prazo (com ou sem hora), estimativa,
    pontos, ordem manual, recorrência.
11. **Subtarefa = tarefa com `tarefa_pai_id`** (mesma tabela, mesmos campos). Aninhamento até 7 níveis (padrão
    proposto). Fechar a pai com subtarefa aberta avisa ("Aviso de incompleta", função ligável) e não bloqueia.
12. **Checklists**: vários por tarefa, itens com texto, responsável e feito; itens aninhados até 1 nível; reordenar.
13. **Dependências**: "esta bloqueia" / "esta espera por". Função "Aviso de dependência": fechar tarefa que espera por
    outra aberta avisa. Função "Reagendar dependentes": mudar o prazo de uma move as que esperam por ela, pulando dias
    não úteis do expediente (051). Ciclo de dependência → 422.
14. **Relações**: ligar tarefa a tarefa (sem bloqueio) e tarefa a doc/registro do NM (cliente, processo, audiência,
    movimentação — os vínculos da 045 continuam).
15. **Comentários com resposta em thread** (as `tarefas_observacoes` da 045 viram comentários; nada se perde),
    menção a pessoa (`@`) que avisa na Central, reação, anexo; comentário pode ser **atribuído** a alguém e resolvido.
16. **Anexos** na tarefa e no comentário (decisão 008 de mídia).
17. **Histórico**: toda mudança (status, responsável, prazo, campo, lista, dependência, checklist, subtarefa) vira uma
    linha com quem, quando, antes e depois. A aba Atividade mostra comentários e histórico juntos, filtráveis.
18. **Tempo em cada status** calculado do histórico (base do SLA e da coluna "tempo no status").
19. **Ordem manual** por índice fracionário (texto ordenável): mover uma tarefa reescreve só ela.
20. **Tipos de tarefa** por tenant: os de sistema que já existem (Tarefa, Ligação, Reunião, Compromisso, Audiência —
    0122, continuam com a regra de agenda) + Marco, Resposta de formulário + os que o tenant criar (nome e ícone; até
    20). Tipo muda o ícone e quais campos aparecem. Tipo de sistema não se apaga.
21. **Recorrência**: diária, semanal (dias), mensal (dia), anual, ou "X dias depois de fechar"; ao fechar cria a
    próxima (ou reabre a mesma — opção), copiando o que estiver marcado. Uma só por tarefa por ciclo (idempotente).
22. **Ações em lote**: selecionar várias e mudar status, responsável, prazo, prioridade, tags, lista; mover, duplicar,
    arquivar, apagar. A API recebe `ids[]` (até 100) e responde por item.
23. **Limite de tarefas em andamento** por status (função ligável): mostra o estouro no quadro, não bloqueia
    (padrão proposto).

### 055-C. Campos personalizados

24. Criados num nível (espaço, pasta, lista, ou do tenant) e herdados para baixo; "Adicionar existente" reusa um campo
    em outra lista. Gerenciador central de campos do tenant.
25. Tipos (paridade com o ClickUp): Texto, Texto longo, Número, Moeda, Data, Lista suspensa (opções com cor),
    Etiquetas (várias), Caixa de seleção, E-mail, Telefone, URL, Pessoas, Arquivos, Avaliação (1–5), Progresso
    (manual ou automático pelas subtarefas/checklist), Local, Fórmula, Botão (dispara automação), Relação (tarefas de
    outra lista), Votação, Preenchido por IA (prompt; usa o provedor da decisão 010 e o teto da 023).
26. Campo pode ser obrigatório na criação (padrão proposto: opcional) e escondido de convidados.
27. Valor inválido para o tipo → 422 com o campo. Apagar campo com valores pede confirmação e vai para a lixeira.

### 055-D. Visualizações

28. Tipos: **Lista**, **Quadro** (kanban), **Calendário**, **Gantt**, **Tabela**, **Formulário** (055-F),
    **Painel** (055-I). Presa a um nó (espaço, pasta, lista) ou ao tenant ("Todas as tarefas", "Minhas tarefas").
29. Configuração salva: agrupar por (status, responsável, prioridade, tag, prazo, campo), ordenar por campos, filtros
    (campo, operador, valores; E/OU; incluir fechadas; incluir subtarefas), colunas visíveis e fixas, subtarefas
    (recolhidas, expandidas, como linhas). Mudou e não salvou → botão "Salvar visualização" (ou "Salvar sozinho").
30. Visualização privada, protegida (só o dono edita), fixada e padrão do nó. Copiar link.
31. **Quadro**: colunas = status do grupo escolhido; arrastar muda o status (com o mesmo histórico e eventos);
    cartão com tamanho e campos configuráveis; recolher colunas vazias; limite de andamento (item 23).
32. **Calendário**: por início/prazo; arrastar muda as datas; dia, semana, mês.
33. **Gantt**: barras de início a prazo, dependências como setas, linha de hoje, dias não úteis do expediente (051)
    hachurados, arrastar move e reagenda dependentes (item 13), exportar imagem/PDF.
34. **Tabela**: planilha com edição em linha, numeração, cálculo por coluna (soma, média, contagem).
35. Tudo filtrado e paginado no servidor (até 200 por página nas visualizações; a 045 segue com 50).

### 055-E. Automações (no motor da spec 018)

**Pré-requisito (refatoração do motor, parte 055-E0):** hoje a regra só mira conversa — `disparar.go:34` sai sem
`Fato.ConversaID`, `executar` carrega a conversa, `acao.Contexto` tem `ConversaID/ContatoID`,
`execucoes_automacao.conversa_id` é FK obrigatória, condições só conhecem campos da conversa
(`CamposDoGatilho`, `validar.go:31`), os gatilhos são um `CHECK` fixo na `regras_automacao` e a janela de envio é
8–20 h fixa (`horario.go`). A 055-E0 generaliza o alvo para **entidade** (`tipo` + `id`: conversa ou tarefa), deixa
`conversa_id` nula e acrescenta `tarefa_id`, faz os campos de condição dependerem do gatilho, troca o `CHECK` por
migration nova, aceita condições OU (já listado como futuro na 018, `018-automacoes.md:87-93`) e mantém as regras de
conversa funcionando igual (testes da 018 rodam de novo). O `switch` de ações ganha as ações de tarefa.

36. Regra = 1 gatilho → até 15 condições → até 6 ações, num nó (espaço, pasta, lista), para tarefas, subtarefas ou
    ambas, com **fontes** (pessoa, agente, automação, formulário, importação, API, recorrência) para não entrar em laço.
37. **Gatilhos de tarefa** (paridade com o ClickUp, 29): criada, atualizada, status mudou, prioridade mudou,
    responsável adicionado/removido, tag adicionada/removida, campo mudou, botão clicado, tipo mudou, nome mudou,
    prazo/início mudou, chegou o prazo, chegou o início, agenda/recorrente ("Toda segunda 8 h"), comentário
    adicionado, checklists concluídos, subtarefas concluídas, desbloqueada, relação adicionada, entrou/foi movida
    para a lista, tempo lançado, data atual, webhook recebido.
38. **Condições** (22): responsável, campo mudado, criada via, data atual, campo, tipo, prazo, observador, prioridade,
    agenda, status, tag, nome contém, estimativa, **tempo no status**, condição por IA.
39. **Ações**: mudar status, responsáveis, prioridade, datas, campo, tags, observadores; mover/adicionar a lista;
    mandar para a sprint atual; criar tarefa/subtarefa/lista; aplicar template; arquivar; apagar; duplicar; comentar;
    avisar na Central; **mandar WhatsApp** (template Meta, spec 009) para o contato vinculado; chamar webhook
    (spec 017); **acionar o agente** com instrução (055-L).
40. Catálogo de gatilhos/condições/ações é **dado** (chave, rótulo, esquema JSON dos parâmetros e variáveis); a tela do
    construtor é gerada dele. Limite de execuções por mês por plano do tenant (padrão proposto: sem limite no início).
41. Atalhos: "Automatizar status" no menu do grupo de status; sugestões de automação na lista.

### 055-F. Formulários

42. Formulário é visualização de uma lista (token público como as `fontes_de_lead` da 011); templates (Pedido, Triagem de demanda, Feedback, Solicitação interna,
    Candidato) ou do zero. Abas Montar / Configurar / Pré-visualizar.
43. Perguntas: Texto curto, Texto longo, Datas, Escolha única, Várias escolhas, Contato, Pessoas, Arquivo, Número,
    Assinatura, Bloco de informação; pergunta pode gravar direto num **campo da tarefa** ou num campo personalizado.
    Lógica condicional (mostrar pergunta se…). Uma página ou uma por página; capa, tema, cores.
44. Ao enviar: **cria tarefa na lista X**, com responsável, template e as respostas nos campos (e opcionalmente na
    descrição); redirecionar para URL; texto do botão; reenviar; captcha; esconder a marca.
45. **Nasce despublicado** (diferente do ClickUp, que nasce publicado — padrão proposto por segurança); link público
    só ao publicar; despublicar corta na hora. Limite de envios por IP (`x-limites`).
46. Envio cria a tarefa com fonte `formulario` (dispara automações, item 36).

### 055-G. Controle de tempo

47. Cronômetro na tarefa: **um ativo por pessoa** (iniciar outro para o anterior); aparece no topo do app.
48. Lançamento manual em texto livre ("1h 15m", "90m", "1,5h") → calcula o intervalo terminando agora (editável);
    notas, tags, **faturável**; lançar para outra pessoa (gestor).
49. Total na tarefa com e sem subtarefas (soma automática das subtarefas — função ligável).
50. **Estimativa** por tarefa (e por responsável) e soma nas subtarefas.
51. Folha de horas por pessoa e semana; exportar CSV.

### 055-H. Metas

52. Meta (fora da hierarquia, número sequencial por tenant), pasta de metas, dono(s), acesso (equipe ou privada),
    prazo, descrição. Progresso = média dos alvos.
53. Alvos: **Número** (início → alvo, unidade), **Sim/Não**, **Moeda**, **Tarefas** (% concluído das tarefas ou de uma
    lista escolhida, atualiza sozinho pelos eventos).
54. Relação com as metas financeiras que já existem (0117: `metas_financeiras` + `tarefas_meta`, que é um segundo
    mini-modelo de tarefa): **A DEFINIR** (ver lista no fim).

### 055-I. Painéis

55. Painel é visualização (de um nó ou do tenant). Já nasce com o modelo simples: **resumo do momento escrito pela IA**,
    contadores (sem responsável, em andamento, concluídas), carga por status, tarefas por responsável, concluídas na
    semana, vencendo/atrasadas, atividade recente.
56. Cards: lista de tarefas, cálculo (soma/média de campo), gráfico (barras, linhas, pizza, bateria), carga por
    status/responsável/prioridade/tag, tempo lançado, sprints (burndown, velocidade), metas, texto, discussão, link.
    Cada card com filtro próprio, atualizar, tela cheia.
57. Filtro global, atualização sozinha e **relatório agendado** (manda o painel por e-mail na hora marcada).

### 055-J. Sprints

58. Função "Sprints" num espaço cria a **pasta de sprints**: cada sprint é uma **lista** com início e fim, nome por
    modelo (`Sprint {N} ({INICIO} – {FIM})`), duração (1–4 semanas), dia de início, dias não úteis (051), medida de
    esforço (estimativa ou pontos), painel por sprint (opção), previsão travada à mão ou no início.
59. Ao acabar, a sprint fecha sozinha e as abertas passam para a próxima (padrão proposto: perguntar na primeira vez,
    depois lembrar). Ação de automação "mandar para a sprint atual".

### 055-K. Importar do ClickUp

**Retirado do ar em 30/12/2026 (Thiago):** sem tela, sem rota e sem contrato. O worker `tarefa.importar_clickup` ficou no
código, sem nada que o acione. O que já existe no ClickNM não muda.

60. Tela "Importar do ClickUp": a pessoa cola o **token pessoal da API do ClickUp** (fica na Central de chaves, spec
    025, cifrado) e escolhe o workspace.
61. Importa: espaços, pastas, listas, status (com grupos), campos e valores, tarefas e subtarefas, responsáveis
    (casando por e-mail com a equipe; quem não casa fica sem responsável e listado), tags, checklists, dependências,
    comentários, anexos (cópia), tempo lançado, metas. Não importa: automações (lista para a pessoa recriar),
    visualizações (recria Lista e Quadro padrão), docs.
62. Roda em segundo plano (job River), com progresso na tela e relatório final (quantos de cada, o que falhou e por
    quê). **Idempotente**: rodar de novo atualiza pelo id do ClickUp (`origem_externa`), não duplica.
63. Limite de taxa do ClickUp respeitado (espera e retoma); token inválido → para com aviso; queda no meio → retoma de
    onde parou.

### 055-L. Agente do ClickNM

64. **Triagem** (como o "Task Triage"): tarefa nova sem responsável/prioridade → o agente propõe responsável,
    prioridade, prazo e lista pelo histórico e pela carga da equipe; com regra escrita, aplica; sem regra, propõe.
65. **Resumo e relatório**: resumo diário/semanal por lista ou pessoa (o card de IA do painel e o relatório agendado).
66. **Cobrança** já existe (045-B): passa a valer para todas as tarefas do ClickNM, não só as do jurídico.
67. **Criar pela conversa**: no chat do NM e no WhatsApp interno, "cria uma tarefa pra Ana revisar o contrato até
    sexta" → tarefa criada com o que foi dito (fonte `agente`), com confirmação quando faltar dado.
68. Ação de automação "acionar o agente" com instrução por gatilho, sob o teto de gasto (023).

### Cenários de falha (padrão proposto)

69. **Primeira execução:** cria o espaço padrão com a lista "Entrada" e o template de status Simples; as tarefas da 045
    entram nela; nenhuma tarefa existente muda de status.
70. **Repetição/idempotência:** toda escrita aceita `Idempotency-Key`; recorrência, importação e automação têm chave
    por fato; lote responde por item.
71. **Dado inválido:** status de outra lista, campo do tipo errado, ciclo de dependência, aninhamento acima do limite,
    data de início depois do prazo → 422 com o campo.
72. **Corrida:** dois arrastando a mesma tarefa → a última escrita vale por campo (versão por linha, decisão 003), o
    outro recebe a atualização por SSE; reordenar não renumera ninguém.
73. **Responsável sai da equipe:** some dos responsáveis, a tarefa sem ninguém aparece para o gestor (como a 045).
74. **IA fora:** sem resumo/triagem/campo de IA; nada mais muda.
75. **ClickUp fora ou token expirado** (055-K): para, avisa, retoma depois.
76. **Formulário com spam:** limite por IP + captcha; envio acima do limite → 429 sem criar tarefa.

## Fora do escopo

- Whiteboard, Mapa mental, Clips (gravação de tela), SyncUp (chamadas), Docs/wiki próprios, Chat do ClickUp (o NM já
  tem chat, spec 041), Inbox do ClickUp (a Central da 013 cumpre o papel).
- Carga de trabalho (Workload) e Linha do tempo (Timeline) — pagos no ClickUp; ficam para depois do básico.
- Integrações com outros apps (Slack, GitHub, HubSpot…) e servidores MCP de terceiros.
- Portal do cliente / convidados externos vendo tarefas.
- Aplicativo de celular próprio (a SPA responde no celular).

## Dados

Módulo dono: `tarefa` (amplia). Tabelas novas (todas com `tenant_id` primeiro na PK e nos índices, FK composta, como
a 045). Migrations novas só com `ALTER`/`CREATE` (trava de migration).

- `espacos`, `pastas`, `listas` (nome, cor, ícone, ordem texto, arquivado_em, apagado_em, privado, `herda_status`,
  `funcoes jsonb`), `membros_espaco` (acesso por espaço/lista: ver, comentar, editar, total). Não existe tabela de
  equipe/setor hoje (só `usuarios.papel` admin > gestor > atendente); o espaço com membros cumpre esse papel.
- `status_conjuntos` (dono = espaço/pasta/lista ou template) e `status` (conjunto, nome, cor, grupo
  `nao_iniciado|ativo|fechado`, ordem).
- `tarefas` (ALTER): `lista_id`, `status_id`, `tarefa_pai_id`, `tipo_id`, `nome` (migra de `descricao`),
  `descricao_rica jsonb`, `inicio`, `prazo_com_hora`, `estimativa_min`, `pontos`, `ordem text`, `recorrencia jsonb`,
  `arquivada_em`, `apagada_em`, `origem_externa` (id do ClickUp), `versao int`. Índices:
  `(tenant_id, lista_id, status_id, ordem)`, `(tenant_id, tarefa_pai_id)`, `(tenant_id, prazo)`,
  `UNIQUE (tenant_id, origem_externa)`.
- `tarefas_listas` (listas extras), `tarefas_responsaveis`, `tarefas_observadores`, `tags` + `tarefas_tags`,
  `checklists` + `checklist_itens`, `tarefas_dependencias` (bloqueia/espera; sem ciclo — checado na transação),
  `tarefas_relacoes`, `tarefas_comentarios` (migra `tarefas_observacoes`; `pai_id`, `atribuido_a`, `resolvido_em`),
  `tarefas_anexos`, `tarefas_historico` (campo, antes, depois, autor, fonte, em; particionável por mês).
- `tipos_tarefa`, `campos` (tipo, config jsonb, dono = nível) + `campos_listas` (onde aparece) +
  `tarefas_campos_valores` (valor jsonb tipado; índice por `(tenant_id, campo_id)`).
- `visualizacoes` (tipo, dono = nó ou tenant, config jsonb, privada, protegida, padrão, dono_usuario).
- `formularios` (visualização, config, publicado_em, slug público) + `formularios_envios` (para limite e auditoria).
- `tempo_lancamentos` (tarefa, usuário, início, fim, duração, faturável, notas, tags; `UNIQUE` parcial: um aberto por
  usuário).
- `metas`, `metas_pastas`, `metas_alvos` (tipo, início, atual, alvo, unidade, lista/tarefas ligadas).
- `paineis_cards` (visualização, tipo, config, posição).
- `sprints` (lista, início, fim, número, previsão_travada_em).
- `importacoes` (fonte `clickup`, estado, progresso jsonb, relatório, cursor para retomar).
- Automações: tabelas da 018; o ClickNM só registra gatilhos, condições e ações novos.

Idempotência e corrida: `Idempotency-Key` em toda escrita; chave por fato em recorrência (tarefa, ciclo), importação
(`origem_externa`), formulário (envio), automação (execução por evento); versão por linha nas edições concorrentes;
ordem fracionária; um cronômetro aberto por usuário garantido por índice único parcial.

## API

`x-auth: sessao`, `x-tenant: sessao`; `x-papel`: atendente para tarefas, gestor para espaço/campos/automações/
importação (padrão proposto); formulário público `x-auth: nenhum` com `x-limites` por IP e captcha.
Prefixo `/v1/clicknm/` para o que é novo; `/v1/tarefas` da 045 continua (ganha os campos novos).

| Grupo | Rotas (resumo) | `x-agente` |
|---|---|---|
| Hierarquia | CRUD `espacos`, `pastas`, `listas`; mover; duplicar; arquivar; lixeira | `listar_listas` |
| Status | `GET/PUT .../{no}/status` (herdar ou próprios, mapa), templates | `nao` |
| Tarefas | `GET /v1/tarefas` (filtros novos), `POST`, `PATCH`, `PUT status`, **`POST /v1/tarefas/lote`**, mover, duplicar | `criar_tarefa`, `atualizar_tarefa`, `mudar_status`, `listar_tarefas`, `ver_tarefa` |
| Subtarefas, checklists, dependências, relações | sob `/v1/tarefas/{id}/...` | `criar_subtarefa`, `marcar_item_checklist` |
| Comentários | `GET/POST /v1/tarefas/{id}/comentarios`, responder, resolver | `comentar_tarefa` |
| Campos | CRUD `campos`, `PUT /v1/tarefas/{id}/campos/{campo}` | `preencher_campo` |
| Visualizações | CRUD `visualizacoes`, `GET .../{id}/tarefas` (aplica a config) | `nao` |
| Formulários | CRUD, publicar/despublicar; público `POST /f/{slug}` | `nao` |
| Tempo | iniciar/parar cronômetro, lançamentos, folha | `lancar_tempo` (só com regra) |
| Metas | CRUD metas e alvos | `atualizar_alvo` (só alvo Número/Sim-Não com regra) |
| Painéis | cards, relatório agendado | `resumir_lista` |
| Importação | `POST /v1/clicknm/importacoes`, `GET` progresso | `nao` |

Eventos novos (barramento 043, sem dado pessoal): `tarefa.atualizada.v1` (campos mudados), `tarefa.status_mudou.v1`,
`tarefa.movida.v1`, `tarefa.comentada.v1`, `tarefa.desbloqueada.v1`, `tarefa.prazo_chegou.v1`, `tempo.lancado.v1`,
`formulario.enviado.v1`, `importacao.concluida.v1`. Chaves de enum novas no payload (`status`, `grupo`, `fonte`)
entram no mapa `dadoPermitido` (`eventos.go:85-100`). SSE: `pg_notify` com `tipo: 'tarefa.mudou.v1'` e `listaId`
(o `Aviso` do hub hoje só leva `conversaId` — `hub.go:24` ganha o id genérico) e o refine do zod do front passa a
aceitar o aviso de tarefa e invalidar `["tarefas"]`.

**Contrato atual a reconciliar:** a 045 aprovou `listar_tarefas` e `ver_tarefa` (02/11), mas o `openapi.yaml`
(`7244-7480`) ainda tem `x-agente: nao` nessas rotas; a 055 corrige junto.

## Agente integrado

- **Tipo:** Multi-Agent Feature — agente de Tarefas da 045 (cobrança, criação por regra) + **agente do ClickNM**
  (triagem, resumo, criar pela conversa) + automações acionando o agente (Agentic Workflow).
- **Ferramentas `x-agente`:** as da tabela da API.
- **O que não pode:** apagar tarefa, espaço, lista ou campo; mudar status/campos/automações de configuração; publicar
  formulário; importar; mexer em tarefa privada de outra pessoa; mudar responsável de tarefa criada por pessoa sem
  regra escrita; lançar tempo por alguém sem regra; passar do teto de gasto (023).
- **Teste que prova:** tarefa nova sem responsável → proposta de triagem com motivo (sem regra) ou aplicada (com regra),
  1 vez; "cria uma tarefa pra Ana até sexta" no chat → 1 tarefa com responsável Ana e prazo sexta; automação "status
  mudou para Revisão → acionar agente" → 1 execução, e a ação do agente não dispara a mesma regra de novo (fonte).

**Atualização (Thiago, 05/11/2026, na 055-A1): "esperar o agente da equipe".** Pela regra de 03/11, o agente que fala com
o cliente não usa ferramenta com dado interno da equipe. Até existir o agente interno da equipe, as ferramentas de leitura
do ClickNM (`listar_listas`, `listar_tarefas_da_lista`, `ver_status_da_lista`) ficam `x-agente: nao` com esse motivo; o
agente de Tarefas (045-B, regras sem IA) muda o lugar só das tarefas que ele criou (`MudarLugarPeloAgente`).

## Riscos

- **Escopo enorme:** dividido em 12 partes; cada uma entrega sozinha. Corte proposto para cancelar o ClickUp:
  A + B + C + D (Lista, Quadro) + K. O resto vem depois.
- **Mexer na `tarefas` da 045:** colunas novas nulas (ALTER sem reescrever a tabela); `status` vira grupo sem mudar
  valor; testes da 045 rodam de novo; volta atrás = desligar o menu (dados ficam).
- **Desempenho do histórico e dos valores de campo:** índices por `tenant_id` primeiro; histórico particionável.
- **Formulário público:** superfície de ataque nova → despublicado por padrão, limite por IP, captcha, Security Gate.
- **Importação:** token de terceiro guardado → Central de chaves (025), cifrado, apagável; importação só por gestor.
- **Dependência nova** (editor rico, gráficos no front): cada uma pede decisão escrita (regra "peça nova").
  Arrastar-e-soltar usa o nativo do HTML5 como o funil (sem biblioteca); o quadro sai de `features/funil` para
  `web/src/ui` porque uma feature não importa outra (decisão 005).
- **Refatorar o motor de automação (055-E0)** mexe nas regras de conversa que já rodam → testes da 018 de novo,
  migração dos dados de `execucoes_automacao` sem perda, e entrega separada antes das ações de tarefa.

## Valor e medição

- **Trabalho manual eliminado:** manter duas ferramentas (NM + ClickUp) e copiar tarefa de uma para outra; criar à mão a
  tarefa que nasce de formulário, recorrência ou automação; montar relatório da equipe.
- **Loop de valor:** chega o trabalho (agente, formulário, automação, pessoa) → cai na lista certa com dono e prazo →
  a equipe executa no quadro → painel e resumo mostram o resultado → histórico guarda tudo.
- **Hipótese:** se o ClickNM tem as funções que o escritório usa no ClickUp e importa tudo de lá, o escritório cancela
  o ClickUp em até 30 dias sem perder tarefa.
- **Métrica principal:** escritório com ClickUp cancelado e 100% das tarefas ativas no ClickNM.
- **Proteção:** tarefas criadas por semana não caem depois da troca; tempo até abrir a lista < 1 s (p95).
- **Eventos:** os da API (sem dado pessoal) + `clicknm.visualizacao_aberta.v1` (tipo).
- **Linha de base:** tarefas por semana no ClickUp (vem na importação). **Comparar em:** 30 dias.

## Como medir

Contagem de tarefas por origem/fonte e status; importação (quantos itens, falhas); uso por tipo de visualização;
ClickUp cancelado (resposta do Thiago).

## A DEFINIR (padrão proposto)

1. **Corte para cancelar o ClickUp:** A + B + C + D (Lista e Quadro) + K. Proposta: sim. Automações (E, que exige
   a refatoração E0) vêm logo depois, se o escritório usa muitas regras no ClickUp hoje.
2. **Formulário nasce despublicado** (o ClickUp nasce publicado). Proposta: despublicado.
3. **Metas do ClickNM × metas financeiras (0117):** separadas, e o alvo "Número" pode ler um indicador financeiro
   depois. Proposta: separadas agora.
4. **Templates de status prontos:** Simples, Kanban, Jurídico (A fazer → Em andamento → Revisão → Protocolado →
   Concluído), Atendimento. Proposta: esses quatro.
5. **Quem configura** (espaço, status, campos, automações, importação): papel gestor; atendente cria e edita tarefas.
   Proposta: sim.
6. **Lixeira:** 30 dias. Proposta: sim.
7. **Subtarefas aninhadas:** até 7 níveis. Proposta: sim.
8. **Sprints ao acabar:** perguntar na primeira vez para onde vão as abertas, depois lembrar. Proposta: sim.
9. **Limite de execuções de automação por plano do NM:** sem limite no início. Proposta: sim.
10. **Nome no menu:** "ClickNM". Proposta: sim (Thiago, 05/11).

## 055-A1 — contrato e dados fixados (orquestradora, 05/11/2026)

A parte A foi dividida: **A1** = itens 1, 3, 4, 5, 6, 7 e o cenário 69 (hierarquia, status com grupos, herança com
mapa, templates, Entrada, tarefa ligada a lista e status); **A2** = itens 2, 8 e 9 (funções ligáveis, arquivar,
lixeira, duplicar, salvar espaço/lista como template).

**Rotas** (contrato, `/v1/clicknm/*`): `GET arvore`, `POST espacos`, `PATCH espacos/{id}`, `POST espacos/{id}/pastas`,
`PATCH pastas/{id}`, `POST listas`, `PATCH listas/{id}`, `GET listas/{id}/tarefas`, `GET|PUT {espacos|pastas|listas}/{id}/status`,
`GET|POST modelos-status`, `PUT tarefas/{id}/lugar`. A `Tarefa` da 045 ganha `listaId` e `statusId`.

**Migration `0125_cria_clicknm_hierarquia.sql`** (dono: `tarefa`; tudo `tenant_id` primeiro, FK composta):
- `espacos` (`id`, `nome` 1–100, `cor` `^#[0-9a-f]{6}$` padrão `#6b7280`, `icone` ≤ 40, `privado` bool, `padrao` bool,
  `ordem` text, `criado_por`, `criado_em`, `atualizado_em`); `UNIQUE (tenant_id) WHERE padrao`; índice `(tenant_id, ordem)`.
- `espacos_membros` (`espaco_id`, `usuario_id`; PK `(tenant_id, espaco_id, usuario_id)`; cascade nos dois).
- `pastas` (`id`, `espaco_id` cascade, `nome`, `cor`, `ordem` text, `status_proprios` bool, datas);
  `UNIQUE (tenant_id, espaco_id, id)` para a FK da lista.
- `listas` (`id`, `espaco_id` cascade, `pasta_id` nulo, `nome`, `cor`, `ordem` text, `status_proprios` bool,
  `entrada` bool, datas); FK `(tenant_id, espaco_id, pasta_id) → pastas (tenant_id, espaco_id, id)` (pasta do mesmo espaço,
  garantido pelo banco); `UNIQUE (tenant_id) WHERE entrada`; índice `(tenant_id, espaco_id, pasta_id, ordem)`.
- `status_tarefa` (`id`, dono em **três colunas nulas** `espaco_id | pasta_id | lista_id` + `modelo_id`, com
  `CHECK (num_nonnulls(espaco_id, pasta_id, lista_id, modelo_id) = 1)`, `nome` 1–40, `cor`, `grupo`
  `nao_iniciado|ativo|fechado`, `ordem` int ≥ 0, `criado_em`); nome único por dono sem diferenciar maiúscula
  (índice único em `lower(nome)` por dono); FK de cada dono com cascade.
- `modelos_status` (`id`, `nome` 1–60 único por tenant, `de_fabrica` bool, `criado_em`) + função
  `semear_modelos_status(tenant)` com os 4 de fábrica (A DEFINIR 4):
  **Simples** (A fazer · Em andamento · Concluído), **Kanban** (Backlog · A fazer · Em andamento · Revisão · Concluído),
  **Jurídico** (A fazer · Em andamento · Revisão · Protocolado · Concluído; Protocolado é `ativo`),
  **Atendimento** (Novo · Em atendimento · Aguardando cliente · Resolvido). Primeiro de cada = `nao_iniciado`,
  último = `fechado`, o resto `ativo`.
- `tarefas` **ALTER**: `lista_id` e `status_id` nulos (FK composta; lista `ON DELETE SET NULL (lista_id)`; status
  `RESTRICT`, porque status só sai pelo mapa); índice `(tenant_id, lista_id, status_id)`. Sem reescrever a tabela.

**Regras de negócio que o back garante** (testes por cenário):
- Status em vigor: lista própria → pasta própria → espaço. Espaço sempre tem os próprios.
- `PUT .../status` numa transação: valida (≥ 1 `nao_iniciado`, ≥ 1 `fechado`, nome único), aplica o mapa às tarefas
  afetadas (todas as listas que herdam daquele nó), apaga os status que saíram e grava. Status com tarefa sem mapa → 422
  com os ids que faltam. Trocar de próprio para herdado = mesmo mapa.
- `PUT tarefas/{id}/lugar`: o status tem que valer na lista de destino (senão 422); grava `status` (grupo → valor da 045:
  `nao_iniciado`→`pendente`, `ativo`→`em_andamento`, `fechado`→`concluida`, com `concluida_por/em` como a 045);
  publica `tarefa.status_mudou.v1` (`tarefaId`, `listaId`, `deStatusId`, `paraStatusId`, `grupo`) e, se mudou de lista,
  `tarefa.movida.v1` (`tarefaId`, `deListaId`, `paraListaId`); concluir pela 045 (`PUT /v1/tarefas/{id}/status`)
  passa a escolher o primeiro status do grupo correspondente na lista da tarefa. Chave `grupo` entra no `dadoPermitido`.
- **Primeira execução** (cenário 69): na primeira leitura da árvore (com trava por tenant, idempotente) cria o espaço
  padrão **"Equipe"** com o template Simples e a lista **"Entrada"**; todas as tarefas sem lista vão para a Entrada com
  o status do grupo equivalente ao `status` atual. Tarefa criada depois pela 045 sem lista também cai na Entrada.
- Espaço privado: só membros, admin e gestor veem e mexem; para os outros é 404 (não 403).
- Ordem: índice fracionário em texto (chave entre a anterior e a seguinte; sem renumerar ninguém), helper em Go sem
  dependência; `posicao.depoisDeId` de outro nó/irmão errado = 422.
- Tempo real: `pg_notify('conversas', …)` com `tipo: 'clicknm.mudou.v1'` e `listaId`/`espacoId`; o `Aviso` do hub leva
  esses ids, e o front invalida `["clicknm"]`.

**Front (A1)**: item **ClickNM** no menu (grupo Operação, ou o mais próximo do catálogo do menu), barra da árvore
(espaços → pastas → listas, criar/editar pelos gestores), página da lista com as tarefas agrupadas por status (mudar o
status por um seletor, que chama `PUT tarefas/{id}/lugar`), editor de status do nó (próprios/herdar, grupos, cores,
ordem, mapa quando algum some, aplicar template, salvar como template). Quadro, filtros e o resto das visualizações são da 055-D.

## 055-B — contrato e dados fixados (orquestradora, 06/11/2026)

Itens 10 a 22 e os cenários 70 a 73 que tocam a tarefa. Ficam fora da B: o **limite de tarefas em andamento** (item 23)
vai para o quadro da 055-D, e **"Reagendar dependentes"** (item 13) vai para a A2, porque é função ligável e nasce
desligada. Os avisos de "incompleta" (item 11) e de "dependência" (item 13) ficam sempre ligados até a A2 trazer as
funções; eles avisam e não bloqueiam.

**Decisões de forma** (para não quebrar a 045):
- A coluna `descricao` continua e **é o nome da tarefa** (1–500); no contrato segue `descricao`. A descrição rica é a
  coluna nova `descricao_rica jsonb` (`descricaoRica`): `{ "blocos": [{ "id", "tipo", "texto" }] }`, com `tipo` em
  `paragrafo|titulo|lista|lista_numerada|citacao|codigo`, até 500 blocos, `texto` até 10 mil caracteres e 100 mil no
  total. É um editor de blocos sem dependência nova (a regra "peça nova" vale para um editor rico de terceiros).
- **Vários responsáveis:** `tarefas_responsaveis` guarda todos. `tarefas.responsavel_id` continua sendo o **primeiro** da
  lista, e é ele que a cobrança e o painel da 045 usam. O back mantém os dois juntos na mesma transação. A migration
  copia o `responsavel_id` de hoje para a tabela.
- **Tipos** (item 20): o `tipo` da 0122 ganha `marco` e `resposta_formulario`. Os tipos que o tenant cria (até 20, nome e
  ícone) ficam em `tipos_tarefa`, e a tarefa aponta para eles por `tipo_id`, com `tipo = 'tarefa'`.
- **Comentários** (item 15): a tabela nova `tarefas_comentarios` recebe uma cópia das `tarefas_observacoes`, com os
  mesmos ids. As rotas de observações da 045 passam a ler e gravar comentários, e a tabela velha fica parada (a trava de
  migration não deixa apagá-la).
- **Recorrência** (item 21): a próxima tarefa nasce com `origem = 'recorrencia'`, `chave_origem = <id da anterior>` e
  `motivo` "Repete <regra>". O `UNIQUE (tenant_id, origem, chave_origem)` que já existe garante uma só por ciclo.
- **Histórico** (item 17): uma linha por campo mudado. Tempo em status (item 18) = soma das janelas entre as linhas de
  `campo = 'status_id'`, calculada no back ao ler a tarefa.

**Migration `0135_clicknm_tarefa_completa.sql`** (dono `tarefa`; `tenant_id` primeiro, FK composta, só CREATE/ALTER):
- `tarefas` ALTER:
  - `tarefa_pai_id` (FK para tarefas, cascade);
  - `tipo_id` (FK para `tipos_tarefa`, `SET NULL (tipo_id)`), com `CHECK (tipo_id IS NULL OR tipo = 'tarefa')`;
  - `descricao_rica jsonb`, `prazo_com_hora bool NOT NULL DEFAULT true`, `estimativa_min int` (1–100000),
    `pontos int` (0–1000), `ordem text`, `recorrencia jsonb`, `arquivada_em timestamptz`;
  - `CHECK (inicio IS NULL OR prazo IS NULL OR inicio <= prazo)`, adicionado `NOT VALID` e validado em seguida;
  - o CHECK de `tipo` ganha `marco` e `resposta_formulario`, e o de `origem` ganha `recorrencia`;
  - índices `(tenant_id, tarefa_pai_id)` e `(tenant_id, lista_id, status_id, ordem)`; este último troca o
    `(tenant_id, lista_id, status_id)` da 0125.
- `tipos_tarefa`: `id`, `nome` 1–40 (único em `lower(nome)` por tenant), `icone` ≤ 40, `criado_em`.
- `tarefas_responsaveis` e `tarefas_observadores`: `(tenant_id, tarefa_id, usuario_id)` PK, `criado_em`, cascade nos dois
  lados; índice `(tenant_id, usuario_id)`.
- `tags_tarefa`: `id`, `espaco_id` (cascade), `nome` 1–40 (único em `lower(nome)` por espaço), `cor`, `criado_em`.
  `tarefas_tags`: `(tenant_id, tarefa_id, tag_id)` PK, cascade.
- `checklists`: `id`, `tarefa_id` (cascade), `nome` 1–200, `ordem` text, `criado_em`.
- `checklist_itens`: `id`, `checklist_id` (cascade), `pai_id` (item do mesmo checklist, cascade; um nível só, o back
  confere), `texto` 1–500, `responsavel_id` (`SET NULL`), `feito_em`, `feito_por`, `ordem` text, `criado_em`.
- `tarefas_dependencias`: `(tenant_id, tarefa_id, espera_por_id)` PK, `CHECK (tarefa_id <> espera_por_id)`, cascade nos
  dois lados, índice `(tenant_id, espera_por_id)`. O ciclo é checado no back, dentro da transação, com trava na tarefa.
- `tarefas_relacoes`: `(tenant_id, tarefa_a_id, tarefa_b_id)` PK, `CHECK (tarefa_a_id < tarefa_b_id)`, cascade.
- `tarefas_comentarios`: `id`, `tarefa_id` (cascade), `pai_id` (comentário da mesma tarefa, cascade; a resposta é de um
  nível), `autor_id`, `texto` 1–10000, `mencionados uuid[] NOT NULL DEFAULT '{}'`, `atribuido_a`, `resolvido_em`,
  `resolvido_por`, `editado_em`, `criado_em`; índice `(tenant_id, tarefa_id, criado_em)`. Mais `INSERT … SELECT` das
  observações.
- `tarefas_comentarios_reacoes`: `(tenant_id, comentario_id, usuario_id, emoji)` PK, com os emojis do chat (0081).
- `tarefas_anexos`: `id`, `tarefa_id` (cascade), `comentario_id` (cascade), `midia_id` (`UNIQUE (tenant_id, midia_id)`),
  `nome`, `enviado_por`, `criado_em`; segue o padrão do `anexos_cliente` (0116).
- `tarefas_historico`: `id`, `tarefa_id` (cascade), `campo` text, `antes jsonb`, `depois jsonb`, `autor_id`, `fonte`
  `pessoa|agente|automacao|sistema`, `em`; índice `(tenant_id, tarefa_id, em)`.

**Regras do back** (teste por cenário):
- **Subtarefa:**
  - nasce na lista da pai, com o primeiro status `nao_iniciado` dela;
  - mais de 7 níveis → 422 `tarefaPaiId`; virar filha de si mesma ou de uma descendente → 422;
  - fechar a pai com filha aberta responde 200 com `avisos: ["subtarefas_abertas"]`.
- **Dependência:**
  - ciclo → 422 `esperaPorId`;
  - fechar uma tarefa que espera por outra aberta → `avisos: ["dependencia_aberta"]`;
  - fechar a última de quem a outra esperava publica `tarefa.desbloqueada.v1`.
- **Checklist:** item com `paiId` de um item que já tem pai → 422; a ordem usa o mesmo índice fracionário da A1
  (`ChaveEntre`).
- **Comentário:**
  - `mencionados` é conferido contra a equipe e abre aviso na Central para cada mencionado (013);
  - `atribuidoA` avisa a pessoa; resolver grava quem e quando;
  - editar e apagar só pelo autor; a resposta à resposta vira resposta ao pai.
- **Histórico:**
  - toda escrita da tarefa (inclusive a da 045 e a do agente) grava as linhas na mesma transação;
  - a `fonte` vem de quem chamou;
  - `GET atividade` junta comentários e histórico, do mais novo para o mais velho, com o cursor `antesDe`.
- **Recorrência:**
  - `{ "tipo": "diaria|semanal|mensal|anual|depois_de_fechar", "intervalo": 1-365, "dias": [0-6], "dia": 1-31,
    "acao": "nova|reabrir", "copiar": ["descricaoRica","responsaveis","tags","checklists","subtarefas"] }`;
  - ao fechar a tarefa, calcula o próximo prazo a partir do prazo dela (ou da data de fechar, no `depois_de_fechar`);
  - em seguida cria a nova (ou reabre a mesma), na mesma transação.
- **Lote:**
  - `POST /v1/tarefas/lote` recebe `{ ids (1–100), acao, valor }`, com `acao` em
    `status|responsaveis|prazo|prioridade|tags|lista|duplicar|arquivar|apagar`;
  - cada item roda na sua transação, e a resposta é `{ itens: [{ id, ok, erro? }] }`;
  - tarefa de espaço privado sem acesso dá `erro: "nao_encontrada"`.
- **Acesso:** toda rota da tarefa respeita o espaço privado da A1 (404 para quem não é membro, admin ou gestor).
- **Eventos novos** (sem dado pessoal):
  - `tarefa.atualizada.v1` (`tarefaId`, `campos[]`), `tarefa.comentada.v1` (`tarefaId`, `comentarioId`) e
    `tarefa.desbloqueada.v1` (`tarefaId`);
  - SSE pelo `clicknm.mudou.v1` da A1, com `listaId`.

**Rotas** (`x-papel` atendente; tipos e tags pelo gestor; `x-agente: nao`, pelo mesmo motivo da A1: "esperar o agente da
equipe"):
- **Tarefa:**
  - `Tarefa` ganha `tarefaPaiId`, `tipoId`, `descricaoRica`, `responsaveis[]`, `observadores[]`, `tags[]`,
    `prazoComHora`, `estimativaMin`, `pontos`, `recorrencia`, `arquivadaEm`, `subtarefas {total, fechadas}` e
    `checklist {total, feitos}`;
  - `POST` e `PATCH /v1/tarefas` aceitam esses campos, com `responsavelIds[]`, `observadorIds[]` e `tagIds[]`; o
    `corpo-max` sobe para 256 KiB por causa da descrição rica;
  - `PUT /v1/tarefas/{id}/status` e `PUT /v1/clicknm/tarefas/{id}/lugar` passam a devolver `avisos[]`.
- **Ficha:** `GET /v1/clicknm/tarefas/{id}` devolve `TarefaCompleta` = a `Tarefa` + `subtarefas[]` (as filhas diretas,
  como `TarefaNaLista`) + `checklists[]` (com os itens) + `esperaPor[]` + `bloqueia[]` + `relacionadas[]` + `anexos[]` +
  `tempoEmStatus[]`.
- **Subtarefa e duplicar:** `POST /v1/tarefas/{id}/subtarefas` e `POST /v1/tarefas/{id}/duplicar` (com `subtarefas` e
  `checklists` bool).
- **Checklist:**
  - `POST /v1/tarefas/{id}/checklists`;
  - `PATCH` e `DELETE /v1/clicknm/checklists/{id}`; `POST /v1/clicknm/checklists/{id}/itens`;
  - `PATCH` e `DELETE /v1/clicknm/checklist-itens/{id}`, com `texto`, `responsavelId`, `feito`, `paiId` e `posicao`.
- **Dependência e relação:** `POST` e `DELETE /v1/tarefas/{id}/dependencias[/{outraId}]` (`{ esperaPorId }` ou
  `{ bloqueiaId }`) e `POST` e `DELETE /v1/tarefas/{id}/relacoes[/{outraId}]`.
- **Comentário:**
  - `GET` e `POST /v1/tarefas/{id}/comentarios`, com `paiId`, `texto`, `mencionados[]`, `atribuidoA` e `anexoIds[]`;
  - `PATCH` e `DELETE /v1/clicknm/comentarios/{id}`; `PUT` e `DELETE /v1/clicknm/comentarios/{id}/reacoes/{emoji}`.
- **Anexo:** `POST /v1/tarefas/{id}/anexos` (multipart; 25 MB, como o chat), `GET` e `DELETE /v1/clicknm/anexos/{id}`.
- **Atividade:** `GET /v1/tarefas/{id}/atividade?filtro=tudo|comentarios|historico&antesDe=`.
- **Cadastros do gestor:**
  - `GET` e `POST /v1/clicknm/espacos/{id}/tags`; `PATCH` e `DELETE /v1/clicknm/tags/{id}`;
  - `GET` e `POST /v1/clicknm/tipos-tarefa`; `PATCH` e `DELETE /v1/clicknm/tipos-tarefa/{id}`; o tipo de sistema não
    está nessa tabela, então nunca se apaga.
- **Lote:** `POST /v1/tarefas/lote`.

**Front (B):**
- A tarefa abre num **painel lateral** a partir da lista do ClickNM. Ele mostra nome, status, responsáveis, observadores,
  tags, datas, estimativa, pontos, tipo e recorrência; depois a descrição em blocos, as subtarefas (criar e abrir), os
  checklists, as dependências e relações, os anexos e a aba Atividade (comentários com resposta, menção, atribuir,
  resolver e reação, mais o histórico, com filtro).
- A descrição não gravada continua lá ao trocar de aba ou abrir uma subtarefa e voltar. Se outra pessoa mudou a descrição
  enquanto se escrevia, nada é gravado por cima: a tela avisa e a pessoa escolhe a dela ou a nova.
- A lista ganha a seleção múltipla com a barra de ações em lote.
- A tela do gestor ganha os cadastros de tags (no espaço) e de tipos.

## 055-C — contrato e dados fixados (orquestradora, 06/11/2026)

Itens 24 a 27 e o cenário 71 (campo do tipo errado). **Dois tipos ficam para a parte que traz o que eles usam:**
**Botão** vai para a 055-E, porque dispara automação, e **Preenchido por IA** vai para a 055-L, porque é o agente do ClickNM
e usa o teto da 023. **Escondido de convidados** fica fora, porque o NM não tem convidado externo ("Fora do escopo:
portal do cliente"). A **lixeira** do campo apagado é um `apagado_em` com "Restaurar"; a limpeza depois de 30 dias
entra com a lixeira da A2.

**Onde o campo vale** (item 24):
- **Campo de nível:** o campo pode ser do espaço, da pasta ou da lista, e vale nesse nó e em tudo abaixo dele.
- **Campo do escritório:** pode também não ter dono (`dono` = escritório). Esse campo só aparece onde alguém o
  acrescentou ("Adicionar existente"), e o gerenciador central lista todos.
- **Adicionar existente:** põe qualquer campo do escritório numa lista (`campos_listas`).
- **Campos em vigor numa lista:** os do escritório acrescentados a ela, mais os do espaço, da pasta e da própria lista,
  mais os acrescentados de outro nó. Cada um vem com a origem (`espaco|pasta|lista|adicionado`).
- **Tarefa que muda de lista:** guarda os valores, mas só mostra os campos em vigor na lista nova.

**Tipos e valor** (`valor` em JSON, conferido no back por tipo; valor inválido → 422 com `campoId`):

| tipo | `config` | `valor` |
|---|---|---|
| `texto` | — | string 1–2000 |
| `texto_longo` | — | string 1–100000 |
| `numero` | `casas` 0–8 | número |
| `moeda` | `moeda` (padrão `BRL`) | inteiro em centavos |
| `data` | — | `{ "data": date-time, "comHora": bool }` |
| `lista_suspensa` | `opcoes[{ id, nome 1–60, cor }]` até 200 | id de uma opção |
| `etiquetas` | `opcoes` (como acima) | ids de opção, até 50, sem repetir |
| `caixa` | — | bool |
| `email` | — | e-mail válido, até 254 |
| `telefone` | — | `+` e 8 a 15 dígitos |
| `url` | — | `http`/`https`, até 2000 |
| `pessoas` | `varias` bool | ids de usuários da equipe (até 50; 1 se não `varias`) |
| `arquivos` | — | ids de anexos **da própria tarefa** (`tarefas_anexos`), até 20 |
| `avaliacao` | `maximo` 1–5 (padrão 5) | inteiro 0–`maximo` |
| `progresso` | `modo` `manual\|subtarefas\|checklist` | `manual`: inteiro 0–100. Nos outros modos é calculado e não aceita escrita (422) |
| `local` | — | `{ "endereco": 1–500, "lat"?, "lng"? }` |
| `formula` | `expressao` até 500 | sempre calculado; não aceita escrita |
| `relacao` | `listaId?`, que restringe | ids de tarefas visíveis (até 50; da `listaId` quando há) |
| `votacao` | — | calculado: quem votou; escreve-se pela rota de voto |

- **Fórmula:**
  - aceita números, `+ - * /`, parênteses e `{<id do campo>}`;
  - o campo citado tem que ser `numero`, `moeda`, `avaliacao` ou `progresso`, nunca outra fórmula (sem ciclo);
  - a fórmula é conferida ao criar e ao editar (422 com o erro) e calculada ao ler;
  - campo vazio ou divisão por zero dá `null`;
  - o analisador é escrito em Go, sem dependência nova, e não usa `eval`.
- **Opção apagada** de lista suspensa ou etiquetas: o valor que a usava é limpo na mesma transação, com uma linha no
  histórico.
- **Obrigatório** (item 26): `obrigatorio` é do campo. Criar tarefa numa lista onde um campo obrigatório está em vigor
  sem mandar o valor dele → 422 com os `campoId` que faltam. A subtarefa herda essa regra; a importação (K) e o agente
  ficam de fora dela.
- **Apagar** (item 27): campo sem valores sai na hora (vai para a lixeira). Campo com valores pede `?confirmar=true`;
  sem isso, responde 409 com `valores` (a contagem). Campo na lixeira some das listas e da ficha, mas guarda os valores
  e volta com eles pelo "Restaurar".
- **Histórico:** cada escrita de valor grava `campo = "campo:<id>"` com o antes e o depois, e publica
  `tarefa.atualizada.v1`.

**Migration `0136_clicknm_campos.sql`** (dono `tarefa`; `tenant_id` primeiro, FK composta, só CREATE/ALTER):
- `campos`:
  - `id`, `nome` 1–100, `tipo` (CHECK com os 19 tipos da tabela), `config jsonb NOT NULL DEFAULT '{}'`,
    `descricao` ≤ 500, `obrigatorio bool`, `espaco_id | pasta_id | lista_id` nulos (cascade) com
    `CHECK (num_nonnulls(espaco_id, pasta_id, lista_id) <= 1)`, `ordem text`, `apagado_em`, `criado_por`, `criado_em`,
    `atualizado_em`;
  - índices `(tenant_id, espaco_id)`, `(tenant_id, pasta_id)` e `(tenant_id, lista_id)`;
  - nome único em `lower(nome)` por dono, entre os não apagados.
- `campos_listas`: `(tenant_id, campo_id, lista_id)` PK, `ordem text`, `criado_em`, cascade nos dois lados.
- `tarefas_campos_valores`: `(tenant_id, tarefa_id, campo_id)` PK, `valor jsonb NOT NULL`, `atualizado_por`,
  `atualizado_em`, cascade nos dois lados, índice `(tenant_id, campo_id)`.
- `campos_votos`: `(tenant_id, campo_id, tarefa_id, usuario_id)` PK, `criado_em`, cascade.

**Rotas** (os campos são configurados pelo gestor; os valores e o voto, pelo atendente; `x-agente: nao`, pelo mesmo
motivo da A1):
- **Gerenciador:**
  - `GET /v1/clicknm/campos`: o gerenciador central, com filtro `apagados` e com onde cada campo é usado;
  - `POST /v1/clicknm/campos`, com `dono { tipo: escritorio|espaco|pasta|lista, id? }`;
  - `PATCH` e `DELETE /v1/clicknm/campos/{id}` (`?confirmar=true`; o tipo não muda);
  - `POST /v1/clicknm/campos/{id}/restaurar`.
- **Campos da lista:**
  - `GET /v1/clicknm/listas/{id}/campos`: os em vigor, com a origem;
  - `PUT` e `DELETE /v1/clicknm/listas/{id}/campos/{campoId}`: "Adicionar existente" e tirar; tirar um campo herdado
    → 422.
- **Valores:**
  - `PUT` e `DELETE /v1/tarefas/{id}/campos/{campoId}` (`{ valor }`) devolvem o `ValorCampo`;
  - `POST` e `DELETE /v1/tarefas/{id}/campos/{campoId}/voto`.
- **Na tarefa:**
  - `TarefaCompleta` ganha `campos: ValorCampo[]`, com `{ campoId, valor, calculado bool }` de todo campo em vigor na
    lista da tarefa; os calculados (`formula`, `progresso` automático e `votacao`) vêm prontos;
  - `POST /v1/tarefas` ganha `campos: [{ campoId, valor }]`.

**Front (C):**
- **Painel lateral:** ganha a seção **Campos**, com o editor de cada tipo (o calculado é só leitura, e a votação tem o
  botão "Votar").
- **Gerenciador central:** a tela **Campos** do gestor, onde ele cria em qualquer nível, edita, apaga com confirmação
  e restaura da lixeira.
- **Campos da lista:** lista os campos com a origem, permite "Adicionar existente" e "Criar campo nesta lista".
- **Criar tarefa:** pede os campos obrigatórios da lista.

## 055-D — contrato e dados fixados (orquestradora, 06/11/2026)

Itens 28 a 31 e 35, mais o item 23, que veio da B, no corte para cancelar o ClickUp: **Lista e Quadro** (A DEFINIR 1).
Calendário, Gantt e Tabela (itens 32 a 34) ficam numa D2, depois da K. Formulário e Painel são da F e da I. O
filtro montado em Go segue a decisão 025.

**Visualização** (item 28):
- `tipo` é `lista` ou `quadro`.
- Ela fica presa a um espaço, a uma pasta, a uma lista ou ao escritório ("Todas as tarefas"). "Minhas tarefas" é a
  visualização do escritório com o filtro `responsavel = eu`, criada pronta na primeira leitura; o `eu` é resolvido
  no servidor.
- Toda lista nasce com uma visualização Lista e uma Quadro padrão, criadas na primeira leitura, com trava e
  idempotentes, como a Entrada da A1.

**Configuração** (`ConfigVisualizacao`, item 29), validada no back (422 com o caminho do erro):
- **Agrupar e ordenar:**
  - `agruparPor`: `{ tipo: status|responsavel|prioridade|tag|prazo|campo|nenhum, campoId? }`. O campo tem que ser
    `lista_suspensa`, `etiquetas`, `pessoas` ou `caixa`. O prazo agrupa em atrasada, hoje, esta semana, depois e
    sem prazo, no fuso de São Paulo.
  - `ordenarPor`: até 3 itens `{ campo: ordem|prazo|inicio|prioridade|criadaEm|atualizadaEm|nome|campo, campoId?,
    direcao: asc|desc }`. Sem ordenação, vale a `ordem` manual.
- **Filtros:**
  - `filtros`: `{ ligacao: e|ou, condicoes: [{ campo, campoId?, operador, valores[] }] }`, com até 20 condições.
  - `campo` é um destes: `status`, `grupo`, `responsavel` (aceita `eu`), `prioridade`, `tag`, `prazo`, `inicio`,
    `tipo`, `tipoId`, `criadaPor`, `tarefaPai`, `lista` (só fora da lista) ou `campo`.
  - `operador` é um destes: `e|nao_e|contem|nao_contem|vazio|nao_vazio|antes|depois|entre|hoje|atrasada|esta_semana|
    maior|menor`. O operador tem que servir para o campo; para campo personalizado, para o tipo dele.
  - `incluirFechadas` (padrão false) e `incluirSubtarefas` (padrão false).
- **Lista e Quadro:**
  - `subtarefas`: `recolhidas|expandidas|como_linhas`. Recolhidas mostra as pais com a contagem; como linhas
    devolve as subtarefas soltas.
  - `colunas` (Lista): até 30 itens `{ campo, campoId?, fixa, largura? }`.
  - `cartao` (Quadro): `{ tamanho: pequeno|medio|grande, campos: [...] }` (até 8) e `recolherVazias`.

**Visualização salva** (item 30):
- `nome` 1–60, `privada` (só quem criou vê; para os outros é 404), `protegida` (só quem criou edita e apaga; os
  outros recebem 403), `fixada` e `padrao`. Só uma padrão por nó; marcar outra tira a anterior na mesma transação.
- `salvarSozinho` é de quem criou.
- Quem pode criar: todo atendente. Visualização da equipe protegida só o criador, o admin ou o gestor mexem.
- Copiar link: `/clicknm/listas/<id>?vis=<id>`, `/clicknm/espacos/<id>?vis=<id>` e o mesmo para pasta e escritório.

**Consulta** (item 35):
- `POST /v1/clicknm/consulta-tarefas` com `{ dono: {tipo, id?}, config, grupo?, pagina }`. A tela usa a mesma rota
  para a visualização salva e para a mudada e ainda não salva.
- Resposta: `{ grupos: [{ chave, rotulo, total, tarefas: TarefaNaLista[] }], total }`.
- Sem `grupo`: cada grupo traz até 50 tarefas e o `total`. Com `grupo`, pagina só aquele grupo, até 200 por página.
  Para grupos de status, a chave é o `statusId`.
- **Dono:**
  - a consulta do nó espaço ou pasta junta as listas de baixo;
  - a consulta do escritório junta todas as listas visíveis;
  - o espaço privado vale sempre: o filtro é base fixa, fora da config.

**`TarefaNaLista` ganha** `listaId`, `tarefaPaiId`, `responsaveis[]`, `tags[]`, `inicio`, `prazoComHora`, `tipo`,
`tipoId`, `subtarefas {total, fechadas}`, `checklist {total, feitos}`, `ordem` e `campos: ValorCampo[]`. Os
`campos` trazem só os pedidos nas `colunas` ou no `cartao`, com a máscara de relação da C.

**Quadro** (item 31):
- As colunas são os status em vigor (agrupar por status) ou os grupos de outro agrupamento.
- Arrastar entre colunas de status usa o `PUT lugar` (com `posicao`), que já existe, e o mesmo histórico e eventos.
- Arrastar entre prioridades usa o `PATCH` da tarefa. Nos outros agrupamentos, não arrasta.
- Recolher colunas vazias.
- **Limite de andamento** (item 23): `status_tarefa.limite_andamento` (1–999, nulo = sem limite). O
  `PUT .../status` da A1 aceita `limiteAndamento` por status. O quadro mostra "5/3" em destaque quando estoura e
  não bloqueia.

**Migration `0137_clicknm_visualizacoes.sql`** (dono `tarefa`):
- `visualizacoes`:
  - `id`, `tipo` (`lista|quadro`), `nome`;
  - `espaco_id | pasta_id | lista_id` nulos (cascade), com `CHECK (num_nonnulls(...) <= 1)` (os três nulos =
    escritório);
  - `config jsonb`, `privada`, `protegida`, `fixada`, `padrao`, `salvar_sozinho`, `minhas bool` (a "Minhas tarefas"
    do usuário), `criada_por`, `ordem text`, `chave_idempotencia`, datas;
  - uma `padrao` por dono e tipo de dono, por índice único parcial; uma "Minhas tarefas" por usuário;
  - índices por dono.
- `status_tarefa` ALTER: `limite_andamento int CHECK (BETWEEN 1 AND 999)`.

**Rotas** (`x-agente: nao`, pelo mesmo motivo da A1):
- `GET /v1/clicknm/visualizacoes?donoTipo&donoId`: as que a pessoa vê, com as fixadas primeiro.
- `POST /v1/clicknm/visualizacoes`.
- `PATCH` e `DELETE /v1/clicknm/visualizacoes/{id}`.
- `POST /v1/clicknm/consulta-tarefas`.
- `PUT .../status` com `limiteAndamento`.
- `StatusTarefa` (A1) ganha `limiteAndamento`.

**Front (D):**
- **Barra de visualizações** no nó: abas, "+ Visualização" (Lista ou Quadro), renomear, privada, protegida,
  fixar, padrão, copiar link e apagar.
- **Barra de ferramentas:**
  - Filtro (construtor de condições E/OU com os operadores do campo), Agrupar, Ordenar, Subtarefas e Colunas
    (ou Cartão);
  - "Incluir fechadas" e "Salvar visualização" quando mudou (ou salva sozinho).
- **Lista:** grupos recolhíveis com o total, colunas escolhidas e fixas, ordem manual arrastando, "carregar mais"
  por grupo, e as subtarefas nos três modos.
- **Quadro:** colunas com contagem e limite, arrastar entre colunas e dentro delas (ordem), cartão no tamanho e com
  os campos escolhidos, recolher vazias e "carregar mais".
- O quadro do funil sai de `features/funil` para `web/src/ui/quadro`, sem mudar o funil (decisão 005: uma feature
  não importa outra).
- **Rotas:**
  - `/clicknm/listas/$id` (com `?vis=`) e as rotas novas `/clicknm/espacos/$id`, `/clicknm/pastas/$id`,
    `/clicknm/tudo` e `/clicknm/minhas`;
  - o painel lateral da tarefa (B) continua abrindo por `?tarefa=`.

## 055-K — contrato e dados fixados (orquestradora, 06/11/2026)

Itens 60 a 63 e o cenário 75. É a parte que permite cancelar o ClickUp. A fonte é a API pública v2 do ClickUp
(`https://api.clickup.com/api/v2`, token pessoal `pk_…` no cabeçalho `Authorization`). A referência fica em
`docs/referencia/clickup/`, baixada da doc oficial (developer.clickup.com).

**O que muda em relação ao item 60:**
- **Onde fica o token:** a Central de chaves (spec 025) é só da plataforma, sem escritório. Por isso o token do
  ClickUp fica cifrado na própria importação (`plataforma/cifra`, com o tenant como dado associado). Só o gestor
  vê e usa, e ele pode **apagar o token** quando quiser; sem token, a importação não roda de novo.
- **O que fica fora por enquanto:** tempo lançado e metas, porque as partes G e H ainda não existem. A importação
  conta esses itens e os lista no relatório como "ainda não importado". Quando a G e a H existirem, rodar de novo
  traz o que faltava.

**O que importa** (item 61), com o mapa de cada id do ClickUp para o id no NM:
- **Workspace (team) → o escritório**, com a escolha do workspace na tela.
- **Espaço → espaço.**
  - Privado no ClickUp → privado.
  - Os membros vêm pelo e-mail.
- **Pasta → pasta.**
- **Lista → lista**, incluindo as listas sem pasta.
- **Status:**
  - O status do ClickUp vira `status_tarefa` do nó (espaço, pasta ou lista), nos que usam status próprios.
  - O tipo do ClickUp vira o grupo: `open` → `nao_iniciado`; `custom` → `ativo`; `closed` e `done` → `fechado`.
  - O nó passa a "usar os próprios" quando o ClickUp diz que ele sobrescreve.
- **Campos personalizados → campos (055-C).** A tabela de tipos:

  | ClickUp | NM |
  |---|---|
  | `short_text`, `text` | `texto`, `texto_longo` |
  | `number` | `numero` |
  | `currency` | `moeda` |
  | `date` | `data` |
  | `drop_down` | `lista_suspensa` |
  | `labels` | `etiquetas` |
  | `checkbox` | `caixa` |
  | `email` | `email` |
  | `phone` | `telefone` |
  | `url` | `url` |
  | `users` | `pessoas` |
  | `attachment` | `arquivos` |
  | `emoji` (rating) | `avaliacao` |
  | `manual_progress` | `progresso` manual |
  | `automatic_progress` | `progresso` automático |
  | `location` | `local` |
  | `formula` | `formula`, quando a expressão cabe na 055-C; se não cabe, vira `texto` com o último valor e entra no relatório |
  | `tasks` | `relacao` |
  | `votes` | `votacao` |

  Os tipos sem par (`button`, campos de IA e outros) entram no relatório e não são criados.
- **Tags do espaço → tags.**
- **Tarefas e subtarefas:**
  - nome;
  - `markdown_description` vira descrição em blocos: um bloco por parágrafo, título, item de lista e código;
  - status;
  - prioridade: `urgent|high|normal|low` → `urgente|alta|media|baixa`;
  - responsáveis e observadores, casando pelo e-mail com a equipe; quem não casa fica de fora e vai para o relatório;
  - tags, início, prazo (`due_date_time` → `prazoComHora`), estimativa (ms → min), pontos e tipo (custom item → tipo
    do escritório);
  - valores dos campos;
  - checklists e itens (com o feito);
  - dependências (`waiting_on` / `blocking`) e tarefas ligadas (relação);
  - comentários e respostas, com o autor pelo e-mail; sem par, o comentário entra com "(do ClickUp: Nome)";
  - anexos copiados para `midias`, até 25 MB cada; os maiores entram no relatório;
  - a origem da tarefa importada é `importacao` (CHECK novo).
- **Automações:** não são importadas. Os nomes entram no relatório para a pessoa recriar na 055-E.
- **Visualizações:** viram as padrões Lista e Quadro (055-D).

**Execução** (itens 62 e 63):
- Roda num job do River (`tarefa.importar_clickup`) em fases, nesta ordem:
  1. estrutura;
  2. campos e tags;
  3. tarefas, lista por lista, de 100 em 100 (`page`, com `subtasks=true` e `include_closed=true`);
  4. ligações (dependências e relações), depois que todas as tarefas existem;
  5. comentários e anexos.
- Cada passo grava o **cursor** (`fase`, lista e página) e o **progresso** (`{fase, feitos, total}` por tipo) na
  mesma transação que grava os dados.
- Uma queda no meio faz o job retomar do cursor.
- **Idempotente:** `importacoes_mapa (tenant, fonte, tipo, id_externo) → id_interno`. Rodar de novo atualiza o que
  já existe, nunca duplica, e não apaga o que foi criado no NM.
- **Limite de taxa:** lê `X-RateLimit-Remaining` e `X-RateLimit-Reset`. Com 429, o job adia (snooze) até o reset.
  Nunca mais de 90 pedidos por minuto por token.
- **Token inválido** (401, ou `err` de token no corpo): a importação vai para `falhou` com `motivo = token_invalido`,
  e o gestor recebe um aviso na Central (tipo novo `importacao_falhou`).
- **ClickUp fora do ar ou 5xx:** o River tenta de novo com espera crescente, até 10 vezes; depois, `falhou` com
  `motivo = clickup_fora` e o mesmo aviso.
- **Retomar:** a pessoa pode retomar, com token novo se quiser. Uma importação `concluida` que roda de novo começa do
  início e atualiza pelo mapa.
- **Uma importação por vez por escritório**, por índice único parcial com `estado IN ('na_fila','rodando')`.
- **No fim:** publica `importacao.concluida.v1` (`importacaoId` e as contagens) e grava o **relatório**:
  - contagens por tipo, de importados e atualizados;
  - os que falharam, com o motivo;
  - as pessoas sem par;
  - os tipos de campo sem par;
  - as automações para recriar;
  - os itens ainda não importados (tempo e metas).

**Migration `0138_clicknm_importacoes.sql`** (dono `tarefa`):
- `importacoes`:
  - `id`, `fonte` (`clickup`), `workspace_id` e `workspace_nome`;
  - `token_cifrado bytea` (nulo depois de apagado);
  - `estado` (`na_fila|rodando|concluida|falhou`) e `motivo`;
  - `cursor jsonb`, `progresso jsonb` e `relatorio jsonb`;
  - `criada_por`, `chave_idempotencia`, `iniciada_em`, `concluida_em` e as datas;
  - índice único parcial de uma ativa por tenant.
- `importacoes_mapa`:
  - `(tenant_id, fonte, tipo, id_externo)` PK, `id_interno uuid`, `importacao_id`, `atualizado_em`;
  - `tipo` é um destes: `espaco|pasta|lista|status|campo|opcao|tag|tarefa|checklist|item_checklist|comentario|anexo|tipo_tarefa`.
- `tarefas`: o CHECK de `origem` ganha `importacao`, `NOT VALID` e validado em seguida, como na B.

**Rotas** (todas de gestor; `x-externos: [clickup]` onde chama o ClickUp; `x-agente: nao`, porque o agente nunca
importa — seção "O que não pode"):
- `POST /v1/clicknm/importacoes/workspaces` com `{ token }`: valida o token e lista os workspaces. Não guarda nada.
  Token recusado dá 422 `token_invalido`.
- `POST /v1/clicknm/importacoes` com `{ token, workspaceId }` e Idempotency-Key: cria e enfileira (202). Se já
  houver uma ativa, 409.
- `GET /v1/clicknm/importacoes`: as do escritório, mais nova primeiro.
- `GET /v1/clicknm/importacoes/{id}`: progresso e relatório. O token nunca volta, só `temToken`.
- `POST /v1/clicknm/importacoes/{id}/retomar` com `{ token? }`.
- `DELETE /v1/clicknm/importacoes/{id}/token`.

**Front (K):** a tela **Importar do ClickUp**, entrando pela barra da árvore e só para o gestor:
1. Colar o token pessoal, com o texto de onde ele fica no ClickUp: Configurações → Apps → API Token.
2. Escolher o workspace.
3. Importar.
4. Acompanhar a fase e as contagens, relendo a cada 3 s enquanto roda.
5. Ver o relatório no fim, com as listas do que faltou.
6. Retomar, com o campo de token novo quando falhou por token.
7. Apagar o token.

## 055-G — contrato e dados fixados (orquestradora, 07/11/2026)

Itens 47 a 51. A G também fecha o "ainda não importado" da 055-K para o **tempo lançado**: a importação ganha a fase
`tempo`, que roda depois de `comentarios`. As metas continuam de fora até a 055-H.

**Regras:**
- **Cronômetro** (item 47):
  - um ativo por pessoa no escritório, garantido por índice único parcial (`fim IS NULL`);
  - iniciar outro na mesma transação para o anterior: grava o `fim` e calcula a duração;
  - o cronômetro ativo aparece no topo do app (nome da tarefa, tempo correndo, botão "Parar").
- **Lançamento manual** (item 48):
  - `duracao` em texto livre, interpretado no servidor: `1h 15m`, `1h15`, `90m`, `90`, `1,5h`, `1.5h`, `2h`, `45min`;
    número sozinho são minutos;
  - de 1 minuto a 24 horas; fora disso, ou texto que não se entende, dá 422 com o campo `duracao`;
  - sem `inicio` e `fim`, o intervalo termina agora; com `inicio` e `fim` explícitos, a duração é calculada (`fim > inicio`);
  - `notas` até 1000 caracteres, `tags` até 10 (cada uma de 1 a 40), `faturavel` (padrão false);
  - `usuarioId` diferente de quem lança só pelo gestor ou admin (403); a pessoa tem que ser da equipe.
  - Editar e apagar: o dono do lançamento, o gestor ou o admin. O cronômetro ativo não se edita, só se para.
- **Totais na ficha** (itens 49 e 50):
  - `TarefaCompleta.tempo` = `{ lancadoSeg, lancadoComSubtarefasSeg, estimativaMin, estimativaComSubtarefasMin,
    porPessoa: [{ usuarioId, lancadoSeg, estimativaMin? }] }`;
  - a soma das subtarefas é recursiva, com os 7 níveis da B;
  - a estimativa por responsável fica em `tarefas_estimativas`; a estimativa geral continua sendo a `estimativa_min`
    da B.
- **Folha de horas** (item 51):
  - por pessoa e semana (segunda a domingo, no fuso de São Paulo);
  - linhas por tarefa, colunas por dia, totais por dia e da semana, e o total faturável;
  - a pessoa vê a própria folha; o gestor e o admin veem a de qualquer pessoa da equipe;
  - exportar em CSV UTF-8 com BOM e `;`, com a proteção contra fórmula da decisão 024.
- **Histórico e evento:** cada lançamento grava `campo = "tempo"` no histórico da tarefa e publica `tempo.lancado.v1`
  (`tarefaId`, `lancamentoId`), sem dado pessoal.
- **Espaço privado da A1:** vale em tudo (404). A folha só mostra o tempo das tarefas que quem pede vê.
- **Importação (055-K):**
  - a fase `tempo` lê `GET /team/{id}/time_entries` por janelas de 30 dias, desde a criação da tarefa mais antiga
    importada, com `assignee` = todos os membros do workspace (o ClickUp só devolve os do token sem esse parâmetro);
  - casa o usuário pelo e-mail; quem não casa vai para o relatório;
  - é idempotente pelo mapa (tipo novo `tempo`);
  - o `ainda não importado` passa a listar só as metas.

**Migration `0139_clicknm_tempo.sql`** (dono `tarefa`):
- `tempo_lancamentos`:
  - `id`, `tarefa_id` (cascade), `usuario_id` (cascade), `inicio`, `fim` (nulo quando o cronômetro está ativo);
  - `duracao_seg int` (nulo quando o cronômetro está ativo; senão 60 a 86400);
  - `faturavel bool`, `notas` (até 1000), `tags text[]`, `origem` (`pessoa|importacao`), `criado_por`,
    `chave_idempotencia`, datas;
  - `CHECK (fim IS NULL OR fim > inicio)`;
  - `UNIQUE (tenant_id, usuario_id) WHERE fim IS NULL`;
  - índices `(tenant_id, tarefa_id)` e `(tenant_id, usuario_id, inicio)`.
- `tarefas_estimativas`: `(tenant_id, tarefa_id, usuario_id)` PK, `minutos` 1–100000, cascade nos dois lados.
- `importacoes_mapa`: o CHECK de `tipo` ganha `tempo`.

**Rotas** (atendente; lançar por outra pessoa e ver a folha de outra pessoa exige gestor; `x-agente: nao`, pelo
mesmo motivo da A1, até o agente da equipe):
- **Cronômetro:**
  - `GET /v1/clicknm/cronometro`: o meu ativo, ou 204;
  - `POST /v1/tarefas/{id}/cronometro`: inicia, para o anterior e devolve o novo, mais o parado, se houve;
  - `POST /v1/clicknm/cronometro/parar`.
- **Lançamentos:**
  - `GET` e `POST /v1/tarefas/{id}/tempo`, com Idempotency-Key no POST;
  - `PATCH` e `DELETE /v1/clicknm/tempo/{id}`.
- **Estimativas:** `PUT /v1/tarefas/{id}/estimativas` (`itens [{ usuarioId, minutos }]`, só de responsáveis da tarefa).
- **Folha:** `GET /v1/clicknm/folha?usuarioId&semana=AAAA-MM-DD` e `GET /v1/clicknm/folha.csv` (os mesmos
  parâmetros).
- **TarefaCompleta** ganha `tempo`.

**Front (G):**
- **No painel da tarefa:** a seção **Tempo**, com:
  - iniciar e parar o cronômetro;
  - o lançamento manual em texto e o 422 perto do campo;
  - a lista de lançamentos, com editar e apagar;
  - os totais (com e sem subtarefas) e as estimativas por responsável.
- **Topo do app:** a faixa do cronômetro ativo, com a tarefa, o tempo correndo e "Parar". É o único arquivo fora da
  feature, em `web/src/app`.
- **Folha de horas:** a tela da semana, com a escolha da pessoa para o gestor, semana anterior e próxima, os totais e
  "Exportar CSV". Ela abre pela árvore do ClickNM.

## 055-E0 — contrato e dados fixados

Refatoração do motor da 018 para o alvo ser **conversa ou tarefa**, sem nenhum comportamento novo. Os gatilhos,
condições e ações de tarefa entram na E1 e na E2. Correções ao texto da 055-E feitas pelo mapa do motor:
`execucoes_automacao.conversa_id` já é nula na DDL (o que prende é a FK para `conversas`), e a janela de 8–20 h
só segura execução com ação que manda mensagem (`executar.go:111`), então `horario.go` não muda.

**Banco** (só `ALTER`, migrations `0140` e `0141`):

- `0140_automacao_alvo.sql`:
  - `regras_automacao` ganha `alvo_tipo text NOT NULL DEFAULT 'conversa' CHECK (alvo_tipo IN ('conversa','tarefa'))`
    e `escopo jsonb NOT NULL DEFAULT '{}'`.
  - `execucoes_automacao` ganha `alvo_tipo` (igual), `tarefa_id uuid` e `fonte text NOT NULL DEFAULT 'sistema'`.
  - FK composta `(tenant_id, tarefa_id) REFERENCES tarefas (tenant_id, id) ON DELETE CASCADE`.
  - CHECK: conversa → `tarefa_id IS NULL`; tarefa → `conversa_id IS NULL AND tarefa_id IS NOT NULL`.
  - Sem coluna `alvo_id` e sem backfill: o id do alvo é `conversa_id` ou `tarefa_id`, conforme `alvo_tipo`.
  - Índice `(tenant_id, tarefa_id, criada_em DESC) WHERE tarefa_id IS NOT NULL`.
- `0141_automacao_gatilho_por_formato.sql`: o `CHECK` fixo de `regras_automacao.gatilho` vira CHECK de formato
  (`^[a-z_]+(\.[a-z_]+)*$`, até 60). Qual gatilho existe passa a ser decidido em Go (`gatilho.Valido`). O Down
  apaga regras com gatilho fora dos cinco antes de recriar o CHECK antigo.

**Escopo da regra** (só alvo tarefa; filtro de elegibilidade, não conta no limite de condições):
`{noTipo: espaco|pasta|lista, noId, aplicaA: tarefas|subtarefas|ambas, fontes[]}`. As fontes aceitas são
`pessoa, agente, formulario, importacao, api, recorrencia, sistema`; `automacao` é recusada ao salvar. Padrão:
`pessoa, agente, formulario, api, recorrencia` (importação fica fora, para mil tarefas importadas não dispararem mil
execuções). Na E0 o escopo é gravado, validado e devolvido; a E1 aplica.

**Condições com OU:** `condicoes` aceita a lista plana antiga (todas em E, gravada como veio) ou uma lista de grupos
`{ou: [condição, …]}` combinados em E. Até 10 condições para conversa (como hoje) e até 15 para tarefa, somando os
grupos. Até 10 ações para conversa (como hoje) e até 6 para tarefa.

**Go** (mover código, não reescrever):

- `gatilho`:
  - registro `Definicao{Gatilho, Alvo, …}` que alimenta `Todos`, `Valido` e `AlvoDe`; na E0 só os cinco de conversa;
  - `Fato` ganha `AlvoTipo`, `TarefaID` e `Fonte`; o assinante lê `tarefaId` e `fonte` dos dados do evento.
- `disparar`/`executar`: o ramo de conversa é extraído sem mudar ordem nem query; o de tarefa é um stub que a E1
  preenche; o fato sem alvo continua descartado.
- `acao`:
  - `Contexto` ganha `AlvoTipo`, `TarefaID` e `Fonte`;
  - ação de conversa em alvo de tarefa é `pulada` com `acao_so_de_conversa` (e o contrário com `acao_so_de_tarefa`);
  - `avisar_sistema` manda `conversaId` ou `tarefaId`, com o payload de conversa byte a byte igual;
  - as assinaturas atuais de `Validar` e `Executar` ficam; o alvo vai no `Contexto` ou num método novo.
- `plataforma/eventos`: `fonte` entra no mapa de enums.
- Atividade: a execução devolve `alvoTipo` e `tarefaId`; `conversaId` continua.

**Contrato** (só campos opcionais, nenhuma rota nova):

- `Automacao` e `EntradaAutomacao` ganham `escopo`; `Automacao` ganha `alvoTipo` (somente leitura).
- `ExecucaoAutomacao` ganha `alvoTipo` e `tarefaId`.
- A condição vira `oneOf` (condição simples ou grupo `{ou}`).
- `GatilhoAutomacao` segue com os cinco.

**Testes:**

- Toda a suíte atual de `internal/automacao/...` passa **sem editar teste**.
- Novos: grupos OU (lista plana equivale a E), campos dos cinco gatilhos intactos, fato sem alvo descartado, ação
  de conversa em alvo de tarefa pulada, payload do `avisar_sistema` de conversa idêntico, CHECK conversa XOR
  tarefa, jsonb da regra sem OU gravado como lista plana, `fonte` aceita no barramento, gatilho desconhecido 422,
  migrations Up/Down/Up.

## 055-E1 — gatilhos e condições de tarefa, fixados

Em cima da E0 (#368). Só o lado do disparo: a regra de tarefa passa a criar execução. As ações de tarefa entram na
E2 e a tela na E3 (catálogo). Até a E2, uma regra de tarefa só pode ter `avisar_sistema`.

**Gatilhos** (os que já têm evento; chave = nome do evento sem `.v1`, alvo `tarefa`):

| Gatilho | Evento | Rótulo |
|---|---|---|
| `tarefa.criada` | `tarefa.criada.v1` | Tarefa criada |
| `tarefa.status_mudou` | `tarefa.status_mudou.v1` | Status mudou |
| `tarefa.atualizada` | `tarefa.atualizada.v1` | Tarefa alterada |
| `tarefa.atribuida` | `tarefa.atribuida.v1` | Responsável adicionado |
| `tarefa.comentada` | `tarefa.comentada.v1` | Comentário adicionado |
| `tarefa.desbloqueada` | `tarefa.desbloqueada.v1` | Tarefa desbloqueada |
| `tarefa.movida` | `tarefa.movida.v1` | Entrou na lista |
| `tarefa.concluida` | `tarefa.concluida.v1` | Tarefa concluída |

**Dados do evento** (módulo `tarefa`, parte back-tarefa). Todo evento acima passa a levar `tarefaId` e `fonte`:
- `fonte` = `pessoa` (sessão de pessoa), `agente`, `importacao`, `recorrencia` ou `sistema`, a partir do `fonteDe` /
  `origem` que já existem;
- `tarefa.status_mudou` leva também `deStatusId` e `paraStatusId`;
- `tarefa.atualizada` leva `campos`: os nomes dos campos mudados, separados por vírgula, se o validador do
  barramento aceitar. Se não aceitar, o `campo_mudado` fica de fora da E1 e vai para a pendência.

O assinante de `gatilho` é ligado no módulo `tarefa` (`eventos.AssinarNaTransacao(..., "automacao", gatilho.Assinante(g))`).
O `gatilho` continua folha.

**Disparo de tarefa** (`automacao`, parte back-motor):
- O `dispararTarefa` lê a tarefa na hora: lista, espaço, pasta, pai, status, grupo, prioridade, responsáveis, tags,
  nome, tipo e prazo. Uma query só no módulo `tarefa`, por função pública de leitura sem sessão de pessoa, no padrão
  do `conversa.VerConversa`.
- A ordem é a mesma da conversa: regras ativas, escopo, condições e só então a execução.
- Escopo:
  - nó: lista igual, ou a lista da pasta, ou a lista do espaço;
  - `aplicaA`: tarefa (sem pai), subtarefa (com pai) ou ambas;
  - fontes: a fonte do fato tem que estar na lista;
  - fonte `automacao` nunca dispara (camada 3);
  - o `noId` é conferido no tenant **ao salvar** a regra (pendência da E0), e um nó apagado deixa a execução pulada com
    `no_sumiu`.
- Tarefa apagada/arquivada até executar: `pulada` com `tarefa_sumiu`.
- O `contextoDe` monta `acao.Contexto{AlvoTipo: tarefa, TarefaID, Fonte}`.

**Condições de tarefa** (por gatilho, no registro):

| Campo | Operadores |
|---|---|
| `status` | é, não é |
| `grupo` | é, não é (`nao_iniciado`, `ativo`, `fechado`, os valores do CHECK da 0125) |
| `prioridade` | é, não é |
| `responsavel` | inclui, não inclui, vazio |
| `tag` | inclui, não inclui |
| `nome` | contém |
| `tipo` | é, não é |
| `criada_via` | é (a fonte) |
| `prazo` | vazio, vencido, nos próximos N dias |
| `campo_mudado` | inclui (só `tarefa.atualizada`) — **ficou para depois**: o barramento não aceita a lista; o caminho é o `Recebido.Extra`, que já leva os campos ao assinante na transação |

Os operadores são os que o motor já conhece, e cada operador novo entra no mapa fechado. Entraram `vazio`, `vencido` e `proximos_dias` (1 a 365); por isso o `valor` da condição perdeu o
`minLength` no contrato, e o Go segue dando 422 em valor vazio nos outros operadores. `status`, `responsavel` e `tag`
comparam por id.

**Contrato:** `GatilhoAutomacao` ganha os 8. `CondicaoAutomacao.campo` ganha os campos acima. O
`TestGatilhosDoContratoTemMotor` exige o emissor de cada um.

**Testes:**
- cada gatilho vira execução com `tarefaId`;
- nó (lista, pasta, espaço) e `aplicaA` filtram;
- fonte fora da lista não dispara, e `automacao` nunca dispara;
- importação fora do padrão;
- mesmo evento duas vezes → uma execução;
- tenant A não dispara regra do B, e `noId` de outro tenant dá 422;
- condições OU com campos de tarefa;
- toda a suíte da 018 e da E0 verde sem edição.

## 055-E2 — ações de tarefa, fixadas

Em cima da E1 (#370). A regra de tarefa ganha ações que mexem na tarefa. A tela de montar regra fica para a E3.

**Ações** (alvo `tarefa`; até 6 por regra, como fixado na E0):

| Tipo | Config | Efeito |
|---|---|---|
| `mudar_status` | `statusId` | troca o status pela regra de lugar que já existe (posição no fim da coluna) |
| `definir_responsavel` | `modo` (`adicionar`, `remover`, `substituir`), `usuarioIds[]` | mexe nos responsáveis |
| `definir_prioridade` | `prioridade` (obrigatória: a coluna é `NOT NULL` com 4 valores) | troca a prioridade |
| `comentar` | `texto` (até 2000) | comentário com autor nulo e o texto `(Automação: <regra>) …`, no padrão do comentário importado sem par |
| `mover_lista` | `listaId` | muda a lista principal, como o mover da tela; o status fica se vale no destino, senão o primeiro do mesmo grupo, senão o primeiro do destino |
| `por_tag` / `tirar_tag` | `tagId` | põe ou tira a tag |
| `avisar_sistema` | (já existe) | aviso na Central |

**Quem faz e a fonte:**
- A ação roda com o contexto marcado por `gatilho.PorRegra` (já é assim no `rodar`).
- O `fonteDe` do módulo `tarefa` passa a receber o `ctx`. Com a marca `eventos.CausadoPorRegra(ctx)`, ele devolve `automacao`, e então o histórico e o evento saem com `fonte=automacao` (pendência da E1).
- A ação usa uma identidade de sistema do tenant, com o papel de admin e sem usuário, pelas mesmas funções de escrita da tela. Não se cria um caminho paralelo que pule as regras do módulo. As rotas de automação são só de admin.

**Validação e execução:**
- Ao salvar, os ids (`statusId`, `usuarioIds`, `listaId`, `tagId`) são conferidos no tenant (422 com o campo).
- Na execução, um alvo que não vale mais para a tarefa deixa a ação `pulada` com motivo e frase: status de outro conjunto, pessoa fora da equipe, lista apagada, tag de outro espaço.
- Uma ação de tarefa em regra de conversa continua recusada ao salvar, e vice-versa.

**Contrato:**
- `AcaoAutomacao.tipo` ganha os 7 tipos novos.
- A config ganha campos opcionais por tipo, sem `default:`.
- Nenhuma rota nova.

**Testes:**
- cada ação muda a tarefa e grava o histórico com `fonte=automacao`;
- o evento que ela publica não dispara regra: "status mudou → mudar status" não entra em laço, e há um teste de ponta a ponta da escrita real até a execução (pendência da E1);
- ação pulada com tarefa apagada e com alvo inválido;
- id de outro tenant dá 422 ao salvar;
- ação de conversa em regra de tarefa é recusada;
- as suítes da 018, da E0 e da E1 seguem verdes.

## 055-F — formulários, contrato e dados fixados (corte F1)

O corte F1 cobre os itens 42 a 46 com o essencial para trocar o formulário do ClickUp. Ficam para a F2: perguntas
de Arquivo, Assinatura e Pessoas; várias páginas; capa e tema; captcha de terceiro; esconder a marca. Os templates
são dados do front (Pedido, Triagem de demanda, Feedback, Solicitação interna), sem tabela.

**Banco** (migration `0142_clicknm_formularios.sql`):
- `formularios`:
  - `id`, `tenant_id`, `lista_id` (FK composta; formulário é de uma lista) e `nome` (1–120);
  - `descricao` (até 2000), `perguntas jsonb` e `config jsonb`;
  - `token` (32 bytes aleatórios em base64url, único) e `publicado_em` (nulo = despublicado; **nasce nulo**);
  - `criado_por`, `criado_em`, `atualizado_em` e `apagado_em`.
- `formularios_envios`:
  - `id`, `tenant_id`, `formulario_id`, `tarefa_id` (FK composta, `ON DELETE SET NULL`);
  - `ip_hash` (sha256 do IP com sal do tenant; o IP puro não é gravado) e `criado_em`;
  - índice `(formulario_id, ip_hash, criado_em)` para o limite.
- `tarefas.origem` ganha `formulario` (CHECK novo NOT VALID + VALIDATE, como a 0138).

**Perguntas** (`perguntas[]`, até 50): `{id, tipo, titulo (1–200), ajuda?, obrigatoria, opcoes?[], destino?, mostrarSe?}`.
- **Tipos:** `texto_curto`, `texto_longo`, `data`, `escolha_unica`, `varias_escolhas`, `numero`, `email`, `telefone`,
  `informacao` (bloco sem resposta).
- **`destino`:** pode ser `nome`, `descricao`, `prazo`, `prioridade`, `campo:<campoId>` (campo personalizado da lista, de
  tipo compatível) ou nada (a resposta só vai para a descrição).
  - Só uma pergunta pode ir para `nome`, e ela é obrigatória.
  - Sem pergunta em `nome`, a tarefa se chama "<nome do formulário> — envio".
- **`mostrarSe`:** `{perguntaId, igual: valor}` sobre uma pergunta anterior de escolha. A pergunta escondida não é
  exigida e é descartada no servidor.

**Config:**
- `{responsavelIds[], tipoId?, statusId?, respostasNaDescricao, textoBotao (até 40), mensagemFinal (até 500),
  redirecionarPara? (https), permitirReenviar}`.
- Os ids são conferidos no tenant e na lista ao salvar (422 com o campo).

**Rotas:**
- **Gestor** (`x-tenant: sessao`; criar, editar, publicar e apagar só para gestor/admin, ler para a equipe):
  - `GET/POST /v1/clicknm/listas/{id}/formularios`;
  - `GET/PATCH/DELETE /v1/clicknm/formularios/{id}`;
  - `POST /v1/clicknm/formularios/{id}/publicar` e `/despublicar`;
  - `POST /v1/clicknm/formularios/{id}/novo-token` (o link antigo para na hora).
- **Públicas** (`x-tenant: token-url`, sem sessão):
  - `GET /v1/publico/formulario/{token}`:
    - devolve só nome, descrição, perguntas (sem `destino`) e textos;
    - despublicado ou apagado dá **404**, igual a token inexistente;
    - nunca devolve ids de tenant, lista ou pessoa.
  - `POST /v1/publico/formulario/{token}`:
    - valida as respostas contra as perguntas (422 com o `id` da pergunta);
    - cria a tarefa na lista com `origem=formulario` e `fonte=formulario`, numa transação, e grava o envio;
    - o evento `tarefa.criada.v1` dispara as automações (E1);
    - limite de 10 envios por IP a cada 10 min por formulário, mais o `x-limites` da rota (429);
    - campo-isca (`nm_hp_x`) preenchido devolve 201 falso, sem criar nada;
    - corpo até 64 KB.

**Front:**
- Na visualização da lista, um botão "Formulários" (gestor) abre a lista dos formulários da lista.
- O editor tem as abas **Montar** (perguntas, tipo, destino e `mostrarSe`), **Configurar** e **Pré-visualizar**.
- Ações: publicar, despublicar, copiar link e gerar link novo.
- A página pública é `/f/$token`, fora do app e sem login: uma página, mobile primeiro, com a mensagem final ou o
  redirecionamento.

**Testes:**
- despublicado dá 404 e publicar abre;
- envio cria tarefa com campos, responsável e fonte, e dispara a automação;
- `mostrarSe` respeitado no servidor;
- isca e limite;
- tenant B não vê nem mexe no A, e o token de um tenant não cria tarefa no outro;
- a resposta pública não vaza ids;
- XSS: texto da pergunta e da resposta só como texto;
- migration Up/Down/Up.

## 055-E3 — catálogo e construtor de regras, fixados

Em cima da E2 (#371). Com esta parte, a pessoa monta pela tela as regras de tarefa que o motor já roda. Também
fecha o item "o catálogo vem do Go": um gatilho, condição ou ação nova aparece na tela sem mexer no front.

**Rota nova** `GET /v1/automacoes/catalogo` (`x-papel: admin`, `x-agente: nao` com o motivo da decisão de
05/11/2026). O JSON é montado dos registros do Go, sem lista à mão:

```
{ gatilhos: [{ chave, rotulo, alvo, condicoes: [campo...] }],
  condicoes: [{ campo, rotulo, alvo, operadores: [op...], valor: texto|numero|status|pessoa|tag|prioridade|tipo|fonte|grupo|nenhum }],
  acoes: [{ tipo, rotulo, alvo, campos: [{ nome, tipo: texto|status|pessoas|prioridade|lista|tag|modo, obrigatorio }] }],
  fontes: [{ chave, rotulo, padrao }] }
```

- Um teste garante que o catálogo lista exatamente os registros do Go (gatilho, campo de condição e ação). Esse
  teste substitui a comparação à mão com o enum.
- Para isso, o registro de ações e o de condições ganham os rótulos e o tipo do valor, no pacote do motor, ao lado
  das definições. As frases ficam no Go, como as frases dos motivos.

**Front** (`web/src/features/automacoes/`):
- **Alvo:** escolher "Conversa" ou "Tarefa" ao criar a regra. O alvo não muda depois de salvo. A lista de regras
  mostra o alvo e, na de tarefa, o nó.
- **Escopo (tarefa):**
  - nó, escolhido na árvore do ClickNM (espaço, pasta ou lista; dados de `GET /v1/clicknm/arvore`);
  - "Aplica a" tarefas, subtarefas ou ambas;
  - fontes por marcação, já com o padrão do catálogo.
- **Gatilho, condições e ações vêm do catálogo:**
  - condições em grupos "ou", combinados em "e". Até 15 condições somando os grupos; o limite e a numeração do erro
    contam os grupos (pendência da E0);
  - seletor do valor pelo tipo:
    - status do nó, pessoas da equipe e tags do espaço vêm das rotas do ClickNM que já existem;
    - prioridade, tipo, fonte e grupo vêm de lista fechada;
    - "nos próximos N dias" é um número.
  - ações com os campos do catálogo, até 6 na tarefa e 10 na conversa.
  - O editor de conversa continua igual para a pessoa, com uma mudança consciente da 018 item 6 (decisão da
    orquestradora no QA da E3): em etiquetas, a tela passa a oferecer os operadores que o motor já aceita e roda
    (`e` "tem a etiqueta", `nao_e` "não tem a etiqueta", `contem`; `condicoes.go`, `casaEtiquetas`), e não só `e`.
  - Status e tag saem do nó: com "Todos os espaços", o seletor dá lugar ao aviso "Escolha um espaço, pasta ou lista
    para usar status ou tags" e a regra não salva. Trocar o nó limpa o status e a tag já escolhidos.
  - `definir_responsavel` em adicionar ou remover exige ao menos uma pessoa; no substituir, a lista vazia tira todos.
- **Atividade:** a execução de tarefa mostra a tarefa e abre o painel dela (`/clicknm/tarefas/$id`).
- **ClickNM:** na barra da árvore, só para o gestor, um item "Automações" que leva a `/automacoes?alvo=tarefa`.

**Testes:**
- catálogo igual aos registros do Go, e `TestGatilhosDoContratoTemMotor` verde;
- o mock do front é o golden `web/src/features/automacoes/mocks/catalogo.json`: `TestCatalogoIgualAoGoldenDoFront`
  falha se ele divergir de `MontarCatalogo()`, e `ATUALIZA_GOLDEN=1` regrava;
- o vitest monta uma regra de tarefa de ponta a ponta com o catálogo mockado: nó, condição com grupo "ou",
  ação `mudar_status`, e o corpo enviado confere com o contrato;
- abrir uma regra de conversa existente e salvar sem mudar manda o mesmo corpo;
- Atividade com execução de tarefa.

## 055-H — metas, contrato e dados fixados

Itens 52 a 54. Pelo A DEFINIR 3 (aprovado), as metas do ClickNM ficam **separadas** das `metas_financeiras` da 0117.

**Banco** (migration `0144_clicknm_metas.sql`):
- `metas_pastas`: `id`, `tenant_id`, `nome` (1–80), `ordem`, `criado_em`.
- `metas`:
  - `id`, `tenant_id`, `numero` (sequencial por tenant, `UNIQUE (tenant_id, numero)`, vindo de um contador por tenant com trava, sem `max()+1`), `pasta_id` (nulo = sem pasta);
  - `nome` (1–120), `descricao` (até 2000), `cor`, `prazo` (date), `privada` (bool);
  - `criado_por`, `criado_em`, `atualizado_em`, `arquivada_em`.
- `metas_donos (tenant_id, meta_id, usuario_id)`. Uma meta privada só é vista pelos donos, por quem criou e pelo admin.
- `metas_alvos`:
  - `id`, `tenant_id`, `meta_id`, `nome` (1–120), `tipo` (`numero`, `sim_nao`, `moeda`, `tarefas`) e `ordem`;
  - **número e moeda:** `inicio`, `alvo` e `atual` (numeric), `unidade` (até 20; na moeda, o código ISO, padrão BRL);
  - **sim/não:** `feito` (bool);
  - **tarefas:** `lista_id` (todas as tarefas da lista) **ou** uma lista de tarefas em `metas_alvos_tarefas`. O CHECK garante uma forma só por tipo.
- `importacoes_mapa.tipo` aceita `meta` e `meta_alvo`.

**Progresso** (calculado na leitura; o alvo Tarefas "atualiza sozinho" porque é contado na hora):
- **número e moeda:** `(atual − inicio) / (alvo − inicio)`, preso entre 0 e 1, e vale para alvo menor que o início (meta de reduzir);
- **sim/não:** 0 ou 1;
- **tarefas:** as concluídas sobre o total, contando só as que a pessoa vê; a tarefa arquivada não conta;
- **meta:** a média dos alvos; sem alvo, 0.

**Rotas** (`x-tenant: sessao`). A equipe lê e cria. Editar e apagar fica com os donos, quem criou, o gestor e o admin:
- pastas: `GET` e `POST /v1/clicknm/metas/pastas`; `PATCH` e `DELETE /v1/clicknm/metas/pastas/{id}` (apagar a pasta solta as metas);
- metas: `GET` e `POST /v1/clicknm/metas` (filtro por pasta e por arquivada); `GET`, `PATCH` e `DELETE /v1/clicknm/metas/{id}`;
- alvos: `POST /v1/clicknm/metas/{id}/alvos`; `PATCH` e `DELETE /v1/clicknm/metas/alvos/{id}`;
- `POST /v1/clicknm/metas/alvos/{id}/atualizar` para número, moeda e sim/não: grava `atual` ou `feito`, com uma nota opcional, no histórico do alvo `metas_alvos_historico`.

**Importação do ClickUp** (fase nova `metas`, depois de `tempo`):
- lê os goals e as pastas de goals, com os alvos;
- `key_results` do tipo `number`, `currency` e `boolean` vão direto;
- `automatic` (tarefas) e `list` viram o alvo Tarefas, com as tarefas ou a lista pelo mapa;
- os donos entram pelo e-mail;
- é idempotente pelo mapa;
- `metas` sai do `aindaNaoImportado`.

**Front:**
- item "Metas" na barra da árvore do ClickNM;
- tela com as pastas à esquerda e as metas em cartões com barra de progresso, número, prazo e donos;
- a meta aberta mostra os alvos com o progresso, um botão para atualizar o alvo manual e o histórico;
- formulários de meta e de alvo;
- estados de carregando, vazio e erro.

**Testes:**
- progresso de cada tipo, inclusive a meta de reduzir;
- o alvo Tarefas muda ao concluir uma tarefa;
- a privada só para os donos;
- tenant B 404;
- número sequencial concorrente sem repetir;
- importação idempotente;
- migration Up/Down/Up.

## 055-I — painéis, contrato e dados fixados (corte I1)

O corte I1 cobre os itens 55 e 56 e o essencial do 57. Ficam para a I2: o relatório agendado por e-mail (o
sistema ainda não manda e-mail; precisa de decisão de envio), os cards de sprints, metas e discussão (dependem de
J, H e de um chat), e a tela cheia com edição livre do layout. Os gráficos seguem a decisão nova **026** (SVG
próprio, sem biblioteca).

**Dados** (migration `0143_clicknm_paineis.sql`):
- `visualizacoes.tipo` aceita `painel`.
  - O painel é uma visualização presa ao nó, como Lista e Quadro.
  - Ele herda privada/protegida/fixada/padrão da 055-D.
  - Fica em `config`: `{filtroGlobal?, cards: [...]}`.
- `paineis_resumos` guarda o resumo de IA:
  - colunas `(tenant_id, visualizacao_id, texto, gerado_em, gerado_por)`, PK `(tenant_id, visualizacao_id)`;
  - o resumo é cache: um por painel, e gerar de novo substitui.

**Card** (`cards[]`, até 24): `{id, tipo, titulo (até 80), largura (1–4 colunas), filtro?, ...}`. O filtro é o
mesmo da consulta (decisão 025) e se combina em E com o `filtroGlobal`.

| Tipo | Config | Dado devolvido |
|---|---|---|
| `contador` | — | `{valor}`: tarefas que casam |
| `carga` | `por`: status, responsável, prioridade ou tag | `{serie: [{chave, rotulo, valor, cor?}]}` |
| `lista` | `ordenar`, `limite` (até 20) | as tarefas, no formato `TarefaNaLista` |
| `calculo` | `operacao` (soma, média, mínimo, máximo), `campo` (campo número ou moeda, estimativa, pontos, tempo lançado) | `{valor, unidade}` |
| `grafico` | `forma` (barras, linhas, pizza, bateria); `por` como na carga, ou `tempo` (criadas ou concluídas por dia ou semana, em até 12 períodos) | série ou séries |
| `tempo` | `por`: pessoa ou dia, na semana ou no mês | série em segundos |
| `texto` | `texto` (até 2000, só texto) | — |
| `link` | `url` (https), `rotulo` | — |
| `resumo_ia` | — | lido em `GET …/resumo` |

**Modelo simples** (item 55): ao criar um painel sem cards, ele nasce com:
- o resumo de IA;
- os contadores sem responsável, em andamento e concluídas na semana;
- a carga por status;
- as tarefas por responsável;
- vencendo e atrasadas (lista com filtro de prazo);
- a atividade recente (lista ordenada por atualização).

**Rotas** (`x-tenant: sessao`; ler para a equipe com as regras de visualização da 055-D, mexer na config pelas
rotas de visualização que já existem):
- `POST /v1/clicknm/consulta-card`:
  - entrada: `{no, filtroGlobal?, card}`; saída: o dado do card;
  - a config do painel não salva também consulta por aqui, como a consulta de tarefas;
  - a mesma base fixa (tenant, privado, arquivadas), `statement_timeout` de 5 s e limite por rota.
- `GET /v1/clicknm/visualizacoes/{id}/resumo` devolve o resumo guardado (`texto`, `geradoEm`) ou 204.
- `POST /v1/clicknm/visualizacoes/{id}/resumo` gera um novo:
  - **o que vai para a IA:** os números do modelo simples e os nomes das tarefas atrasadas (até 20), sem descrição nem comentário;
  - **limites:** teto de tokens e timeout de 30 s;
  - **sem IA:** se a IA não estiver configurada ou falhar, dá 503 com um título claro, e o card mostra "Resumo indisponível";
  - **frequência:** no máximo 1 a cada 5 min por painel (429);
  - o log leva só ids e números.

**Front:**
- "Painel" entra na escolha de tipo da barra de visualizações.
- Os cards ficam numa grade de 4 colunas, com:
  - atualizar por card e atualização sozinha a cada 60 s com a aba visível;
  - filtro global no topo;
  - adicionar, editar, mover e tirar card (só quem pode editar a visualização);
  - estados de carregando, vazio e erro por card.

**Testes:**
- cada tipo de card contra Postgres de verdade;
- a base fixa: o filtro do card não fura tenant nem privado (fuzz como o da 025);
- o modelo simples nasce;
- resumo: cache, 429, 503 sem IA (`iateste`) e o que é mandado à IA;
- tela: grade, filtro global, card com erro e gráficos com `<title>`.

## 055-D2 — Calendário, Gantt e Tabela, fixados

Itens 32 a 34, depois da importação. As três são visualizações salvas da 055-D, presas ao nó e com as mesmas opções
(privada, protegida, fixada, padrão e link), o mesmo filtro (decisão 025) e a mesma consulta, com dois acréscimos.

**Banco** (migration `0146_clicknm_visualizacoes_d2.sql`): `visualizacoes.tipo` aceita `calendario`, `gantt` e
`tabela` (CHECK novo com NOT VALID e VALIDATE; o Down apaga essas visualizações antes de voltar o CHECK). A config
ganha os campos opcionais:
- `datas: {inicio: "inicio", fim: "prazo"}`, que hoje são fixos e ficam para crescer;
- `escala` (dia, semana ou mês), no Calendário e no Gantt;
- `calculos` na Tabela: `{colunaId: soma|media|contagem}`.

**Consulta** (`POST /v1/clicknm/consulta-tarefas`, só acréscimos compatíveis):
- **`periodo` opcional** `{de, ate}` (date), na entrada.
  - Traz as tarefas cujo intervalo início–prazo toca o período.
  - Quem só tem uma das datas entra por ela.
  - Com `periodo`, o agrupamento é ignorado e a resposta vem num grupo só, até 500 tarefas.
- **`TarefaNaLista` ganha campos opcionais:** `estimativaMin`, `pontos`, `criadaEm`, `atualizadaEm` (pendência da D) e
  `bloqueadaPor[]` (ids das tarefas de que ela depende, só as visíveis), este último só quando a consulta pede `comDependencias`.
- **Cálculo por coluna da Tabela:** usa a `consulta-card` da 055-I (card `calculo` ou `contador` com o mesmo filtro),
  para valer sobre todas as tarefas e não só a página.

**Front:**
- **Calendário:**
  - mês, semana e dia;
  - a tarefa aparece no prazo; com início, aparece como faixa de vários dias;
  - arrastar muda as datas pelo `PATCH` da tarefa (prazo, e início junto se houver, mantendo a duração);
  - clicar abre o painel da tarefa;
  - "sem data" fica numa lista ao lado.
- **Gantt:**
  - uma linha por tarefa com a barra do início ao prazo; com uma data só, aparece como marco;
  - escala dia, semana ou mês, com a linha de hoje;
  - fim de semana e feriado nacional sombreados (`plataforma/calendario`, exposto ao front pela lista de feriados do
    ano, se já houver rota; senão, só o fim de semana, e o feriado vira pendência);
  - setas de dependência (`bloqueadaPor`);
  - arrastar a barra muda as datas e puxar a ponta muda o prazo.
- **Tabela:**
  - planilha com numeração e as colunas da Lista;
  - edição na linha: nome, status, responsável, prioridade, prazo e campos personalizados, pelas rotas que já existem;
  - rodapé com soma, média ou contagem por coluna;
  - teclado: setas e Enter.
- O tipo novo entra na escolha de "+ Visualização".

**Testes:**
- `periodo` (intervalo que toca, só prazo, só início, sem data fica fora) e tenant/privado na base fixa;
- `bloqueadaPor` não mostra tarefa invisível;
- vitest:
  - arrastar no calendário manda o `PATCH` certo;
  - Gantt com marco e seta;
  - Tabela edita na linha e mostra o rodapé.

## 055-J — sprints, contrato e dados fixados

Itens 58 e 59. Uma sprint é uma **lista** dentro da **pasta de sprints**, por isso Lista, Quadro, Painel, campos,
automações e tempo valem nela sem nada novo. Os cards de burndown e velocidade do painel ficam para a I2.

**Banco** (migration `0145_clicknm_sprints.sql`):
- `sprints_config`:
  - PK `(tenant_id, pasta_id)`; a pasta é a de sprints, e uma pasta só tem uma config;
  - `duracao_semanas` (1–4) e `dia_inicio` (0–6, 0 = domingo; padrão segunda);
  - `modelo_nome` (até 80, padrão `Sprint {N} ({INICIO} – {FIM})`) e `medida` (`estimativa` ou `pontos`);
  - `pular_nao_uteis` (bool: o fim cai no último dia útil, por `plataforma/calendario` com fim de semana e feriado nacional);
  - `ao_fechar` (`perguntar`, `mover` ou `manter`; padrão `perguntar`) e `painel_por_sprint` (bool);
  - `criado_em` e `atualizado_em`.
- `listas` ganha, só para lista de sprint:
  - `sprint_numero`, `sprint_inicio` e `sprint_fim` (date);
  - `sprint_estado` (`futura`, `atual` ou `fechada`);
  - `previsao_travada` (numeric) e `previsao_travada_em`.
- CHECKs: `sprint_inicio <= sprint_fim`; as colunas de sprint são todas nulas ou todas preenchidas; e uma só `atual`
  por pasta (`UNIQUE (tenant_id, pasta_id) WHERE sprint_estado = 'atual'`).

**Regras:**
- **Ativar Sprints num espaço:**
  - cria a pasta "Sprints", a config e a primeira sprint, que vai de hoje (ou do próximo `dia_inicio`) até o fim da duração;
  - a sprint nasce `atual` e já com a próxima `futura`;
  - o nome sai do modelo, com as datas em dd/mm;
  - ativar de novo devolve a mesma pasta.
- **Job diário** (River periódico, 00:10 em São Paulo, idempotente):
  - fecha a `atual` cujo fim já passou, promove a `futura` e cria a nova `futura`;
  - **o que fazer com as tarefas abertas da que fechou:**
    - `mover`: vão para a nova atual, numa transação, com histórico e evento `tarefa.movida.v1` com `fonte=sistema`;
    - `manter`: ficam onde estão;
    - `perguntar`: abre o aviso `sprint_fechou` na Central para os gestores, com o número de abertas; a resposta vem pela rota de mover.
  - Com `painel_por_sprint`, cada sprint nova nasce com uma visualização painel do modelo simples (055-I).
- **Previsão:**
  - é a soma da medida (estimativa em minutos ou pontos) das tarefas da sprint;
  - "travar" grava o valor do momento;
  - sem trava, a previsão trava sozinha quando a sprint vira `atual`.
- **Ação de automação `mandar_para_sprint_atual`** (055-E2), com `pastaId`:
  - põe a tarefa como lista principal na sprint atual da pasta;
  - sem sprint atual, a ação é `pulada` com `sem_sprint_atual`.

**Rotas** (`x-tenant: sessao`; configurar é do gestor, ler é da equipe):
- `POST /v1/clicknm/espacos/{id}/sprints`: ativa e devolve a config e as sprints.
- `GET` e `PATCH /v1/clicknm/pastas/{id}/sprints`: a config e as sprints com número, datas, estado, previsão, total da
  medida e o que já foi concluído. A velocidade é a média do concluído nas 3 últimas fechadas.
- `POST /v1/clicknm/pastas/{id}/sprints/proxima`: cria mais uma `futura` à mão.
- `POST /v1/clicknm/listas/{id}/sprint/travar-previsao`.
- `POST /v1/clicknm/listas/{id}/sprint/mover-abertas`:
  - corpo `{lembrar: bool}`;
  - move as abertas da sprint fechada para a atual;
  - `lembrar` grava `ao_fechar=mover` (ou `manter`, com a variante `{mover:false, lembrar:true}`).

**Front:**
- No menu do espaço, "Ativar Sprints". A pasta de sprints aparece na árvore com as sprints e as datas; a atual leva a marca "Atual".
- Na visualização de uma lista de sprint, uma faixa com:
  - as datas e os dias que faltam;
  - a previsão (travada ou não) contra o concluído na medida;
  - o botão "Travar previsão".
- A configuração da pasta de sprints traz os campos da config, com prévia do nome.
- O aviso `sprint_fechou` na Central abre a escolha entre mover e manter, com "lembrar a escolha".

**Testes:**
- datas com cada duração e dia de início, com e sem dias não úteis;
- o job fecha, promove e cria, e rodar duas vezes no mesmo dia não duplica;
- `mover`, `manter` e `perguntar`;
- uma só atual por pasta, inclusive com jobs concorrentes;
- previsão travada e automática;
- a ação de automação;
- tenant B 404;
- migration Up/Down/Up.

## 055-L1 — agente do ClickNM sem IA, fixado

**Decisão do Thiago (07/11/2026):** "L sem IA hoje". Entram agora só os itens que não dependem do agente interno da
equipe, que ainda não tem spec: a cobrança (66) e a triagem por regra escrita (64, a parte "com regra, aplica").
Ficam para a spec do agente interno:
- a triagem que **propõe** com IA;
- o resumo e o relatório (65);
- criar pela conversa (67);
- a ação "acionar o agente" (68).

Todas as rotas seguem `x-agente: nao` pela decisão de 05/11.

**Cobrança (item 66).** O job diário da 045 (`tarefa.cobrar`, 8 h) passa a valer direito para as tarefas do ClickNM:
- não cobra tarefa apagada nem de lista na lixeira, arquivada, nem de status do grupo `fechado`; a escalada ao admin e as
  atrasadas que o Caco lê seguem a mesma regra;
- avisa **todos os responsáveis** da tarefa (`tarefas_responsaveis`), não só o principal, com uma cobrança por pessoa
  por tarefa por dia;
- a escalada ao admin em 24 h segue igual;
- a tarefa da 045 sem status do ClickNM continua como antes.

**Triagem por regra (item 64).** Nova ação de automação `triar` (alvo tarefa, no padrão da E2):
- config: `candidatos` (pessoas, 1 a 20), `criterio` (`menos_carga` ou `rodizio`), `prioridade` (opcional) e
  `prazoDiasUteis` (opcional, 1 a 60);
- **só preenche o que está vazio:** sem responsável, escolhe pelo critério; sem prioridade, põe a da config; sem
  prazo, põe hoje + N dias úteis (fim de semana e feriado nacional, `plataforma/calendario`);
- **`menos_carga`:** o candidato ativo com menos tarefas abertas atribuídas; no empate, o primeiro da lista;
- **`rodizio`:** o próximo depois do último que recebeu por essa regra, guardado na execução anterior da mesma regra
  (sem tabela nova; se precisar, um campo no `escopo` não serve, então guarde na própria execução);
- tudo com `fonte=automacao` e a trava de laço da E0;
- candidato fora da equipe é ignorado; sem candidato válido, a ação fica `pulada` com `sem_candidato`;
- o uso típico é a regra "tarefa criada → triar", que já se monta no construtor da E3.

**Testes:**
- cobrança não cobra apagada, arquivada ou fechada, e avisa cada responsável uma vez por dia;
- triar com `menos_carga` e com `rodizio`, sem mexer no que já está preenchido;
- prazo em dias úteis;
- `sem_candidato`;
- a tarefa criada pelo formulário (fonte `formulario`) é triada pela regra;
- catálogo golden atualizado.

**Decisões da implementação (07/11/2026, menor caminho certo):**
- O aviso da Central é do escritório e único por tarefa aberta (`uq_avisos_aberto`), sem destinatário. A cobrança segue
  com a marca `cobrada_em` por tarefa e o aviso nomeia todos os responsáveis ("Responsáveis: A, B."), o que dá uma
  cobrança por pessoa por tarefa por dia sem marca nova. A tarefa apagada já não existe (o apagar é `DELETE`).
- A prioridade é `NOT NULL DEFAULT 'media'`: o `triar` trata `media` como "sem prioridade" só sem linha `prioridade` no
  `tarefas_historico`; a média escolhida ao criar (o corpo mandou `prioridade`, ou a pergunta de destino `prioridade` do
  formulário foi respondida) grava essa linha, e não é trocada. `prazoDiasUteis` 0 é 422.
- O prazo do `triar` vai sem hora (`prazoComHora = false`), às 23:59 de São Paulo do dia útil.
- O rodízio guarda o escolhido em `escolhidoId` na ação gravada da execução (`execucoes_automacao.acoes`).

## 055-A2 — contrato e dados fixados (orquestradora, 08/11/2026)

A parte que a A1 deixou de fora: itens **2** (funções ligáveis), **8** (arquivar, apagar, lixeira) e **9** (duplicar,
salvar como template) do espaço, pasta e lista. Entram também os três pontos que ficaram esperando a A2:
**"Reagendar dependentes"** (item 13, função nova, nasce desligada), o toggle dos avisos **"incompleta"** (item 11) e
**"dependência"** (item 13) — hoje sempre ligados, viram função — e o job de **limpar a lixeira** depois de 30 dias
(A DEFINIR 6), que também purga os `campos` apagados que a 055-C deixou esperando (`campos.apagado_em`).
**Fora da A2:** o limite de tarefas em andamento (item 23) já saiu resolvido na 055-D como campo opcional do status
(`limite_andamento` nulo = sem limite), sem precisar de função ligável.

### Funções ligáveis (item 2)

**Catálogo fixo em Go** (como o catálogo de tipos de campo da 055-C e de ações da E3; sem tabela, com teste golden):
`{ chave, nome, nasceLigada, dependeDe[] }`.

| chave | nome | nasce | depende de |
|---|---|---|---|
| `prioridade` | Prioridade | ligada | — |
| `tags` | Tags | ligada | — |
| `multiplos_responsaveis` | Vários responsáveis | ligada | — |
| `subtarefas_aninhadas` | Subtarefas aninhadas | ligada | — |
| `tempo` | Controle de tempo | ligada | — |
| `estimativa` | Estimativa | ligada | — |
| `pontos_sprint` | Pontos de sprint | ligada | — |
| `sprints` | Sprints | ligada | `estimativa` |
| `tempo_em_status` | Tempo em status | ligada | — |
| `aviso_incompleta` | Aviso de subtarefa incompleta | ligada | — |
| `aviso_dependencia` | Aviso de dependência aberta | ligada | — |
| `reagendar_dependentes` | Reagendar dependentes | **desligada** | — |

- **Dono:** espaço, pasta ou lista (`CHECK num_nonnulls = 1`, igual ao `status_tarefa`). **Herança** igual à de status:
  lista própria → pasta própria → espaço; ausência de linha em qualquer nó usa o valor do nó acima, e no espaço usa o
  `nasceLigada` do catálogo quando também não há linha.
- **Dependência declarada:** ligar uma função que depende de outra desligada liga a outra junto (`ligouTambem[]` na
  resposta); desligar uma função de que outra ligada depende desliga a dependente junto (`desligouTambem[]`). Sem 422:
  o PUT sempre resolve para um estado consistente, como o mapa de status da A1.
- **O que o desligar muda de fato** (as únicas com comportamento no back; as outras são só exibição na tela, o dado
  continua existindo e a API continua aceitando, para não quebrar automação nem histórico):
  - `aviso_incompleta` desligada na lista da tarefa pai → fechar com subtarefa aberta não devolve mais
    `avisos: ["subtarefas_abertas"]` (fecha direto, como hoje sem a A2).
  - `aviso_dependencia` desligada na lista da tarefa → fechar tarefa que espera por outra aberta não devolve mais
    `avisos: ["dependencia_aberta"]`.
  - `reagendar_dependentes` **ligada** na lista da tarefa que teve o prazo mudado → tarefas que esperam por ela
    (`tarefas_dependencias.espera_por_id`) têm o prazo deslocado pelo mesmo tanto de dias úteis (pula fim de semana e
    feriado nacional, `plataforma/calendario`, igual ao `prazoDiasUteis` da L1), numa linha de histórico
    `campo = "prazo"`, `fonte = "sistema"`, e publica `tarefa.atualizada.v1` de cada uma. Tarefa sem prazo não desloca.
    O início,
    se houver, anda junto e nunca passa do prazo. Desligada (o padrão), nada muda — é o comportamento de hoje.
- **Rotas** (`x-papel: gestor`, `x-agente: nao`, mesmo motivo da A1): `GET` e `PUT /v1/clicknm/{espacos|pastas|listas}/{id}/funcoes`.
  `PUT` recebe `{ chave: bool }` parcial (só o que muda) e devolve o mapa resolvido inteiro
  `{ chave: { ligada, herdada: bool } }` + `ligouTambem[]`/`desligouTambem[]`.

### Arquivar, apagar e lixeira (item 8, A DEFINIR 6)

- `arquivado_em` e `apagado_em` (nulos) em `espacos`, `pastas` e `listas`. **Arquivar** só esconde: a `GET arvore`
  deixa de descer no nó arquivado por padrão (`?incluirArquivados=true` traz de volta); quem já tem o link, a
  automação e a cobrança continuam enxergando o nó e as tarefas dele, como a tarefa já arquivada da 055-B.
  `PUT .../arquivar` e `PUT .../desarquivar`.
- **Apagar** (`DELETE /v1/clicknm/{espacos|pastas|listas}/{id}`) é sempre soft (grava `apagado_em`, nunca `DROP`):
  vazio (sem pastas/listas dentro) apaga direto; com conteúdo pede `?confirmar=true` (sem isso, 409 com a contagem de
  pastas/listas/tarefas dentro) e apaga em cascata, tudo na mesma transação. O espaço `padrao` (da primeira execução,
  A1) nunca apaga — 422. `POST .../restaurar` desfaz (volta o próprio nó; o que estava dentro quando apagou em
  cascata volta junto, pelo mesmo `apagado_em`).
- **Lixeira:** `GET /v1/clicknm/lixeira` lista espaços, pastas, listas e campos (`campos.apagado_em`, da 055-C) com
  quando foi apagado e quantos dias faltam para a limpeza, para restaurar daqui (reusa
  `POST /v1/clicknm/campos/{id}/restaurar` que já existe). **Sem "quem apagou"** (decisão da orquestradora, 08/11/2026,
  no QA): nenhuma tabela da A2 nem a `campos` da 055-C guarda quem apagou; acrescentar isso é peça nova para outra hora.
- **Job `tarefa.purgar_lixeira`** (River, diário, idempotente): apaga de verdade (hard `DELETE`, cascade) o que está
  com `apagado_em` há mais de 30 dias, em `espacos`, `pastas`, `listas` e `campos`. Rodar de novo no mesmo dia não
  falha (não acha mais nada).

### Duplicar e salvar como template (item 9)

- `POST /v1/clicknm/{espacos|pastas|listas}/{id}/duplicar`, corpo `{ nome?, comTarefas: bool }`: copia o nó e tudo
  dentro dele (pastas e listas, status próprios ou herdados, campos do nó, funções ligadas do nó), com
  `" (cópia)"` no nome quando `nome` não vem (mesmo padrão da `DuplicarTarefa` da B). Com `comTarefas`, cada lista
  copiada leva as tarefas dela (reaproveitando `copiarTarefa`/`copiarChecklists`/`copiarSubtarefas` da B, sempre com
  checklists e subtarefas, sem perguntar de novo).
- **Salvar como template:** `POST /v1/clicknm/{espacos|pastas|listas}/{id}/salvar-como-template`, corpo `{ nome }`
  grava a estrutura do nó (pastas, listas, status, campos, funções — nunca tarefas) num `modelos_estrutura` novo
  (`id`, `nome` 1–60 único por tenant, `tipo` `espaco|pasta|lista`, `estrutura jsonb`, `criado_em`). `GET
  /v1/clicknm/modelos-estrutura?tipo=` lista para escolher; `POST .../espacos` e as rotas de criar pasta/lista da A1
  ganham `modeloEstruturaId?` opcional, que aplica a estrutura salva em vez do padrão vazio.

**Migration `0147_clicknm_funcoes_lixeira.sql`** (dono `tarefa`; `tenant_id` primeiro, FK composta, só CREATE/ALTER):
- `espacos`, `pastas`, `listas` ALTER: `arquivado_em timestamptz`, `apagado_em timestamptz`; índice parcial
  `(tenant_id, apagado_em) WHERE apagado_em IS NOT NULL` nos três, para o job da lixeira.
- `funcoes_ligadas`: `id`, `espaco_id | pasta_id | lista_id` nulos (cascade) com `CHECK (num_nonnulls(...) = 1)`,
  `chave text` (CHECK com as 12 chaves do catálogo), `ligada bool NOT NULL`, `criado_em`; `UNIQUE (tenant_id,
  espaco_id, pasta_id, lista_id, chave)`; índices por dono.
- `modelos_estrutura`: `id`, `nome` 1–60, `tipo` (`espaco|pasta|lista`), `estrutura jsonb NOT NULL`, `criado_por`,
  `criado_em`; nome único em `lower(nome)` por tenant.

**Regras de negócio que o back garante** (teste por cenário):
- Resolver função: lista → pasta → espaço → catálogo, nunca lê mais de 3 níveis.
- Cascata de dependência nos dois sentidos, numa transação só; `PUT` idempotente (mandar o mesmo valor de novo não
  grava linha nova se já é esse o valor resolvido).
- Arquivar/apagar nó privado: só quem já via o nó (membro, admin, gestor) pode arquivar/apagar/restaurar; para os
  outros, 404.
- Apagar com `confirmar=true` conta certo o que está dentro mesmo com herança de status misturada (próprio e
  herdado).
- Restaurar depois dos 30 dias → 404 (o job já apagou de verdade).
- `copiarEstrutura` não duplica `UNIQUE (tenant_id) WHERE padrao`/`WHERE entrada`: o espaço copiado nunca nasce
  padrão, a lista copiada nunca nasce `entrada`.

**Front (A2):**
- Editor do nó (A1) ganha a aba **Funções**, com a lista do catálogo, o estado herdado/próprio e o aviso de cascata
  (`ligouTambem`/`desligouTambem`) antes de confirmar.
- Menu de contexto do nó na árvore ganha: Arquivar/Desarquivar, Apagar (confirmação quando tem conteúdo), Duplicar
  (com o toggle "copiar tarefas") e Salvar como template.
- Tela **Lixeira** (link no menu do gestor): lista o que foi apagado (espaço, pasta, lista, campo), com "Restaurar" e
  os dias que faltam para a limpeza automática.
- Criar espaço/pasta/lista ganha "Começar de um template" com os templates salvos.

## 055-F2 — formulários, contrato e dados fixados (orquestradora, 08/11/2026)

O que a F1 deixou de fora: perguntas de **Arquivo**, **Assinatura** e **Pessoas**; **várias páginas**; **capa e
tema**; **captcha de terceiro** (decisão [027](../decisoes/027-captcha-turnstile.md), Cloudflare Turnstile); **esconder
a marca**. Os templates (Pedido, Triagem de demanda, Feedback, Solicitação interna) continuam sem tabela, como a F1
já tinha decidido — são dados do front.

**Sem migration:** `formularios.perguntas` e `.config` já são `jsonb` livre (validados só no Go), e os três tipos
novos reaproveitam o que já existe — `midias` avulsas (`GuardarAvulsa`, dec. 008) e `tarefas_anexos` (055-B) para
Arquivo, Assinatura e a imagem da capa; `usuarios` do tenant para Pessoas. Por isso **esta parte não tem agente-banco**
(orquestracao.md: "feature que não toca uma camada não lança o agente dela").

### Perguntas novas (item 43)

- **Arquivo** e **Assinatura:** a resposta é um arquivo (a assinatura, um PNG do canvas no front). Sempre vira um
  anexo da tarefa criada (`tarefas_anexos`, igual ao anexo da 055-B); se o `destino` for um campo personalizado do
  tipo `arquivos` (055-C), o id do anexo entra no valor dele também. Sem `opcoes`. Mime da Assinatura só `image/png`;
  do Arquivo, o que a 055-B já aceita em anexo, até 10 MB cada.
- **Pessoas:** a pergunta ganha `varias` (bool, como o campo tipo `pessoas` da 055-C); a resposta é um array de ids de
  usuários **ativos da equipe do tenant do formulário** (conferido no envio, 422 com o `id` da pergunta se algum não
  bater). `destino` pode ser `campo:<id>` de um campo tipo `pessoas`, ou nada (vai para a descrição como os nomes
  separados por vírgula).

### Envio com arquivo (substitui o corpo só-JSON da F1 para quem usa Arquivo/Assinatura)

`POST /v1/publico/formulario/{token}` passa a aceitar **também** `multipart/form-data` (o JSON puro da F1 continua
valendo para formulário sem pergunta de Arquivo/Assinatura): campo `respostas` com o mesmo JSON de sempre, e campo
`arquivos` com os arquivos enviados, na ordem que a tela manda; a resposta de uma pergunta Arquivo/Assinatura traz
`arquivoIndice` (a posição em `arquivos`) em vez de `valor`. Corpo até 10 MB (sobe do `x-limites` de 64 KB da F1, que
só cobria texto). Os anexos entram na mesma transação da tarefa criada: tarefa sem anexo nunca fica se um upload falhar.

### Várias páginas (item 43)

Cada pergunta ganha `pagina` (int, 0–9; ausente = 0, como hoje). O front mostra uma página por vez ("Continuar" /
"Voltar"), com a barra de progresso; `mostrarSe` (de uma pergunta de página anterior) continua resolvido no servidor,
igual à F1. Enviar sem responder uma pergunta obrigatória de qualquer página → 422 com o `id` dela, como hoje.

### Capa e tema (item 43)

`ConfigFormulario` ganha:
- `capa: { titulo?, subtitulo?, imagemId? }` — a imagem é uma mídia avulsa do tenant (`GuardarAvulsa`), subida pelo
  gestor em `POST /v1/clicknm/formularios/{id}/capa` (multipart, até 5 MB, só imagem) e tirada em
  `DELETE /v1/clicknm/formularios/{id}/capa`; a página pública busca em
  `GET /v1/publico/formulario/{token}/capa` (404 igual ao resto, despublicado ou sem capa).
- `tema: { corPrimaria?, corFundo? }` — hex (`^#[0-9a-f]{6}$`), ausente = tema padrão do NM.

### Captcha e esconder a marca (item 44)

- `ConfigFormulario.captchaLigado` (bool): quando `true`, o envio exige `turnstileToken` (JSON ou campo do
  multipart) e o back verifica no Turnstile (decisão 027) antes de validar as respostas; falha → 422. O limite de
  10 envios por IP a cada 10 min da F1 continua valendo antes disso (429 nem chega a gastar a verificação).
- `ConfigFormulario.escondeMarca` (bool): só tela — tira o rodapé "Feito com NM" da página pública. Sem lógica no
  back além de aceitar e devolver o campo.

**Migration:** nenhuma. **Env novo** (back): `TURNSTILE_SECRET_KEY`, opcional (só usado por formulário com
`captchaLigado`). **Env novo** (front): `VITE_TURNSTILE_SITE_KEY`, opcional pelo mesmo motivo.

**Rotas** (gestor onde já era gestor na F1; as públicas continuam `x-tenant: token-url`, sem sessão):
- `POST` e `DELETE /v1/clicknm/formularios/{id}/capa`.
- `GET /v1/publico/formulario/{token}/capa`.
- `GET /v1/publico/formulario/{token}` e `POST /v1/publico/formulario/{token}` (mesmas rotas da F1): schemas
  `PerguntaFormulario` e `ConfigFormulario` ganham os campos acima; o `POST` ganha a variante multipart.

**Testes** (além dos que a F1 já tinha):
- Arquivo e Assinatura criam o anexo na tarefa, e no campo tipo `arquivos` quando há destino;
- Pessoas confere contra a equipe do tenant certo (id de outro tenant ou inativo → 422);
- várias páginas: `mostrarSe` entre páginas, obrigatória de página 2 sem resposta → 422;
- capa: subir, trocar, apagar, 404 pelo token sem capa e com formulário despublicado;
- captcha: sem token → 422; token inválido (mock do Turnstile) → 422; `captchaLigado=false` não exige nada;
- `escondeMarca` chega na resposta pública;
- migration: nenhuma (nada a testar de Up/Down).

**Front (F2):**
- Editor: a aba **Montar** ganha Arquivo, Assinatura (com o campo de desenhar a assinatura, exportado como PNG) e
  Pessoas (escolher da equipe); o seletor de página agrupa as perguntas e deixa arrastar entre páginas.
- A aba **Configurar** ganha a capa (subir/trocar/apagar imagem, título e subtítulo), o tema (duas cores) e os
  toggles de captcha e esconder a marca.
- A página pública (`/f/$token`) mostra a capa quando houver, segue o tema, pagina pelo "Continuar"/"Voltar" com
  barra de progresso, mostra o widget do Turnstile quando `captchaLigado`, tem o campo de assinatura (canvas) e o de
  arquivo (upload), e tira o rodapé da marca quando `escondeMarca`.
- Os 5 templates do item 42 (Pedido, Triagem de demanda, Feedback, Solicitação interna, Candidato) nascem como dados
  do front (array de `perguntas`/`config` prontos), sem rota: "Começar de um template" no criar formulário.

## 055-I2 — painéis, contrato e dados fixados (orquestradora, 08/11/2026)

O que a I1 deixou de fora (item 57): os cards de **sprints**, **metas** e **discussão** (dependiam de J, H e de um
chat — as três já estão na main) e a **tela cheia com edição livre do layout**. **Fica fora desta entrega: o
relatório agendado por e-mail** — o sistema não manda e-mail e o provedor é decisão do Thiago (AGENTS.md, princípio
7: peça nova de infra); a rota e a config de agendamento entram quando ele decidir.

### Cards novos (item 56)

- **`sprint`:** `{pastaId, modo: burndown|velocidade}`. `pastaId` tem que ser uma pasta de sprints (`sprints_config`),
  senão 422. Lê a mesma config e sprints que `GET /v1/clicknm/pastas/{id}/sprints` (055-J) já devolve — sem query
  nova. `burndown`: uma linha por sprint (`numero`, `nome`, `estado`, `total`, `concluido`, `previsao`).
  `velocidade`: o número já calculado (`SprintsDaPasta.velocidade`).
- **`metas`:** `{metaIds}` (1 a 10, escolhidas na tela, como a 055-H não é presa a nó). Meta privada que a pessoa não
  vê fica de fora da lista (nunca 422 por isso — poderia mudar quem vê o card sem ele saber). Devolve
  `{id, numero, nome, cor?, progresso, prazo?}` de cada uma, na ordem pedida.
- **`discussao`:** sem config. Não é um card de leitura pelo `consulta-card` (como o `resumo_ia` já não é) — é uma
  conversa anexada ao painel, com rotas próprias (abaixo). No máximo um card `discussao` por painel (422 no
  segundo).

### Tela cheia com edição livre do layout (item 57, padrão proposto)

Não é posicionamento livre em pixels: continua a grade de 4 colunas da I1 (`largura`, 1 a 4, e o "mover" que já
existe). O que entra:
- **`altura`** (1 a 3 linhas) em todo card, com o mesmo default de hoje (1) para os já salvos.
- Uma **tela cheia só de editar** (rota própria, fora do painel normal): a mesma grade, sem os dados dos cards
  (só título e tipo, para não gastar a consulta de cada um enquanto edita), com adicionar, mover, redimensionar
  (largura e altura) e tirar — tudo que a I1 já tinha, reunido numa tela sem as distrações da visualização normal.

### Discussão do painel

**Migration `0148_clicknm_discussao_painel.sql`** (dono `tarefa`; `tenant_id` primeiro, FK composta):
- `visualizacoes_comentarios`: `id`, `visualizacao_id` (FK composta para `visualizacoes`, cascade), `autor_id`
  (`SET NULL`), `texto` 1–10000, `mencionados uuid[] NOT NULL DEFAULT '{}'`, `editado_em`, `criado_em`; índice
  `(tenant_id, visualizacao_id, criado_em)`. Sem resposta em thread, sem reação, sem anexo — é a conversa do
  painel, não a da tarefa (055-B); se precisar de mais, cresce depois.

**Rotas** (`x-papel` atendente para ler e comentar, como o resto do painel; `x-agente: nao`, mesmo motivo da A1):
- `GET /v1/clicknm/visualizacoes/{id}/comentarios` (até 50, do mais novo para o mais velho, cursor `antesDe`).
- `POST /v1/clicknm/visualizacoes/{id}/comentarios` (`{texto, mencionados?}`): mencionado que é da equipe abre
  aviso na Central (013), igual ao comentário da tarefa.
- `PATCH` e `DELETE /v1/clicknm/comentarios-painel/{id}`: só o autor edita ou apaga.

**Regras de negócio que o back garante** (teste por cenário):
- Card `sprint` com `pastaId` que não é de sprints, ou de outro tenant, ou de espaço privado sem acesso → 422/404
  como as outras rotas de nó.
- Card `metas` nunca dá 422 por meta privada fora de alcance: só sai da lista.
- Segundo card `discussao` no mesmo painel → 422 `cards[n]`.
- Comentário: mencionados conferidos contra a equipe do tenant; editar/apagar de outro autor → 404 (mesma regra de
  "não é seu" da A1); `antesDe` sem repetir comentário já visto.
- `altura` fora de 1–3 → 422 `cards[n].altura`; card antigo sem `altura` lê como 1.

**Front (I2):**
- Card de sprint (burndown em linhas, SVG próprio como a 026) e velocidade (número).
- Card de metas: barra de progresso por meta, com a cor dela.
- Card de discussão: lista de comentários com `@menção` (como o chat, 041) e o campo de escrever, sem resposta em
  thread.
- A tela cheia de editar: rota própria, grade com título/tipo dos cards, redimensionar nos dois eixos, mover,
  adicionar, tirar; "Sair" volta para o painel com os dados.
