# 030-B2 — /whatsapp: envio, status, mídia e tempo real

**Estado:** a fazer, **depois do B1 mesclado** (usa a conversa aberta do B1). **Branch:** `feat/nmone-whatsapp-envio`.
Siga o `docs/migracao/README.md` inteiro.

Você vai migrar a **parte B2 da spec 030**: a caixa de envio, o status da mensagem, a mídia e a atualização em tempo
real do `/whatsapp`. Só isso neste PR.

## Leia, além do README

1. `docs/specs/030-nm-one-primeiro-modulo.md` — parte B, cenários **9, 10, 11 e 12**.
2. Decisão 001 (SSE único) e decisão 003 (máquina de estados do envio: na fila → enviada / falhou).
3. `contrato/openapi.yaml`: `POST /v1/conversas/{id}/mensagens`, `POST /v1/conversas/{id}/mensagens/midia`,
   `GET /v1/mensagens/{id}/midia`, `GET /v1/eventos`.

## O que o NM 2.0 já tem (reaproveite)

Em `web/src/features/caixa-de-entrada/`:
- `api/envio.ts`, `api/midia.ts`, `api/tempo-real.ts` (SSE já ligado, com teste) e `regras/otimista.ts`, `regras/janela.ts`.
- `componentes/caixa-de-mensagem/` (texto, emoji, clipe, gravador de áudio, soltar arquivo) e `componentes/midia/`
  (imagem, áudio, documento).

O trabalho é trocar a **aparência** desses componentes pela do NM ONE. A lógica, o SSE e as regras ficam como estão.

## A tela original (só ler)

`~/Documents/pedro/nm-one/src/components/whatsapp/`:
- `WhatsAppCRM.tsx`: `MessageStatus` (perto da linha 30), as bolhas de mensagem (perto da 285) e a caixa de envio
  com o aviso de desconectado (perto da 430 a 460).
- `MediaMessage.tsx` (355 linhas): imagem, áudio e documento. Entra quebrado em arquivos menores.

**Fora deste PR:** `useRealtimeMessages` e `postgres_changes` (o NM 2.0 usa o SSE único, não traga nada disso),
`useSendWhatsAppMessage` e tudo da uazapi, `components/chat/` (é o chat interno da equipe, outro módulo), templates.

## O que fazer

- Enviar texto mostra a mensagem na hora com o status "na fila" e troca para "enviada" ou "falhou" (cenário 9), com
  os ícones de status do `MessageStatus` do NM ONE.
- Mensagem nova de outra aba ou de outro atendente aparece sozinha pelo SSE que já existe (cenário 10). Não abra
  conexão nova.
- Imagem, áudio e PDF abrem pelo `GET /v1/mensagens/{id}/midia`, com o visual do `MediaMessage` (cenário 11).
- Janela de 24 horas fechada: a caixa bloqueia o texto livre e explica que é preciso um template (cenário 12). A tela
  de template **não** entra; só o bloqueio e a explicação. A regra já está em `regras/janela.ts`.
- O aviso "WhatsApp desconectado" do NM ONE manda para "Definições > Integrações". No NM 2.0 a conexão fica em
  `/conexoes`: use o mesmo texto e o mesmo visual, com o link para `/conexoes`, e avise no PR.
- A caixa do NM 2.0 tem emoji, anexo, áudio e soltar arquivo, que a do NM ONE não tem. **Continuam funcionando.** Se
  não couberem no visual do NM ONE, pare e pergunte.
- Erro de envio em português (o NM ONE mostra `error.message` cru: traduza).

## Limites desta tarefa

- Até cerca de 400 linhas alteradas. Se não couber, entregue envio e status neste PR e a mídia no próximo, e diga no PR.
- Só dentro de `web/src/features/caixa-de-entrada/`.

## Pare e pergunte se

- emoji, anexo, áudio ou soltar arquivo não tiverem lugar no visual do NM ONE;
- o status da mensagem no contrato não bater com os ícones do `MessageStatus`;
- o B1 ainda não estiver mesclado na `main`.
