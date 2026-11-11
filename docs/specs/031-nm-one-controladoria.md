# 031 — Migração do NM ONE: Controladoria (`/controladoria` e a pasta do cliente)

- **Status:** aprovada pelo Thiago em 30/10/2026 (aceitas as propostas padrão de todos os A DEFINIR).
- **Base:** decisão 015 (NM ONE vira o front), 005 (front), 003 (dados), 008 (mídia), 007 (ação da tela é ferramenta do agente); spec 026 (processos) e spec 030 (primeiro módulo).
- **Raspagem:** `docs/produto/raspagem/controladoria.md`, gerada por `scripts/raspa-nm-one.py` sobre o NM ONE `5fc32e5` (29/10/2026).
- Caminhos `src/...` e `supabase/...` abaixo são do repositório do NM ONE. Só a regra entra; nada é copiado.

## Definição do dono

Só frases já registradas (decisão 015 e spec 030). O resto fica `A DEFINIR`.

- **Quem usa:** o escritório (Pedro e a equipe, que usam o NM ONE hoje) — spec 030.
- **Por quê:** "o objetivo é migrar esse sistema todo e sobrepor o que nós fizemos do agente lá; a diferença lá é que o sistema tá todo vibe codado" (Thiago, 29/10/2026, decisão 015).
- **A ideia:** a tela do NM ONE, igual, falando com o NM 2.0 em vez do Supabase (spec 030). Primeira tela do ambiente Jurídico.
- **O que a pessoa vê:** a mesma tela de hoje. Nada de layout, texto ou fluxo muda (spec 030).
- **Ordem dos módulos:** "na ordem que o Thiago escolher pelo `INDICE.md`" (decisão 015). **A DEFINIR:** confirmar que a Controladoria é a próxima. Proposta: sim, como primeira do Jurídico.

## O módulo em 5 linhas

1. `/controladoria` é a carteira do escritório: uma pasta por cliente, com área do direito (cor e ícone), status da demanda em 6 etapas, advogado e estagiário responsáveis.
2. O topo são números que também são filtros: pastas ativas, documentos pendentes, audiência marcada, prazo fatal; mais busca, filtros por área, responsável e status, grade ou lista, 12 por página.
3. A pasta (`/controladoria/:id`) é a demanda (título, descrição, prazo estimado, urgência, campos que gravam sozinhos ao sair) e a conversa da equipe ao lado.
4. O barema é o checklist de documentos: modelos configuráveis por área copiados para a pasta; cada documento guardado (upload, scanner do celular, conversor) pode marcar o item como recebido.
5. As abas da pasta juntam o que é de outros módulos: processos, audiências, tarefas, produção jurídica, financeiro e as mensagens do WhatsApp do lead ligado.

## Tamanho (raspagem)

- **Front:** 49 arquivos, 9.816 linhas, 11 acima de 250 (as duas páginas, `DemandaDoCliente`, `ChatDaPasta`, scanner e conversor de documentos, e hooks de outros módulos). A conta do pedido (17 + 41 arquivos) separa por página; a raspagem junta sem repetir.
- **Tabelas:** 30 (destas, 6 são da Controladoria: `clientes`, `barema_templates`, `barema_template_itens`, `cliente_barema_itens`, `cliente_anexos` e o uso de `profiles`; o resto é de outro módulo).
- **RPC:** 2 (`confirmar_pagamento`, `descartar_pagamento`, ambas do financeiro).
- **Edge functions:** 0. **Storage:** 5 buckets (1 da Controladoria, `cliente-anexos`). **Tempo real:** `postgres_changes` só no chat.

## Problema

A Controladoria só existe no NM ONE, sobre Supabase com dado mock. As políticas de RLS das tabelas dela são `USING (true)` para qualquer autenticado (`supabase/migrations/20260802_controladoria.sql:34-37`, `:76-79`, `:100-102`): não há isolamento por escritório no banco, e o isolamento de arquivos depende do caminho começar pelo id da organização (`src/lib/caminhoDoArquivo.ts:1-13`). O NM 2.0 não tem a entidade "cliente" (pasta): tem `contatos`, um por canal (`back/banco/migrations/0003_cria_contatos.sql:1`).

## Divisão em partes

Cada parte é um PR de ~400 linhas, nesta ordem (backend antes da tela, decisão 015):

| Parte | O que entra | Depende de |
|---|---|---|
| **031-A** | Cliente (pasta): banco, API e a tela `/controladoria` (lista, números-filtro, filtros, nova pasta, excluir) | sessão (spec 002) |
| **031-B** | Pasta `/controladoria/:id`: cabeçalho da demanda, dados pessoais, status, ligar ao contato do WhatsApp | 031-A |
| **031-C** | Barema: modelos (Gerenciar Baremas), cópia para a pasta, marcar recebido | 031-A |
| **031-D** | Anexos: upload, renomear, abrir, excluir; "Guardar na pasta" ligado ao barema; scanner e conversor (só no navegador) | 031-C, mídia (decisão 008) |
| **031-E** | Abas de outros módulos: Processos (spec 026) e WhatsApp (conversas); as demais ficam como estado vazio até o módulo dono chegar | 031-B |

A conversa da equipe (`ChatDaPasta`) depende do módulo de chat interno, que não está convertido: ver "Fora do escopo".

## Comportamento esperado

Padrão proposto a partir do NM ONE, com a fonte. **(novo)** marca o que lá não existia.

### 031-A. Lista `/controladoria`

1. **Dado** a pessoa logada, **quando** abre `/controladoria`, **então** vê os clientes do escritório em ordem de nome (`src/hooks/useControladoria.ts:31`), 12 por página (`src/pages/ControladoriaPage.tsx:36`), em lista por padrão (`:168`).
2. **Cada linha** traz nome, área (cor e ícone fixos por área, `src/hooks/useClientes.ts:37-55`), status, advogado e estagiário, documentos "recebidos/total" e total de processos (`useControladoria.ts:84-97`).
3. **Pasta sem barema** mostra "sem barema", nunca 100% (`useControladoria.ts:9`, `ControladoriaPage.tsx:69-72`).
4. **Números do topo** (`ControladoriaPage.tsx:186-196`): total; pastas ativas = status diferente de concluído; documentos pendentes = soma dos itens pendentes; audiência marcada = cliente com audiência `agendada` em algum processo dele; prazos fatais = cliente com tarefa de prazo fatal em aberto. Clicar no número filtra a lista (`:38-40`, `:209-219`).
5. **Filtros** por área, advogado, estagiário e status, contados no selo de filtros ativos (`:203-207`); trocar filtro volta à página 1 (`:233`).
6. **Busca** sem diferença de maiúscula em nome, CPF/CNPJ, telefone, e-mail, número do contrato e palavras-chave (`:224-232`).
7. **Próxima providência** só quando a documentação está completa: "em andamento" → "Iniciar Produção Jurídica"; "pronto para protocolo" → "Protocolar"; nos outros, nada (`:63-70`).
8. **Status em 6 etapas** e 5 grupos de cor: falta documento (vermelho); em andamento e pronto para protocolo (azul); feito protocolo (amarelo); concluído (verde); acompanhar (cinza) (`src/hooks/useClientes.ts:10-35`, `src/lib/status-cliente.ts:9-75`). Status desconhecido vindo do banco aparece como "falta documento", sem quebrar a linha (`status-cliente.ts:78-80`). Pasta nova nasce em "falta documento" (`supabase/migrations/20260923_status_da_demanda.sql:30`).
9. **Áreas** são 6 fixas: Cível, Criminal, Trabalhista, Previdenciário, Administrativo, Consultoria Jurídica (`20260802_controladoria.sql:4-5`).
10. **Nova pasta:** **quando** cadastra, **então** a pasta aparece na lista na hora, sem recarregar (`useClientes.ts:173-178`: lá faltar isso fazia a equipe digitar duas vezes). Nome obrigatório.
11. **A DEFINIR:** a pasta nova recebe o barema base sozinha? O NM ONE tem `is_base` "aplica a toda pasta nova" (`20260802_controladoria.sql:20-27`), mas a cópia só acontece ao escolher o modelo (`src/hooks/useBarema.ts` `useAtribuirBarema`). Proposta: copiar o modelo base na criação, na mesma transação.
12. **Excluir pasta:** pede confirmação (`ControladoriaPage.tsx:170`) e apaga os anexos junto (`useClientes.ts:186-192`). **A DEFINIR:** apagar de vez ou arquivar. Proposta: arquivar (some da lista, fica no banco), porque a pasta tem documento de cliente e processos ligados.
13. **Estados:** carregando, vazio ("Cadastre a primeira pasta de cliente"; com filtro, "Ajuste os filtros…" e "Limpar filtros", `ControladoriaPage.tsx:426-430`), erro e com dados.
14. **Isolamento (novo):** **dado** dois escritórios, **quando** o A lista, **então** nunca vê pasta do B (lá a RLS era `true`).

### 031-B. A pasta `/controladoria/:id`

15. **Cabeçalho da demanda:** o título é escrito pela equipe; vazio, mostra o nome do cliente em cinza (`src/components/controladoria/CabecalhoDaDemanda.tsx:16-22`). Urgência em 4 níveis: Sem pressa, Normal, Alta, Urgente (`useClientes.ts:83-91`). Prazo estimado opcional.
16. **Grava ao sair do campo**, sem botão de salvar; cada informação aparece uma vez (`DemandaDoCliente.tsx:41-45`). Nome vazio não grava.
17. **Trocar o status** pelo ponto de status, na lista ou na pasta, redesenha a linha da lista (`useClientes.ts:209-216`).
18. **Dados pessoais:** nome, CPF/CNPJ, data de nascimento, telefone, e-mail, RG, estado civil, profissão, endereço, CEP, número do contrato, palavras-chave (`useClientes.ts:57-79`).
19. **Ligar ao WhatsApp:** a pasta liga a um lead/contato (`LeadCombobox`, `ClientePastaPage.tsx:70`, `:78`). No NM 2.0 liga a um `contato` existente. **A DEFINIR:** um cliente pode ter mais de um contato (WhatsApp e Instagram são contatos separados no NM 2.0)? Proposta: sim, 0..n contatos por cliente.
20. **A DEFINIR:** o CPF do cliente e o CPF do contato (spec 026, cenário 11, guardado como HMAC) são o mesmo dado? Proposta: o CPF fica no cliente; a ligação contato→cliente passa a ser o que a consulta do agente (spec 026) confere.
21. **Abas** na ordem de hoje: Visão 360º, Dados Pessoais, Anexos & Barema, Produção Jurídica, Processos, Agenda, Financeiro, WhatsApp (`ClientePastaPage.tsx:220-230`).
22. **Visão 360º:** o "Resumo Inteligente" e os cartões "Fase 2" são placeholders sem IA (`src/components/shared/FaseDoisCard.tsx:10-14`). Entram iguais, sem gerar conteúdo. Histórico recente, situação atual e próximos compromissos vêm das abas da parte E.
23. **Pasta de outro escritório ou inexistente:** 404 e a tela de "não encontrado", sem dizer qual dos dois.

### 031-C. Barema

24. **Modelos** com nome, área e tipo de demanda opcionais e itens em ordem; o admin cria, apaga e adiciona/remove itens em "Gerenciar Baremas" (`useBarema.ts` `useCreateBaremaTemplate`, `useAddTemplateItem`, `useDeleteTemplateItem`; `BaremaManagerModal.tsx`). **A DEFINIR:** só admin ou toda a equipe? Proposta: só admin (lá qualquer autenticado podia, `20260802_controladoria.sql:34-37`).
25. **Modelos iniciais (novo no NM 2.0):** todo escritório nasce com os 6 modelos e itens de `20260802_controladoria.sql:121-159` (Documentação Básica como base; Salário-Maternidade Rural; Auxílio por Incapacidade; BPC/LOAS; Aposentadoria; Ação de Alimentos).
26. **Atribuir modelo à pasta copia os itens** (retrato): editar o modelo depois não muda a pasta (`20260802_controladoria.sql:57-58`). Modelo sem item não faz nada.
27. **Atribuir o mesmo modelo duas vezes (novo):** não duplica itens (lá duplicava). `UNIQUE (tenant_id, cliente_id, modelo_id, ordem)` e `ON CONFLICT DO NOTHING`.
28. **Marcar item:** pendente ↔ recebido, guardando quem marcou e o anexo que comprova (`useBarema.ts` `useToggleBaremaItem`; `20260802_controladoria.sql:66-68`). O percentual da lista é recebidos ÷ total, arredondado (`useControladoria.ts:91`).

### 031-D. Anexos e documentos

29. **Upload:** o nome mostrado é o original; o arquivo guardado não depende de acento ou espaço (`useClienteAnexos.ts:48-51`). Origem: upload, scanner, celular ou WhatsApp (`20260802_controladoria.sql:91`).
30. **Renomear** troca só o nome mostrado; nome vazio é recusado com "O nome não pode ficar vazio" (`useClienteAnexos.ts:66-80`).
31. **Abrir** o anexo por link curto (lá 60 s, `useClienteAnexos.ts:108`). No NM 2.0, pela rota de mídia autenticada (decisão 008), não por link público.
32. **Excluir** anexo apaga o arquivo e solta o item do barema ligado (`20260802_controladoria.sql:104-105`, `ON DELETE SET NULL`). **A DEFINIR:** o item volta para "pendente"? Proposta: sim, item sem anexo não conta como recebido.
33. **Guardar na pasta:** depois de escanear ou converter, escolhe a pasta por nome ou CPF e, opcionalmente, o item pendente que o documento comprova; o item vira "recebido" com o anexo (`src/components/documentos/GuardarNaPasta.tsx:15-18`, `src/hooks/useGuardarDocumento.ts:38-60`). **(novo)** guardar e marcar numa operação só: lá eram duas chamadas e a segunda podia falhar sozinha.
34. **Scanner e conversor** rodam no navegador (Fotografar → Ajustar → Guardar, `EscanerDocumento.tsx:17-23`; limites mostrados antes, `ConversorDocumentos.tsx:18-22`). Não têm backend: só o "guardar" passa pela API.
35. **Arquivo de outro escritório (novo no banco):** nunca abre; o tenant vem da sessão, não do caminho.

### 031-E. Abas de outros módulos

36. **Processos:** os processos do cliente vêm da API da spec 026 (`GET /v1/processos` filtrado pelo cliente). O NM ONE baixa todos e filtra na tela (`ClientePastaPage.tsx:55`, `:114`); no NM 2.0 o filtro é no servidor.
37. **WhatsApp:** as mensagens do contato ligado vêm de `GET /v1/conversas` e `/mensagens` (spec 030 B), não de `lead_messages`.
38. **Audiências, Agenda/Tarefas, Produção Jurídica, Financeiro:** os módulos donos não estão convertidos. **A DEFINIR:** a aba aparece vazia ("ainda não disponível") ou fica escondida até o módulo chegar? Proposta: aparece com estado vazio, para a tela continuar igual; os números "audiência marcada" e "prazos fatais" do topo mostram "—" até lá.
39. **"Iniciar Produção Jurídica"** cria tarefa (`IniciarProducaoModal.tsx:41`), que é do módulo de tarefas: fica desligado até ele chegar.

### Cenários de falha (padrão proposto)

40. **Primeira execução:** escritório sem pasta vê o estado vazio; os 6 modelos de barema já existem.
41. **API fora do ar ou timeout:** estado de erro com "tentar de novo"; campo que grava ao sair mantém o texto digitado e avisa que não salvou.
42. **Sessão expirada:** volta para entrar (spec 030, cenário 3).
43. **Repetição:** criar pasta com o mesmo `Idempotency-Key` devolve a mesma pasta; atribuir modelo de novo não duplica (cenário 27).
44. **Dado inválido:** área ou status fora da lista → 422 com o campo; CPF/CNPJ com dígito errado → 422. **A DEFINIR:** conferir dígito do CPF/CNPJ? Proposta: sim (lá não conferia).
45. **Falha parcial no upload:** arquivo subiu e o registro falhou → o arquivo órfão é apagado por job (River); o usuário vê erro e tenta de novo.
46. **Edição simultânea:** duas pessoas editam o mesmo campo → vale a última gravação; **A DEFINIR** se precisa aviso. Proposta: não, como hoje.

## Fora do escopo

- **Conversa da equipe na pasta** (`ChatDaPasta`, tabelas `chat_*`, buckets `chat-anexos` e `chat-capas`, tempo real): é o módulo de chat interno, ainda não convertido. Até lá a metade direita da pasta fica vazia. **A DEFINIR:** converter o chat antes ou logo depois da Controladoria. Proposta: logo depois, como módulo próprio.
- Audiências, tarefas, produção jurídica e financeiro (incluindo as RPC `confirmar_pagamento` e `descartar_pagamento` e as tabelas `honorarios*`, `pagamentos_a_confirmar`): módulos donos próprios.
- `leads`, `lead_messages`, `lead_status_history`, `post_sale_stages`: o NM 2.0 já tem contatos e conversas; o funil de leads e a pós-venda são outro módulo.
- Resumo por IA da Visão 360º: continua placeholder.
- Nada da raspagem cai em campanha em massa, prospecção ativa ou WhatsApp não oficial; não há edge function a descartar.
- Qualquer mudança visual, de texto ou de fluxo.

## Dados

Módulo dono: **controladoria** (novo). Nada a migrar: o NM ONE só tem dado mock (decisão 015). Todas com `tenant_id`, `id uuidv7()`, índice começando por `tenant_id`, chaves estrangeiras compostas `(tenant_id, id)` como na `0060`.

| Tabela NM 2.0 | Vem de (NM ONE) | Notas |
|---|---|---|
| `clientes` | `clientes` (só as colunas da pasta) | nome, cpf_cnpj, nascimento, telefone, email, rg, estado_civil, profissao, endereco, cep, area (CHECK das 6), status (CHECK das 6, padrão `falta_documento`), advogado_id e estagiario_id → `usuarios`, numero_contrato, palavras_chave, titulo, descricao, prazo_estimado, urgencia (CHECK 4), arquivado_em, criado_em, atualizado_em. Índices `(tenant_id, nome)`, `(tenant_id, status)`, `(tenant_id, advogado_id)` |
| `clientes_contatos` | `clientes.lead_id` | `(tenant_id, cliente_id, contato_id)` UNIQUE; contato em no máximo um cliente: UNIQUE `(tenant_id, contato_id)` |
| `modelos_barema` | `barema_templates` | nome, area, tipo_demanda, base (bool); um base por escritório: índice único parcial `(tenant_id) WHERE base` |
| `itens_modelo_barema` | `barema_template_itens` | modelo_id, rotulo, ordem |
| `itens_barema` | `cliente_barema_itens` | cliente_id, modelo_id (SET NULL), modelo_nome (retrato), rotulo, ordem, status (`pendente`/`recebido`), anexo_id, atualizado_por; UNIQUE `(tenant_id, cliente_id, modelo_id, ordem)` |
| `anexos_cliente` | `cliente_anexos` | cliente_id, nome, midia_id → `midias` (decisão 008), origem (CHECK 4), versao, enviado_por |

- `processos.cliente_id`: hoje a spec 026 liga processo a **contato**. **A DEFINIR:** o processo passa a ligar ao cliente (e o contato vem do cliente) ou continua no contato? Proposta: continua no contato; a aba Processos lista os processos dos contatos do cliente. Evita migration na tabela da 026.
- `profiles` → `usuarios` (já existe, `0030`); o nome de quem marcou ou enviou vem num join, não em N consultas (lá `namesById`).
- RLS `USING (true)` vira `WHERE tenant_id = $sessao` em toda query, com o teste "tenant A não lê B".
- **Corridas:** atribuir modelo (UNIQUE + `ON CONFLICT`); guardar documento e marcar item numa transação; marcar item por update condicional `WHERE status <> $novo`; os números do topo são uma query agregada só (sem query dentro de `for`).

## Contrato

Rotas novas em `contrato/openapi.yaml`, todas `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente` salvo nota. Toda escrita aceita `Idempotency-Key`. Ação marcada `x-agente` vira ferramenta do agente (decisão 007).

| Caso de uso | Rota | Substitui | Parte |
|---|---|---|---|
| Listar carteira com números e filtros | `GET /v1/clientes?busca&area&status&advogado&estagiario&foco&pagina` | `useClientesControladoria` (5 leituras) | A |
| Números do topo | `GET /v1/clientes/resumo` | contas em `ControladoriaPage.tsx:186-196` | A |
| Criar pasta | `POST /v1/clientes` (`x-agente`) | `useCreateCliente` | A |
| Arquivar pasta | `DELETE /v1/clientes/{id}` | `useDeleteCliente` | A |
| Ver pasta | `GET /v1/clientes/{id}` | `useCliente` | B |
| Editar campo ou status | `PATCH /v1/clientes/{id}` (`x-agente` só para status) | `useUpdateCliente` | B |
| Ligar/desligar contato | `PUT`/`DELETE /v1/clientes/{id}/contatos/{contatoId}` | `lead_id` | B |
| Modelos de barema | `GET`/`POST /v1/modelos-barema`, `PATCH`/`DELETE /v1/modelos-barema/{id}` (`x-papel: admin` na escrita) | `useBaremaTemplates` e mutações | C |
| Barema da pasta | `GET /v1/clientes/{id}/barema`, `POST /v1/clientes/{id}/barema` (modelo) | `useClienteBarema`, `useAtribuirBarema` | C |
| Marcar item | `PATCH /v1/itens-barema/{id}` (sem agente: `x-agente: nao`, decisão do Thiago em 04/11) | `useToggleBaremaItem` | C |
| Anexos | `GET`/`POST /v1/clientes/{id}/anexos` (multipart, opcional `itemBaremaId`), `PATCH`/`DELETE /v1/anexos-cliente/{id}`, `GET /v1/anexos-cliente/{id}/arquivo` | `useClienteAnexos`, `useGuardarDocumento`, bucket `cliente-anexos` | D |
| Processos do cliente | `GET /v1/processos?cliente={id}` (filtro novo na rota da 026) | `useProcessos` + filtro na tela | E |

- `x-limites`: upload até o limite da decisão 008; lista até 50 por página.
- `x-externos`: nenhum. Edge function: nenhuma. Job River: limpeza de arquivo órfão (cenário 45).
- **A DEFINIR:** o agente de atendimento pode criar pasta e mudar status (`x-agente`)? Proposta: criar pasta e marcar item recebido sim (cliente mandou o documento no WhatsApp); mudar status não, só a equipe.

## Front

Em `web/src/features/controladoria/` (`api/`, `componentes/`, `index.ts`), rotas TanStack Router `/controladoria` e `/controladoria/$id`. `supabase.auth.getUser` (10 chamadas, para achar o `profile`) some: quem grava vem da sessão no servidor.

| NM ONE | Entra como | Quebra |
|---|---|---|
| `src/pages/ControladoriaPage.tsx` (615) | rota + `numeros-do-topo`, `filtros-da-carteira`, `linha-da-pasta`, `paginacao` | 4 arquivos < 250 |
| `src/pages/ClientePastaPage.tsx` (657) | rota + um componente por aba | 8 abas |
| `components/controladoria/DemandaDoCliente.tsx` (454) | `demanda-do-cliente`, `campo-que-grava`, `bloco-de-informacoes` | 3 |
| `PastaCliente`, `StatusDot`, `CabecalhoDaDemanda`, `NewClientePastaModal`, `BaremaManagerModal`, `UploadAnexoModal`, `LeadCombobox` (< 250) | iguais, renomeados em `kebab-case` | — |
| `lib/status-cliente.ts`, `AREA_COLOR`/`AREA_ICON` de `useClientes.ts` | `estilos.ts` | — |
| `components/documentos/*` (scanner 454, conversor 499, `lib/documentos/conversores.ts` 541) | feature `documentos` própria, chamada pela rota; `GuardarNaPasta` usa a API da controladoria | por passo do scanner e por conversão |
| hooks `useControladoria`, `useClientes`, `useBarema`, `useClienteAnexos`, `useGuardarDocumento` | `api/` com o cliente gerado do contrato | — |
| `useProcessos`, `useLeads`, `useChat`, `useAudiencias`, `useTarefas`, `useProducaoJuridica`, `useFinanceiro` | **não entram**: a rota junta a feature `processos` e `caixa-de-entrada` pela `index.ts` delas (decisão 005) | — |
| `ChatDaPasta` (322), `useChat` (399), `useChatMensagens` | fora (módulo chat) | — |

## Riscos

- **Entidade nova "cliente" ao lado de "contato".** Se o modelo de ligação estiver errado, a 026 e a caixa ficam inconsistentes. Mitigação: decidir os `A DEFINIR` 19, 20 e o de `processos.cliente_id` antes do 031-A.
- **Tela igual sem metade da pasta.** Sem o chat e as abas de outros módulos, a pasta fica parcialmente vazia. Mitigação: estados vazios explícitos e chat como próximo módulo.
- **Documento pessoal** (RG, laudo): vazamento entre escritórios. Mitigação: teste de tenant em cada rota de anexo; nenhum link público.
- **Reverter:** cada parte é um PR; migration só para frente, então reverter o front e deixar as tabelas.

## Valor e medição

Tela existente, sem mudança visível (como a 030).

- **Loop de valor:** pasta com documento faltando → ver no número do topo → cobrar o cliente / guardar documento → item recebido → próxima providência aparece.
- **Hipótese:** com o barema no NM 2.0, a equipe vê o que falta sem abrir pasta por pasta.
- **Métrica principal:** tela igual ao NM ONE nos 4 estados, nas capturas do PR.
- **Métricas de proteção:** nenhum endpoint fora do contrato; zero chamada a Supabase; teste de tenant passando.
- **Eventos:** `pasta_criada`, `barema_atribuido`, `item_barema_recebido` (com origem do anexo), sem nome nem CPF.
- **Linha de base:** primeira medição. **Comparar em:** 14 dias de uso.

## Como medir

Pastas com barema 100% por semana e tempo entre criar a pasta e o último item recebido, pelos eventos acima.

## Critérios de aceitação

- Cada cenário de A a E vira teste (Go para regra e tenant; Vitest + MSW na tela).
- `pnpm fronteira`, `scripts/trava-front.py` e as travas do CI passam.
- Captura lado a lado com o NM ONE em cada estado, anexada a cada PR.

## A DEFINIR (resumo para o Thiago)

1. Controladoria é o próximo módulo → **proposta:** sim.
2. Barema base na pasta nova (11) → **proposta:** copiar na criação.
3. Excluir pasta (12) → **proposta:** arquivar.
4. Cliente com vários contatos (19) → **proposta:** sim, 0..n.
5. CPF no cliente ou no contato (20) → **proposta:** no cliente.
6. Processo ligado a cliente ou contato → **proposta:** continua no contato.
7. Quem edita modelos de barema (24) → **proposta:** só admin.
8. Excluir anexo devolve item a pendente (32) → **proposta:** sim.
9. Abas de módulos não convertidos (38) → **proposta:** visíveis com estado vazio.
10. Conferir dígito de CPF/CNPJ (44) → **proposta:** sim.
11. Aviso de edição simultânea (46) → **proposta:** não.
12. Chat da pasta (Fora do escopo) → **proposta:** próximo módulo, logo depois.
13. Ferramentas do agente (Contrato) → **proposta:** criar pasta e marcar item sim; mudar status não.


## Decisões de 05/11/2026 (Thiago: "segue com as propostas padrão nas decisões")

- **Aba Agenda da pasta (031-E):** sem endpoint novo de compromissos: `GET /v1/tarefas` e `GET /v1/audiencias` ganham o filtro `cliente=<id da pasta>` e a aba junta as duas listas em ordem de data.
- **Guardar e marcar (031-D, cenários 32 e 33):** o `POST /v1/clientes/{id}/anexos` aceita `itemBaremaId` opcional e o item guarda o `anexoId`; apagar o anexo volta o item a pendente.
