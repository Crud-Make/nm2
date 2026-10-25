# 013 — Caixa de entrada: primeira tela igual à do nm-connect

- **Status:** aprovada pelo Thiago em 24/10/2026 ("sim")

## Definição do dono

- **Pedido (Thiago, 24/10/2026):** "essas coisas tem na primeira tela ali no inbox vamos clonar pra nossa menos a
  opcao de conatos do lado". "Essas coisas" = a lista dele: "Lista com 'Carregar mais' e atualização em tempo real;
  contadores de abas; marca como lida ao abrir; item com nome, prévia, etiquetas, canal, tempo de espera e avatar;
  erro com 'Tentar novamente' e estado vazio por filtro".
- **Quem usa / por quê:** "atendente e dono"; "achar rápido o que é meu" (spec 012).
- **O que a pessoa vê:** a primeira tela do inbox do nm-connect, em duas colunas (lista e conversa), sem o painel do
  contato do lado.

## Já existe ou já está em outra spec (não repete aqui)

| Pedido | Onde |
|---|---|
| "Carregar mais" (botão, cursor) | 003 critério 3; `web/src/features/caixa-de-entrada/componentes/lista/lista-de-conversas.tsx:101` |
| Tempo real | 003 parte B; branch `feat/caixa-tempo-real` |
| Contadores das abas, abas Fila/Minhas/Automático/Todas | 010 item 8; 012 |
| Marca como lida ao abrir, até a última vista (melhor que o nm-connect, que zerava cego) | 003; `componentes/conversa/historico.tsx:145-148` |
| Avatar, nome, prévia, não lidas, tempo de espera, canal no avatar | `componentes/lista/item-da-conversa.tsx` |
| Etiquetas e filtro E/OU | 012 |
| Vazio por filtro com "Limpar filtros" | 010 item 9 |

## Comportamento esperado

Só a diferença entre a tela do nm-connect e a nossa. Regras de lá como padrão proposto
(consultor-nm-connect, `~/Projetos/sandbox/nm-connect`).

**Item da lista** (nm-connect `components/inbox/ConversationListItem.tsx`)
1. Etiquetas da conversa: no máximo 2 chips na terceira linha do item e "+N" para o resto (`:152-154`, `:368`).
2. **Só o que diferencia aparece:** o nome de quem atende só quando a página tem mais de um dono e a aba não é
   Minhas; o selo de quem atende não aparece na aba Automático (`ConversationList.tsx:98-114`).
3. **Na Fila**, o item mostra a posição ("1º", "2º"...) e o horário do canto passa a ser desde quando o cliente espera,
   com dica "Desde quando o cliente espera resposta" (`ConversationListItem.tsx:175-177`, `:285-297`, `:329`). A
   posição é o lugar na lista, na mesma ordem do servidor (`aguardando_desde`).
4. Nome em negrito quando há não lidas (`:301-308`).

**Erro e carregamento** (nm-connect `ConversationList.tsx:128-159`, issue #2366)
5. O erro com "Tentar novamente" só aparece quando não há nenhuma lista na tela. Recarga que falha com a lista
   aberta mantém a lista e mostra um aviso curto ("Não deu para atualizar as conversas"), sem trocar a tela por erro.
6. O esqueleto só aparece na primeira carga; recarga nunca volta ao esqueleto.

**Vazio** (nm-connect `components/inbox/EmptyPorFiltro.tsx:27-46`)
7. O vazio por filtro lista os filtros ligados: "Ativos: Não lidas · Etiqueta", separados por " · ", na ordem não
   lidas, busca, etiquetas, canal, número. A aba não conta como filtro.
8. Vazio por filtro com página seguinte ainda mostra "Carregar mais" (`ConversationList.tsx:176-180`).

**Conversa**
9. Sem conversa aberta, a coluna da direita mostra "Escolha uma conversa" e "Ou navegue com J e K"; J e K abrem a
   próxima e a anterior da lista (nm-connect `InboxLayout.tsx:803-804`, `InboxKeyboardShortcuts.tsx`). Atalho não
   dispara com o foco num campo de texto.
10. A conversa aberta fica na URL (`?id=`) e abre direto por link, mesmo fora da aba atual, buscada junto com a lista
    e não depois (`InboxLayout.tsx:340-363`).
11. No celular, uma coluna por vez; "‹ Conversas" volta para a lista (`InboxLayout.tsx:71-76`, `:671`).

**Falhas**
12. Conversa do link apagada ou de outro escritório: "Conversa não encontrada." no lugar do chat; a lista segue.

## Fora do escopo

- O painel do contato do lado (`CRMSidePanel.tsx`) e a gaveta "Ficha" (Thiago: "menos a opcao de conatos do lado").
- Ações do cabeçalho que dependem de peça que não existe: fechar, reabrir, arquivar (012: "deixar para depois"),
  transferir (feature 4), pausar o automático, marcar como pessoal.
- Selo de setor e de grupo (012); bolinha roxa de IA (`rules/produto.md`, `telas.md`).
- Visto azul para o cliente ao abrir: o nm-connect não mandava (`hooks/inbox/useMarkAsRead.ts`); é decisão nova.
- Divisórias arrastáveis além da que já existe.

## Dados

Nenhuma tabela nova. As etiquetas no item dependem da coluna `conversas.etiquetas` da 012.

## API

Nenhuma rota nova. O item lê `etiquetas` do `ConversaResumo` (012).

## Riscos

Depende da 012 (etiquetas) e do tempo real (`feat/caixa-tempo-real`) entrarem antes; sem a 012, o critério 1 espera.

## Valor e medição

- **Loop de valor:** abrir a caixa → ver a posição na Fila e quem espera há mais tempo → abrir com J → responder.
- **Hipótese:** com a posição na Fila e o horário da espera no canto, o atendente pega primeiro quem espera há mais
  tempo, e o tempo de espera na Fila cai.
- **Métrica principal:** a mesma da 012 (tempo de `aguardando_desde` até a primeira resposta do atendente).
- **Métricas de proteção:** erro na listagem; recarga com falha.
- **Eventos (sem dado pessoal):** `caixa.atalho_usado` (tecla), `caixa.recarga_falhou`.
- **Linha de base:** primeira medição. **Comparar em:** 7 dias de uso.
