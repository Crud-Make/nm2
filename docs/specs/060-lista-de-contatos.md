# 060 — Lista de contatos

- **Status:** aprovada pelo Thiago em 20/11/2026 ("aprovado a 060"), com as propostas dos A DEFINIR

## Definição do dono

- **Quem usa:** o atendente (Thiago, 20/11/2026, escolheu "Achar e abrir").
- **Por quê:** achar um contato por nome ou telefone e chegar na ficha ou na conversa dele. Hoje só se chega a um contato
  pela caixa de entrada (`docs/produto/features.md:19`, item 5: "falta a lista com busca").
- **A ideia:** "Atendente busca por nome ou telefone, vê a lista e abre a ficha ou a conversa. Só supervisiona, sem
  cadastro manual."
- **O que a pessoa vê:** A DEFINIR. Proposta: tabela com nome, canal, telefone, etiquetas, etapa do funil e última
  atividade; campo de busca no topo; "Carregar mais" no fim.

## Problema

Para achar um cliente que não está nas conversas recentes, o atendente rola a caixa ou usa a busca de outra tela
(controladoria, financeiro, minuta), que só acha pelo nome e devolve 10 (`contrato/openapi.yaml`, `buscarContatos`).
Telefone não é buscável em lugar nenhum. No nm-connect, o contato do WhatsApp sem nome cadastrado era 15 de 33 e
sumia da busca, e o agente desistia de marcar retorno por não achar quem existia
(`nm-connect app/api/v1/contacts/_handler.ts:203-221`).

## Comportamento esperado

Padrão proposto (nm-connect `app/app/contacts/_client.tsx`, `components/contacts/ContactsTable.tsx`,
`app/api/v1/contacts/_handler.ts`; NM ONE `pages/ControladoriaPage.tsx`). O Thiago muda se quiser.

1. **Dado** um escritório com contatos, **quando** o atendente abre `/contatos` sem busca, **então** vê os 50 mais
   recentes por última atividade (a última mensagem de qualquer conversa do contato; sem conversa, a data de criação),
   do mais novo ao mais velho, empate pelo `id`.
2. **Dado** mais de 50 contatos, **quando** clica em "Carregar mais", **então** vêm os 50 seguintes pelo cursor, sem
   repetir nenhum, mesmo que chegue mensagem nova no meio (paginação por cursor de `(ultima_atividade, id)`). O contato
   que recebe mensagem durante a leitura sobe para o topo e só reaparece ao recarregar a lista.
3. **Dado** um contato "João Silva", **quando** busca "joao" ou "JOÃO", **então** ele aparece (sem diferenciar
   maiúscula nem acento).
4. **Dado** um contato de WhatsApp `5532984793302`, **quando** busca "984793302", "32984793302" ou "(32) 98479-3302",
   **então** ele aparece (a busca compara só os dígitos com o número do contato; com 10 ou 11 dígitos, acha também com o
   55 na frente). Termo com letra (ex.: "Maria 2") busca só pelo nome, para "a1" não casar com todo número.
5. **Dado** uma busca com menos de 2 caracteres úteis (ex.: "a", "()"), **então** a lista volta ao estado sem busca e o
   servidor recusa com 400 se chamado direto (nm-connect #1835: "a" devolvia a base inteira).
6. **Dado** um contato sem nome, **então** a linha mostra o telefone formatado (WhatsApp) ou "Sem nome" (Instagram),
   nunca o id da Meta (nm-connect `lib/contacts/rotulo-do-contato.ts:62-70`).
7. **Dado** um contato com conversa, **quando** o atendente clica na linha, **então** abre a caixa nessa conversa
   (`/caixa?aba=todas&conversa=<id>`, a mais recente do contato; a aba "todas" garante que a conversa está na lista).
8. **Dado** um contato sem conversa, **então** a linha mostra "Sem conversa" e não abre nada.
9. **Dado** um contato bloqueado (pediu para parar, spec do opt-out), **então** a linha mostra o selo "Bloqueado".
10. **Dado** um contato de outro escritório, **então** ele nunca aparece, nem pela busca nem pelo cursor.
11. **Dado** uma busca sem resultado, **então** a tela diz "Nenhum contato com <termo>" e oferece limpar a busca.
12. **Dado** um cursor adulterado, **então** 400, sem detalhe interno.

## Fora do escopo

Criar, editar, apagar, fundir duplicados, importar e exportar contato; filtro por etiqueta, origem ou etapa; ordenar
por coluna; editar etiqueta na lista. (Thiago escolheu "Achar e abrir", não "Achar + editar" nem "Gestão completa".)
Ficha nova: a ficha continua a do painel do contato na caixa.

## Dados

Sem tabela nova. Leitura de `contatos` (dono: módulo `contato`), com a conversa mais recente, as etiquetas (união das
`conversas.etiquetas` do contato), a etapa (`contatos_funil` → `etapas_funil`) e o bloqueio.

- **Índice novo** (migration, `CREATE INDEX CONCURRENTLY`): `conversas (tenant_id, contato_id, ultima_mensagem_em DESC)`
  se o `consultor-banco` não achar um que sirva. Busca por nome com `ILIKE` em até ~10 mil contatos por escritório não
  pede índice de texto agora.
- **Acento:** A DEFINIR. Proposta: comparar com `lower(translate(nome, 'áàâãäéèêëíìîïóòôõöúùûüç', 'aaaaaeeeeiiiiooooouuuuc'))`
  dos dois lados, sem extensão nova (a `unaccent` seria peça nova, `AGENTS.md` item 7).
- Só leitura: sem corrida nem idempotência a garantir.

## API

`GET /v1/contatos/lista` (rota nova em `api/cmd/nm/rotas_contato.go`, módulo `contato`):

- `x-auth: sessao`, `x-papel: atendente`, `x-tenant: sessao`, `x-limites: { rate-limit: "120/min por sessao", corpo-max: 0 }`, `x-externos: []`.
- Query: `busca` (opcional, 2 a 80), `cursor` (opcional, opaco), `limite` (opcional, 1 a 100, padrão 50).
- 200: `{ itens: [{ id, nome, canal, telefone?, etiquetas[], etapa?, ultimaAtividade, conversaId?, bloqueado }], proximo? }`.
- 400 (busca curta ou cursor inválido), 401, 429.
- `x-agente: nao`, motivo: lista para a tela; o agente acha o contato pelo `buscar_contato` (abaixo).

## Agente integrado

**Agentic Feature.** O agente já tem `buscar_contato` (`GET /v1/contatos`), que só acha pelo nome. Ele passa a achar
pelo telefone e sem acento, com a mesma regra dos itens 3, 4 e 6 (uma função só no módulo `contato`).

- **Ferramenta:** `buscar_contato` (sem rota nova; muda a descrição no contrato para "pelo nome ou telefone").
- **Não pode:** listar a base inteira nem paginar (continua com até 10 por busca).
- **Teste:** o agente pede "984793302" e recebe o contato `5532984793302`; pede "joao" e recebe "João".

## Riscos

- Mudar a busca do `buscar_contato` muda o resultado das telas que já o usam (controladoria, financeiro, marketing,
  minuta): passam a achar também por telefone e sem acento. Volta atrás revertendo o PR.
- Lista pesada em escritório grande: limite de 100 por página e índice acima.

## Valor e medição

- **Loop de valor:** procurar cliente → digitar nome ou telefone → abrir a conversa → atender com o histórico à mão.
- **Hipótese:** com busca por telefone e sem acento, o atendente acha o contato na primeira busca e o agente para de
  dizer que não achou quem existe.
- **Métrica principal:** buscas na lista que terminam em clique numa linha / buscas feitas.
- **Métricas de proteção:** tempo da resposta da lista (p95 abaixo de 300 ms); `buscar_contato` do agente com zero resultado.
- **Eventos:** `contato.lista_buscada.v1` (tamanho do termo, só dígitos ou não, quantos achou; sem o termo) e
  `contato.lista_aberta.v1` (posição da linha clicada).
- **Linha de base:** primeira medição.
- **Comparar em:** 14 dias de uso → manter, ajustar ou remover.

## Como medir

Os dois eventos acima e a taxa de `buscar_contato` sem resultado nos atendimentos do agente, antes e depois.
