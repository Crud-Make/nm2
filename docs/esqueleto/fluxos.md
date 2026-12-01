# Fluxos do NM 2.0

Desenhados a partir do código da `main` em 01/12/2026 (commit `764812ca`). Cada passo cita o arquivo que o prova.
Os passos internos de cada função não foram lidos linha a linha: antes de mudar, abra o arquivo e a spec.

## 1. Mensagem chega pelo WhatsApp (spec 001)

```mermaid
sequenceDiagram
  participant M as Meta
  participant W as whatsapp (webhook.go)
  participant DB as Postgres
  participant R as River
  participant P as whatsapp (processar.go)
  participant C as conversa
  M->>W: POST do webhook
  W->>DB: grava webhooks_whatsapp
  W->>R: InsertTx whatsapp.processar (mesma transação)
  W-->>M: 200
  R->>P: Work
  P->>C: RegistrarRecebida (mensagem)
  P->>C: AvancarStatus (status de entrega)
  P->>C: TratarOptOut
  C->>DB: eventos.Publicar mensagem.recebida.v1
  P->>R: agente.PedirTurno (mesma transação da mensagem)
```

Provas: `api/internal/whatsapp/webhook.go:81`, `api/internal/whatsapp/processar.go:108,115,136,146`,
`api/internal/conversa/webhook.go:33`. O Instagram segue o mesmo desenho com `instagram.processar`.

## 2. Evento vira reação (spec 043)

```mermaid
sequenceDiagram
  participant U as Caso de uso
  participant DB as Postgres
  participant D as eventos.distribuir
  participant E as eventos.entregar
  participant A as Assinante
  U->>DB: eventos.Publicar(tx, tenant, evento)
  Note over U,DB: linha do evento e job nascem na mesma transação
  D->>E: um job por assinante
  E->>A: entrega com retry do River
  Note over E,A: falha de um assinante não bloqueia os outros
```

Evento leva só ids e enums, nunca nome, telefone, CPF ou texto de mensagem. Publicar duas vezes o mesmo
`(tenant, nome, chave)` não duplica.

Assinantes registrados hoje em `api/cmd/nm/eventos.go:34-40`:

| Evento | Assinante |
|---|---|
| `mensagem.recebida.v1` | `orquestrador` (`Propor`) |
| pergunta ao agente no chat | `orquestrador` interno (`Responder`) |
| audiência cadastrada | agente de tarefas |
| prazo criado | agente de tarefas |
| processo parado | agente de processos |
| prazo vencendo | agente de processos |

Automações e webhook de saída assinam na própria transação (`eventos.AssinarNaTransacao`), por exemplo em `api/internal/captacao/webhook.go:20-21`. A lista completa sai de `grep -rn 'Assinar' api --include=*.go`.

## 3. Orquestrador propõe (spec 044)

```mermaid
flowchart TD
  M[mensagem.recebida.v1] --> O[orquestrador.Propor]
  O --> C{Contato ligado a uma pasta de cliente?}
  C -- não --> F[nada acontece]
  C -- sim --> R[Confere as regras escritas]
  R --> P{Alguma regra bate?}
  P -- não --> F
  P -- sim --> PR[Cria proposta: tabela propostas]
  PR --> T[Aparece na Central de avisos e no topo da conversa]
  T --> AP{Equipe}
  AP -- aprova --> EX[proposta.aprovada.v1]
  AP -- recusa --> RC[proposta.recusada.v1]
```

Com aprovação nunca executa sozinho: cria pendência (decisão 017). Prova: `api/internal/orquestrador/propor.go:25`.

## 4. Turno do agente de atendimento (specs 018 e 020)

```mermaid
sequenceDiagram
  participant P as whatsapp ou instagram (processar.go)
  participant AG as agente.PedirTurno
  participant R as River
  participant T as job agente.turno
  participant EN as conversa.EnviarDoAgente
  participant W as whatsapp.Envio
  participant M as Meta
  P->>AG: na transação da mensagem nova
  AG->>AG: pode pedir? (só com o Atendimento ligado)
  AG->>R: agenda agente.turno com atraso para agrupar mensagens
  Note over AG,R: já existe turno esperando para a conversa = não agenda outro
  R->>T: Work (espera a trava da conversa)
  T->>EN: resposta do agente
  EN->>W: Enviar
  W->>M: Graph API
  EN->>C: mensagem.enviada.v1
```

Provas: `api/internal/whatsapp/processar.go:115`, `api/internal/instagram/processar.go:122`, `api/internal/agente/turno_pedir.go:18-45`, `api/internal/conversa/enviar_do_agente.go:23`,
`api/internal/whatsapp/envio.go:26`. Tabelas do módulo ligadas ao turno e ao gasto: `turnos_agente`, `travas_turno`, `consumo_ia`, `tetos_ia`.
O que decide o turno (modelo, ferramentas, passagem ao humano) está nas specs 018, 020, 023 e 027, não neste desenho.

## 5. Pessoa responde pela caixa (spec 005)

```mermaid
sequenceDiagram
  participant U as Atendente na caixa
  participant C as conversa.Enviar
  participant W as whatsapp.Envio
  participant M as Meta
  participant J as conversa.falhar_presas
  U->>C: POST da mensagem
  C->>W: Enviar
  W->>M: Graph API
  M-->>C: status pelo webhook (AvancarStatus)
  J->>C: a cada minuto, mensagem presa em enviando vira falhou
```

Provas: `api/internal/conversa/enviar.go:46`, `api/internal/conversa/presas.go:48`.

## 6. Lead captado (spec 011)

```mermaid
flowchart LR
  S[Site, anúncio da Meta ou outro sistema] --> CA[captacao]
  CA --> CH[chegadas_de_lead + origens_contato]
  CA --> EV[eventos.Publicar lead.recebido.v1]
  EV --> AU[assinante automacao: gatilho LeadRecebido]
  EV --> WS[assinante webhook: entrega em destinos_webhook]
```

Provas: `api/internal/captacao/webhook.go:16-27`. Como o lead entra no funil e a IA o chama está nas specs 011 e 018; não foi conferido no código nesta leitura.

## Jobs periódicos confirmados

| Job | Intervalo | Arquivo |
|---|---|---|
| `whatsapp.sincronizar_templates` | 30 min | `api/internal/whatsapp/template_sync.go:153` |
| `conversa.falhar_presas` | 1 min | `api/internal/conversa/presas.go:48` |

Os demais jobs estão listados por módulo em [módulos](modulos.md).
