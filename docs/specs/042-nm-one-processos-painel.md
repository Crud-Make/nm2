# 042 — Migração do NM ONE: painéis de Processos (gráficos e prazos)

- **Status:** aprovada pelo Thiago em 30/10/2026 ("escreve a spec dos gráficos do processos ... mande pro grok criar"),
  com as propostas padrão abaixo.
- **Base:** decisão 015, spec 026 (processos, movimentações e prazos), spec 032 (menu), decisão 001, decisão 005.
- **Tela original:** `~/Documents/pedro/nm-one/src/components/processos/PainelMovimentacoes.tsx` (522 linhas),
  `PainelDeProcessos.tsx` (255), troca de área em `src/pages/ProcessosPage.tsx:270-330`; números do rpc
  `painel_movimentacoes` em `supabase/migrations/20261007_central_de_movimentacoes.sql`.

## Definição do dono

- **Quem usa:** o escritório (advogados e equipe do jurídico).
- **Por quê:** Thiago, 30/10: "essa parte de processos tem os graficos ? que tem no outro ?" e "escreve a spec dos
  gráficos do processos". Base: "o sistema tem que ficar igualzinho" (decisão 015).
- **A ideia:** a tela `/processos` do NM 2.0 ganha os dois painéis do NM ONE, com os números somados no servidor.
- **O que a pessoa vê:** igual ao NM ONE.

## Como é no NM ONE

A página de Processos tem um trilho de abas no topo (`ProcessosPage.tsx:262-268`) e abre na primeira:
**Painel** | Movimentações | Histórico | **Prazos e audiências** | E-mails conectados. A lista de processos existe no código
(área `'processos'`, `:94`), mas não tem aba: no NM ONE ela ficou inacessível.

**Painel** (`PainelMovimentacoes.tsx`), com seletor de período **Hoje, 7 dias, 30 dias, Tudo** (`:37-42`, padrão 30):
- Indicadores (`:362-366`): Chegaram hoje (abre a lista de movimentações), Últimos 7 dias (**sem clique**), Esperando
  alguém (abre as não lidas), A conferir (abre as não lidas), Prazos vencidos (abre as com prazo).
- Medidor: percentual já analisado, com analisadas e pendentes (`:148`, `:393`).
- Cartões: Movimentações por dia (área, `:398`), Por tribunal (pizza, `:433`), Por advogado (caixa de e-mail, `:476`),
  Por tipo de movimento (`:483`), O que já andou (`:491-497`): Analisadas, Em produção, Protocoladas, Prazos abertos.
- Zero fica cinza (`:22-25`).

**Prazos e audiências** (`PainelDeProcessos.tsx:197-255`): cinco cartões (Prazos atrasados, Vencem hoje ou amanhã, Nos
próximos 7 dias, Movimentações novas — **o único clicável**, abre a aba Movimentações —, Processos parados "de N em
andamento") e a lista **Prazos em aberto**, do mais apertado ao mais folgado, com responsável, abrir o processo e
começar a manifestação.

## Comportamento esperado

1. **Dado** a pessoa em `/processos`, **então** vê o trilho de abas do NM ONE e a tela abre no **Painel**.
2. **Abas no NM 2.0** (decisão do Thiago, 30/10): **Painel | Processos | Movimentações | Prazos e audiências**. "Processos"
   é a lista e a ficha que o NM 2.0 já tem; "Movimentações" é a aba que já existe (spec 004/026). Histórico e E-mails
   conectados não entram agora.
3. **Quando** troca o período (Hoje, 7 dias, 30 dias, Tudo), **então** todos os números do Painel são do novo período,
   numa chamada só ao servidor.
4. **Quando** clica num indicador clicável, **então** vai para a aba Movimentações com o filtro dele (Chegaram hoje: sem
   filtro; Esperando alguém e A conferir: não lidas; Prazos vencidos: com prazo). Últimos 7 dias não clica.
5. **Prazos e audiências:** os cinco cartões e a lista Prazos em aberto; "Movimentações novas" leva à aba Movimentações;
   cada linha abre o processo. Audiências: não existem ainda (033), a aba mostra só prazos.
6. Os números vêm somados do banco, com `tenant_id` da sessão; nada é contado no navegador.
7. Dia, semana e mês no fuso `America/Sao_Paulo`.
8. O que o NM 2.0 ainda não tem mostra "ainda não disponível", nunca zero: Em produção e Protocoladas (034), Por
   advogado se a movimentação não guardar a caixa de origem, botão de começar a manifestação (034).
9. Os quatro estados em cada aba: carregando, vazio, erro, com dados.
10. Movimentação nova pelo SSE invalida o painel (decisão 001).

## Decisões (propostas padrão, aprovadas)

1. **Por advogado:** agrupa pela caixa de e-mail de origem se a movimentação guardar; senão, "ainda não disponível".
2. **Tribunal:** lido do número CNJ (segmento J.TR).
3. **Medidor e cores:** iguais ao NM ONE; degradê acusado pelo `unslop-scan` leva `unslop-ignore: tela igual ao NM ONE
   (decisão 015)`.
4. **Gráficos:** SVG simples se der; `recharts` só com justificativa no PR.
5. **Agente:** `ler_painel_processos`, só leitura.

## Fora do escopo

- Produção Jurídica, Histórico e E-mails de movimentação do NM ONE (outras abas).
- Mudar as regras de prazo e de processo parado da 026.

## Dados

Nenhuma tabela nova. Consultas de soma sobre `movimentacoes` e `processos` da 026, com índice começando por `tenant_id`;
se a consulta por período precisar de índice novo, ele entra numa migration nova.

## Contrato

- `GET /v1/processos/painel?periodo=hoje|7|30|tudo` → um objeto com `chegaram {hoje, seteDias}`, `leitura {naoLidas,
  aConferir, analisadas}`, `prazos {vencidos, vencemHoje, proximos7}`, `porDia [{dia, total}]`,
  `porTribunal [{tribunal, total}]`, `porTipo [{tipo, total}]`, `porAdvogado` (ou ausente, decisão 1),
  `prazos.abertos`, `processos {parados, emAndamento}`. Campos em `camelCase`.
- `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente`, `x-agente` com `ler_painel_processos`, `evento: nenhum`.
- A aba Prazos e audiências usa `GET /v1/processos/painel` para os cartões e, para a lista Prazos em aberto, as rotas da
  026; se faltar a lista de prazos em aberto ordenada por data, ela entra como `GET /v1/processos/prazos` neste PR.

## Front

Em `web/src/features/processos/`: o trilho de abas (Painel, Processos, Movimentações, Prazos e audiências), componentes do painel quebrados em arquivos de
até 250 linhas, hook em `api/` com o cliente gerado do contrato.

## Riscos

- Consulta de soma lenta com muitos processos. Mitigação: uma consulta por grupo, com índice, e teste com volume.
- Reverter: reverte o PR; nada no banco além de índice.

## Valor e medição

- **Trabalho manual que elimina:** contar à mão prazos e movimentações da semana.
- **Métrica principal:** captura lado a lado com o NM ONE nos quatro estados.
- **Proteção:** o painel responde em menos de 500 ms com 10 mil movimentações.

## Critérios de aceitação

- Cada cenário de 1 a 10 vira teste: Go (soma por tenant, fuso, período, isolamento A/B) e Vitest (estados, clique).
- Lint, tipos, build, `fronteira`, `trava-front.py`, inventário e Security Gate do contrato passam.
- Teste de verdade da `revisar-grok` (passo 7b): API e Postgres reais, painel com dados.
