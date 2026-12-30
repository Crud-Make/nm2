# 116 — Caco: o que a conferência independente ainda achou aberto

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); pedido de 30/12/2026 ("não deixa nem uma correção pra trás")
- **Continua:** 108 e 115 (memória, pesquisa, operação), 091 (tarefa pelo ID), 092 (permissão), 110 (operação). O que é do importador do ClickUp fica na 102.

## Definição do dono

- **Quem usa:** a equipe que conversa com o Caco; a direção, que audita o que ele consultou.
- **Por quê:** duas conferências independentes, feitas só com o documento de correções de 29/12/2026 e o código, acharam perguntas do
  documento que o Caco ainda não responde inteiras, uma leitura que passava da permissão e consultas sem rastro completo.
- **O que a pessoa vê:** prazo e tarefa por pessoa e por período; a lista longa até o fim; a memória do cliente achada pelo primeiro nome; a
  demanda com subtarefas, checklists e campos; a direção vê de quem foi cada consulta e quanto levou a do tribunal.

## Comportamento esperado

### A. Permissão

1. **Dada** a tarefa de um cliente com processamento travado, **quando** alguém fora da direção a pede pelo ID, **então** recebe só o aviso do
   travado, mesmo sem ver a tarefa no NM (espaço privado), e nunca o texto que a exportação do ClickUp traz dela.
   - **1a.** **Dada** a busca na base feita por alguém fora da direção, por pergunta ou pelo ID, no chat ou na voz, **então** não volta trecho da fonte
     de um cliente travado, nem da tarefa do ClickUp ligada a ele no NM. O mesmo vale para ler o documento inteiro, procurar e listar os arquivos do
     Drive, ler o texto da tarefa pelo ID e procurar no acervo o que vincular a uma pasta; no arquivo que junta tarefas de vários clientes, sai só a
     tarefa dele, com o aviso. Se não der para saber quem está travado, a busca falha e diz, em vez de devolver tudo. Limite: o texto exportado de uma tarefa que no NM não está ligada a cliente nenhum não é reconhecido.

### B. Operação

2. **Dado** "quais prazos de processo da Lia vencem semana que vem?", **então** `ver_operacao` com o assunto `prazos` e `ler_prazos_em_aberto`
   filtram por pessoa e por período antes de cortar, com o total exato do filtro. Sem período valem todos os em aberto, os que vão vencer primeiro.
3. **Dado** "quais tarefas do escritório vencem esta semana?", **então** `ver_operacao`, assunto `prazos`, traz as tarefas abertas com prazo no
   período, junto dos prazos de processo e das audiências do período. Quem não é da direção vê as próprias tarefas, como nos outros assuntos.
4. O período é de dias de São Paulo, com o primeiro e o último incluídos. Fora de `prazos` e `audiencias` ele é recusado com o motivo; data
   inválida ou invertida também. A resposta diz o período que leu.
5. **Dada** uma lista maior que a mostrada, **quando** a pessoa pede o resto ("quais são os clientes da Lia?", com 60), **então** o Caco continua de
   onde parou, uma parte por vez, até o fim, sem repetir nem pular. Na voz também, no tamanho que cabe nela.

### C. Memória

6. **Dada** a memória do cliente Osvaldo Jurema, **quando** alguém pergunta "que horas posso ligar pro seu osvaldo?" em conversa nova, **então** o
   Caco a recebe. Uma palavra só identifica o cliente quando é o primeiro nome de um único cliente ativo e não é o de ninguém da equipe
   (tratamento de cliente na frente, "seu", "dona", "cliente", desfaz a dúvida com a equipe). Palavra comum que também é nome ("clara", "rosa",
   "vitória") só vale com maiúscula no meio da frase ou com o tratamento.
7. Nome curto que serve a mais de um cliente não identifica ninguém e não tira a pasta aberta da conversa. Com a pasta aberta, um nome curto
   nunca troca o cliente dela.
8. **Dado** um pedido para lembrar algo de um cliente que não deu para identificar, **então** a memória fica com quem pediu, como hoje, e o Caco diz isso
   e pergunta o nome completo.
9. **Dada** a pergunta que foi ao acervo e não achou trecho, **quando** a memória de quem pergunta responde, **então** a resposta sai da memória, com a data
   dela, e diz que a base não trouxe nada. Sem memória que case com a pergunta, continua o "não encontrei".

### D. Demanda completa

10. `ver_tarefa_clickup` traz também a tarefa de cima, as subtarefas de todos os níveis (com os comentários delas na mesma linha do tempo), os
    checklists, os campos preenchidos, as dependências, as etiquetas, e quando foi criada, começou e foi concluída. O que não couber é contado.
11. Subtarefa ou dependência de espaço privado que quem pede não vê não aparece, nem pelo título; o total não a denuncia.
12. `ver_historico_do_cliente` traz também os itens de checklist ainda abertos das tarefas abertas do cliente: é onde o ClickUp guarda o documento que falta.

### E. Auditoria

13. A consulta que lê um cliente, um processo ou uma tarefa grava de quem foi, só pelo ID; a direção abre dali. Nem nome, nem a pergunta.
14. A consulta a tribunal grava quanto levou e aparece na lista das pesquisas da direção, junto das da internet, com o tema enviado, o tribunal e o
    resultado; a que voltou vazia não conta como erro. O servidor de julgados é nosso, sem custo por consulta. A busca pelo número do tema mostra o número.
15. **Dado** um pedido claro para pesquisar na internet, **quando** o classificador não achou tema público, **então** a pessoa é avisada e a recusa fica registrada.

### F. O que a segunda rodada da conferência achou (30/12/2026)

**Memória**

16. **Dado** um lembrete, uma tarefa ou uma opinião de quem falou ("lembra que eu tenho que ligar pra Jandira Umbuzeiro amanhã") ou um pedido só para
    ela ("só pra mim: …"), **quando** o texto cita um cliente, **então** a memória fica com a pessoa e só ela a vê. O "só pra mim" quem garante é o
    código, não o modelo. O fato sobre o cliente continua do cliente (item 8).
17. **Dado** o que a pessoa mandou lembrar e ficou na memória de um cliente, **quando** ela pergunta em conversa nova o que pediu para lembrar, **então** o
    Caco traz isso também, com o nome do cliente. A memória que é do cliente da conversa continua vindo primeiro.
18. **Dada** uma senha dita no pedido de lembrar, no resumo da ligação, na avaliação, no que se ensina ao Caco ou na edição pela tela, **então** ela não é
    gravada: fica a marca no lugar, e o Caco diz que não guarda senha. Vale também quando a pessoa só responde ("qual a senha do portal?", "é X"). A que
    já estava gravada sai com a marca em toda leitura.
19. **Dada** a memória de um cliente com processamento travado, **então** só a direção a recebe no chat, na voz e na tela "O que o Caco lembra", e só ela a
    edita ou apaga. Quem não é da direção e manda lembrar algo dele ouve que só ela vai receber.
20. **Dado** "lembra que essa semana…", **então** vai para a memória e não sai cartão de ajuste do manual nem de ensinar, montado antes ou depois, também
    quando a pergunta caiu no ensino ou na conversa livre.

**Operação**

21. **Dado** "quais documentos faltam?", de todos ou de um cliente, **então** `ver_operacao`, assunto `documentos`, traz as pastas com item do barema pendente
    e, em outra parte, as tarefas abertas com item de checklist por fazer, cada uma uma vez, com os itens, o cliente e o responsável. Valem o termo, a
    continuação da lista e o espaço privado; a tarefa de cliente travado, só para a direção.
22. **Dada** a pergunta à operação cujo resultado é todo de um cliente, **então** o registro da consulta diz de quem foi, como no item 13.
23. Na tarefa parada também conta como movimento o item de checklist que alguém marcou, o anexo que alguém pôs e o que andou nas subtarefas de todos os
    níveis. O que a importação grava sozinha continua sem contar.
24. A última providência e o que já foi feito incluem a mudança de status e o item de checklist marcado, com quem e quando.
25. **Dadas** tarefas sem cliente ligado que citam o nome completo do cliente no título ou na descrição, **então** o histórico dele as traz à parte, dizendo que
    ninguém as ligou à pasta; e a resposta nunca é "não há nada" quando elas existem. Valem o espaço privado e o teto da lista.

**Pesquisa**

26. **Dada** uma pergunta jurídica hipotética com mais de 200 caracteres, **quando** ela pede precedente, **então** vai ao tribunal o tema curto que o
    classificador tirou dela, limpo como o da internet. Sem esse tema a consulta não sai, e o registro diz "sem assunto", não "dado do escritório".
27. A pergunta hipotética feita depois de uma conversa que cita cliente entra na bateria do classificador, e um teste sem o modelo prova que o tema dela sai.

### G. O que a terceira rodada da conferência achou (30/12/2026)

**Regra e memória**

28. **Dada** a direção mudando uma regra que o Caco já aprendeu com outras palavras ("agora o retorno é em 24h", e ele já ensinava 48h para "qual o prazo de
    retorno?"), **quando** ela confirma, **então** a antiga sai do ar junto: nunca ficam as duas valendo. O cartão mostra a que sai, antes do aceite; se for
    outro assunto, a antiga fica. Vale também para a resposta certa que a direção escreve na avaliação.
    A memória que uma avaliação deixou ("Resposta certa: 48h") sai junto, do escritório e de quem a sugeriu: quando a direção troca, recusa, ajusta ou apaga
    a regra pela tela. O 👎 que vira 👍 devolve a regra de antes. A mesma resposta certa dada por várias pessoas é uma proposta só, e a memória de cada uma sai com
    ela. O 👎 só tira do ar a regra que ele corrige: se o erro estava em outra frase da resposta, a regra fica. Quem corrigiu recebe o recado do que saiu ou do que
    continua valendo. Correção que só acrescenta ("faltou dizer que aceitamos pix") não tira nada.
29. **Dado** um escritório sem tarefa em espaço privado, **quando** a pessoa lê o histórico, a operação ou uma tarefa de um cliente e em seguida manda lembrar
    algo dele, ou corrige o que o Caco lembrava ("não, é às 15h"), **então** a memória é do cliente e a corrigida sai do lugar da antiga. Havendo algo que só
    ela vê, a memória fica com ela, como hoje, e o Caco diz que a antiga continua valendo para os outros. Fonte de uma área ou só da direção conta como algo que só
    ela vê, também no 👎 da equipe. O 👎 com a resposta certa troca a memória do cliente que a resposta repetiu, e o 👍 a devolve.
30. **Dado** um tema de pesquisa com nome de lugar que também é nome de alguém citado na conversa ("em São Paulo", com o cliente João Paulo; "em Santos", com
    Ana Santos), **então** o lugar fica no tema. O nome da pessoa continua saindo, também quando é igual a estado ou capital ("a Bahia não recebeu", de Maria
    Bahia): só o sinal claro ("na Bahia", "governo da Bahia") diz que é o lugar.

**Operação**

31. **Dado** "quem cuida do Ivo?" com a pasta dele arquivada, **então** o Caco diz que ela está arquivada e quem respondia por ela, em vez de "nada encontrado".
    "Dona", "seu", "doutor" e "senhora" na frente do nome não atrapalham a procura. No histórico e nas ações também: quem só tem "ivo" dentro do nome,
    como a Ivonete, não entra no lugar dele.
32. **Dado** "o que eu tenho amanhã?", ou outro período, **então** vêm também a reunião, a tarefa marcada na agenda e o retorno prometido naqueles dias, com a
    mesma visão do "hoje".
33. **Dado** um nome que serve a mais de um cliente, **então** `ver_operacao` diz quantos são e quais, para a resposta separar um do outro e perguntar qual é.

**Histórico do cliente**

34. O responsável que saiu do escritório aparece como quem saiu, nunca como quem cuida hoje.
35. **Dado** "me dá o histórico completo" de um cliente com mais do que cabe numa resposta, **quando** a pessoa diz "continua", **então** o Caco segue de onde
    parou, uma parte por vez, até o fim, sem repetir nem pular; na voz também. O registro de uma tarefa já vai a 200 comentários e 60 mil letras, com a conta do resto.
36. O anexo que alguém pôs numa tarefa do cliente entra no que foi feito e pode ser a última providência.

**Acervo a vincular**

37. **Dado** o arquivo da exportação do ClickUp, que mistura clientes, **quando** quem não é da direção procura nele pela pasta de outro cliente, ou abre o
    histórico importado dela, **então** o que cita tarefa de cliente com o processamento travado não aparece, nem para confirmar que existe.

**Falhas:** leitura fora do ar é dita e não vira "não há"; a lista que mudou entre uma página e outra segue pela posição, e o total diz o de agora;
falha ao gravar o rastro não derruba a resposta e vai para o log sem dado pessoal.

## Fora do escopo

Importador do ClickUp (102). Autor de mudança de status no ClickUp, que a API não informa. De quem foi a consulta a uma conversa ou a um lead: é
contato, não cliente. Item de checklist criado, desmarcado ou apagado não deixa rastro no NM e não conta como movimento. Prazo, audiência,
pendência, processo e tarefa do cliente travado continuam nas listas do `ver_operacao`, como na tela (spec 115, itens 14c e 15): a trava é do
histórico, da memória e do que está escrito, e sumir com um prazo seria pior.

## Onde mora

- **Já existe e será reusado:** `painel/operacao*.go`, `usuario.PorNome`, `processo.PrazosEmAbertoAte` e `Responsaveis`,
  `audiencia.AgendadasEntre`, `controladoria.ClientesCitados`, `tarefa.Ocultas`, `equipe.Registro.Parametros`.
- **Bateria:** cada parte num `api/cmd/nm/testdata/caco_respostas_<parte>.json`, com o que semeia no próprio arquivo de teste.

## Dados

Nenhuma tabela nova. `conhecimentos_propostos` ganha `outras_mensagens` (migration 0260, item 28). `consultas_agente_interno.parametros` ganha `alvo` (`tipo` e `id`), `durMs` e `vazia`.

## API

`ConsultaAgenteInterno` ganha `alvo` e `durMs`; `CacoPesquisa.origem` ganha `tribunal`. Nenhuma rota nova.

## Agente integrado

**Embedded AI Agent** (o Caco). Nenhuma ferramenta nova: `ver_operacao` ganha o assunto `prazos` e os campos `de`, `ate`, `parte` e `aPartirDe`;
`ver_historico_do_cliente` ganha `parte` e `aPartirDe`; `propor_conhecimento` ganha `substitui`, a pergunta já ensinada que a nova troca;
`ler_prazos_em_aberto` ganha `responsavel`, `de`, `ate` e `aPartirDe`; `ver_tarefa_clickup` e `ver_historico_do_cliente` devolvem mais. Só leitura.
O Caco não pode listar as tarefas de um colega (atrasadas, paradas, prioritárias, prazos) sem ser da direção, nem atribuir memória a cliente que o
código não identificou. O item de checklist por fazer sai para quem vê a tarefa na tela.
Prova: um teste por item acima e a bateria, sem modelo.

## Riscos

Primeiro nome atribuído ao cliente errado: só vale com um único cliente e fora da equipe; a memória diz de quem é, e a pessoa apaga na tela.

## Valor e medição

Elimina conferir a planilha de prazos por pessoa e abrir subtarefa por subtarefa. Métrica: as perguntas da bateria respondidas pela fonte certa.
