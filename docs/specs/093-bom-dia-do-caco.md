# 093 — Bom dia do Caco

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); ideia do Dr. Carlos em 20/12/2026 ("Onde eu concentraria nosso diferencial competitivo").

## Definição do dono

- **Quem usa:** o gestor (admin) ao abrir o NM ONE pela manhã.
- **Por quê:** "que o CACO evolua de uma inteligência que responde perguntas para uma inteligência que também identifica problemas e apresenta recomendações"; "o tipo de demonstração que eu gostaria de apresentar a um empresário para vender o NM ONE".
- **A ideia:** "Bom dia, Carlos. Identifiquei cinco situações que precisam da sua atenção hoje [...] Preparei uma sugestão de prioridades para sua aprovação."
- **O que a pessoa vê:** saudação, até 5 situações com número e o que significa, cada uma abrindo os registros que a compõem (diagnóstico SaaS p. 3: "cada número deve abrir os registros que o compõem"), e a lista de prioridades sugeridas com Aprovar / Ajustar.

## Comportamento esperado

Situações (cada uma só aparece se o número for > 0; a contagem é SQL, a IA só escreve o texto):

| # | Situação | Regra (padrão proposto) | Fonte |
|---|---|---|---|
| 1 | Oportunidades sem acompanhamento | contato em `contatos_funil` (`triagem='lead'`, `perdido_em IS NULL`, etapa fora de `lead_novo` e `fechamento`) cuja última mensagem (`MAX(conversas.ultima_mensagem_em)` do contato) tem mais de 48 h | funil + conversa (leitura) |
| 2 | Contratos fechados sem responsável | contato na etapa `fechamento`, `perdido_em IS NULL`, sem cliente ligado (`clientes_contatos`) ou com `clientes.advogado_id IS NULL` | funil + clientes |
| 3 | Valor em atraso | `sum(parcelas_honorario.valor_centavos)` com `situacao='aberta' AND vencimento < hoje`, honorário não cancelado (mesmo join de `SemanaParcelas`, `painel/queries.sql:213`) | financeiro |
| 4 | Processos para revisão prioritária | processos distintos com, em ordem: prazo aberto com `data_limite <= hoje+3` (inclui vencidos); movimentação sem `ciencia_em` ou leitura `a_conferir`; parado ≥ 30 dias (`ParadosDoPainel`). Conta processos, não sinais | processo |
| 5 | Conversão comercial | `fecharam/novos` da semana vs semana anterior (`funil.ResumoDaSemana` + `contato.ContarNovos`, já usados em `bi/relatorio.go`); aparece só se a variação for ≤ -10% ou ≥ +10% | funil + contato |

- **Dado** admin abre o painel, **então** vê o Bom dia com as situações > 0, em ordem de gravidade (atraso de dinheiro e prazos primeiro).
- **Dado** clica num número, **então** abre a lista dos registros que o compõem (rota de detalhe por situação), cada um com link para o lead, cliente, parcela ou processo.
- **Dado** nenhuma situação, **então** "Nada pendente hoje" — e, se alguma fonte não foi lida (sem dados de funil, financeiro vazio), diz "fonte ainda sem dados" em vez de zero (diagnóstico p. 2 item 05).
- **Prioridades:** o Caco sugere até 5 ações ("ligar para os 8 leads parados", "definir advogado nos 3 contratos") a partir das situações. É nível 2 (spec 092): não executa nada. **Aprovar** grava a lista como prioridades do dia do gestor; **Ajustar** deixa reordenar, remover e escrever item antes de aprovar.
- Gerado uma vez por dia por tenant às 07:00 (job) e sob demanda pelo botão "Refazer"; respeita o teto de IA (`TetoEstourado`) e a suspensão do Caco (spec 092). Sem IA (teto/suspenso), mostra os números sem o texto.
- Números nunca vêm do modelo: o texto recebe os números já calculados e não pode alterá-los (regra 8: não distorcer).

## Fora do escopo
- Responsável de entrega pós-venda e "venda gera entrega" (diagnóstico p. 3), que tornariam a situação 2 mais precisa.
- Recebimentos de INSS/RPV no valor em atraso (só honorários nesta versão).
- Envio por WhatsApp/e-mail do Bom dia.

## Dados
- Queries novas: funil (1, 2), painel (3), processo (4 agrupado por `processo_id`). Cada uma no `queries.sql` do dono; `painel` orquestra.
- Tabela `bom_dia` (módulo painel), migration `0230_cria_bom_dia.sql`: `tenant_id`, `dia date`, `situacoes jsonb` (números), `texto text`, `prioridades jsonb`, `aprovadas_por uuid`, `aprovadas_em timestamptz`, `gerado_em`. `UNIQUE (tenant_id, dia)`; o job faz upsert (idempotente). Refazer não apaga prioridades já aprovadas.

## API
- `GET /v1/painel/bom-dia` → `{saudacao, texto, situacoes:[{tipo, quantidade, valorCentavos?, variacao?}], prioridades:[{ordem, texto, situacao}], aprovadas, geradoEm, fontesSemDados:[]}`. `x-auth sessao`, `x-papel admin`, `x-tenant sessao`, `x-limites 60/min`, `x-externos: llm`, `x-agente: ferramenta ler_bom_dia, autonomia 1`.
- `POST /v1/painel/bom-dia/refazer` (admin, 6/min).
- `GET /v1/painel/bom-dia/situacoes/{tipo}` → lista de registros (id, nome, motivo, link), máx 100.
- `PUT /v1/painel/bom-dia/prioridades` `{prioridades:[{ordem, texto}]}` → aprova a lista do dia (admin).

## Agente integrado
AI-Powered Feature. O Caco lê as situações e escreve o texto e as prioridades; ganha a ferramenta `ler_bom_dia` (nível 1) no chat interno para responder "o que eu preciso ver hoje?". **Não pode** executar nenhuma prioridade, mudar números, nem aprovar. Teste: com dados fictícios fixos (2 tenants), as contagens batem com o SQL esperado e o tenant B nunca entra no A; texto gerado contém os mesmos números.

## Riscos
- Etapas do funil editáveis por tenant: a regra usa as chaves fixas `lead_novo`/`fechamento`; tenant sem elas mostra "fonte sem dados" na situação 1/2/5.
- Custo de IA: uma geração por dia por tenant + refazer limitado.

## Valor e medição
- Loop: abrir → ver o que pede atenção → abrir os registros → agir → amanhã o número cai.
- Hipótese: o gestor age sobre leads parados e atrasos mais cedo, porque o sistema mostra sem ele procurar.
- Métrica principal: % de dias com Bom dia aberto pelo admin; queda das situações 1–3 em 14 dias.
- Proteção: custo de IA por tenant; aprovações de prioridades por dia.
- Linha de base: primeira medição.
