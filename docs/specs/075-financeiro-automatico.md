# 075 — Financeiro automático: comprovante Pix e notas fiscais

- **Status:** aprovada pelo Thiago (ordem de 13/12/2026)
- **Pedido:** "quando o cliente mandar o comprovante pix a IA já pega e atualiza o sistema do financeiro"; "saber quem
  precisa emitir nota fiscal"; "todo cliente que pagou no mês, tudo tem que ir pro financeiro automático".

## Regras de negócio

1. **Comprovante Pix dá baixa sozinho.** O cliente manda a foto do comprovante pelo WhatsApp; a IA lê (a cada 10 min).
   Leitura com confiança alta e valor igual ao de uma parcela aberta do cliente: a parcela é baixada com a data do
   comprovante, sem ninguém confirmar. Sem essa certeza (foto ruim, valor diferente, sem parcela aberta), fica em
   "Pagamentos a confirmar".
2. **Todo cliente que pagou no mês precisa de nota fiscal.** A lista se monta sozinha dos pagamentos: parcela paga no
   mês e comprovante confirmado sem parcela, somados por cliente, no fuso de São Paulo. O sistema não emite a nota.

## Agente integrado

- **Tipo:** Agentic Feature.
- **Ferramenta:** `listar_notas_do_mes` no agente Financeiro da equipe: a IA responde "quem precisa de nota este mês?"
  (ou de um mês AAAA-MM) com o cliente e o total.
- **Não pode:** emitir nota; dar baixa sem a certeza da regra 1.
- **Rota:** `GET /v1/financeiro/notas-fiscais?mes=AAAA-MM`.
