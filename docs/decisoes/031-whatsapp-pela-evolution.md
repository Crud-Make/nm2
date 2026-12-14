# 031 — WhatsApp também pela Evolution API (canal extra)

- **Data:** 13/12/2026
- **Quem decidiu:** Thiago ("vamos subir a api da evo mesmo"; escolheu "Canal extra no nm2")

## Contexto

O NM 2.0 fala com o WhatsApp só pela API oficial da Meta. O escritório quer também ligar um número por QR code,
sem a aprovação da Meta, pela Evolution API (open source, github.com/EvolutionAPI/evolution-api).

## Decisão

A Evolution entra como **canal extra** (`canal = 'evolution'`), ao lado da Meta, sem substituí-la:
módulo próprio `api/internal/evolution` no molde do `instagram`, a mesma caixa, o mesmo contato e o mesmo agente.
Serviço próprio do nm2 (container no `compose.yaml`), não o de outro sistema da VPS.

## Consequências

- Não é API oficial: a Meta pode bloquear o número. O risco é do escritório, dito na tela de Conexões.
- Sem template nem janela de 24 h nesse canal: regras de template (Meta) não se aplicam a ele.
- A chave da Evolution (`AUTHENTICATION_API_KEY`) fica só no env; o webhook dela é validado por um segredo no caminho.
