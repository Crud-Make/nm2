# 068 — Meu Painel com o layout do NM ONE

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Origem:** NM ONE `5fc32e5` (`src/components/dashboard/PainelJuridico.tsx`, `PainelEmpresarial.tsx`,
  `ProximaAudienciaCard.tsx`, `MiniAgendaCard.tsx`, `financeiro/MetaDoPeriodo.tsx`). Completa a
  [049](049-nm-one-meu-painel.md).

## Definição do dono

- **Quem usa:** toda a equipe, na tela inicial (`/dashboard`).
- **Por quê:** "quero que adicione o layout do meu painel do início" (Thiago, 13/12/2026).
- **A ideia:** o painel inicial com a disposição do NM ONE, nos dois ambientes (jurídico e empresarial).

## Problema

O painel do NM 2.0 segue a ordem do NM ONE, mas faltam blocos (cartão da próxima audiência, agenda do mês, tarefas com
ações, "Meta e equipe") e o empresarial chega vazio: meta, comprovantes e frases vêm fixos do servidor
(`api/internal/painel/ver_empresarial.go:39-40`, `painel.go:50`, `saudacao.go:43-53`).

## Comportamento esperado

### A. Jurídico

1. **Saudação** igual ao empresarial: cumprimento + nome, data por extenso e frases que se revezam a cada 6 s
   (`SaudacaoDoPainel`). Frases montadas pelo servidor (049:141-143): audiências de hoje e hora da próxima, prazos
   fatais, tarefas pendentes, ou "Tudo em dia" (NM ONE `PainelJuridico.tsx:127-152`). Admin vê o selo "Visão do administrador".
2. **Próxima audiência**, largura total (`ProximaAudienciaCard.tsx`): quadro com os dias que faltam (vermelho hoje/amanhã,
   âmbar até 7 dias, azul depois), tipo · cliente, data por extenso com hora, nº do processo, local e "por vídeo" quando
   há link, anel com o % de preparo, botões "Resumo do caso" e "Preparar perguntas" (a IA de preparo que já existe em
   `features/audiencias`, `POST /v1/audiencias/{id}/preparo-ia`) e "Abrir audiência" → `/audiencias/$id`. Vazio:
   "Nenhuma audiência marcada" e o botão "Audiências". Dados: `GET /v1/audiencias?proximas=true&porPagina=1`.
3. **Resumo do dia** (o cartão de IA que já existe) logo abaixo.
4. **Abas** Visão Geral / Lista / Produtividade.
5. **Visão Geral:**
   - 3 cartões numéricos com ícone (finalizadas em verde, pendentes, prazos fatais em vermelho); o clique abre a Lista
     filtrada;
   - "Prazos das próximas duas semanas" (já existe);
   - grade de 3 colunas: **Minhas Tarefas** (botão + abre a "Nova tarefa" de `features/tarefas`; até 6 pendentes com
     prioridade, processo · cliente, prazo e as ações Iniciar, Concluir e Solicitar ajuda de `features/tarefas`),
     **Avisos** (5, com título, texto, data e hora, o urgente em vermelho) e **Minha Agenda** (calendário do mês com
     setas, ponto nos dias com compromisso, vermelho se houver prazo fatal; o dia escolhido lista as audiências com hora
     e as tarefas pelo prazo; `MiniAgendaCard.tsx:21-117`). A mini agenda sai do topo e o bloco "Audiências de hoje" sai;
   - **Lembretes** em largura total, até 4, pendentes primeiro, clique no círculo marca/desmarca, "+" só para admin;
   - **Painel do Escritório** (só admin) com 4 números: processos parados 30+ dias, audiências hoje,
     **recebimentos aguardando** e top colaborador.
6. **Lista:** os chips de filtro, busca por tarefa, cliente **ou processo**, e select de **área do direito**.
7. **Produtividade:** como hoje, com o ranking mostrando avatar de iniciais.

### B. Empresarial

8. **Saudação** com as 5 frases do NM ONE (`PainelEmpresarial.tsx:188-208`): quanto entrou, % da meta, contatos novos,
   atraso para cobrar, comprovantes esperando. Frase sem dado não aparece.
9. **4 cartões**, cada um com cor própria (Entrou: primária; Comprovantes: verde; Contatos novos: violeta; Em atraso:
   vermelho ou cinza). Comprovantes e Contatos novos ganham **variação e fio** como o Entrou.
10. **Comprovantes** com número real (dos comprovantes do período) e **Comprovantes a conferir** com os até 5 que esperam.
11. **Grade de 3 colunas:** "Caminho até a meta" em 2 colunas, com a **linha da meta e o selo % da meta** preenchidos pela
    meta do período, e **"Meta e equipe"** na 3ª (o `MetaDoPeriodo` de `features/financeiro`: % grande, barra, falta R$ e
    R$ por dia útil, "Quem faz o quê", "Definir meta" para admin).
12. Grade de 2 colunas: Funil e Comprovantes a conferir (já existem).
13. **"Entra nos próximos 7 dias"**: até 6 parcelas, cada uma com cliente, "vence hoje / amanhã / em N dias" e R$, em 2
    colunas (substitui o agrupado por dia da 049:75-76).
14. Lembretes continuam no fim (o NM 2.0 já tem; não se tira).

## Fora do escopo

- "+ Novo aviso": no NM 2.0, aviso é alerta do sistema, não recado da equipe; recado da equipe é o lembrete.
- "Protocolos realizados": no NM ONE é um número fixo "ainda não rastreado" (proibido dado fictício, `rules/qualidade.md`).
- Degradê no nome da saudação (049:22).

## Dados

Nenhuma tabela nova. Lê metas (`/v1/metas-financeiras`), comprovantes, recebimentos e parcelas que já existem.

## API (contrato)

- `PainelJuridico.frases: string[]` (as frases da saudação).
- `PainelJuridico.escritorio.recebimentosAguardando { total, centavos }`.
- `PainelJuridico.avisos[]` ganha `corpo` e `criadoEm`.
- `TarefaDoPainelJuridico` ganha `prioridade`, `cliente` (`Responsavel`), `numeroProcesso` e `area`.
- `PainelEmpresarial.comprovantes` e `contatosNovos` ganham `variacao` e `fio` (mesmo formato do `entrou`).
- `PainelEmpresarial.proximasParcelas[]` (até 6): `{ parcelaId, cliente, vencimento, centavos }`.
- O back passa a preencher `curva.alvoCentavos`, `curva.pctMeta`, `comprovantes`, `aConferir` e as frases.

## Agente integrado

**AI-Powered Feature** que já existe: o "Resumo do dia" (LLM) e o preparo de audiência por IA no cartão da próxima
audiência. Não ganha ferramenta nova; as ações (concluir tarefa, criar tarefa, marcar lembrete) já são ferramentas do
agente. Teste: o painel carrega a próxima audiência e o botão "Preparar perguntas" chama a mesma rota do módulo audiências.

## Valor e medição

- **Trabalho manual que elimina:** abrir agenda, tarefas e financeiro separados para saber o que fazer hoje.
- **Métrica principal:** ações feitas direto do painel (concluir, iniciar, criar tarefa, abrir audiência) por dia.
- **Linha de base:** primeira medição (`/v1/painel/cartao-clicado` já registra cliques).
