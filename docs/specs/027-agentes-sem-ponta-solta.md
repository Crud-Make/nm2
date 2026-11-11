# 027 — Agentes sem ponta solta

- **Status:** aprovada pelo Thiago em 29/10/2026 ("aprovado a 027 e a 028"; padrões propostos mantidos)

## Definição do dono

- **Quem usa:** o escritório (equipe e admin), sem tela nova.
- **Por quê:** Thiago (29/10/2026), escolhendo "1+2+3 juntas" do estudo `docs/produto/estudos/melhorar-agentes.md`:
  o agente usar a base de conhecimento, nenhum trabalho perdido calado e as pontas soltas da tela.
- **A ideia:** corrigir o que os agentes de hoje (specs 018, 022, 024, 026) fazem pela metade, sem função nova.
- **O que a pessoa vê:** respostas que usam o material do escritório; na Central, aviso quando um agente não conseguiu
  ler ou avisar; a aba Atendimentos com nomes em português; nenhum aviso com "Sem permissão".

## Problema

Evidência em `docs/produto/estudos/melhorar-agentes.md` (itens 1-5, 7-10). Em resumo: as regras da plataforma mandam o
agente usar "só instruções, conversa, resumo e notas" (`back/internal/agente/instrucoes/plataforma.md:8-9`) e não citam o
material; Leitor e Aviso ao cliente abandonam movimentação sem ninguém saber (`back/internal/agente/leitor.go:56-75`,
`aviso_cliente.go:51-54,107`); dois avisos abrem "Sem permissão" (`back/internal/aviso/destino.go:23-58`).

## Comportamento esperado

Todos são **padrão proposto**; o Thiago muda o que quiser.

**A. Base de conhecimento**
1. **Dado** um escritório com material indexado, **quando** o agente atende, **então** as regras da plataforma dizem que ele
   pode afirmar o que veio da consulta ao material (além de instruções, conversa, resumo e notas) e que deve consultar antes
   de responder sobre áreas, documentos e valores; sem material, a regra não aparece.
2. **Dado** um turno em que o agente consultou o material, **quando** o veto de promessa avalia a resposta, **então** ele
   recebe os trechos consultados no turno, e valor que está num trecho não é "honorário fora da tabela".

**B. Nenhum trabalho perdido calado**
3. **Dado** uma movimentação, **quando** a IA recusa o conteúdo ou as tentativas do Leitor acabam, **então** a leitura fica
   "a conferir" com o texto bruto e sai o aviso "Movimentação a conferir" (o mesmo do cenário 26 da 026).
4. **Dado** um aviso ao cliente, **quando** as tentativas de envio acabam, **então** sai na Central "Fale com o cliente: o
   aviso do processo final X não saiu", e nada vai ao cliente.
5. **Dado** o Leitor ou o Aviso desligado ou no teto do mês, **quando** a movimentação chega, **então** ela fica pendente (não
   é descartada); **uma varredura diária** lê ou avisa as pendentes **dos últimos 7 dias** assim que o papel estiver ligado
   e fora do teto. Mais antigas que 7 dias não vão ao cliente (notícia velha) e ficam na ficha como estão.
6. **Dado** um processo cuja movimentação não bate com nenhum contato (026, 29a), **quando** o Leitor lê, **então** sai na
   Central "Processo final X sem cliente", com o botão para a ficha (sem nome nem CPF no aviso).

**C. Pontas soltas da tela**
7. **Dado** os avisos `ocr_indisponivel` e `conhecimento_sem_chave`, **quando** quem não pode resolver (admin ou atendente
   do escritório) abre, **então** vê o texto com "O suporte da plataforma já foi avisado", sem botão "Sem permissão"; o dono
   da plataforma segue indo a `/chaves` (conhecimento) ou vê o mesmo texto (OCR, que se resolve no servidor).
8. **Dado** um atendimento que usou `confirmar_cpf` ou `consultar_processos`, **quando** aparece na aba Atendimentos,
   **então** mostra "Conferiu o CPF" e "Consultou o processo"; o mapa dos vetos fica num lugar só para o painel Testar e a aba.
9. **Dado** o Testar da tela Agente, **quando** o ensaio consulta o material, **então** a consulta não grava em
   `consultas_conhecimento` nem emite `conhecimento.consultado.v1`.

## Fora do escopo

Consulta à equipe (021), agentes por área (020), follow-up pelo agente (spec própria), modo assistido, "decisão de mérito"
interlocutória (A DEFINIR com o Thiago, estudo item 14), aviso à equipe quando o contato está bloqueado (026, 35).

## Dados

Nenhuma tabela nova. A varredura diária (cenário 5) usa as leituras e movimentações que existem (`P/queries.sql`), filtrando
por `tenant_id` e data; idempotente porque o job do Leitor e o do Aviso já são únicos por movimentação (026, 28 e 35).

## API

Nenhuma rota nova nem mudada. Tipo de aviso novo, se preciso, entra na lista fechada de `back/internal/aviso/aviso.go` com
destino em `destino.go` (o cenário 6 pode reaproveitar `ligar_processo`).

## Riscos

- Varredura diária pode mandar ao cliente, de uma vez, a semana de um processo quando o Aviso é ligado; o agrupamento do
  mesmo dia (026, 34) limita a um aviso por dia de movimentação. Volta atrás: desligar o papel.
- Trechos do material no veto aumentam um pouco o custo do classificador (cabe no teto da 023).

## Valor e medição

- **Loop de valor:** movimentação chega → agente lê e avisa → se não conseguiu, a equipe sabe na hora → nada se perde.
- **Hipótese:** se o agente usar o material e nenhuma falha ficar calada, caem as passagens à equipe por "não sei" e somem
  movimentações sem leitura.
- **Métrica principal:** movimentações sem leitura nem "a conferir" há mais de 24 h (meta: zero).
- **Métricas de proteção:** taxa de veto por versão publicada (024) não sobe; gasto do mês (023).
- **Eventos:** os que existem (`conhecimento.consultado.v1`, `agente.turno.concluido.v1`, `aviso.aberto.v1`).
- **Linha de base:** primeira medição.
- **Comparar em:** 7 dias de uso.

## Como medir

SQL em `movimentacoes` × `leituras` (sem leitura há > 24 h) e em `consultas_conhecimento` (acertos por turno), sem tela nova.
