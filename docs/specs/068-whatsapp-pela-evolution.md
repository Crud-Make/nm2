# 068 — WhatsApp pela Evolution API

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Pedido:** "vamos subir a api da evo mesmo" e "Canal extra no nm2" (Thiago, 13/12/2026). Decisão 031.

## Comportamento esperado (padrão proposto)

1. **Conexões** ganha o card "WhatsApp (QR code)": "Conectar" cria a instância do escritório na Evolution e mostra o QR; ao parear, mostra o número e "Desconectar". Aviso fixo: "Conexão não oficial: a Meta pode bloquear o número."
2. **Receber:** webhook da Evolution (`MESSAGES_UPSERT`) → contato pelo telefone (o mesmo contato da Meta, se houver) → conversa `canal = 'evolution'` → mensagem na caixa → o agente de atendimento responde como nos outros canais. Ignora mensagens enviadas pelo próprio número, grupos e status. Idempotente pelo id da mensagem.
   A mensagem que a equipe manda pelo celular do número não é gravada: fica só o telefone do cliente e a hora, uma linha por telefone, mesmo sem conversa. Com uso do celular nas últimas 24 h para aquele cliente, a IA fica calada nele. O que o próprio NM 2.0 mandou não conta (Thiago, 28/12/2026).
3. **Enviar:** resposta do agente ou da pessoa na caixa vai por `sendText` (texto) e `sendMedia` (mídia) da Evolution.
4. **Mídia recebida** (áudio, imagem, documento): baixa pela Evolution e guarda como a mídia dos outros canais; áudio passa pela transcrição que já existe.
   O base64 é decodificado enquanto chega e vai direto para o disco; acima de 100 MB a mídia fica indisponível, e resposta cortada é
   erro que o job tenta de novo (28/12/2026).
5. **Estado da conexão** (`CONNECTION_UPDATE`): caiu → card mostra "Reconectar" e a caixa avisa.

## Cenários de falha

- Evolution fora do ar: envio falha com motivo na mensagem; a entrada volta quando ela voltar.
- Webhook com segredo errado: 401, sem gravar.
- Número desconectado no celular: estado "desconectado" e Reconectar.
- Mensagem repetida: grava uma vez.

## Dados

Tabela `evolution_instancias` (tenant_id, nome_instancia, numero, estado, segredo_webhook, criada_em) — uma por escritório.
Tabela `evolution_uso_celular` (tenant_id, telefone sem o 9º dígito, usado_em; 0249) — uma linha por telefone; a de quem não é contato é apagada depois das 24 h.
`conversas.canal` aceita `'evolution'`.

## API

`GET /v1/conexoes/evolution` (estado, número, QR quando pareando), `POST /v1/conexoes/evolution` (cria/reconecta, devolve QR),
`DELETE /v1/conexoes/evolution`, `POST /v1/webhooks/evolution/{segredo}` (público, validado pelo segredo).

## Agente integrado

**Agentic Feature**: o agente de atendimento responde nesse canal com as mesmas ferramentas dos outros (`x-agente` das rotas de conversa).
Não pode conectar/desconectar o número. Teste: mensagem recebida pelo webhook falso gera resposta enviada por `sendText` falso.

## Infra

Container `evolution` (imagem oficial `evoapicloud/evolution-api`, versão fixada) no `compose.yaml`, banco próprio no Postgres do nm2, porta só interna; env `EVOLUTION_URL`, `EVOLUTION_API_KEY`.
