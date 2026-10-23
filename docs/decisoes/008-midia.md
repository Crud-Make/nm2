# 008 — Mídia: onde o arquivo fica e como o áudio é convertido

- **Status:** aprovada em 23/10/2026, com a spec 005 ("siimm aprovo o template padrao")
- **Contexto:** a spec 005 envia e mostra documento, foto, vídeo e áudio. A Meta não guarda para sempre
  (media id do webhook vale 7 dias, a URL de download 5 minutos) e o navegador grava áudio em webm (Chrome) ou mp4
  (Safari), que a Meta não aceita como nota de voz (`audio-messages`: ogg/opus mono com `voice: true`).

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Onde fica o arquivo | Disco do servidor, num volume: `<MIDIA_DIR>/<tenant_id>/<midia_id>`; o banco (`midias`) guarda só os metadados | Postgres `bytea` (incha o banco e o backup); S3/MinIO agora (só faz sentido com mais de um servidor) |
| Quem serve o arquivo | A API, pela sessão e pelo tenant (`GET /v1/mensagens/{id}/midia`), com `Content-Type` gravado e `nosniff` | Pasta pública ou URL fixa sem sessão |
| Conversão do áudio | `ffmpeg` na imagem da API, chamado com `exec.CommandContext` e timeout; WhatsApp → ogg/opus mono; Instagram → m4a/aac | Codificador WASM no navegador (dependência no front, cada navegador diferente); remux manual de webm em Go (só cobre o Chrome) |
| Mídia recebida | Job do River baixa da Meta ao chegar e grava no disco; tenta de novo enquanto o media id vale | Baixar só quando alguém abre (a URL e o id vencem) |

## Consequências

- Config nova por env: `MIDIA_DIR` (obrigatória). `/readyz` falha se o diretório não for gravável.
- O backup do servidor passa a incluir o volume de mídia.
- Mudar para S3 depois é trocar a implementação do armazenamento atrás de uma interface pequena (`Gravar`, `Abrir`).
