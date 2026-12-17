# 087 — Painel da Controladoria

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Pedido (Thiago, 17/12/2026):** "pode tirar todos esses nomes da parte superior, voce vai organizar um dashboard tipo o que te mandei aqui como referencia, na parte superior voce vai colocar para ser vizualidado um do lado do outro, quantas finalizadas na semana, quantas pendentes de documento, quantas precisam de atenção, ai quando clica da pra ver a lista, ai voce pode fazer bem organizado e profissional cada um com cor diferente, vidrado, com mudanças de tonalidades e intensidade das cores, e embaixo a lista das pastas dos clientes que pode ser organizado por ordem de criação ou alfabetica. pode manter a barra de pesquisa pelo nome ou cpf"

## Objetivo
Ao abrir /controladoria, a equipe vê em três cartões grandes, lado a lado, o que importa na semana; clicando num cartão a lista de baixo mostra só aquelas pastas. Abaixo, a lista das pastas com busca por nome ou CPF e ordem por nome ou por criação.

## Escopo
1. **Sai** a linha de números pequenos do topo (clientes, pastas ativas, documentos pendentes, com audiência marcada, prazos fatais).
2. **Três cartões** lado a lado (empilham no celular), cada um com um tom da paleta e efeito vidro (pedido explícito do Thiago para esta tela; exceção à regra "sem vidro/degradê" de `telas.md`, só aqui), número grande com `tabular-nums` e uma linha de detalhe com dado real:
   - **Finalizadas na semana** — pastas que passaram para `concluido` desde segunda 00:00 (America/Sao_Paulo) e continuam concluídas. Detalhe: "Semana passada: N".
   - **Pendentes de documento** — pastas não concluídas com ao menos um item de barema `pendente`. Detalhe: "N documentos faltando".
   - **Precisam de atenção** — pastas não concluídas com prazo fatal (tarefa não concluída com prazo até 48 h ou vencido), pendência aberta (`pendencias_cliente.resolvida_em IS NULL`) ou urgência `urgente`. Detalhe: "N prazos fatais · N pendências".
3. **Clique no cartão** filtra a lista (`foco` = `finalizadas` | `documentos` | `atencao`); o cartão ativo fica marcado; clicar de novo volta a todas. Um título acima da lista diz o recorte ("Pendentes de documento · 4 pastas") com "Ver todas".
4. **Lista**: busca por nome ou CPF (mantida); seletor **Ordem**: "Nome (A–Z)" (padrão) ou "Mais recentes" (criação, mais nova primeiro). Botões Nova Pasta e Caco continuam. Linha da pasta igual à de hoje.

## Dados
Sem tabela nova. "Finalizada na semana" usa `clientes_eventos` (`tipo='status'`, `para='concluido'`, `criado_em >= início da semana`) e `clientes.status = 'concluido'`.

## Contrato
- `GET /v1/clientes/resumo` ganha: `finalizadasSemana`, `finalizadasSemanaPassada`, `pastasComDocumentoPendente`, `precisamAtencao`, `atencaoPrazos`, `atencaoPendencias` (inteiros; os campos antigos ficam).
- `GET /v1/clientes`: `foco` aceita também `finalizadas` e `atencao`; novo `ordem` = `nome` (padrão) | `criacao`.

## Critérios de aceitação
1. Dado uma pasta concluída nesta semana e outra na semana passada, quando abro o resumo, então `finalizadasSemana=1` e `finalizadasSemanaPassada=1`.
2. Dado uma pasta concluída nesta semana e reaberta depois, então ela não conta.
3. Dado pasta ativa com item pendente, então conta em `pastasComDocumentoPendente`; concluída não conta.
4. Dado pasta ativa com prazo fatal, outra com pendência aberta e outra urgente, então `precisamAtencao=3`; a mesma pasta com dois motivos conta uma vez.
5. `foco=finalizadas|atencao` devolve só essas pastas; `ordem=criacao` devolve a mais nova primeiro; valor fora do enum, 400.
6. Tenant A não conta nem lista pasta do B.
7. Na tela: os cinco números antigos não aparecem; os três cartões aparecem com os números do resumo; clicar filtra a lista; trocar a ordem reordena.

## Falhas
- Resumo fora do ar: cartões mostram "—" e a lista segue funcionando.
- Primeira execução (sem pastas): cartões com 0 e a frase "Nenhuma pasta ainda".

## Valor e medição
Elimina o trabalho de abrir pasta por pasta para saber o que falta: o que precisa de alguém aparece no topo.

## Agente integrado
**AI-Powered Feature.** Os números de atenção vêm do que o Caco já registra (pendências e prazos); o botão do Caco continua na tela. Sem ferramenta nova: o painel é leitura da equipe (`x-agente: nao` mantido nas duas rotas, motivo já escrito).
