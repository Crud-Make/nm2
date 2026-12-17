# 088 — Meu Painel em quatro quadros e informe da equipe

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Pedido (Thiago, 17/12/2026):** "eu quero que o meu painel seja dividido em quatro, audiencias da semana, a agenda da semana, pendencias do dia, o que tem pra fazer, etc, quantas pastas estão pendentes, e outra da parte financeira da semana, quantos comprovantes de pagamento foi recebido no contato do escritorio, quantos clientes tem agendado para pagar na semana etc, atenção, quero um painel vivo, seguindo as diferentes tonalidades da paleta que te enviei, com graficos etc, quero que seja em movimento, vivo, movimentos suaves, só para dar ideia de funcionamento, etc, quero que logo na parte superior tenha uma parte de informe onde o administrador vai poder colocar algum informe pra equipe tipo: 'equipe fazer com prioridade o habeas corpus do fernando'". Referência: dashboard escuro com cartões, gráfico de área, barras por dia, rosca e calendário.

## Objetivo
Meu Painel (ambiente Jurídico) abre com o informe do administrador no topo e, abaixo, quatro quadros da semana (segunda a domingo, America/Sao_Paulo), com números reais, gráficos e animação suave.

## Escopo
1. **Informe da equipe** (faixa no topo, Midnight Navy com texto Ice/branco): mostra os informes ativos (até 3, mais recente primeiro) com autor e hora. Admin tem "Escrever informe" (até 500 caracteres) e "Encerrar" em cada um. Atendente só lê. Sem informe: admin vê "Nenhum informe para a equipe" com o botão; atendente não vê a faixa.
2. **Quadro 1 — Audiências e agenda da semana:** total da semana, barras por dia (seg–dom; audiências e prazos de tarefa por dia), hoje destacado, e a lista das próximas audiências da semana (até 6: dia, hora, título/cliente, "Entrar na sala" quando há link). Clique leva a /audiencias.
3. **Quadro 2 — O que fazer hoje:** tarefas de hoje (prazo hoje, não concluídas), atrasadas, prazos fatais (48 h) e lembretes pendentes; anel de progresso "concluídas hoje / (concluídas hoje + pendentes de hoje)"; lista curta (até 6) das tarefas, atrasadas primeiro. O atendente vê só as próprias tarefas, o admin todas (mesma regra do painel jurídico).
4. **Quadro 3 — Pastas (Controladoria):** pendentes de documento, precisam de atenção e finalizadas na semana (mesmas regras da spec 087), rosca por status das pastas não arquivadas (6 status). Clique leva a /controladoria.
5. **Quadro 4 — Financeiro da semana:** comprovantes recebidos na semana (quantidade e soma lida), quantos confirmados e quantos a confirmar; gráfico de área por dia dos comprovantes; clientes com parcela vencendo na semana (clientes distintos, valor total, quantas já pagas); parcelas atrasadas (vencidas e abertas). Só admin vê valores em R$; atendente vê o quadro com contagens. Clique leva a /financeiro.
6. **Vivo:** números contam do 0 ao valor ao entrar (~800 ms), barras e área crescem, a rosca e o anel desenham, um pulso suave no "hoje" e no indicador "ao vivo"; atualiza sozinho a cada 60 s. Tudo desligado com `prefers-reduced-motion`.
7. **Cores:** paleta da plataforma (`telas.md`), cada quadro com um tom (Royal, Electric, Navy/Skyline, Ice) e a escala sequencial nos gráficos; verde/âmbar/vermelho só para status com texto. Os blocos de hoje do painel jurídico (próxima audiência, resumo do dia, abas) ficam abaixo dos quatro quadros.

## Dados
Tabela nova `informes` (dono: módulo painel), migration 0217:
`tenant_id uuid NOT NULL REFERENCES tenants(id), id uuid DEFAULT uuidv7(), texto text NOT NULL CHECK (char_length(btrim(texto)) BETWEEN 1 AND 500), autor_id uuid, chave_idempotencia uuid, criado_em timestamptz NOT NULL DEFAULT now(), encerrado_em timestamptz, encerrado_por uuid, PRIMARY KEY (tenant_id, id), FKs (tenant_id, autor_id) e (tenant_id, encerrado_por) → usuarios ON DELETE SET NULL (coluna), UNIQUE (tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL`; índice (tenant_id, criado_em DESC) WHERE encerrado_em IS NULL.
O resto lê o que existe: `audiencias`, `tarefas`, `lembretes`, `clientes`/`itens_barema`/`pendencias_cliente`/`clientes_eventos`, `comprovantes`, `parcelas_honorario` + `honorarios`.

## Contrato
- `GET /v1/painel/semana` → `PainelDaSemana` (sessão, atendente; valores em centavos ausentes para quem não é admin).
- `GET /v1/informes` (atendente) → lista de `Informe` ativos (até 3).
- `POST /v1/informes` (admin, Idempotency-Key) `{texto}` → 201 `Informe`; texto vazio ou > 500 → 422.
- `POST /v1/informes/{id}/encerrar` (admin) → 204; de outro tenant ou já encerrado → 404.

## Critérios de aceitação
1. Admin cria informe; atendente do mesmo escritório o vê em GET; de outro escritório não vê.
2. Atendente que tenta criar ou encerrar recebe 403; texto vazio ou com 501 caracteres, 422; repetir a Idempotency-Key devolve o mesmo informe.
3. Encerrado some do GET; encerrar de novo ou de outro tenant, 404.
4. `GET /v1/painel/semana`: audiências agendadas da semana contadas por dia (seg..dom, 7 posições); tarefas de hoje/atrasadas/fatais com a visão de quem pergunta; números de pastas iguais aos da 087; comprovantes da semana por `recebido_em`, confirmados e a confirmar; parcelas abertas ou pagas com vencimento na semana, clientes distintos; atrasadas = abertas com vencimento antes de hoje.
5. Atendente não recebe os campos em centavos; admin recebe.
6. Tenant B não entra em nenhum número.
7. Tela: faixa de informe no topo; quatro quadros com os números da rota; com reduced motion nada anima.

## Falhas
- Rota da semana fora do ar: quadros com "Não foi possível carregar a semana" e "Tentar de novo"; informe continua.
- Sem dados: cada quadro diz o vazio ("Nenhuma audiência nesta semana", "Nada para hoje", "Nenhum comprovante nesta semana").

## Valor e medição
Elimina abrir quatro telas para saber a semana e mandar recado no grupo: o informe do admin chega a toda a equipe na tela de entrada.

## Agente integrado
**AI-Powered Feature.** Ferramenta nova `ver_painel_semana` no agente de Análise (mesmo padrão de `ver_painel_juridico`): responde "como está a semana?" com os quatro quadros, na visão de quem pergunta; só leitura. Não pode: criar ou encerrar informe (recado do admin, decisão humana; `x-agente: nao` com motivo). Teste: a ferramenta está registrada em `analise.Ferramentas` e devolve o JSON da rota.
