# Spec 095 — Meu Painel objetivo: quadro de informes, pendências e ranking da semana

- **Status:** aprovada pelo Thiago (ordem de 22/12/2026)
- **Pedido (Thiago, 22/12/2026, com print do painel jurídico):** "ficou 2 boa tarde [...] deixe só uma parte para falar
  as coisas que estão pendentes [...] o administrador é que vai poder alterar essa parte [...] etiqueta se é urgente, se é
  extremamente urgente, se pode ser feito depois [...] com cores diferentes. Achei esse azul muito forte [...] como se
  fosse um quadro mesmo [...] chamasse mais atenção da equipe, talvez com uma letra com uma cor diferente, um amarelo [...]
  pode tirar essa parte de gráfico [...] mais objetiva, o que cada um tem pendente, quais os prazos que são fatais [...]
  ranking da semana de quem produziu mais, de quem mexeu mais na plataforma."

## Escopo (painel jurídico)

1. **Uma saudação só:** fica a linha do topo (nome, data, "Visão do administrador"). Sai o cartão "Boa tarde, <nome>" do
   Bom dia do Caco e o "Refazer" dele; o que ele dizia de pendente vai para o bloco de pendências (item 3).
2. **Quadro de informes** (substitui a faixa azul): um quadro de avisos de verdade — fundo neutro claro, notas em grade
   simétrica (3 por linha no computador, 1 no celular), cada nota com etiqueta de prioridade colorida, texto grande,
   autor e data. Título do quadro com destaque amarelo. Prioridades e cores (com texto, nunca só cor):
   - `extremamente_urgente` — vermelho; `urgente` — laranja; `normal` — azul claro; `pode_esperar` — verde/cinza.
   Ordem: prioridade, depois o mais recente. Só o admin escreve, altera (texto e prioridade) e encerra; a equipe só lê.
   Até 12 ativos. Vazio: "Nenhum informe para a equipe agora."
3. **Pendências e prazos** (sem gráfico): prazos fatais (vencidos e próximas 48 h) em destaque, audiências de hoje,
   tarefas pendentes — do admin, por pessoa da equipe; do atendente, as dele. Lista direta com link para cada item.
4. **Ranking da semana** (segunda a domingo, America/Sao_Paulo), visível para toda a equipe: por pessoa, tarefas
   concluídas e peças finalizadas na semana, ordenado pelo total. "Quem mexeu mais na plataforma" fica de fora: o sistema
   não registra atividade por pessoa hoje (a tabela `eventos` não guarda quem fez); entra quando houver esse registro.
5. **Sai:** os gráficos (quadros da semana e aba Produtividade em gráfico). A lista de tarefas continua acessível.

## Dados

- `informes.prioridade text NOT NULL DEFAULT 'normal' CHECK (prioridade IN ('extremamente_urgente','urgente','normal','pode_esperar'))` (migration 0232).

## Contrato

- `Informe.prioridade` (obrigatório na resposta); `POST /v1/informes` aceita `prioridade` (padrão `normal`); GET até 12.
- `PATCH /v1/informes/{id}` (admin): `{texto?, prioridade?}`; encerrado ou de outro escritório, 404.
- `GET /v1/painel/ranking-semana` (atendente): `{inicio, fim, pessoas: [{usuarioId, nome, tarefasConcluidas, pecasFinalizadas, total}]}`.

## Agente integrado

Sem agente novo: informe é decisão humana do admin (spec 088); o ranking é leitura. Motivo registrado no `x-agente-motivo`.

## Critérios de aceitação

1. Dado o admin, quando cria um informe "urgente", então todos veem a nota com a etiqueta laranja "Urgente", acima das "normal".
2. Dado o atendente, quando abre o painel, então não vê botões de escrever, alterar nem encerrar informe; PATCH devolve 403.
3. Dado PATCH de informe encerrado ou de outro escritório, então 404; prioridade fora da lista, 422.
4. Dado tarefas concluídas e peças finalizadas na semana, então o ranking soma por pessoa e ordena pelo total; semana vazia mostra "Ninguém concluiu nada nesta semana ainda".
5. O painel jurídico não mostra mais gráfico nem a segunda saudação.
