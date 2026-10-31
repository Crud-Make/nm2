# Raspagem do NM ONE: /business-intelligence (NM ONE 5fc32e5 de 2026-10-29)

Gerado por `scripts/raspa-nm-one.py`; não editar à mão. Regra, não código: nada daqui é copiado.

É o **teto**: entra tudo que os imports da tela alcançam, inclusive hooks de outro módulo que um componente importa. A coluna Imports diz a quantos passos da página o uso aparece; quanto maior, mais provável que seja de outro módulo. Escrita feita só por rpc e `.from(variável)` não aparecem em Lê/Escreve.

## Telas

- `/business-intelligence` → BusinessIntelligencePage (`src/pages/BusinessIntelligencePage.tsx`)

## Arquivos do front (37, 9180 linhas)

Acima de 250 linhas precisam ser quebrados ao entrar no `web/`.

- `src/components/leads/LeadDetailModal.tsx`: 1011 ⚠
- `src/contexts/CallContext.tsx`: 794 ⚠
- `src/components/leads/LeadTimeline.tsx`: 576 ⚠
- `src/components/leads/SalesDossierTab.tsx`: 558 ⚠
- `src/hooks/useAISalesAgent.ts`: 533 ⚠
- `src/components/bi/PainelPosVenda.tsx`: 510 ⚠
- `src/pages/BusinessIntelligencePage.tsx`: 416 ⚠
- `src/components/whatsapp/MeetingTranscriptionModal.tsx`: 353 ⚠
- `src/components/tasks/NewTaskModal.tsx`: 340 ⚠
- `src/components/inbox/AIAgentBadge.tsx`: 332 ⚠
- `src/hooks/useSalesCoach.ts`: 302 ⚠
- `src/hooks/useMeetingTranscription.ts`: 283 ⚠
- `src/hooks/useLeads.ts`: 257 ⚠
- `src/hooks/useCallTranscription.ts`: 231
- `src/hooks/usePosVenda.ts`: 206
- `src/components/calls/SalesAnalysisResult.tsx`: 192
- `src/hooks/use-toast.ts`: 187
- `src/hooks/useGravacaoDaLigacao.ts`: 167
- `src/components/tasks/MeetingStartModal.tsx`: 155
- `src/hooks/useSellers.ts`: 153
- `src/components/tasks/LeadTasksPanel.tsx`: 147
- `src/components/tasks/TaskCard.tsx`: 134
- `src/components/bi/RegistrarContatoPosVenda.tsx`: 133
- `src/components/leads/SalesScoreBANT.tsx`: 127
- `src/hooks/useAuth.ts`: 125
- `src/hooks/useRelatorioSemanal.ts`: 124
- `src/hooks/useLeadTasks.ts`: 116
- `src/hooks/useAnalyzeSalesCall.ts`: 94
- `src/hooks/usePlaybooks.ts`: 90
- `src/lib/parecerDaLigacao.ts`: 88
- `src/hooks/useInstagramData.ts`: 86
- `src/components/leads/LeadQuickMetrics.tsx`: 84
- `src/components/layout/PageHeader.tsx`: 74
- `src/components/calls/CallButton.tsx`: 60
- `src/lib/constants.ts`: 57
- `src/components/leads/LeadStatusPipeline.tsx`: 50
- `src/hooks/useLeadMeetings.ts`: 35

## Tabelas (23)

| Tabela | Imports | Lê | Escreve | Nasce em | Políticas RLS vivas |
|---|---|---|---|---|---|
| `call_history` | 2 | `src/components/leads/LeadTimeline.tsx:75` | `src/contexts/CallContext.tsx:316`, `src/contexts/CallContext.tsx:384`, `src/contexts/CallContext.tsx:483`, `src/contexts/CallContext.tsx:570` e mais 6 | `20260210193824_45a8564c-8e75-48c9-93fb-dd8aba2e7b2b.sql` | 3 |
| `clientes` | 2 | — | `src/hooks/usePosVenda.ts:148` | `20260726_processos_module.sql` | 3 |
| `lead_instagram_content` | 2 | `src/hooks/useInstagramData.ts:45` | — | `20260114212741_d3bd306d-2b20-4e66-be50-09f527168de0.sql` | 3 |
| `lead_meetings` | 2 | `src/hooks/useLeadMeetings.ts:24` | `src/components/whatsapp/MeetingTranscriptionModal.tsx:125`, `src/components/whatsapp/MeetingTranscriptionModal.tsx:158`, `src/hooks/useAnalyzeSalesCall.ts:76`, `src/hooks/useMeetingTranscription.ts:220` | `20260224191431_47eb4e03-a8aa-47ed-b9c5-a444caea1a13.sql` | 3 |
| `lead_messages` | 2 | `src/hooks/useLeads.ts:122` | `src/hooks/useLeads.ts:245` | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 3 |
| `lead_status_history` | 2 | `src/hooks/useLeads.ts:159` | — | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 2 |
| `leads` | 2 | `src/contexts/CallContext.tsx:553`, `src/hooks/useAnalyzeSalesCall.ts:47`, `src/hooks/useLeads.ts:79`, `src/hooks/useLeads.ts:94` e mais 1 | `src/hooks/useLeads.ts:195`, `src/hooks/useLeads.ts:220` | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 5 |
| `pos_venda_contatos` | 2 | — | `src/hooks/usePosVenda.ts:120` | `20260901000008_pos_venda.sql` | 3 |
| `post_sale_stages` | 2 | `src/hooks/useLeads.ts:176` | — | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 3 |
| `profiles` | 2 | `src/components/calls/SalesAnalysisResult.tsx:132`, `src/components/leads/LeadQuickMetrics.tsx:21`, `src/components/tasks/NewTaskModal.tsx:114`, `src/components/whatsapp/MeetingTranscriptionModal.tsx:117` e mais 5 | — | `20260114203424_9c96595f-4a58-474b-ac68-26498e2dd57f.sql` | 3 |
| `ai_agent_cadence_enrollments` | 3 | `src/hooks/useAISalesAgent.ts:504` | `src/hooks/useAISalesAgent.ts:521` | `20260305_ai_sales_agent.sql` | 1 |
| `ai_agent_conversations` | 3 | `src/hooks/useAISalesAgent.ts:388` | — | `20260305_ai_sales_agent.sql` | 1 |
| `ai_agent_logs` | 3 | `src/hooks/useAISalesAgent.ts:407` | — | `20260305_ai_sales_agent.sql` | 2 |
| `ai_agent_tools` | 3 | `src/hooks/useAISalesAgent.ts:258` | `src/hooks/useAISalesAgent.ts:309`, `src/hooks/useAISalesAgent.ts:315`, `src/hooks/useAISalesAgent.ts:332` | `20260305_ai_sales_agent.sql` | 1 |
| `ai_sales_agents` | 3 | `src/hooks/useAISalesAgent.ts:226`, `src/hooks/useAISalesAgent.ts:241` | `src/hooks/useAISalesAgent.ts:276`, `src/hooks/useAISalesAgent.ts:285`, `src/hooks/useAISalesAgent.ts:349` | `20260305_ai_sales_agent.sql` | 1 |
| `lead_tasks` | 3 | `src/components/tasks/NewTaskModal.tsx:73`, `src/hooks/useLeadTasks.ts:31` | `src/hooks/useLeadTasks.ts:104`, `src/hooks/useLeadTasks.ts:63`, `src/hooks/useLeadTasks.ts:83` | `20260224192412_8e3452aa-3f25-4f36-8771-baa6ca03a6d4.sql` | 4 |
| `sales_pipeline_stages` | 3 | `src/hooks/useAISalesAgent.ts:168` | `src/hooks/useAISalesAgent.ts:183`, `src/hooks/useAISalesAgent.ts:189`, `src/hooks/useAISalesAgent.ts:206` | `20260305_ai_sales_agent.sql` | 2 |
| `user_roles` | 3 | `src/hooks/useSellers.ts:103`, `src/hooks/useSellers.ts:28`, `src/hooks/useSellers.ts:84` | `src/hooks/useSellers.ts:119`, `src/hooks/useSellers.ts:140` | `20260119202621_19d89f5e-98b0-4cb1-a1bb-7da3388c5df9.sql` | 4 |
| `v_ai_agent_dashboard` | 3 | `src/hooks/useAISalesAgent.ts:467` | — | `não achada` | 0 |
| `wavoip_devices` | 3 | `src/contexts/CallContext.tsx:259` | `src/contexts/CallContext.tsx:298` | `20260210193824_45a8564c-8e75-48c9-93fb-dd8aba2e7b2b.sql` | 4 |
| `whatsapp_instances` | 3 | `src/hooks/useSellers.ts:51` | — | `20260119202621_19d89f5e-98b0-4cb1-a1bb-7da3388c5df9.sql` | 4 |
| `coach_sessions` | 4 | — | `src/hooks/useSalesCoach.ts:224`, `src/hooks/useSalesCoach.ts:240`, `src/hooks/useSalesCoach.ts:76` | `20260210193824_45a8564c-8e75-48c9-93fb-dd8aba2e7b2b.sql` | 3 |
| `sales_playbooks` | 4 | `src/hooks/usePlaybooks.ts:36` | `src/hooks/usePlaybooks.ts:52`, `src/hooks/usePlaybooks.ts:78` | `20260210193824_45a8564c-8e75-48c9-93fb-dd8aba2e7b2b.sql` | 3 |

## Tabela por variável (ler à mão) (0)

Nenhum.

## Funções SQL (rpc) (5)

- `find_lead_by_phone`: `src/contexts/CallContext.tsx:312`
- `get_ai_agent_status_for_lead`: `src/hooks/useAISalesAgent.ts:371`
- `pos_venda_painel`: `src/hooks/usePosVenda.ts:102`
- `relatorio_semanal`: `src/hooks/useRelatorioSemanal.ts:92`
- `semanas_com_movimento`: `src/hooks/useRelatorioSemanal.ts:81`

## Storage (buckets) (0)

Nenhum.

## Tempo real (0)

Nenhum.

## Login (supabase.auth) (6)

- `getSession`: `src/hooks/useAISalesAgent.ts:433`, `src/hooks/useAuth.ts:26`
- `getUser`: `src/components/calls/SalesAnalysisResult.tsx:128`, `src/components/tasks/NewTaskModal.tsx:110`, `src/components/whatsapp/MeetingTranscriptionModal.tsx:113`, `src/hooks/usePosVenda.ts:119` e mais 1
- `onAuthStateChange`: `src/hooks/useAuth.ts:17`
- `signInWithPassword`: `src/hooks/useAuth.ts:75`
- `signOut`: `src/hooks/useAuth.ts:100`
- `signUp`: `src/hooks/useAuth.ts:46`

## Edge functions (9)

- `ai-sales-agent` (2685 linhas, **sai**: o NM 2.0 já faz pelo WhatsApp oficial e pelos agentes); chamada em `src/hooks/useAISalesAgent.ts:434`, `src/hooks/useAISalesAgent.ts:484`
  - tabelas: `agendamento_links`, `ai_agent_cadence_enrollments`, `ai_agent_conversations`, `ai_agent_logs`, `ai_agent_message_queue`, `ai_agent_scheduled_followups`, `ai_agent_send_counts`, `ai_agent_tools`, `ai_sales_agents`, `lead_meetings`, `lead_messages`, `lead_tasks`, `leads`, `profiles`, `sales_pipeline_stages`, `user_availability`, `whatsapp_instances`
  - rpc: `agenda_horarios_livres`, `agenda_reservar`, `claim_queue_messages`, `claim_scheduled_followups`, `process_ai_agent_queue`, `release_agent_lock`, `try_acquire_agent_lock`
  - serviços externos: `api.openai.com`
  - variáveis de ambiente: `SUPABASE_SERVICE_ROLE_KEY`, `SUPABASE_URL`
- `analyze-lead` (134 linhas, decidir na spec: vira Go ou cai no Fora de `docs/produto/features.md`); chamada em `src/components/leads/LeadDetailModal.tsx:141`
  - serviços externos: `api.openai.com`
- `analyze-sales-call` (147 linhas, decidir na spec: vira Go ou cai no Fora de `docs/produto/features.md`); chamada em `src/hooks/useAnalyzeSalesCall.ts:54`
  - serviços externos: `api.openai.com`
- `bi-leitura-semanal` (154 linhas, decidir na spec: vira Go ou cai no Fora de `docs/produto/features.md`); chamada em `src/hooks/useRelatorioSemanal.ts:109`
  - rpc: `relatorio_semanal`
  - serviços externos: `api.openai.com`
  - variáveis de ambiente: `SUPABASE_SERVICE_ROLE_KEY`, `SUPABASE_URL`
- `enrich-instagram` (408 linhas, decidir na spec: vira Go ou cai no Fora de `docs/produto/features.md`); chamada em `src/hooks/useInstagramData.ts:63`
  - tabelas: `lead_instagram_content`, `leads`
  - serviços externos: `api.openai.com`, `instagram-scraper-stable-api.p.rapidapi.com`, `www.instagram.com`
  - variáveis de ambiente: `SUPABASE_SERVICE_ROLE_KEY`, `SUPABASE_URL`
- `generate-sales-dossier` (251 linhas, decidir na spec: vira Go ou cai no Fora de `docs/produto/features.md`); chamada em `src/components/leads/SalesDossierTab.tsx:102`
  - tabelas: `lead_instagram_content`, `lead_messages`, `lead_post_sale_stages`, `lead_status_history`, `leads`
  - serviços externos: `api.openai.com`
  - variáveis de ambiente: `SUPABASE_SERVICE_ROLE_KEY`, `SUPABASE_URL`
- `get-soniox-token` (36 linhas, decidir na spec: vira Go ou cai no Fora de `docs/produto/features.md`); chamada em `src/hooks/useCallTranscription.ts:177`, `src/hooks/useMeetingTranscription.ts:202`
- `ia-parecer-ligacao` (271 linhas, decidir na spec: vira Go ou cai no Fora de `docs/produto/features.md`); chamada em `src/lib/parecerDaLigacao.ts:59`
  - tabelas: `call_history`
  - serviços externos: `api.openai.com`
  - variáveis de ambiente: `SUPABASE_SERVICE_ROLE_KEY`, `SUPABASE_URL`
- `sales-coach-analyze` (164 linhas, decidir na spec: vira Go ou cai no Fora de `docs/produto/features.md`); chamada em `src/hooks/useSalesCoach.ts:102`
  - serviços externos: `api.openai.com`
