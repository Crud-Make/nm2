# 069 — E-mails dos advogados em Processos: as movimentações dos tribunais chegam sozinhas

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Origem:** NM ONE `5fc32e5` (`src/components/processos/EmailsDeMovimentacao.tsx`, `supabase/functions/receber-movimentacao`,
  `20260924_caixas_de_movimentacao.sql`). Completa a [004](004-movimentacoes-por-email.md) e escreve a regra das caixas
  por advogado que já estão no código (`api/migrations/0161_cria_caixas_movimentacao.sql`) sem spec (026:164 as punha fora).

## Definição do dono

- **Quem usa:** os advogados ("doutores") e a equipe.
- **Por quê:** "processo: local para adicionar email para ele colocar lá as movimentações que chegam dos tribunais nos
  emails dos doutores" (Thiago, 13/12/2026).
- **A ideia:** em Processos, um lugar para cadastrar o e-mail de cada doutor; o aviso do tribunal que chega nesse e-mail
  vira movimentação no processo certo, já com o doutor como responsável.

## Problema

A leitura já existe (Outlook do escritório pelo Microsoft Graph, job a cada minuto, `api/internal/processo/ler.go`), e o
doutor encaminha o e-mail dele para esse Outlook. Mas:
- a tela fica escondida em Processos → Movimentações → E-mails (`web/src/app/pagina-de-processos.tsx:37-49`) e só o admin
  consegue usar (`api/internal/processo/caixas_http.go:21-22`); os outros veem erro;
- o responsável escolhido na caixa não chega à movimentação (`queries.sql:44-48`), embora a tela prometa
  (`como-ligar.tsx:67`);
- não dá para editar a caixa nem filtrar as movimentações por caixa;
- a leitura só liga com `MICROSOFT_CLIENT_ID`, que não está no `.env.example`.

## Comportamento esperado

1. **Dado** Processos, **então** existe a aba de primeiro nível **"E-mails conectados"** no trilho (NM ONE
   `ProcessosPage.tsx:266`), com endereço próprio (`/processos?aba=emails`), para qualquer pessoa da equipe.
2. **Dado** "Novo e-mail", **quando** a pessoa informa nome, e-mail do doutor e advogado responsável, **então** a caixa é
   criada e o passo a passo mostra o endereço para onde encaminhar (o Outlook conectado), para Gmail e para Outlook.
3. **Dado** um atendente (não admin), **então** ele vê, cadastra, edita, liga/desliga e remove caixas (no NM ONE qualquer
   pessoa da equipe cadastrava).
4. **Dado** uma caixa, **então** a linha mostra nome, e-mail, responsável, "N recebidos / nada recebido ainda", data do
   último e os botões editar (nome e responsável), ligar/desligar e remover.
5. **Dado** um aviso encaminhado do e-mail de uma caixa com responsável, **quando** ele vira movimentação, **então** a
   movimentação mostra esse responsável (`advogado`), mesmo que o processo ainda não tenha cliente. Sem caixa, vale o
   advogado do cliente, como hoje.
6. **Dado** a lista de movimentações, **então** dá para filtrar por caixa (`caixaId`), e cada movimentação de e-mail
   mostra a caixa por onde chegou.
7. **Dado** que o Outlook do escritório não está conectado, **então** a aba diz isso e leva a Conexões (já existe), e o
   `.env.example` documenta `MICROSOFT_CLIENT_ID`.
8. **Dado** a aba, **então** ela mostra quando o Outlook foi lido pela última vez, para a equipe saber que está rodando.

## Fora do escopo

- Ler o Gmail direto (script do Google Apps, como no NM ONE): o caminho do NM 2.0 é o doutor encaminhar para o Outlook
  do escritório, o que serve para Gmail e Outlook.
- Mudar a leitura (CNJ, criação de processo, agente Leitor): continua como na 004 e na 026.

## Dados

Nenhuma tabela nova. `movimentacoes.caixa_id` já existe (0161). O responsável sai de
`COALESCE(caixas_movimentacao.responsavel_id, clientes.advogado_id)`, na leitura e no agrupamento "por advogado".

## API (contrato)

- `/v1/conexoes/outlook/caixas` e `/{id}`: `x-papel` passa de `admin` para `atendente`.
- `GET /v1/conexoes/outlook/caixas` passa a devolver `lidoEm` (última leitura do Outlook) junto de `encaminharPara`.
- `Movimentacao` ganha `caixa { id, nome }`; `advogado` passa a vir do responsável da caixa quando houver.
- `GET /v1/movimentacoes` ganha o filtro `caixaId`.

## Agente integrado

**Agentic Workflow** que já existe: o agente Leitor lê cada movimentação que chega (tipo, resumo, prazo) e o Aviso ao
cliente manda o resumo. Esta spec só põe o responsável certo. O agente não cadastra nem remove caixa (é configuração,
`x-agente: nao`). Teste: movimentação de e-mail de caixa com responsável sai na lista com esse advogado.

## Riscos

- Abrir a caixa para atendente: qualquer pessoa da equipe passa a configurar; é como o NM ONE fazia.
- Sem o app no Microsoft Entra (`MICROSOFT_CLIENT_ID`) e sem conta corporativa Microsoft, nada é lido. Dependência do
  Thiago (004:32).

## Valor e medição

- **Trabalho manual que elimina:** copiar o aviso do tribunal do e-mail do doutor para o processo e avisar o responsável.
- **Métrica principal:** movimentações recebidas por e-mail por semana, por caixa.
- **Linha de base:** primeira medição.
