# 030 — Transcrição ao vivo da reunião de venda: Soniox

- **Status:** aceita (Thiago, 11/12/2026: "usa o soniox igual o nm one"); integração externa nova (AGENTS.md, princípio 7)
- **Contexto:** a reunião de venda só recebia transcrição colada ou .txt/.vtt. O NM ONE transcreve ao vivo com o Soniox
  (`src/components/whatsapp/MeetingTranscriptionModal.tsx`, `src/hooks/useMeetingTranscription.ts`), mas a edge function
  `supabase/functions/get-soniox-token/index.ts` entrega a **chave mestra** ao navegador.

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Provedor | Soniox, WebSocket `wss://stt-rt.soniox.com/transcribe-websocket`, modelo `stt-rt-v6`, `language_hints: ["pt"]`, `audio_format: "auto"` (o navegador manda webm/opus do `MediaRecorder`) | Áudio passando pelo nosso back: mais carga e latência sem ganho |
| Chave | `POST /v1/reunioes-venda/{id}/chave-transcricao` pede ao Soniox `POST https://api.soniox.com/v1/auth/temporary-api-key` (`usage_type: transcribe_websocket`, `expires_in_seconds: 60`, `single_use: true`, `max_session_duration_seconds: 10800`), timeout de 10 s | Mandar a chave mestra ao front, como o NM ONE |
| Autenticação do WebSocket | Chave temporária no protocols list: `new WebSocket(url, ["soniox-api-key", chave])` | `api_key` na mensagem de início: obsoleto, recusado a partir de 15/01/2027 |
| Segredo | `SONIOX_API_KEY` só no env do back; nunca no front, no log ou no banco. Vazia → 503 "Transcrição não configurada" | — |
| Fim | Ao parar, o navegador manda o frame de texto vazio, espera `finished` e grava o texto pela rota de transcrição que já existe | — |
| Custo | Não somado no consumo da IA: o back não vê a duração do áudio. Fica no painel do Soniox | Estimar pelo tempo de chave emitida (impreciso) |

Fonte: docs.soniox.com — `api-reference/auth/create_temporary_api_key`, `api-reference/stt/websocket-api`,
`authentication/websocket-authentication` (lidas em 11/12/2026).

## Consequências

- Config nova opcional: `SONIOX_API_KEY`. Sem ela o resto da reunião (colar texto, analisar) segue igual.
- A rota só emite chave para reunião do tenant da sessão (404 fora dele), 10 por minuto por sessão.
