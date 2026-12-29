# 011 — Captação de leads

- **Status:** aprovada pelo Thiago em 23/10/2026 ("aprovo a spec 011, pode lançar")

## Definição do dono

Respostas do Thiago, com as palavras dele (23/10/2026).

- **A ideia:** "mas o sistema em si é voltado pra captação de lead"; "ponha a opção de webhooks também que tem no nm-connect".
- **De onde vem o lead:** "Formulário do site", "Anúncio da Meta", "Outro sistema".
- **Quando chega:** "A IA chama no WhatsApp", "Aparece na caixa de entrada", "Entra no funil".
- **OAB:** captação passiva (o lead pediu contato) é permitida; abordagem fria continua fora (`docs/produto/features.md`).
- **Base:** webhooks do nm-connect (`app/api/v1/webhooks/in/[token]/route.ts`, `webhook-sources`, `lib/webhooks/*`,
  `lib/automation/actions/call-webhook.ts`), como padrão proposto.

## Entregas (em partes)

| Parte | O que entrega | Depende de |
|---|---|---|
| **A — agora** | Receber leads do formulário do site e de outro sistema; lead vira contato e conversa na caixa com a origem; a IA chama no WhatsApp por template | templates (009) |
| B | Anúncio da Meta (Lead Ads): o lead do formulário do anúncio chega pelo webhook `leadgen` | permissão `leads_retrieval` e App Review da Meta |
| C | Lead entra na primeira etapa do funil | funil (feature 6, spec própria, estudo no nm-connect) |
| D | Avisar outro sistema (webhook de saída) com os eventos do NM | — |

## Comportamento esperado (parte A)

**Fonte de leads (em Conexões, admin)**

1. **Criar fonte:** nome (ex.: "Site do escritório"), template de primeira mensagem (só aprovado) e se a IA chama sozinha.
   A tela mostra a URL secreta, o formulário HTML pronto para copiar e o exemplo para Zapier/n8n.
2. **Assinatura opcional:** o admin gera um segredo (mostrado uma vez, guardado cifrado); com segredo, lead sem
   assinatura HMAC-SHA256 do corpo é recusado (`401`) e fica no histórico com o motivo.
3. **Pausar** a fonte: a URL responde `404` sem dizer por quê.

**Lead chegando (`POST /entrada/{token}`, público)**

4. **Campos:** nome, telefone, e-mail, mensagem, consentimento, e qualquer outro campo (vai para a ficha). Telefone BR
   normalizado e guardado com o 9º dígito (nm-connect `lib/channels/phone-variants.ts`).
   a. **Com e sem o 9 é o mesmo contato** (revisão de 28/12/2026): no canal WhatsApp, o celular brasileiro que chega numa
      forma acha o contato guardado na outra, venha do formulário, do link rastreado, da Meta ou do QR code, mesmo ao
      mesmo tempo. Quando a Meta informa o número, é o dela que fica guardado: é para ele que se envia (spec 005, item 14).
      Se já existirem dois contatos, vale o da forma exata e nenhum é juntado nem apagado. Fixo e número de fora do Brasil
      ficam como vieram.
5. **Sem telefone válido:** vira contato e conversa sem WhatsApp, a IA não chama, o histórico marca "sem telefone".
6. **Repetido:** o mesmo `idExterno` (ou o mesmo telefone na mesma fonte em 10 min) não cria outro lead; responde `200`
   com o mesmo id.
7. **Na caixa:** conversa nova com o selo da origem ("Site do escritório") e os campos numa nota interna; aparece em
   "Todas" e, se a IA não puder chamar, em "Precisa de você" com o motivo.
8. **A IA chama:** com consentimento marcado e template aprovado, sai a primeira mensagem pelo template da fonte
   (as variáveis vêm dos campos: `{{nome}}`). Sem consentimento: não envia, passa ao humano com o motivo.
9. **Limites:** 60 por minuto por fonte (`429`), corpo até 64 KB (`413`), campos desconhecidos guardados até 50.
10. **Histórico da fonte:** cada chegada com resultado (criado, repetido, recusado com motivo) por 365 dias.
11. **Outro tenant:** token de outro escritório nunca cria lead aqui; a fonte é achada só pelo token.

## Fora do escopo (parte A)

Funil (parte C), Lead Ads (parte B), webhook de saída (parte D), mapear campo por campo pela tela (depois).

## Dados

Padrão proposto (dono: módulo novo `captacao`): `fontes_de_lead` (tenant, nome, token único, segredo cifrado, template,
ativa), `chegadas_de_lead` (fonte, resultado, motivo, id externo, contato, recebida_em; único por fonte+id externo).

## Riscos

- Mensagem automática a quem não consentiu: bloqueada pelo cenário 8.
- URL pública atacada: token longo, rate limit, corpo máximo, assinatura opcional.
