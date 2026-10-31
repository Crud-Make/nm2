# 016 — Presença online e "digitando" no SSE

- **Status:** aprovada pelo Thiago em 31/10/2026, junto com a spec 041 ("aprovado as 6 specs")
- **Contexto:** o chat da equipe (spec 041, itens 24 e 25) mostra "Online/Offline" e "Fulano está digitando…". No NM ONE
  isso era Presence e Broadcast do Supabase Realtime (`useChatPresence.ts:21`, `:57`), que sai (decisão 015). A decisão
  001 só previa avisos nascidos de dado gravado (NOTIFY na mesma transação), filtrados por tenant; presença e
  "digitando" não gravam nada e precisam saber **qual usuário** está do outro lado.
- **Não muda a 001:** continua um SSE só (`GET /v1/eventos`), mão única, sem WebSocket.

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Hub conhece o usuário | `Assinar` passa a receber tenant **e** usuário da sessão; o hub conta streams abertos por `(tenant, usuário)`. Online = ao menos um stream aberto | Tabela de presença no banco (escrita a cada conexão, sem valor depois) |
| Presença | `GET /v1/chat/online` lê a contagem do hub; entrar ou sair de online (0↔1 stream) emite `chat.presenca` com `usuarioId` | Batimento periódico da tela |
| Digitando | `POST /v1/chat/conversas/{id}/digitando` confere participação e entrega `chat.digitando` com `conversaId` e `usuarioId` direto ao hub, **sem NOTIFY e sem gravar**; perder o aviso não tem dano | Gravar e notificar pelo Postgres |
| Tipos `chat.*` | `chat.mensagem`, `chat.reacao`, `chat.conversa` (por NOTIFY, mesma transação, regra da 001) e `chat.digitando`, `chat.presenca` (só memória). O `Aviso` ganha `usuarioId` opcional; nenhum leva texto nem nome | Canal SSE separado para o chat |
| Caixa de entrada | A caixa (WhatsApp) só trata os tipos dela e ignora todo tipo com prefixo `chat.`; o chat ignora o que não começa com `chat.`. Teste dos dois lados | Filtrar no servidor por tela (o SSE é um só por aba) |
| Mais de uma instância | Hoje há um servidor só (decisão `011-vps-locaweb`). Com duas instâncias, presença e digitando passam ao Redis (pub/sub e contagem com expiração), como a decisão 000 já prevê | Redis agora (peça sem necessidade medida) |

## Consequências

- Reiniciar o servidor zera a presença; volta quando as telas reconectam (a 001 já reconecta e relê).
- `chat.digitando` vai a todo o tenant como os outros avisos; a tela de quem não participa ignora. Sem texto, sem nome.
- Rate limit do digitando: 1 a cada 3 s por usuário e conversa (`x-limites`), 429 acima.
