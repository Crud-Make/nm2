# 010 — Caixa de entrada: funções trazidas do nm-connect

- **Status:** aprovada pelo Thiago em 23/10/2026 ("pronto mapeou vamos agregar agora essas micro funções dentro da caixa da entrada")

## Definição do dono

- **A ideia:** "vamos estudar uma feature e ver se no nm-connect tem, o agente mapeia, por exemplo a feature inbox, quais
  funções tem lá que dá pra reciclar pra nós"; "vamos agregar agora essas micro funções dentro da caixa de entrada".
- **Quais:** as 5 recomendadas no estudo (`docs/produto/estudos/inbox.md`). Regras do nm-connect como padrão proposto.

## Comportamento esperado

**1. Cartão "por que a IA passou para você"** (nm-connect `lib/escalacao/cartao-da-passagem.ts`)
1. Conversa com `atendimento = aguardando_humano` mostra no topo do histórico: o motivo em português, há quanto tempo
   espera (`aguardandoDesde`), a última fala do cliente (texto puro, link nunca vira link) e o gesto certo:
   sem dono → "Assumir e responder"; dono sou eu → nada; dono é outro → "Fulano está atendendo".
2. Motivo de opt-out provável nunca oferece "responder": só "Ver conversa".

**2. Mensagem presa vira falha** (nm-connect `app/api/v1/cron/recover-stuck-messages/route.ts`)
3. Mensagem enviada parada em `enviando` há mais de 5 min vira `falhou`, motivo "A Meta não confirmou o envio em 5 min.
   Confira antes de reenviar."; nunca reenvia sozinha. Job do River a cada minuto, por lote, filtrando tenant.

**3. Relógio da janela e motivo do envio bloqueado** (nm-connect `components/inbox/JanelaSelo.tsx`, `lib/inbox/motivo-do-envio-bloqueado.ts`)
4. Com a janela aberta, o rodapé do WhatsApp mostra "Janela fecha em 2h10" (minutos, recalcula a cada 30 s);
   faltando 2 h ou menos fica em destaque. Menos de 1 min: "menos de 1 min".
5. Um lugar só decide o texto de envio bloqueado: janela fechada ("Janela de 24 h fechada há 3h; o cliente precisa
   escrever ou use um template") e cliente que nunca escreveu.

**4. Notas internas** (nm-connect migration 0063, `conversations/[id]/notas`)
6. Na conversa, "Nota interna" abre um campo; a nota aparece no histórico com fundo diferente, autor e hora, e
   nunca sai pelo canal. Até 4096 caracteres. Outro tenant: `404`.

**5. Busca e contadores** (nm-connect `lib/inbox/termo-de-busca.ts`, `conversations/counts/route.ts`)
7. Busca por nome do contato, telefone (a partir de 4 dígitos) ou texto da prévia; menos de 2 letras não busca.
8. As abas mostram o número de conversas com os mesmos filtros da lista ("Precisa de você 3", "Todas 12").
9. Filtro ou busca sem resultado mostra "Nenhuma conversa com esses filtros" e "Limpar filtros", nunca "caixa vazia".

## Fora do escopo

Menção de atendente na nota (precisa de central de avisos), aba "Minhas", tempo real (parte B da 003), aviso sonoro.

## Dados

`notas_conversa` (dono: `conversa`): id, tenant_id, conversa_id, autor_id (FK usuarios, mesmo tenant), texto, criada_em;
índice `(tenant_id, conversa_id, criada_em)`. Busca: índice para `contatos.nome` se o EXPLAIN pedir.

## API

`listarConversas` ganha `busca`; `contarConversas`; `listarNotas`, `criarNota` (contrato).
