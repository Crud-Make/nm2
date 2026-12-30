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
   fase de metas é pulada (as metas são do workspace) e o tempo lançado em tarefa de fora é ignorado, sem virar falha. O Doc de
   outro espaço, ou solto no workspace, também é ignorado: nem falha, nem bloqueio, nem contagem.
3. **Incremental.** Dada a importação concluída que roda de novo, então as fases de tarefas, ligações e comentários pedem ao
   ClickUp só as tarefas atualizadas desde o começo da última rodada concluída (`date_updated_gt`, com 1 h de folga). A
   estrutura e os campos são sempre relidos. Tarefa que não mudou no ClickUp não é regravada: o que a equipe editou nela no NM fica.
   Mudou nos dois lados: conflito (cenário 10).
   O tempo lançado é relido desde 30 dias antes da última rodada.
4. **Rodar completa.** Dado `completa: true` ao rodar de novo, então relê tudo (serve quando entrou gente nova na equipe).
   A proteção do cenário 10 vale igual: reler tudo não regrava o que a equipe editou.
5. **Falha não some.** Dada a rodada concluída com falha de espaço, pasta, lista, tarefa ou ligação, então o marco do
   incremental não avança: a próxima relê desde o marco anterior (ou tudo, se não havia). Anexo que o ClickUp não entregou (fora do ar,
   401, 403, 404, 429) vai para o relatório sem parar a importação, e a próxima rodada relê a lista dele inteira e tenta de novo.
6. **Permissão nunca abre.** O espaço importado nasce **privado** no NM, com os membros que o ClickUp devolve para ele; no
   espaço público somam-se os membros do workspace, **menos os convidados** (papel 4: no ClickUp eles só veem o que foi compartilhado
   com eles, developer.clickup.com/docs/faq). Só quem tem o mesmo e-mail na equipe vira membro (gestor e administrador veem todos, como
   na 055). Rodar de novo nunca torna público um espaço; o que ficou privado no ClickUp volta a ser privado; o que o gestor abriu no NM e
   segue público no ClickUp continua aberto. Quem o importador pôs e perdeu o acesso no ClickUp sai; quem o gestor pôs à mão fica.
7. **Datas originais.** A tarefa importada tem `criada_em` do ClickUp; a importada antes disto é corrigida ao ser relida.
8. **Repetir não duplica.** A mesma importação rodada duas vezes, ou outra importação do mesmo espaço, mantém as contagens.

9. **Item privado fica de fora.** Antes de ler ou gravar uma pasta, lista ou tarefa, o importador pergunta ao ClickUp se ela é
   privada (`GET /api/v3/workspaces/{ws}/{folder|list|task}/{id}/acls`, campo `private`, developer.clickup.com/reference/publicgetacl).
   O NM só tem privacidade por espaço, então: privada = bloqueada, com tudo que está dentro (listas da pasta, tarefas da lista,
   subtarefas da tarefa). Sem resposta clara (403, 404, sem o campo) = pendente e **não entra**. A lista privada não tem as tarefas lidas: só se
   conta quantas são. Vínculo com tarefa bloqueada não é gravado nem vira falha. Item que já estava no NM e ficou privado no
   ClickUp não é atualizado e vira pendência ("ficou privado"). Lista com item bloqueado é lida inteira na próxima rodada.
   Espaço privado só entra se todo gestor e administrador ativo do NM é membro dele no ClickUp, porque gestor vê todos os espaços; senão,
   bloqueado. Nome de item bloqueado não aparece: só o tipo, onde está, o motivo e o link do ClickUp.
   **Docs (spec 100, parte B)** seguem a mesma regra pelo lugar deles, conferido em toda rodada antes de ler as páginas: a tarefa, a lista, a
   pasta e o espaço que estão acima. Lugar privado, sem resposta clara ou que ficou privado depois = bloqueio do tipo `doc`, e as páginas não são
   lidas. Esse bloqueio não segura o marco, porque os Docs são relidos em toda rodada. Se o ClickUp não disser em que espaço o Doc está, o
   bloqueio aparece mesmo com espaço escolhido, sem dizer o espaço. O Doc solto no workspace não tem lugar para conferir: não é lido nem
   guardado; na importação do workspace inteiro, conta em `docsSemCliente` e fica entre os pendentes, com o link (cenário 18).
10. **Conflito não sobrescreve.** A cada gravação guarda-se o resumo de cada campo como veio do ClickUp e como ficou no NM. Ao reler:
    só o ClickUp mudou = atualiza; só o NM mudou = fica o NM; os dois mudaram = conflito: **nada** da tarefa é gravado, e o conflito mostra os
    campos com o valor de cada lado. Apagar a tarefa no NM conta como mudança no NM. Comentário novo entra sempre; o editado no NM não é
    regravado. A pessoa ajusta no NM o que quiser e marca como resolvido; os dois lados viram a nova base. Conflito não segura o marco.
11. **Prévia antes de gravar.** Toda rodada (primeira, incremental ou completa) começa pela prévia: lê o ClickUp sem gravar espaço, lista nem
    tarefa, conta por tipo os **importáveis** (novos e a atualizar), **bloqueados** e **pendentes** (não verificado, ficou privado, conflito) e para em
    `aguardando`. Só a confirmação da pessoa começa a gravar, e a gravação confere tudo de novo. Mostra também os gestores do NM que
    passariam a ver o espaço sem ter acesso no ClickUp.
12. **Token cadastrado uma vez.** O administrador cadastra o token na tela; ele é conferido no ClickUp, gravado só cifrado e nunca volta: a tela mostra
    os 4 últimos caracteres, quem cadastrou e quando. Trocar ou remover também é só do administrador; remover apaga os tokens guardados nas
    importações. Gestor usa sem ver.

13. **Senha e chave não entram** (auditoria do escritório de 29/12/2026, item 4: "detecção e exclusão de credenciais e segredos"). Dado um texto do ClickUp
    com o valor de uma senha, token ou chave (nome e descrição da tarefa, checklist, campo de texto, comentário, resposta, página de Doc, meta e
    descrição do tempo), quando ele é lido, então o valor é trocado pelo mesmo marcador da base do Caco **antes** de contar, comparar ou gravar: não vai para o
    banco, a mídia, a prévia, o conflito, o histórico nem o log. O resto do texto fica igual. O relatório diz em que item havia e o link dele no
    ClickUp, sem o valor. Rodar de novo não conta como mudança nem como conflito. O arquivo anexado não é aberto: quem o indexa já esconde a senha.
    O comentário que é só a senha também sai. O nome do campo ou da checklist e o título da tarefa, da página e da meta dizem de que é o texto: em
    "Acesso gov.br" com "login / senha" sai a senha, e embaixo de "Senha do INSS" a palavra sozinha também. O resto ("Ligar para o cliente") fica inteiro.

14. **Histórico de status** (auditoria do escritório de 29/12/2026, item 4: "histórico das alterações"). Dada a tarefa lida na rodada, então o importador pede
    ao ClickUp por quais status ela passou e desde quando, e grava cada passagem no histórico da tarefa com a data original, sem o nome de quem mudou,
    porque a API não diz. A passagem é movimento da tarefa na data dela, e não na da importação. Rodar de novo não duplica. Com o recurso "Total time in
    Status" desligado no workspace, a importação segue e o relatório diz, uma vez só, que o histórico não veio e como ligar; ligado depois, "Reler tudo" o traz.

Os cenários 15 a 20 fecham o que a conferência independente de 30/12/2026 achou aberto no mesmo item 4.

15. **Tarefa em mais de uma lista.** Dada a tarefa que no ClickUp está em mais de uma lista (`include_timl`, developer.clickup.com/reference/gettasks), então ela
    entra uma vez só, pela lista de origem. Nas outras em que aparece ela não entra, e o relatório a aponta com o link, sem o nome: a de origem pode ser privada
    ou não ter sido escolhida. O NM não tem tarefa em várias listas.
16. **Conclusão com a data do ClickUp.** Dada a tarefa concluída no ClickUp (`date_closed` ou, sem ela, `date_done`), então no NM ela fica concluída nessa data e conta
    como providência no histórico do cliente, com a fonte ClickUp e sem dizer quem concluiu, que a API não informa. A concluída sem data nenhuma no ClickUp
    fica com a da importação e não conta como providência.
17. **O que não entrou continua no relatório.** Dado o anexo grande, recusado ou vazio, ou a descrição cortada, então a rodada seguinte lê a lista dele inteira, tenta de
    novo e volta a apontar o que segue de fora.
18. **Doc sem pasta tem o link.** Dado o Doc guardado que não foi para a pasta de cliente nenhum, então o relatório o lista com o nome e o link do ClickUp. O Doc solto no
    workspace, que não é lido, segue entre o que não entrou, também com o link.
19. **Cobertura.** Dada a importação concluída, então a tela diz, por tipo, quantos já vieram do ClickUp, somando todas as rodadas, e quantos ficaram de fora na última
    (bloqueados, pendentes e não importados); e diz se o material foi levado à base do Caco: com a opção desligada, que não foi, e o que o Caco lê direto do NM.
20. **Da tarefa à origem.** Dada a tarefa que veio do ClickUp, pelos dois caminhos, então o painel dela mostra "Abrir no ClickUp".

21. **Responsável que é uma equipe do ClickUp.** Dada a tarefa ou o item de checklist atribuído a uma equipe (`group_assignees`, `group_assignee`), então os
    membros que o ClickUp devolve e que têm par na equipe do NM viram responsáveis; sem membros ou sem par, o que é da equipe entra sem responsável e o
    relatório aponta, com o nome dela e o link.
22. **Campo de pessoas com alguém sem par.** Dado o campo de pessoas que cita quem não está na equipe do NM, então entram os que têm par e o relatório aponta quem
    faltou, como já faz com o responsável.
23. **Nada é cortado calado.** Dado o título, o comentário, o nome de checklist, o item ou o valor de campo maior que o limite do NM, então entra cortado e o
    relatório aponta, como já faz com a descrição (cenário 17), com o link do original.
24. **Subitem de checklist.** Dado o item que o ClickUp devolve dentro de outro (`children`), então entra debaixo dele, igual ao que vem solto com `parent`, sem duplicar.
25. **Doc de cliente travado.** Dado o Doc cujo lugar tem tarefa de cliente com processamento travado, então ele não vai à memória do Caco, nem como material interno; o
    relatório diz quantos ficaram de fora por isso. Vale também para a tarefa que o NM não ligou a ninguém porque o nome, o CPF/CNPJ ou a lista dela apontam um
    cliente travado, sozinho ou em dúvida com outro (spec 100, item 19); e para o Doc que aponta um deles no próprio título, no nome ou no texto de uma página, ou no nome do
    lugar onde está (o da pasta conta também para o Doc de uma lista dela).
26. **Pasta ou lista que mudou de espaço.** Dada a pasta ou a lista que foi para outro espaço no ClickUp, quando se traz o que mudou, então ela nasce no espaço novo do NM e as
    tarefas dela vão junto, com status, etiquetas e campos do lugar novo; nada do lugar fechado entra no aberto, nem o comentário da tarefa que ficou em conflito. A antiga fica
    no NM só com o que não veio do ClickUp, e o relatório aponta, com o link. A prévia a conta como nova. Repetir não muda nada.
27. **Arquivado no ClickUp.** Dado o espaço, a pasta, a lista ou a tarefa arquivada no ClickUp, então entra arquivada no NM: fora da árvore, das listas e da cobrança, mas no
    histórico do cliente, na busca do topo e na contagem. Tarefa dentro de espaço, pasta ou lista arquivada entra arquivada também. Desarquivou no ClickUp, a rodada
    seguinte desarquiva aqui; a tarefa que alguém arquivou no NM fica como está (cenário 10). Na escolha, o espaço arquivado vem com "(arquivado)" no nome.

## Material já exportado e importação direta (auditoria de 29/12/2026, item 4)

| | Exportação que já está na base do Caco | Importação direta (esta spec) |
|---|---|---|
| Para quê | histórico pesquisável: o Caco lê, responde e cita o arquivo | registros de trabalho no NM: tarefa, responsável, prazo, comentário |
| O que tem (medido em 29/12) | 519 arquivos indexados, 573 tarefas achadas pelo ID, 9.307 trechos, nenhum com padrão de senha | tudo que o token alcança, com ID, datas originais e histórico de status |
| O que não tem | 13 arquivos sem texto (12 `.zip` e 1 `.ini`); nada do que mudou depois da exportação | o que está em "Limites conhecidos" |
| Como atualiza | não atualiza | "Trazer o que mudou" lê só o que mudou |

As duas ficam separadas: importar tarefa não manda texto à base do Caco (`indexarNoCaco` segue desligado), e a base não cria tarefa. O Caco junta as duas
na resposta e diz de qual veio cada coisa.

## Limites conhecidos

- A máscara de senha é a da base do Caco, com os limites da spec 115 (item 18c). Às vezes sai algo que não é segredo ("chave: do portão"); o original
  segue no ClickUp.
- Tarefa que ficou privada no ClickUp sem mudar de data só é notada quando a lista é lida inteira ("Reler tudo"). Pasta e lista são
  conferidas em toda rodada.
- A prévia faz três pedidos por tarefa (privacidade, comentários e anexos, que o ClickUp só devolve em `GET /task/{id}`): com o limite de
  100 por minuto do ClickUp, 500 tarefas levam uns 17 min.
- Nome de espaço, pasta e lista mudado no NM volta ao do ClickUp na rodada seguinte.
- O histórico de status só vem com o recurso "Total time in Status" ligado no workspace, sem o autor, e com uma data por status: a tarefa que voltou a um
  status fica com a última entrada nele. Mudança de responsável, prazo e descrição no ClickUp não vem: a API não a entrega.
- Apagados no ClickUp não entram, e apagar no ClickUp não apaga no NM. Automações e painéis não entram.
- Lista que mudou de pasta dentro do mesmo espaço continua onde está no NM: não dá para saber se quem a mudou foi o ClickUp ou o escritório.
- A documentação não diz se `archived=true` devolve só os arquivados, nem se arquivar muda a data de atualização. Conferir no piloto; na dúvida, "Reler tudo".
- **O Doc que é privado sozinho, dentro de um lugar aberto, entra.** A API pública não diz que ele é privado: a consulta de privacidade não
  aceita Doc e o Doc só traz `public`, que é estar publicado na web (`UserAclObjectType` e `PublicDocsDocCoreDto` em
  developer.clickup.com/openapi/ClickUp_PUBLIC_API_V3.yaml, lida em 28/12/2026). Só não vem o que a pessoa do token não abre. Antes de abrir o
  espaço no NM, mova esse Doc para uma lista ou pasta privada no ClickUp; com o espaço fechado no NM, nenhum Doc é guardado.
- Pessoa sem conta no NM fica de fora de responsáveis; o nome dela segue no comentário e no relatório.

- Convidado do ClickUp com acesso só a uma lista ou tarefa não ganha o espaço: o gestor o adiciona nos membros, se for o caso.
- A documentação não diz se mover a tarefa de lista, anexar ou responder um comentário muda a data de atualização que o
  incremental usa. Na dúvida, "Reler tudo". Conferir com o token real antes de confiar só no incremental.
- Espaço importado antes da 0245 que nasceu aberto continua aberto: não dá para saber se foi o gestor que o abriu.
- Membro que o gestor tirar à mão volta na próxima rodada se ainda tiver acesso no ClickUp.
- Fechar no NM um espaço que já esteve aberto não tira da pasta do cliente o anexo e o Doc que já foram levados.

## Agente integrado

Agentic Workflow: o job executa tudo sozinho e a tela só supervisiona. O Caco **não** dispara importação (055, "o que o agente não pode");
depois de importadas, as tarefas são as mesmas que ele já consulta.

## Dados

Migration `0245_importacoes_por_espaco.sql` (dono `tarefa`); reversão em `docs/operacao-migration-0245.md`.
- `importacoes`: `espaco_ids`, `sincronizada_ate`, `previa`, `confirmada_em` e o estado `aguardando`.
- `importacoes_bloqueios` (o que ficou de fora), `importacoes_bases` (resumo dos dois lados), `importacoes_conflitos`, `clickup_conexoes`.

## Contrato

- `POST /v1/clicknm/importacoes/espacos` `{ token, workspaceId }`: lista os espaços, não guarda nada.
- `POST /v1/clicknm/importacoes` ganha `espacoIds`; `POST .../{id}/retomar` ganha `completa`.
- `Importacao` ganha `espacoIds`, `sincronizadaAte`, `previa` e o estado `aguardando`; `POST .../{id}/confirmar` começa a gravar e
  aceita `{ indexarNoCaco }`: vale a escolha da tela na hora de confirmar, e sem corpo fica a gravada (spec 100, item 7).
- `VinculosImportacao` ganha `anexosRetidos` e `docsRetidos`; `BloqueioImportacao.tipo` ganha `doc`.
- `GET .../{id}/bloqueios`; `GET .../conflitos` e `POST .../conflitos/{id}/resolver`.
- `GET|PUT|DELETE .../conexao` (token). Com token cadastrado, `token` é opcional nas outras rotas.
- `VinculosImportacao` ganha `docsSemPasta`, `Importacao` ganha `cobertura` e `TarefaCompleta` ganha `linkClickUp`; `GET .../docs/{id}/arquivo` abre a página
  de Doc guardada (cenários 18 a 20). O que não entrou e a tarefa em várias listas usam `FalhaImportacao`, que já existe.

## Valor e medição

Elimina recriar à mão a operação que está no ClickUp. Medida: tarefas no NM ÷ tarefas no ClickUp por espaço, no relatório da importação.
