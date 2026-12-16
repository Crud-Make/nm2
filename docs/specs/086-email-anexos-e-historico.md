# 086 — Anexos e histórico do e-mail na memória do Caco

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Pedido:** "guardar os anexos dos e-mails e trazer os e-mails antigos para a memória" (16/12/2026).

## Escopo
1. **Anexos:** cada e-mail do Gmail guardado na memória (specs 067/#509/#548) tem os anexos baixados
   (`messages.attachments.get`; o pequeno já vem no corpo), até 200 MB somados por e-mail. Cada anexo vira fonte de
   conhecimento (mesma extração docx/pdf/xlsx). Remetente = e-mail de pasta ativa: o anexo vai também para a pasta do
   cliente (`controladoria.GuardarDocumento`, origem `agente`, dedup por hash) e a fonte fica ligada ao cliente.
2. **Histórico:** uma vez por conta, os últimos 90 dias da INBOX (`messages.list q=newer_than:90d`) entram na memória.
   `gmail_contas.historico_em` marca o início (migration 0206); job River `processo.gmail_historico` por página de 100,
   cada página põe a próxima; 429/5xx voltam pela espera do River; repetição não duplica (nome da fonte leva o id do Gmail).

## Agente integrado
AI-Powered: o Caco (chat interno) responde pelos e-mails e anexos; o agente de prazos lê o documento guardado na pasta.
Não envia nada ao cliente.

## Falhas
Anexo ilegível ou acima de 100 MB (teto da pasta): fica fora da pasta/memória, só log. Token revogado: o job do
histórico cancela; a leitura pede "Reconectar". Log sem assunto nem remetente.
