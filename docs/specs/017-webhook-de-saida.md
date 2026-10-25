# 017 — Webhook de saída (avisar outro sistema)

- **Status:** aprovada pelo Thiago em 25/10/2026 ("SIM APROVE")

Parte D da [011](011-captacao-de-leads.md). A entrada (parte A) já existe; esta spec é só a saída.

## Definição do dono

Respostas do Thiago, com as palavras dele (25/10/2026).

- **A ideia:** "ponha a opção de webhooks também que tem no nm-connect" (011); "essa feature [é] pra tipo conectar outros sistemas".
- **Como configura:** "Cadastro de endereço": em Conexões, URL + quais eventos avisar + segredo, sem depender de automação.
- **Quem usa:** admin do escritório (padrão proposto, igual à fonte de leads da 011).
- **Por quê:** levar lead, mensagem e reunião para o sistema que o escritório já usa (planilha, ERP jurídico, n8n/Zapier) sem ninguém copiar à mão.
- **O que a pessoa vê:** o padrão proposto abaixo, aprovado com a spec.

## Problema

Hoje o que acontece no NM 2.0 só existe no NM 2.0. Quem quer o lead na planilha ou no sistema do escritório copia à mão,
o contrário do princípio do produto (`rules/produto.md`). No nm-connect a saída era uma ação dentro de automação
(`lib/automation/actions/call-webhook.ts:354-515`); o NM 2.0 ainda não tem motor de automação.

## Comportamento esperado

Padrão proposto a partir do nm-connect (`call-webhook.ts`, `docs/integracao/webhooks-de-saida.md`), corrigindo o que lá falhava.

**Cadastro (Conexões → Avisar outro sistema, admin)**

1. **Criar destino:** nome, URL `https` e os eventos marcados numa lista. O segredo é gerado pelo sistema e mostrado
   uma vez para copiar; depois aparece só "definido" (nm-connect `ActionConfigForm.tsx:496-520`).
2. **URL perigosa:** **quando** a URL é `http`, `localhost`, IP privado, link-local, metadado da nuvem ou um nome que
   resolve para um desses, **então** o cadastro é recusado com o motivo; a mesma checagem roda de novo no envio,
   pelo IP resolvido (anti-DNS-rebinding; nm-connect `outbound-url.ts:23-37`, `outbound-ip.ts`).
3. **Testar:** o botão envia o evento `teste.v1` assinado e mostra o status HTTP e o tempo da resposta.
4. **Trocar segredo:** gera um novo; durante 24 h o envio leva as duas assinaturas, para o outro lado trocar sem perder nada.
5. **Pausar e apagar:** pausado não envia nada; o que estava na fila fica parado até reativar.

**Eventos (os que o NM 2.0 já emite)**

6. Lead novo pela captação, mensagem recebida, mensagem enviada, reunião marcada, reunião desmarcada,
   conversa passada para humano. Todos ficam disponíveis; o destino novo vem com só "lead novo" marcado.

**Envio**

7. **Formato:** `POST` JSON `{evento, idEntrega, aconteceuEm, dados}`. Cabeçalhos `X-Webhook-Id`, `X-Webhook-Tentativa`
   e `X-Webhook-Assinatura: t=<segundos>,v1=<hex>`, com v1 = HMAC-SHA256(segredo, `t.idEntrega.corpo`).
   Sem o cabeçalho legado só do corpo (nm-connect manteve por compatibilidade; aqui não há legado).
8. **Dados mínimos:** só os campos públicos de cada evento (nome, telefone, e-mail, origem, etapa, data); nunca
   `tenant_id`, ids internos de usuário, nota interna, consentimento ou conteúdo de mídia (nm-connect `call-webhook.ts:195-242`).
9. **Fila de verdade:** cada entrega é um job do River gravado na mesma transação do evento; o envio nunca atrasa a
   ação que gerou o evento. (No nm-connect o retry era em memória e se perdia com o processo caindo.)
10. **Tentativas:** timeout de 10 s; fora de 2xx é falha; redirecionamento não é seguido. Novas tentativas com espera
    crescente por até 24 h (1 min, 5 min, 30 min, 2 h, 6 h, 12 h).
11. **Mesmo id:** toda tentativa e todo Reenviar levam o mesmo `idEntrega`; o outro lado descarta repetido por ele.
12. **Segredo ilegível:** a entrega **não sai** e o destino gera aviso. (No nm-connect saía sem assinatura.)
13. **Pausa sozinho:** depois de 24 h só com falha, o destino pausa e abre aviso na Central (013) com o último erro;
    ao reativar, as pendentes voltam para a fila.

**Histórico**

14. **Entregas:** cada destino lista as entregas (evento, quando, status HTTP, tentativas, erro), por 30 dias.
15. **Reenviar:** o admin reenvia qualquer entrega, com sucesso ou falha, com o mesmo `idEntrega` e os dados atuais.

**Isolamento**

16. **Dado** os escritórios A e B, **quando** acontece um evento no A, **então** só os destinos do A recebem, e o
    histórico do B não mostra nada.

**Cenários de falha (padrão proposto)**

- Destino fora do ar ou lento: tentativas do item 10, depois pausa (13).
- Primeira execução sem destino: nada é enfileirado.
- Evento repetido no NM: um `idEntrega` por evento e destino (`UNIQUE`), o job aguenta rodar duas vezes.
- Corpo de resposta enorme: lê só os primeiros 2 KB para o histórico.

## Fora do escopo

- Ação "chamar webhook" dentro de automação: entra quando o motor de automação existir.
- Filtro por condição (ex.: só leads da fonte X) e escolher campo a campo do corpo.
- Mapear campos da entrada pela tela, botão "enviar lead de teste" e formatos Respondi/RD/Elementor (melhorias da parte A, spec própria se o Thiago quiser).
- Eventos de funil (lead mudou de etapa, ganho, perdido): entram com a spec do funil.
- Marca `X-Deskcomm-*` do nm-connect.

## Dados

Dono: módulo `captacao`, que já é dono das fontes de entrada.

| Tabela | Chaves e índices |
|---|---|
| `destinos_webhook` | `tenant_id`, nome, url, eventos (`text[]`), segredo cifrado (`plataforma/cifra`), segredo anterior cifrado + validade, `ativo`, `pausado_motivo`; índice `(tenant_id)` |
| `entregas_webhook` | `tenant_id`, `destino_id`, `id_entrega` (uuid), evento, corpo, status, tentativas, último status HTTP, último erro, criada_em, entregue_em; `UNIQUE(destino_id, id_entrega)`; índice `(tenant_id, destino_id, criada_em DESC)`; limpeza com 30 dias |

## API

| Rota | `x-auth` | `x-papel` | `x-tenant` | `x-limites` | `x-externos` | `x-agente` |
|---|---|---|---|---|---|---|
| `GET/POST /destinos-webhook` | sessão | admin | sessão | padrão | — | `nao`: configuração do escritório |
| `PATCH/DELETE /destinos-webhook/{id}` | sessão | admin | sessão | padrão | — | `nao` |
| `POST /destinos-webhook/{id}/testar` | sessão | admin | sessão | 10/min | URL do cliente | `nao` |
| `POST /destinos-webhook/{id}/segredo` | sessão | admin | sessão | padrão | — | `nao` |
| `GET /destinos-webhook/{id}/entregas` | sessão | admin | sessão | padrão | — | `nao` |
| `POST /entregas-webhook/{id}/reenviar` | sessão | admin | sessão | 30/min | URL do cliente | `nao` |

## Riscos

| Risco | Defesa |
|---|---|
| SSRF: usar o servidor para atacar a rede interna ou o metadado da nuvem | Checagem na URL e no IP resolvido, a cada envio; sem redirecionamento; teste dos dois casos |
| Vazar dado pessoal para fora | Só campos públicos (8); só admin cadastra; histórico sem cabeçalho de resposta |
| Destino lento travar o sistema | Fila separada no River com limite de concorrência por destino; timeout de 10 s |
| Segredo vazado | Cifrado, mostrado uma vez, troca com 24 h de convivência |

Volta atrás: pausar ou apagar o destino; nada no NM depende da resposta.

## Valor e medição

- **Loop de valor:** lead chega → aparece sozinho no sistema do escritório → ninguém copia.
- **Hipótese:** se o NM avisar o sistema do escritório, a cópia manual de lead some porque o dado já chega lá.
- **Métrica principal:** entregas com sucesso na 1ª tentativa / total (meta ≥ 95%).
- **Métricas de proteção:** destinos pausados por falha; tempo do evento até a entrega (p95 < 1 min).
- **Eventos:** `webhook_saida.destino_criado`, `webhook_saida.entrega_falhou` (só ids, sem dado pessoal).
- **Linha de base:** primeira medição. **Comparar em:** 14 dias de uso.

## Como medir

Painel do OpenTelemetry com entregas por status e latência; aviso na Central para destino pausado.
