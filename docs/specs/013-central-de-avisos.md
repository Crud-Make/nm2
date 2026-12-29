# 013 — Central de avisos

- **Status:** aprovada pelo Thiago em 24/10/2026 ("aprovado pode imoplemenatr")

## Definição do dono

- **Quem usa:** todo usuário do escritório, admin e atendente (Thiago, 24/10: aviso "do escritório", não por pessoa).
- **Por quê:** A DEFINIR.
- **A ideia:** "a funcao que temos la em cima central de avisos" (a do nm-connect, sino no topo).
- **O que a pessoa vê:** A DEFINIR (padrão proposto abaixo: sino com contador no topo, lista de avisos abertos).

## Problema

O sistema já detecta coisas que precisam de uma pessoa (conversa passada para humano, conexão caída, mensagem presa,
template reprovado), mas cada uma só aparece na própria tela. Quem não está nela não fica sabendo.

## Comportamento esperado

Regras do nm-connect como padrão proposto (relatório do `consultor-nm-connect`, cópia em commit 7279c7a).

**Sino**
1. **Dado** avisos abertos no tenant, **quando** qualquer tela carrega, **então** o sino no topo mostra quantos estão
   abertos (contagem separada da lista, sem limite; acima de 99 mostra "99+"). Zero: sino sem número.
   (`components/shell/AlertsBell.tsx:15-56`, `app/api/v1/ai/inbox/route.ts:73-77`)
2. **Quando** clica no sino, **então** abre a Central: abas "Abertos" e "Resolvidos" (`AgentInboxList.tsx`).
3. A contagem e a lista se atualizam a cada 30 s (polling; `hooks/ai/useAgentInbox.ts:34-36`). Sem peça nova.

**Lista**
4. Abertos em ordem de gravidade (crítico, atenção, informação) e depois do mais recente; uma consulta por gravidade,
   para um crítico antigo não sumir atrás de 50 informativos (`route.ts:61-71`). Resolvidos: mais recente primeiro.
5. 50 por página, máximo 200 (`route.ts:26-29`).
6. Cada linha: gravidade, tipo em português, "há X", título, corpo curto e o botão do destino (abrir a conversa,
   abrir Conexões, abrir Templates). O destino é montado pelo servidor a partir de (tipo, referência); o navegador
   nunca monta URL de texto livre (`lib/ai/inbox-destino.ts:7-36`).
7. Botão de destino respeita o papel: Conexões e Templates só admin; atendente vê "sem permissão", sem link.
8. Título e corpo sem dado pessoal do cliente (a Central é lida pelo escritório todo; o contexto fica na conversa,
   `inbox-destino.ts:65-69`). Ex.: "Conversa aguardando atendente", nunca o nome ou o telefone.

**Resolver**
9. "Marcar resolvido" por item; "Reabrir" na aba Resolvidos. Nada é apagado (`[id]/route.ts:5,54-90`).
10. "Resolver todos": o servidor resolve todos os abertos do tenant, não só os 50 da tela (`resolve-all/route.ts:3-6`).
    Só aparece na aba Abertos com itens.
11. **Resolve sozinho quando a causa some** (zero trabalho manual): conversa assumida ou devolvida fecha o aviso dela;
    conexão reconectada fecha o aviso de queda; template aprovado ou apagado fecha o de reprovação.
12. **Dedup:** um aviso aberto por (tipo, referência) garantido por índice único parcial, não por `not exists`
    (issue #880 do nm-connect). Repetir o evento não cria segundo aviso. Reabrir com outro igual aberto: `409`.

**Quem gera (só o que já existe no NM 2.0)**
13. Conversa vai para `aguardando_humano` → "Conversa aguardando atendente", atenção, destino a conversa (spec 003/010).
14. Mensagem presa vira `falhou` (job da 010) → um aviso por tenant por rodada, não um por mensagem
    (`docs/business-rules/00-business-rules-catalog.md:257`), atenção, destino a Caixa.
15. Conexão WhatsApp, Instagram ou Outlook cai / token vencido (spec 007) → crítico, destino Conexões. No WhatsApp, um
    aviso por número: só o do token recusado.
16. Agenda Google desconectada (`invalid_grant`, spec 006) → crítico, destino Agenda.
17. Template reprovado pela Meta (spec 009) → atenção, destino Templates.
18. O aviso nasce na mesma transação do fato (decisão 001).

**Falhas**
- Primeira execução: Central vazia, texto "Nenhum aviso aberto".
- API fora do ar no polling: sino mantém o último número, sem erro na tela; a Central mostra "Não foi possível carregar".
- Resolver todos falha no meio: "Alguns avisos podem não ter sido resolvidos; confira a lista" (`AgentInboxList.tsx:70-73`).
- Tenant: aviso de outro tenant nunca aparece nem é resolvido (404).

## Fora do escopo

- Lido/não lido por usuário e aviso endereçado a uma pessoa (o nm-connect também não tinha).
- Som e push no celular (precisa de service worker e arquivo de som: decisão nova).
- Tempo real por SSE: entra quando a parte B da 003 existir; até lá, polling.
- Menção de atendente na nota (010): depende desta; fica para depois.
- Tipos que dependem de peça inexistente: orçamento de IA, propostas, follow-up (fase 2), `qr_rescan` (WAHA, descartado),
  cobrança de revendedor.
- Limpeza ou expiração de resolvidos.

## Dados

Módulo dono: `aviso` (novo, `api/internal/aviso/`).

`avisos`: `id`, `tenant_id`, `tipo` text, `gravidade` text (`informacao|atencao|critico`), `titulo`, `corpo`,
`ref_tipo`, `ref_id` uuid (sem FK; destino), `status` (`aberto|resolvido`), `criado_em`, `resolvido_em`, `resolvido_por` (usuário, nulo se automático).
- Tipo validado no Go (lista fechada no código + teste), não CHECK que cresce a cada tipo (dívida do nm-connect).
- Índices: `(tenant_id, gravidade, criado_em desc) where status='aberto'`; `(tenant_id, criado_em desc)`;
  único parcial `(tenant_id, tipo, ref_id) where status='aberto'` (dedup; `ref_id` nulo usa `tipo` só).
- Produtores chamam `aviso.Abrir`/`aviso.Resolver` dentro da transação deles (`ON CONFLICT DO NOTHING`).

## API

| Rota | x-auth | x-papel | x-tenant | x-limites | x-agente |
|---|---|---|---|---|---|
| `GET /v1/avisos?status=&limite=` | sessao | atendente | sessao | limite ≤ 200 | `sim`: o agente lê o que espera humano |
| `GET /v1/avisos/contagem` | sessao | atendente | sessao | — | `nao` |
| `PATCH /v1/avisos/{id}` (`status`) | sessao | atendente | sessao | — | `sim` |
| `POST /v1/avisos/resolver-todos` | sessao | atendente | sessao | — | `nao`: lote só pela tela |

Resposta da lista já traz `destino` (`{rota, rotulo}` ou `{semPermissao: true}`). `x-externos`: nenhum.

## Riscos

- Alarme repetido enterra o aviso certo: dedup no banco (12) e um aviso por rodada (14).
- Produtor esquece de resolver: o critério 11 tem teste por produtor.
- Volta atrás: esconder o sino no front; a tabela fica.

## Valor e medição

- **Loop de valor:** algo precisa de gente → sino mostra → um clique leva ao lugar → resolve → aviso fecha sozinho.
- **Hipótese:** com o sino, conversa passada para humano é assumida mais rápido, porque ninguém precisa estar na Caixa.
- **Métrica principal:** tempo entre `aguardando_humano` e assumir (mediana).
- **Métricas de proteção:** avisos abertos há mais de 24 h; % resolvidos na mão vs. sozinhos (muito manual = produtor sem auto-resolver).
- **Eventos:** `aviso.aberto.v1`, `aviso.resolvido.v1` (tipo, gravidade, automático ou não; sem dado pessoal).
- **Linha de base:** primeira medição.
- **Comparar em:** 7 dias de uso.

## Como medir

Consulta em `avisos` + `conversas`: mediana do tempo até assumir, antes e depois.
