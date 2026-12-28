# 102 — Importar do ClickUp por espaço, incremental e sem abrir permissão

- **Status:** aprovada (pedido do dono do escritório, 28/12/2026)
- **Completa:** spec 055, parte K (o importador já existe: estrutura, campos, tarefas, ligações, comentários, anexos, tempo, metas).

## Definição do dono

- **A ideia:** "reconstrua a estrutura operacional do ClickUp, criando automaticamente os espaços, pastas, listas, tarefas
  e subtarefas, preservando seus vínculos e históricos. Comece com um único espaço como projeto-piloto em ambiente isolado.
  Garanta a prevenção de duplicidades, a preservação das permissões e a possibilidade de importação incremental."
- **Restrições:** não importar em produção sem autorização; nunca alterar o ClickUp (o cliente só faz GET).

## O que já existia e o que falta

| Pedido | Já existe (055-K) | Falta |
|---|---|---|
| Estrutura, tarefas, subtarefas, vínculos | sim | nada |
| Sem duplicar | `importacoes_mapa` (id do ClickUp → id do NM) | nada |
| Um espaço só | importa o workspace inteiro | escolher os espaços |
| Incremental | rodar de novo relê tudo e regrava por cima do que mudou no NM | ler só o que mudou no ClickUp |
| Permissões | espaço público no ClickUp nasce aberto para o escritório inteiro | nascer fechado, com quem tinha acesso |
| Histórico | comentários com autor e data, data de conclusão | data de criação original |

## Comportamento esperado

1. **Escolher espaços.** Dado o token conferido e o workspace, quando a pessoa pede, então vê os espaços do ClickUp e escolhe
   um ou mais. Criar com `espacoIds` importa só esses; ausente ou vazio importa todos. Id que o token não vê: 422.
2. **Só o escolhido.** Dada a importação com espaços escolhidos, então nenhum outro espaço, pasta, lista ou tarefa entra; a
   fase de metas é pulada (as metas são do workspace) e o tempo lançado em tarefa de fora é ignorado, sem virar falha.
3. **Incremental.** Dada a importação concluída que roda de novo, então as fases de tarefas, ligações e comentários pedem ao
   ClickUp só as tarefas atualizadas desde o começo da última rodada concluída (`date_updated_gt`, com 1 h de folga). A
   estrutura e os campos são sempre relidos. Tarefa que não mudou no ClickUp não é regravada: o que a equipe editou nela no NM fica.
   Mudou nos dois lados: vale o ClickUp, e o histórico da tarefa guarda o valor anterior.
   O tempo lançado é relido desde 30 dias antes da última rodada.
4. **Rodar completa.** Dado `completa: true` ao rodar de novo, então relê tudo (serve quando entrou gente nova na equipe).
5. **Falha não some.** Dada a rodada concluída com falha de espaço, pasta, lista, tarefa ou ligação, então o marco do
   incremental não avança: a próxima relê desde o marco anterior (ou tudo, se não havia).
6. **Permissão nunca abre.** O espaço importado nasce **privado** no NM, com os membros que o ClickUp devolve para ele; no
   espaço público somam-se os membros do workspace, **menos os convidados** (papel 4: no ClickUp eles só veem o que foi compartilhado
   com eles, developer.clickup.com/docs/faq). Só quem tem o mesmo e-mail na equipe vira membro (gestor e administrador veem todos, como
   na 055). Rodar de novo nunca torna público um espaço; o que ficou privado no ClickUp volta a ser privado; o que o gestor abriu no NM e
   segue público no ClickUp continua aberto. Quem o importador pôs e perdeu o acesso no ClickUp sai; quem o gestor pôs à mão fica.
7. **Datas originais.** A tarefa importada tem `criada_em` do ClickUp; a importada antes disto é corrigida ao ser relida.
8. **Repetir não duplica.** A mesma importação rodada duas vezes, ou outra importação do mesmo espaço, mantém as contagens.

## Limites conhecidos

- A API v2 não diz se uma **lista, pasta ou tarefa** é privada dentro de um espaço público: ela entra visível aos membros do espaço.
  A tela avisa antes de importar.
- O histórico de mudança de status não vem na API sem o recurso "Total time in Status" ligado no workspace.
- Arquivados e apagados no ClickUp não entram; apagar no ClickUp não apaga no NM. Automações e painéis não entram.
- Pessoa sem conta no NM fica de fora de responsáveis; o nome dela segue no comentário e no relatório.

- Convidado do ClickUp com acesso só a uma lista ou tarefa não ganha o espaço: o gestor o adiciona nos membros, se for o caso.
- A documentação não diz se mover a tarefa de lista, anexar ou responder um comentário muda a data de atualização que o
  incremental usa. Na dúvida, "Reler tudo". Conferir com o token real antes de confiar só no incremental.
- "Reler tudo" e uma importação nova do mesmo espaço não duplicam, mas regravam por cima do que foi editado no NM.
- Espaço importado antes da 0234 que nasceu aberto continua aberto: não dá para saber se foi o gestor que o abriu.
- Membro que o gestor tirar à mão volta na próxima rodada se ainda tiver acesso no ClickUp.

## Agente integrado

Agentic Workflow: o job executa tudo sozinho e a tela só supervisiona. O Caco **não** dispara importação (055, "o que o agente não pode");
depois de importadas, as tarefas são as mesmas que ele já consulta.

## Dados

Migration `0234_importacoes_por_espaco.sql` (dono `tarefa`), em `importacoes`: `espaco_ids text[] NOT NULL DEFAULT '{}'` (vazio = todos; até
100) e `sincronizada_ate timestamptz` (começo da última rodada concluída sem falha que impeça). Só colunas novas.

## Contrato

- `POST /v1/clicknm/importacoes/espacos` `{ token, workspaceId }`: lista os espaços, não guarda nada.
- `POST /v1/clicknm/importacoes` ganha `espacoIds`; `POST .../{id}/retomar` ganha `completa`.
- `Importacao` ganha `espacoIds` e `sincronizadaAte`.

## Valor e medição

Elimina recriar à mão a operação que está no ClickUp. Medida: tarefas no NM ÷ tarefas no ClickUp por espaço, no relatório da importação.
