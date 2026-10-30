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

A página de Processos troca de área por abas no topo. Duas áreas são painéis:

**Painel de movimentações** (`PainelMovimentacoes.tsx`), com seletor de período (7, 30, 90 dias ou tudo):
- Indicadores clicáveis: Chegaram hoje, Últimos 7 dias, Esperando alguém (não lidas), A conferir (o aviso não diz o que
  mudou), Prazos vencidos. O clique abre a lista de movimentações já filtrada (`:362-366`).
- Medidor grande: percentual de movimentações analisadas e pendentes (`:138-200`).
- Gráficos: Movimentações por dia (área, `:398`), Por tribunal (pizza, lido do número do processo, `:433`), Por advogado
  (de qual caixa de e-mail veio, `:476`), Por tipo de movimento (`:483`), O que já andou depois que alguém olhou (`:491`).
- Zero fica cinza: a cor é só para o que precisa de alguém (comentário `:22-25`).

**Painel de processos** (`PainelDeProcessos.tsx`): cartões Prazos atrasados, Vencem hoje ou amanhã, Nos próximos 7 dias,
Movimentações novas, Processos parados (`:200-217`), e a lista dos prazos com responsável, botão para abrir o processo e
para começar a manifestação na Produção Jurídica.

## Comportamento esperado

1. **Dado** a pessoa em `/processos`, **quando** escolhe a aba do painel de movimentações, **então** vê os indicadores,
   o medidor e os gráficos do período escolhido (padrão 30 dias), iguais ao NM ONE.
2. **Quando** troca o período, **então** todos os números e gráficos são do novo período, numa chamada só ao servidor.
3. **Quando** clica num indicador, **então** abre a lista de movimentações com o filtro daquele indicador.
4. **Dado** a aba do painel de processos, **então** vê os cinco cartões e a lista de prazos, com o clique abrindo o processo.
5. Os números vêm somados do banco, com `tenant_id` da sessão; nada é contado no navegador.
6. Dia, semana e mês contados no fuso `America/Sao_Paulo`.
7. Indicador ou gráfico cujo dado o NM 2.0 ainda não tem mostra "ainda não disponível", nunca zero (ver Decisões).
8. Os quatro estados: carregando (esqueleto no formato dos cartões), vazio ("Nenhuma movimentação no período"), erro (o
   que aconteceu e "Tentar de novo"), com dados.
9. Movimentação nova que chega pelo SSE invalida o painel (decisão 001); não abre conexão própria.

## Decisões (propostas padrão, aprovadas)

1. **Por advogado:** no NM ONE é a caixa de e-mail de onde veio. No NM 2.0, a movimentação guarda a caixa de origem? Se
   sim, agrupa por ela; se não, o gráfico mostra "ainda não disponível" até existir.
2. **"O que já andou" e "começar a manifestação":** dependem da Produção Jurídica (034). Até ela entrar: o gráfico mostra
   "ainda não disponível" e o botão da manifestação não aparece.
3. **Tribunal:** lido do número CNJ (segmento J.TR), como no NM ONE.
4. **Medidor e cores:** iguais ao NM ONE. Se o `scripts/unslop-scan.py` acusar o degradê do medidor, a linha leva
   `unslop-ignore: tela igual ao NM ONE (decisão 015)`.
5. **Gráficos:** sem biblioteca nova se der para desenhar em SVG simples; se precisar de `recharts`, o PR justifica a
   dependência (`rules/seguranca.md`).
6. **Agente:** a rota do painel é só leitura e vira ferramenta do agente (`ler_painel_processos`), para ele responder
   "quantos prazos vencem hoje".

## Fora do escopo

- Produção Jurídica, Histórico e E-mails de movimentação do NM ONE (outras abas).
- Mudar as regras de prazo e de processo parado da 026.

## Dados

Nenhuma tabela nova. Consultas de soma sobre `movimentacoes` e `processos` da 026, com índice começando por `tenant_id`;
se a consulta por período precisar de índice novo, ele entra numa migration nova.

## Contrato

- `GET /v1/processos/painel?periodo=7|30|90|tudo` → um objeto com `chegaram {hoje, seteDias}`, `leitura {naoLidas,
  aConferir, analisadas}`, `prazos {vencidos, vencemHoje, proximos7}`, `porDia [{dia, total}]`,
  `porTribunal [{tribunal, total}]`, `porTipo [{tipo, total}]`, `porAdvogado` (ou ausente, decisão 1),
  `processos {parados}`. Campos em `camelCase`.
- `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente`, `x-agente` com `ler_painel_processos`, `evento: nenhum`.
- A lista de prazos do painel de processos usa as rotas da 026 que já existem; se faltar filtro, ele entra na rota da 026.

## Front

Em `web/src/features/processos/`: aba de painéis na tela de Processos, componentes do painel quebrados em arquivos de
até 250 linhas, hook em `api/` com o cliente gerado do contrato.

## Riscos

- Consulta de soma lenta com muitos processos. Mitigação: uma consulta por grupo, com índice, e teste com volume.
- Reverter: reverte o PR; nada no banco além de índice.

## Valor e medição

- **Trabalho manual que elimina:** contar à mão prazos e movimentações da semana.
- **Métrica principal:** captura lado a lado com o NM ONE nos quatro estados.
- **Proteção:** o painel responde em menos de 500 ms com 10 mil movimentações.

## Critérios de aceitação

- Cada cenário de 1 a 9 vira teste: Go (soma por tenant, fuso, período, isolamento A/B) e Vitest (estados, clique).
- Lint, tipos, build, `fronteira`, `trava-front.py`, inventário e Security Gate do contrato passam.
- Teste de verdade da `revisar-grok` (passo 7b): API e Postgres reais, painel com dados.
