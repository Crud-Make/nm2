# 033 — Migração do NM ONE: Audiências (`/audiencias` e `/audiencias/:id`)

- **Status:** aprovada pelo Thiago em 30/10/2026 (aceitas as propostas padrão de todos os A DEFINIR).
- **Base:** decisão 015 (NM ONE vira o front), 005 (front), 003 (dados), 008 (mídia), 007 (ação da tela é ferramenta do agente); spec 026 (processos), spec 030 (primeiro módulo), spec 031 (Controladoria, rascunho: dona da tabela `clientes`), spec 032 (menu).
- **Raspagem:** `docs/produto/raspagem/audiencias.md`, gerada por `scripts/raspa-nm-one.py` sobre o NM ONE `5fc32e5` (29/10/2026).
- Caminhos `src/...` e `supabase/...` abaixo são do repositório do NM ONE. Só a regra entra; nada é copiado.

## Definição do dono

Só frases já registradas (decisão 015 e spec 030). O resto fica `A DEFINIR`.

- **Quem usa:** o escritório (Pedro e a equipe, que usam o NM ONE hoje) — spec 030.
- **Por quê:** "o objetivo é migrar esse sistema todo e sobrepor o que nós fizemos do agente lá; a diferença lá é que o sistema tá todo vibe codado" (Thiago, 29/10/2026, decisão 015).
- **A ideia:** a tela do NM ONE, igual, falando com o NM 2.0 em vez do Supabase (spec 030).
- **O que a pessoa vê:** a mesma tela de hoje. Nada de layout, texto ou fluxo muda (spec 030).
- **Ordem dos módulos:** "na ordem que o Thiago escolher pelo `INDICE.md`" (decisão 015). **A DEFINIR:** Audiências vem logo depois da Controladoria? Proposta: sim, porque precisa da tabela `clientes` da 031.

## O módulo em 5 linhas

1. `/audiencias` é o centro de preparação: lista (agrupada por dia) ou mês, números do topo, filtros e a próxima audiência em destaque.
2. Cada audiência tem cliente (obrigatório), processo (opcional ou número digitado), tipo (8), data e hora, local ou link, advogado e colaborador de preparação.
3. Ao cadastrar, nasce o barema de preparação, montado pelo tipo e pela posição do cliente; o semáforo e o % de preparo são calculados dele e das testemunhas, nunca guardados.
4. O detalhe tem 6 abas: Preparação (barema), Testemunhas (ficha, status, histórico de contatos), Acordo (margem), Documentos (rol de testemunhas), Análise & IA (só placeholders) e Pós-Audiência.
5. "Importar pauta" só guarda o PDF do tribunal; a leitura automática não existe lá.

## Tamanho (raspagem)

- **Front:** 38 arquivos, 5.821 linhas, 5 acima de 250 (`useAudiencias.ts` 517, `EventModal.tsx` 396, `useProducaoJuridica.ts` 379, `AudienciasPage.tsx` 271, `useLeads.ts` 257). Do módulo mesmo: as 2 páginas, 13 componentes em `components/audiencias/` e 2 hooks (`useAudiencias`, `useTestemunhas`), ~3.100 linhas.
- **Tabelas:** 24; do módulo, 5 (`audiencias`, `audiencia_barema_itens`, `audiencia_testemunhas`, `audiencia_testemunha_contatos`, `pautas_audiencia`). O resto é de outro módulo (clientes, processos, tarefas, produção, leads, agenda, `profiles`).
- **RPC:** 0. **Edge functions:** 0. **Storage:** 1 bucket do módulo (`pautas-audiencia`). **Tempo real:** nenhum.

## Problema

Audiências só existe no NM ONE, sobre Supabase com dado mock. As políticas de RLS são `USING (true)` para qualquer autenticado (`supabase/migrations/20260728_audiencias_module.sql`, políticas de `audiencias` e `pautas_audiencia`): não há isolamento por escritório no banco. A criação grava audiência, barema e tarefa em três chamadas separadas do navegador (`src/hooks/useAudiencias.ts:223-259`): a segunda ou a terceira pode falhar e deixar audiência sem barema. A lista baixa todos os itens de barema e todas as testemunhas do escritório para contar na tela (`useAudiencias.ts:364-374`, `src/hooks/useTestemunhas.ts:109-125`). O NM 2.0 não tem audiência: a spec 026 só reconhece "audiência marcada" como tipo de leitura de movimentação.

## Divisão em partes

Cada parte é um PR de até ~400 linhas, nesta ordem (backend antes da tela, decisão 015):

| Parte | O que entra | Depende de |
|---|---|---|
| **033-A** | Audiência e barema: banco, API, `/audiencias` (lista, mês, números, filtros, nova audiência) e o cabeçalho e a aba Preparação de `/audiencias/:id` | 031-A (`clientes`), 026 |
| **033-B** | Testemunhas: ficha, status, histórico de contatos | 033-A |
| **033-C** | Acordo e Pós-Audiência | 033-A |
| **033-D** | Importar pauta (PDF), aba Documentos e aba Análise & IA (placeholders) | 033-A, anexos da 031-D (mídia) |

Ações que criam tarefa, documento de produção ou evento de agenda ficam desligadas até o módulo dono chegar (ver "Fora do escopo").

## Comportamento esperado

Padrão proposto a partir do NM ONE, com a fonte. **(novo)** marca o que lá não existia.

### 033-A. Audiência, lista e barema

1. **Tipos** são 8 fixos: Conciliação, Mediação, Instrução e Julgamento, Una, Inicial, Justificação, Custódia, Outras (`useAudiencias.ts:5-14`).
2. **Status:** agendada, realizada, cancelada, redesignada (`AudienciaDetailPage.tsx:125`). O antigo "adiada" aparece como "Redesignada" (`useAudiencias.ts:20-26`); no NM 2.0 não existe "adiada" (não há dado a migrar).
3. **Nova audiência:** cliente, tipo, data e hora obrigatórios, com as mensagens "Selecione o cliente", "Selecione o tipo de audiência", "Preencha data e hora" (`src/components/audiencias/NewAudienciaModal.tsx:49-51`). Escolher o processo preenche o cliente dele (`:45`). Sem processo, aceita o número digitado à mão (`useAudiencias.ts:228`; `supabase/migrations/20260809000001_audiencias_cliente_direto.sql:3-13`). Sucesso: "Audiência cadastrada! Barema de preparação montado automaticamente." (`NewAudienciaModal.tsx:69`).
4. **Barema gerado** na criação (`useAudiencias.ts:51-81`), em ordem: 7 itens gerais (Cliente ciente da audiência; Cliente orientado sobre o procedimento; Data e horário confirmados; Advogado responsável definido; Processo revisado; Documentos conferidos; Estratégia definida); réu → "Contestação protocolada"; autor → "Petição inicial protocolada"; Conciliação, Mediação e Una → 2 de conciliação; Instrução e Julgamento, Una e Justificação → 5 de testemunhas; por fim "Roteiro da audiência revisado".
5. **(novo) Tudo numa transação:** audiência e barema nascem juntos ou nada nasce. Repetir com o mesmo `Idempotency-Key` devolve a mesma audiência.
6. **Posição do cliente** (autor, réu, outro) vem do processo ligado (`useAudiencias.ts:177`; `20260728_audiencias_module.sql`, `posicao_cliente` em `processos`). Sem processo, o barema sai sem o item de posição.
7. **Barema na aba Preparação:** grupos Geral, Conciliação, Testemunhas, nessa ordem (`BaremaChecklist.tsx:12-18`); marcar concluído grava quem e quando, desmarcar limpa os dois (`useAudiencias.ts:381-385`); observação por item; adicionar item vai para o fim do grupo Geral (`:400-403`); remover item.
8. **% de preparo** = concluídos ÷ total, arredondado; barema vazio = 0% (`useAudiencias.ts:472-475`).
9. **Semáforo**, calculado e nunca guardado (`useAudiencias.ts:498-516`), nesta ordem: realizada → verde "Realizada"; cancelada → cinza; redesignada → cinza "Redesignada"; 100% e nenhuma testemunha pendente → verde "Preparação concluída"; faltam ≤ 2 dias → vermelho "Urgente"; ≤ 5 dias e < 60% → laranja "Atenção"; testemunha pendente ou < 40% → amarelo "Aguardando informações"; senão azul "Em preparação". Testemunha pendente = nem confirmada nem "não poderá comparecer" (`useTestemunhas.ts:119-120`).
10. **Números do topo** (`AudienciasPage.tsx:97-105`), sobre as agendadas de hoje em diante: hoje; em preparação (azul, amarelo, laranja); com pendências (< 100%); sem cliente confirmado (item "Cliente ciente da audiência" pendente, `:80`); com testemunhas pendentes; preparação concluída.
11. **Filtros** por tipo, status, advogado, "só próximas" (ligado por padrão), "só com pendências" e busca (`AudienciasPage.tsx:68-73`, `:112-125`); lista agrupada por dia e vista de mês com um ponto por audiência na cor do semáforo (`AudienciaMonthView.tsx:28`, `:97`).
12. **Detalhe:** status, advogado e colaborador mudam ao escolher; data, hora, local e link só com "Salvar" ("Dados atualizados!", `AudienciaDetailPage.tsx:64-67`, `:175`).
13. **(novo) Isolamento:** **dado** dois escritórios, **quando** o A lista ou abre, **então** nunca vê audiência, testemunha ou pauta do B; id de outro escritório → 404 igual ao inexistente.
14. **Estados:** carregando, vazio, erro e com dados nas duas telas; audiência não encontrada mostra a tela de hoje (`AudienciaDetailPage.tsx:74`).

### 033-B. Testemunhas

15. **Ficha:** nome obrigatório ("Informe o nome da testemunha", `NewTestemunhaModal.tsx:59`); CPF, telefone, endereço, e-mail, relação com o cliente, o que conhece, disponibilidade, forma (presencial, videochamada, outro), observações (`20260809000000_audiencias_centro_preparacao.sql`, `audiencia_testemunhas`).
16. **Status** em 5: não contatada (padrão), contatada, aguardando confirmação, confirmada, não poderá comparecer (`useTestemunhas.ts:4`); trocar o status redesenha semáforo e números.
17. **Histórico de contatos:** tipo (WhatsApp, ligação, presencial, e-mail, outro) e resumo obrigatório, com autor e hora (`useTestemunhas.ts:188-196`). Só se acrescenta; não se edita.
18. **Remover testemunha** pede confirmação "Remover <nome> da lista de testemunhas?" (`TestemunhaCard.tsx:46`) e apaga o histórico junto.
19. **A aba aparece para todo tipo** (lá a aba não é escondida); o barema só ganha os itens de testemunhas nos tipos do cenário 4.
20. **"Agendar orientação"** abre o modal da agenda (`TestemunhaCard.tsx:164-171`, grava em `lead_tasks`): desligado até o módulo Agenda/Tarefas chegar.

### 033-C. Acordo e Pós-Audiência

21. **Acordo:** possui proposta (sim/não/não informado), cliente autoriza negociar (idem), valor mínimo, valor máximo, observações; "Dados do acordo salvos!" (`AcordoConciliacaoCard.tsx:28-57`).
22. **(novo)** valor mínimo maior que o máximo → 422 "O valor mínimo não pode passar do máximo"; valores com 2 casas, nunca negativos.
23. **Pós-Audiência:** resultado, houve acordo, próxima providência, prazo, observações; "Registro pós-audiência salvo!" (`PosAudienciaCard.tsx:29-60`). **A DEFINIR:** salvar o pós muda o status para "realizada"? Lá o tipo aceita `status` (`useAudiencias.ts:319-327`) e a tela decide. Proposta: não muda sozinho; status só pelo seletor do cabeçalho.
24. **"Criar tarefa"** do pós (exige prazo, `PosAudienciaCard.tsx:126`) e a tarefa automática "Entrar em contato com o cliente para verificar se possui proposta de acordo…" na criação de Conciliação, Mediação e Una (`useAudiencias.ts:247-259`) são do módulo Tarefas: ver "Fora do escopo".

### 033-D. Pauta, Documentos e Análise & IA

25. **Importar pauta:** sistema obrigatório (lista de sistemas de `useProcessos`), mês de referência (padrão o atual), PDF obrigatório ("Selecione o sistema", "Anexe o PDF da pauta", `ImportarPautaModal.tsx:28-29`). Só guarda; o texto ao final avisa que a leitura automática não está ativa (`:34`, `:57`). Estado inicial "aguardando leitura".
26. **(novo)** só PDF, até o limite de upload da decisão 008; outro tipo → 422.
27. **Documentos:** lista os documentos de produção ligados à audiência; "Gerar rol de testemunhas" usa o modelo "Rol de Testemunhas" com cliente, processo, advogado e testemunhas (nome, CPF, endereço) (`DocumentosAudienciaTab.tsx:38-65`); "Criar tarefa de protocolo" (`:73-87`); assinatura eletrônica desligada "Fase 2" (`:103-105`). Gerar rol depende da spec 034 e a tarefa do módulo Tarefas: botões desligados até lá.
28. **Análise & IA:** só cartões "Fase 2", sem chamada nenhuma (`AnaliseIaTab.tsx:15-46`, `FaseDoisCard.tsx`). Entram iguais, como na 031 (cenário 22). **A DEFINIR:** `telas.md` proíbe "IA" escrito e o selo "IA" (o barema também mostra selo "IA" em item `auto_marcado`, `BaremaChecklist.tsx:94`). Proposta: tela igual (decisão 015) no rótulo da aba; o selo do item some, porque nada no NM 2.0 marca item sozinho nesta spec.

### Cenários de falha (padrão proposto)

29. **Primeira execução:** escritório sem audiência vê o estado vazio com "Nova audiência".
30. **API fora do ar ou timeout:** estado de erro com "tentar de novo"; formulário aberto mantém o que foi digitado.
31. **Sessão expirada:** volta para entrar (spec 030, cenário 3).
32. **Repetição:** criar audiência, testemunha, contato ou pauta com o mesmo `Idempotency-Key` devolve o mesmo registro; marcar item já concluído não troca quem marcou (update condicional).
33. **Dado inválido:** tipo, status, forma, categoria fora da lista → 422 com o campo; cliente ou processo de outro escritório → 422 (FK composta); data em formato errado → 422. **A DEFINIR:** aceitar audiência com data no passado? Proposta: sim (cadastro atrasado é comum), sem aviso.
34. **Falha parcial no upload da pauta:** arquivo subiu e o registro falhou → mesmo job de órfão da 031 (cenário 45).
35. **Edição simultânea:** vale a última gravação, como na 031 (cenário 46).

## Fora do escopo

- **Tarefas** (`tarefas`, `tarefa_observacoes`, `useTarefas`): tarefa automática de acordo, "Criar tarefa" do pós e "Criar tarefa de protocolo". Módulo Tarefas/Meu Painel ainda sem spec. **A DEFINIR:** quando ele chegar, a tarefa automática nasce na mesma transação da audiência? Proposta: sim, por evento interno, com o texto de `useAudiencias.ts:252`.
- **Produção Jurídica** (`producao_*`, `useProducaoJuridica`, `DocumentoEditorModal`): gerar rol e listar documentos são da spec 034; `producao_documentos.audiencia_id` entra lá.
- **Agenda** (`EventModal`, `PersonCombobox`, `lead_tasks.audiencia_id` e `testemunha_id`): o NM 2.0 tem `reunioes` (spec 006) ligadas a conversa, não a audiência. Módulo Agenda do NM ONE ainda não convertido.
- **Leads** (`leads`, `lead_messages`, `lead_status_history`, `post_sale_stages`, `useSellers`, `user_roles`, `whatsapp_instances`): alcançados só pelos imports de combobox; o NM 2.0 já tem contatos e conversas.
- **Cliente e anexos de cliente** (`clientes`, `cliente_anexos`, `NewClienteModal`): são da 031; aqui só se lê e se escolhe.
- **Edge function `ia-preparar-audiencia`** (resumo do caso e perguntas sugeridas): é chamada pelo `/dashboard` (`INDICE.md`), não por estas rotas; só lê e nada grava (`supabase/functions/ia-preparar-audiencia/index.ts:11-20`). Entra com o Meu Painel.
- **Leitura automática da pauta** e **assinatura eletrônica**: não existem no NM ONE.
- **Criar audiência a partir da leitura "audiência marcada"** da spec 026: não existe no NM ONE. **A DEFINIR:** vale como próxima spec? Proposta: sim, depois desta, com aviso na Central em vez de criar sozinho.
- Nada da raspagem cai em campanha em massa, prospecção ativa ou WhatsApp não oficial.
- Qualquer mudança visual, de texto ou de fluxo.

## Dados

Módulo dono: **audiencia** (novo). Nada a migrar: o NM ONE só tem dado mock (decisão 015). Todas com `tenant_id`, `id uuidv7()`, `UNIQUE (tenant_id, id)`, índice começando por `tenant_id`, chaves estrangeiras compostas `(tenant_id, x_id)` como na `0060`. RLS `USING (true)` vira `WHERE tenant_id = $sessao` em toda query, com o teste "tenant A não lê B" por tabela.

| Tabela NM 2.0 | Vem de (NM ONE) | Colunas e regras |
|---|---|---|
| `audiencias` | `audiencias` | `cliente_id` NOT NULL → `clientes` (031); `processo_id` nulo → `processos`; `numero_processo_manual` text; `tipo` CHECK dos 8; `data_hora` timestamptz NOT NULL; `local`, `link`; `status` CHECK dos 4, padrão `agendada`; `advogado_id`, `colaborador_id` nulos → `usuarios`; acordo: `possui_proposta_acordo`, `cliente_autoriza_negociacao` bool nulos, `valor_minimo_acordo`, `valor_maximo_acordo` numeric(14,2) CHECK ≥ 0 e mín ≤ máx, `observacoes_acordo`; pós: `resultado`, `houve_acordo`, `proxima_providencia`, `prazo_proxima_providencia` date, `observacoes_pos`; `criado_por`, `criado_em`, `atualizado_em`. Índices `(tenant_id, data_hora)`, `(tenant_id, cliente_id)`, `(tenant_id, processo_id)`, `(tenant_id, advogado_id)` |
| `itens_barema_audiencia` | `audiencia_barema_itens` | `audiencia_id` → `audiencias` ON DELETE CASCADE; `categoria` CHECK (`geral`, `conciliacao`, `testemunhas`); `rotulo`; `ordem` int; `status` CHECK (`pendente`, `concluido`); `responsavel_id`, `concluido_em`, `observacao`; CHECK `(status = 'concluido') = (concluido_em IS NOT NULL)`. Índice `(tenant_id, audiencia_id, categoria, ordem)` |
| `testemunhas_audiencia` | `audiencia_testemunhas` | `audiencia_id` CASCADE; `nome` NOT NULL; `cpf`, `telefone`, `endereco`, `email`, `relacao_com_cliente`, `o_que_conhece`, `disponibilidade`; `forma_participacao` CHECK 3 nulo; `status` CHECK 5, padrão `nao_contatada`; `observacoes`; `criado_por`. Índice `(tenant_id, audiencia_id)` |
| `contatos_testemunha` | `audiencia_testemunha_contatos` | `testemunha_id` CASCADE; `tipo` CHECK 5; `resumo` NOT NULL; `criado_por`, `criado_em`. Só INSERT. Índice `(tenant_id, testemunha_id, criado_em DESC)` |
| `pautas_audiencia` | `pautas_audiencia` | `sistema`; `mes_referencia` date (dia 1, CHECK); arquivo pelo mesmo armazenamento dos anexos da 031-D (decisão 008); `status` CHECK (`aguardando_leitura`, `processada`); `enviada_por`, `criada_em`. Índice `(tenant_id, criada_em DESC)` |

- O barema é tabela própria, não o `itens_barema` da 031: lá o item é documento do cliente; aqui é passo de preparação com categoria e responsável.
- `numero_processo_manual`: guardado como digitado. **A DEFINIR:** se for um CNJ válido de processo do escritório, liga sozinho? Proposta: sim, na criação, pelo `numero_cnj` da 026 (só número exato, como na 026 cenário 5).
- **Colunas que o processo do NM 2.0 não tem:** a tela mostra tribunal, vara, sistema e posição do cliente vindos do processo (`useAudiencias.ts:164-182`); `processos` (0021, 0060) só tem número, área e parte contrária. **A DEFINIR:** Proposta: esta spec acrescenta `posicao_cliente` (CHECK autor/réu/outro), `tribunal`, `vara`, `sistema`, todas nulas, em `processos` (dono: processo; `ALTER` sem reescrita); a edição fica com a ficha da 026.
- **Quem é cliente da audiência:** o NM ONE copia `cliente_id` do processo (`20260809000001_audiencias_cliente_direto.sql:15-19`). No NM 2.0 o processo liga a **contato** (026), e a 031 propõe manter assim. Proposta: na criação com processo, a tela sugere o cliente do contato do processo (`clientes_contatos` da 031); a audiência guarda o seu próprio `cliente_id`.
- **Corridas e consistência (decisão 003):** criar audiência + barema numa transação, com `Idempotency-Key`; marcar item por `UPDATE … WHERE status <> $novo`; ordem do item novo por `COALESCE(MAX(ordem),0)+1` dentro da mesma instrução; semáforo, % e números do topo numa query agregada só (sem query dentro de `for` e sem baixar o barema todo, como lá).
- `profiles` → `usuarios` (`0030`); nomes de advogado, colaborador e autor num join, não em N consultas (lá `namesById`, `useAudiencias.ts:154-162`).
- CPF da testemunha: texto, só para a equipe; nunca em log, evento ou resposta de ferramenta do agente.

## Contrato

Rotas novas em `contrato/openapi.yaml`, todas `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente`, `x-externos: []`, salvo nota. Toda escrita aceita `Idempotency-Key`. `x-limites`: `120/min por sessao`, lista até 50 por página, PDF até o limite da decisão 008. Edge function: nenhuma. Job River: só o de arquivo órfão da 031.

| Caso de uso | Rota | Substitui | `x-agente` | Parte |
|---|---|---|---|---|
| Listar com semáforo, % e filtros | `GET /v1/audiencias?tipo&status&advogado&proximas&pendencias&busca&de&ate&pagina` | `useAudiencias`, `useAllBaremaItens`, `useTestemunhasResumo` | `sim` (só leitura das do cliente da conversa) | A |
| Números do topo | `GET /v1/audiencias/resumo` | contas de `AudienciasPage.tsx:97-105` | `nao` | A |
| Cadastrar (com barema) | `POST /v1/audiencias` | `useCreateAudiencia` | `nao` | A |
| Ver | `GET /v1/audiencias/{id}` (com barema, testemunhas resumidas e semáforo) | `useAudiencia`, `useAudienciaBarema` | `nao` | A |
| Editar dados, status, responsáveis | `PATCH /v1/audiencias/{id}` | `useUpdateAudiencia` | `nao` | A |
| Item do barema | `POST /v1/audiencias/{id}/barema`, `PATCH`/`DELETE /v1/itens-barema-audiencia/{id}` | `useAddBaremaItem`, `useUpdateBaremaItem`, `useDeleteBaremaItem` | `sim` só no `PATCH` | A |
| Equipe para os seletores | `GET /v1/usuarios` (id, nome, papel, avatar) | `useTeamProfiles` | `nao` | A |
| Testemunhas | `GET`/`POST /v1/audiencias/{id}/testemunhas`, `PATCH`/`DELETE /v1/testemunhas/{id}` | `useTestemunhas`, `useCreate/Update/DeleteTestemunha` | `nao` | B |
| Contatos da testemunha | `GET`/`POST /v1/testemunhas/{id}/contatos` | `useTestemunhaContatos`, `useAddTestemunhaContato` | `nao` | B |
| Acordo | `PUT /v1/audiencias/{id}/acordo` | `useUpdateAcordo` | `nao` | C |
| Pós-audiência | `PUT /v1/audiencias/{id}/pos-audiencia` | `useUpdatePosAudiencia` | `nao` | C |
| Pautas | `GET /v1/pautas-audiencia` (10 mais recentes), `POST` multipart | `usePautasAudiencia`, `useUploadPauta`, bucket `pautas-audiencia` | `nao` | D |

- Cliente e processo nos seletores vêm das rotas da 031 (`GET /v1/clientes?busca`) e da 026 (`GET /v1/processos`), não de rota nova.
- `GET /v1/usuarios` não existe no contrato e a 031 também precisa dele (advogado e estagiário). Entra aqui se a 031 não trouxer antes.
- **A DEFINIR (ferramentas do agente):** Proposta: o agente de atendimento **consulta** a próxima audiência do cliente da conversa (data, hora, tipo, local ou link; nunca acordo, resultado nem testemunhas) e **marca** os itens "Cliente ciente da audiência" e "Data e horário confirmados" quando o cliente confirma no WhatsApp. Cadastrar, mudar status e mexer em acordo, só a equipe.

## Front

Em `web/src/features/audiencias/` (`api/`, `componentes/`, `index.ts`), rotas TanStack Router `/audiencias` e `/audiencias/$id`. `supabase.auth.getUser` (para achar o `profile` de quem grava) some: quem grava vem da sessão no servidor.

| NM ONE | Entra como | Quebra |
|---|---|---|
| `src/pages/AudienciasPage.tsx` (271) | rota + `numeros-do-topo`, `filtros-das-audiencias`, `lista-por-dia` | 3 arquivos < 250 |
| `src/pages/AudienciaDetailPage.tsx` (217) | rota + `cabecalho-da-audiencia` e as 6 abas | — |
| `components/audiencias/*` (13, todos < 250) | iguais, em `kebab-case` | — |
| `src/hooks/useAudiencias.ts` (517) | `api/audiencias.ts`, `api/barema.ts`, `api/pautas.ts`, `semaforo.ts` (cores e rótulos; a regra vem calculada da API) | 4 arquivos |
| `src/hooks/useTestemunhas.ts` (199) | `api/testemunhas.ts` + rótulos | — |
| `ClienteCombobox`, `ProcessoCombobox` | vêm pela `index.ts` das features `controladoria` e `processos`, juntadas na rota (decisão 005) | — |
| `EventModal`, `PersonCombobox`, `DocumentoEditorModal`, `NewClienteModal` e hooks `useTarefas`, `useProducaoJuridica`, `useLeads`, `useLeadTasks`, `useSellers`, `useClientes`, `useProcessos` | **não entram** aqui; botões que dependem deles ficam desligados com o mesmo visual | — |
| `PageHeader`, `FaixaDeNumeros`, `BotaoIcone`, `FaseDoisCard`, `gravatar` | casca comum já trazida pela 030/031 | — |

- Menu: o item "Audiências" segue a spec 032.
- Captura lado a lado com o NM ONE em cada estado, anexada a cada PR (`REGRAS-GROK.md`).

## Riscos

- **Depende da `clientes` da 031, ainda rascunho.** Se o modelo de cliente mudar, `audiencias.cliente_id` muda junto. Mitigação: 033-A só começa com a 031-A mesclada.
- **Colunas novas em `processos`** (tabela da 026, já em uso). Mitigação: só colunas nulas, `ALTER` sem reescrita, `lock_timeout` do Aplicar.
- **Abas com botão desligado** (rol, tarefas, agenda): a tela fica igual mas faz menos. Mitigação: estado desligado com o motivo no `title`, como o "Fase 2" de lá.
- **Dado pessoal de testemunha** (CPF, endereço) entre escritórios. Mitigação: teste de tenant em cada rota de testemunha.
- **Reverter:** cada parte é um PR; migration só para frente, então reverter o front e deixar as tabelas.

## Valor e medição

Tela existente, sem mudança visível (como a 030 e a 031).

- **Loop de valor:** audiência marcada → semáforo mostra o que falta → marcar item / confirmar testemunha → semáforo verde → pós-audiência registrado.
- **Hipótese:** com o semáforo calculado no servidor, a equipe vê de relance as audiências em risco sem abrir uma a uma.
- **Métrica principal:** tela igual ao NM ONE nos 4 estados, nas capturas do PR.
- **Métricas de proteção:** nenhum endpoint fora do contrato; zero chamada a Supabase; teste de tenant passando.
- **Eventos:** `audiencia_cadastrada` (tipo), `item_barema_concluido` (categoria), `testemunha_confirmada`, `pos_audiencia_registrado`; sem nome, CPF nem valor.
- **Linha de base:** primeira medição. **Comparar em:** 14 dias de uso.

## Como medir

Audiências que chegam ao dia com 100% de preparo ÷ audiências realizadas, por semana, pelos eventos acima.

## Critérios de aceitação

- Cada cenário de A a D vira teste (Go para regra, transação e tenant; Vitest + MSW na tela). O gerador do barema (cenário 4) e o semáforo (cenário 9) têm teste de tabela, um caso por regra.
- `pnpm fronteira`, `scripts/trava-front.py` e as travas do CI passam.
- Captura lado a lado com o NM ONE em cada estado, anexada a cada PR.

## A DEFINIR (resumo para o Thiago)

1. Audiências logo depois da Controladoria → **proposta:** sim.
2. Salvar o pós muda status para realizada (23) → **proposta:** não.
3. Rótulo "Análise & IA" e selo "IA" no item (28) → **proposta:** aba igual; selo some.
4. Audiência com data no passado (33) → **proposta:** aceita.
5. Tarefa automática de acordo quando Tarefas chegar → **proposta:** sim, na mesma transação.
6. Criar audiência pela leitura "audiência marcada" da 026 → **proposta:** spec própria depois, com aviso na Central.
7. Número digitado liga ao processo sozinho → **proposta:** sim, só CNJ exato.
8. Tribunal, vara, sistema e posição do cliente em `processos` → **proposta:** 4 colunas nulas nesta spec.
9. Cliente da audiência com processo → **proposta:** sugerido pelo contato do processo; a audiência guarda o seu.
10. Ferramentas do agente → **proposta:** consultar a próxima audiência do cliente e marcar "cliente ciente" e "data confirmada"; o resto só a equipe.


## Decisões de 05/11/2026 (Thiago: "segue com as propostas padrão nas decisões")

- **Agendar orientação (item 20):** vira tarefa ligada à testemunha: `tarefas.testemunha_id` (FK composta com tenant, migration nova) e `testemunhaId` no `POST /v1/tarefas`; o botão do cartão da testemunha abre a criação de tarefa já preenchida.
