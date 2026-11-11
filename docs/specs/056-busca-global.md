# 056 — Busca global com IA

- **Origem:** migração do NM ONE (`supabase/functions/ia-busca/index.ts`, `src/hooks/useGlobalSearch.ts`, `src/components/layout/GlobalSearchBar.tsx`)
- **Status:** migração do NM ONE

## Definição do dono

- **Quem usa:** a equipe do escritório (papel atendente ou acima).
- **Por quê:** achar na hora o contato, o processo, a conversa ou a tarefa sem abrir tela por tela.
- **A ideia:** a barra do topo do NM ONE — busca por texto enquanto digita e, quando a pessoa pede, a IA investiga e responde citando onde achou.
- **O que a pessoa vê:** um campo "Pesquisar (Ctrl K)" no topo; a lista agrupada por tipo; o botão "Investigar com a IA".

## Problema

O NM 2.0 não tem busca global: para achar "a conversa em que a Maria falou da perícia" é preciso abrir a caixa e rolar.

## Comportamento esperado

1. **Dado** a barra no topo, **quando** a pessoa aperta Ctrl/⌘+K, **então** o campo ganha o foco; Esc e clique fora fecham a lista (`GlobalSearchBar.tsx:68-90`).
2. **Dado** 2 ou mais caracteres, **quando** a pessoa para de digitar por 280 ms, **então** `GET /v1/busca` procura em contatos (nome, telefone), processos (CNJ, nome do cliente), mensagens (texto) e tarefas (descrição), até 4 por tipo (`GlobalSearchBar.tsx:60-63`, `useGlobalSearch.ts:113-129`).
3. **Dado** a busca, **então** os termos são a frase inteira mais cada palavra útil, sem as palavras vazias, e o CNJ digitado com pontuação também acha o gravado só com números (`useGlobalSearch.ts:75-87`).
4. **Dado** um resultado, **quando** a pessoa clica, **então** abre a tela do tipo: processo → Processos, tarefa → Tarefas, contato e conversa → Caixa (`useGlobalSearch.ts:36-49`).
5. **Dado** a lista aberta, **quando** a pessoa clica em "Investigar com a IA", **então** a pergunta vai em `POST /v1/busca/ia` só ao enviar — cada pergunta é paga (`useGlobalSearch.ts:148-155`).
6. **Dado** a pergunta, **então** a IA (modelo rápido) devolve de 2 a 8 termos com sinônimos ("encostado" = auxílio-doença); se a IA falhar, vão as palavras da pergunta (`ia-busca/index.ts:150-167`).
7. **Dado** os termos, **então** o banco procura até 10 por tipo, a IA lê até 30 trechos em rodízio por tipo e escreve a resposta citando [n], com "não encontrei" e até 3 "buscar também" (`ia-busca/index.ts:214-316`).
8. **Dado** o parecer, **então** os achados sobem na ordem da IA com o [n] e o porquê; número citado que não existe é descartado (`ia-busca/index.ts:283-296`).
9. **Dado** a IA sem chave, **quando** a pessoa investiga, **então** 503 `sem_chave` e a tela diz que a busca por texto continua (Thiago: "sem chave da IA, a busca por texto continua").
10. **Dado** o teto do mês estourado (spec 023), **então** 503 `sem_credito`, sem chamar a IA; todo custo soma no tenant da sessão.
11. **Dado** as perguntas anteriores da mesma investigação, **então** as 3 últimas vão junto para "e o processo dela?" saber quem é "ela" (`ia-busca/index.ts:144-148`).
12. **Dado** qualquer busca, **então** só aparecem linhas do tenant da sessão.

Cenários de falha: pergunta com menos de 2 caracteres → 422 sem chamar a IA; IA lenta → 30 s e parecer de reserva com os trechos; banco fora → 500 sem detalhe; corpo acima de 16 KB → 413.

## Fora do escopo

- Ligações, fatos, documentos, modelos, audiências, chat da equipe e legislação (o NM ONE busca; aqui entram numa parte seguinte, cada tipo pela própria tabela).
- As mensagens em volta do trecho (`ia-busca/index.ts:231-253`), a linha do tempo e os próximos passos do parecer.
- Busca sem acento (o NM ONE usa `unaccent`; aqui exige extensão nova — decisão a escrever).
- Abrir direto o item (a conversa do contato, o processo pelo id): hoje abre a tela do tipo.

## Dados

Sem tabela nova. Leitura só, sempre por `tenant_id`, de `contatos`, `processos`, `mensagens` (+ `conversas`) e `tarefas`, numa consulta própria do módulo `busca` (o `back/banco/sqlc.yaml` é do núcleo, decisão 020).

## API

`GET /v1/busca?q=` e `POST /v1/busca/ia` em `contrato/openapi.yaml`, registradas em `back/cmd/nm/rotas_busca.go`.

## Agente integrado

- **Tipo:** Embedded AI Agent — a IA embutida na barra que a pessoa aciona.
- **Ferramentas (`x-agente`):** nenhuma nova. As duas rotas são `x-agente: nao`.
- **O que o agente não pode fazer:** o agente do atendimento fala com um cliente e não pode ler conversas de outros clientes; por isso não ganha a busca global.
- **Teste que prova:** `back/internal/busca/busca_test.go` (termos, teto, sem chave, citação inventada descartada).

## Riscos

- ILIKE sem índice em `mensagens`: varredura por tenant; medir e, se passar de 1 s, índice trigram (decisão nova).

## Valor e medição

- **Trabalho manual que elimina:** abrir telas e rolar conversas para achar uma informação que o sistema já tem.
- **Hipótese:** com a barra, achar contato/processo/conversa cai para menos de 10 s.
- **Métrica principal:** buscas com clique em resultado / buscas feitas.
- **Métricas de proteção:** custo da IA por tenant (teto 023); p95 do `GET /v1/busca`.
- **Eventos:** nenhum novo; o log `busca: ia` traz tokens e custo, sem texto da pergunta.
- **Linha de base:** primeira medição.
- **Comparar em:** 14 dias de uso → manter, ajustar ou remover.
