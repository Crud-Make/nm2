# Estudo: caixa de entrada no nm-connect (23/10/2026)

Processo (Thiago, 23/10): estudar a feature, o `consultor-nm-connect` mapeia o que dá para reciclar, o Thiago escolhe.
Caminhos relativos ao `Crud-Make/nm-connect`. Entrou na spec 010: as 5 primeiras.

| # | Função | Onde | No NM 2.0 | Reciclar |
|---|---|---|---|---|
| 1 | Cartão "por que a IA passou" | `lib/escalacao/cartao-da-passagem.ts`, `components/inbox/PassagemCard.tsx` | só o motivo | sim (spec 010) |
| 2 | Mensagem presa vira falha | `app/api/v1/cron/recover-stuck-messages/route.ts` | não | sim (spec 010) |
| 3 | Relógio da janela, motivo do envio bloqueado | `components/inbox/JanelaSelo.tsx`, `lib/inbox/motivo-do-envio-bloqueado.ts` | só o bloqueio | sim (spec 010) |
| 4 | Notas internas | migration 0063, `app/api/v1/conversations/[id]/notes` | não | sim (spec 010); menção depois |
| 5 | Busca e contadores que não mentem | `lib/inbox/termo-de-busca.ts`, `app/api/v1/conversations/counts` | não | sim (spec 010) |
| — | Responder citando | `MessageBubble.tsx:273`, `Composer.tsx:304` | não | sim (005 parte B) |
| — | Exportar conversa em PDF | `app/api/v1/conversations/[id]/export` | não | sim (prova para advocacia) |
| — | Colar imagem (Ctrl+V) | `lib/inbox/clipboard-image.ts` | não | sim, barato |
| — | Aviso sonoro | `hooks/notifications/useSonsDaCentral.ts` | não | sim, depois do tempo real |
| — | Aba "Minhas", transferir | `InboxFilters.tsx`, `transfer/route.ts` | não | com a atribuição (feature 4) |
| — | Respostas rápidas `/` | `composer/TemplateMenu.tsx`, `lib/inbox/template-vars.ts` | não | feature 8 |
| — | Etiquetas da conversa | `ConversationTagsEditor.tsx` | não | parcial (a IA preenche) |
| — | Editar e apagar mensagem | `app/api/v1/messages/[id]/route.ts` | não | não: só existe no WAHA |
| — | Snooze, "marcar como pessoal" | `SnoozeButton.tsx` | não | não: contraria o zero trabalho manual |
| — | Tempo real | Supabase Realtime | parte B da 003 não feita | não (outra stack); fazer pelo SSE |
