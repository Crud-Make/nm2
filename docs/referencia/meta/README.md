# Referência da Meta (WhatsApp e Instagram)

Cópia local da documentação oficial, para gente e agente consultarem com `grep` sem sair do repositório.
Cada arquivo começa com a URL de origem e a data do download. **Em dúvida, vale a página original.**

Para atualizar tudo: `python3 -I scripts/atualiza-referencia-meta.py`. Para incluir uma página,
acrescente uma linha em [`fontes.txt`](fontes.txt) (caminho depois de `/documentation/` + arquivo de destino).

Quem consulta e confere se a Meta mudou alguma coisa é o agente `consultor-meta` (`.claude/agents/`).

## WhatsApp Cloud API

| Arquivo | Assunto |
|---|---|
| [webhooks-visao-geral.md](whatsapp/webhooks-visao-geral.md) | Campos, reentrega por até 7 dias, duplicatas |
| [webhooks-endpoint.md](whatsapp/webhooks-endpoint.md) | GET de verificação, POST, `X-Hub-Signature-256`, lotes de até 1000 |
| [webhooks-override.md](whatsapp/webhooks-override.md) | URL de callback própria por conta (WABA) ou por número |
| [webhook-messages.md](whatsapp/webhook-messages.md) | Estrutura do webhook `messages`: entrada (`messages`) e saída (`statuses`) |
| [webhook-texto.md](whatsapp/webhook-texto.md) | Mensagem de texto recebida |
| [webhook-status.md](whatsapp/webhook-status.md) | `sent`, `delivered`, `read`, `failed`; `read` pode chegar sem `delivered` |
| [webhook-nao-suportado.md](whatsapp/webhook-nao-suportado.md) | `type: unsupported`, erros 131051 e 131060 |
| [webhook-erros.md](whatsapp/webhook-erros.md) | Erros de sistema, app e conta |
| [no-storage.md](whatsapp/no-storage.md) | Números sem armazenamento na Meta (1 hora) |

## Instagram

| Arquivo | Assunto |
|---|---|
| [webhooks-visao-geral.md](instagram/webhooks-visao-geral.md) | Instagram Login × Facebook Login |
| [webhooks-setup.md](instagram/webhooks-setup.md) | Endpoint, assinatura, lotes, reentrega por até 36 horas |
| [webhooks-campos.md](instagram/webhooks-campos.md) | Campos e permissões |
| [webhooks-exemplos.md](instagram/webhooks-exemplos.md) | Exemplos de payload |
| [messaging-webhooks.md](instagram/messaging-webhooks.md) | Webhooks do Direct: `messages`, `is_echo`, reações, lido |
| [messaging-api-enviar.md](instagram/messaging-api-enviar.md) | Enviar mensagens pelo Direct |
| [messenger-webhooks-entrega.md](instagram/messenger-webhooks-entrega.md) | Assinatura sobre unicode escapado; 1 hora falhando desliga a assinatura; ordem pelo `timestamp` |
| [politica-mensagens.md](instagram/politica-mensagens.md) | Janela de atendimento (24 h; até 7 dias vindo de anúncio), tags, atendente humano |
