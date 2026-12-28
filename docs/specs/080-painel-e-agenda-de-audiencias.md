# 080 — Painel e agenda de audiências, com o Caco

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); os `A DEFINIR` seguem a proposta padrão. Continua a spec 079.

## Definição do dono

Thiago, 17/12/2026: "ao clicar fosse tipo um dashboard [...] mostrando a quantidade de audiencias que ainda falta no
mes, quantas ja tem link ou local, quantas o cliente já esta ciente etc, me traga esses dados em forma de dados ou
gráfico [...] Quero que tenha uma agenda logo de inicio, a agenda tem a opção de ser vizualzada de forma semanal ou
mensal, [...] eu posso selecionar o dia e horario para colocar igual na agenda normal, deixe mais organizada a parte de
colocar os dados, não coloque como titulo como o nome do cliente, deixa essa parte em aberto para colocar o titulo que
quiser na audiencia, e resolva qualquer pendencia [...] pode tirar aqueles filtros [...] para ficar mais simplificado
[...] coloque uma parte onde eu posso ativar o caco para ele fazer as perguntas ou resumo do processo eu podendo anexar
o processo ou se ele tiver acesso já fazer de forma automatica. essa parte do caco faça de forma animada [...] faça todo
esse setor do menu com cores de varias tonalidades de azul".

## Comportamento esperado

Tela `/audiencias` (de cima para baixo), toda em tons de azul (marinho, azul, azul-claro), claro e escuro:

1. **Painel do mês:** cartões com números de `GET /v1/audiencias/numeros-do-mes?mes=` — faltam no mês, realizadas,
   com link, só local, sem local nem link, cliente ciente × não ciente, testemunhas pendentes, preparo médio e completos;
   um gráfico de barras por dia do mês e um por tipo. Setas trocam o mês do painel.
2. **Agenda logo abaixo:** alternância "Semana" e "Mês". Na semana, a grade tem horários (7h às 20h, linhas de 1 h);
   na vista de mês, dias com as audiências do dia. Semana, mês e lista mostram todas as audiências do período.
3. **Clicar num horário vazio** (semana) ou num dia (mês) abre "Nova audiência" com a data e a hora já preenchidas
   (no mês, 09:00). Clicar numa audiência abre a gaveta da spec 079.
4. **Cartão e gaveta mostram o título** da audiência; sem título, "<Tipo> · <Cliente>". O cliente nunca é o título.
5. **Nova audiência organizada** em seções: "Audiência" (título livre, tipo, data e hora), "Cliente e processo",
   "Onde" (link da sala ou local) e "Responsáveis". Erro perto do campo.
6. **Sem a barra de filtros e os números antigos do topo:** a tela abre só com cabeçalho (título, "Nova audiência",
   "Importar pauta"), o painel, a agenda e o Caco. A lista continua acessível como terceira vista ("Lista"), sem filtros.
7. **Caco:** um bloco "Caco" na tela (ao lado ou abaixo do painel) e na gaveta. A pessoa escolhe a audiência (na gaveta,
   já vem escolhida), "Resumo do processo" ou "Perguntas para as testemunhas", e pode anexar o processo (texto ou PDF) e
   escrever o pedido. Com processo ligado, faz sozinho. Enquanto prepara, o Caco aparece animado (a logo `/caco.webp`
   com movimento suave e as frases de andamento); o resultado entra com a tipografia do sistema escrevendo-se na tela
   (revelação progressiva, respeitando `prefers-reduced-motion`). Baixar PDF e Word continuam (spec 079).
8. **Título no servidor:** `titulo` opcional (até 200) na criação e na edição; null ou vazio limpa; volta na lista e no
   detalhe.

Pendências a resolver junto: o filtro `?tipo=` inválido deve dar 400 (`TestAudiencias_ListaResumoEdicao`); a página
da audiência ainda escreve "Preparar com IA" e "gerado por IA" (proibido por `rules/telas.md`).

## Dados

`audiencias.titulo text NULL CHECK (char_length(titulo) <= 200)`, migration nova. Os números do mês saem de
`audiencias` + barema + testemunhas, no fuso `America/Sao_Paulo`, filtrados por `tenant_id`.

## API

- `GET /v1/audiencias/numeros-do-mes?mes=AAAA-MM` (nova; sessão, atendente, 120/min; 400 fora do formato).
- `titulo` em `AudienciaDaLista`, `criarAudiencia` e `editarAudiencia`.

## Agente integrado

**Embedded AI Agent**: o Caco embutido na tela e na gaveta prepara resumo, perguntas ou o pedido livre (rota da spec
079, `x-agente: nao` com o motivo da spec 055). Não grava nada, não cita jurisprudência e não inventa fato. Teste: os
testes do preparo da spec 079 e o teste de tela que manda o pedido do bloco do Caco.

## Valor e medição

Quem abre Audiências vê de cara o que falta no mês e o que não está pronto (sem link, cliente não ciente,
testemunha pendente), sem abrir audiência por audiência. Medida: audiências sem link ou sem cliente ciente a 3 dias da data.
