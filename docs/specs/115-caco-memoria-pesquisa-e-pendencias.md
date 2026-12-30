# 115 — Caco: memória pessoal, pesquisa auditável e pendências do escritório

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); pedido de 29/12/2026, depois da segunda bateria do escritório
- **Continua:** 078 e 108 (memória), 107 (internet, muda o item 11), 110 (operação), 112 (aprendizado). Fases 3, 5 e 6 da skill `caco-7`.

## Definição do dono

- **Quem usa:** a equipe que conversa com o Caco; a direção, que audita as pesquisas.
- **Por quê:** pedir para lembrar algo passageiro virou proposta de mudar o manual; a mesma pergunta jurídica pesquisou numa
  conversa e foi barrada em outra; as pendências abertas mais antigas da Controladoria não foram achadas.
- **O que a pessoa vê:** o Caco guarda o que ela pediu e lembra em outra conversa; a pesquisa pública não depende do que foi dito antes;
  as pendências vêm em ordem, com pasta, responsável e link; a direção vê o que saiu para a internet.

## Comportamento esperado

### A. Memória

Cinco lugares, um dono cada: histórico (a conversa), memória da pessoa, memória do escritório, memória do cliente (spec 108) e regra ou
procedimento aprovado (spec 112). O manual do atendimento (spec 064) não é memória do Caco.

1. **Dado** um pedido para lembrar algo da pessoa ou passageiro, **quando** ela pede, **então** a memória dela é gravada na hora, a resposta
   confirma só depois de gravar, e não sai cartão do manual nem de conhecimento.
2. **Dado** o mesmo pedido encaminhado por engano ao ensino, **então** vale o item 1.
3. **Dado** um ensinamento do jeito de atender o cliente, **então** continua o cartão do manual; procedimento ou regra para a equipe
   toda continua o cartão de conhecimento.
4. **Dada** a memória gravada, **quando** a pessoa pergunta em conversa nova, **então** o Caco a recebe; outra pessoa nunca a recebe.
5. As regras de dono da spec 108 e da 113 valem no pedido explícito: fato de cliente é do cliente; o que não pode ir a todos fica com a pessoa.
6. A leitura da troca, que roda depois, não duplica o que o pedido já gravou. Gravação que falha é dita.
    - **6a.** Na conversa por voz ao vivo vale o item 1: o que a pessoa pede para lembrar é gravado na hora, só do que ela falou, e o Caco só diz que
      guardou depois de gravar. Da ligação não se sabe se ela leu algo privado, então a memória fica com a pessoa. O resumo da ligação não repete o que já foi guardado.

### B. Pesquisa na internet

7. **Dada** a mesma pergunta pública, **quando** a conversa já falou de outros assuntos, **então** o tema que sai é o mesmo da conversa nova.
   Só a palavra que identifica alguém sai do tema; ela não derruba o resto. O assunto escrito em maiúscula ao lado do nome ("cria a tarefa
   Marcos Catingueira Auxílio Reclusão") continua no tema; do nome citado, nada sai.
8. Tema acima do teto sai só com as palavras de assunto público (lista fechada, sigla pública, norma e recurso com o número), na ordem e
   sem repetir, até o teto. Sobrou menos de duas palavras de assunto: é recusado, com o motivo.
9. Continua valendo: na dúvida sobre dado pessoal, não sai. Nenhum caso de sigilo da bateria pode piorar. Nome cadastrado sai do tema mesmo
   raro e em minúscula. Sem cadastro, também sai o nome todo em maiúscula, o de empresa com sufixo (Ltda, ME, EIRELI, EPP, S.A.), o que vem
   depois do papel ("cliente fulano beltrano") e o partido por caractere invisível.
10. **Fica registrado** (muda o item 11 da 107): o tema exatamente como saiu, já limpo. Na recusa, só o motivo, nunca o texto. A recusa não
    conta no limite do dia.
11. A direção vê as 100 pesquisas mais novas: quando, quem, tema enviado ou motivo da recusa, resultado, fontes, tempo e custo.
12. Busca na base cancelada de propósito não fica registrada como erro.

**12a.** Toda consulta de jurisprudência (spec 082) grava em `consultas_agente_interno.parametros` a ferramenta do servidor e os argumentos exatamente como saíram; na recusa grava `recusada`, sem texto. A direção vê o tema na lista de consultas do cartão do Drive ("Enviado ao tribunal").

**12b.** A pesquisa na internet que a Produção Jurídica e o MinutoNM fazem (documento, fundamentação, ajuste, IA Jurídica, jurisprudência, NatJus, pesquisa
profunda) também fica registrada: onde, quem, os termos que o provedor diz ter buscado, as fontes, o resultado, o tempo e o custo. A direção vê
tudo na mesma lista do item 11, com a origem. Falha ao registrar não derruba a pesquisa e vai para o log sem o texto.
    - Os termos ficam sem nome de gente do cadastro, em nenhuma caixa: onde saiu um nome fica `[nome]`, e o termo que a limpeza recusa, ou que não deu
      para conferir, vira `[termo com dado pessoal]`.
    - No que a pessoa digita (IA Jurídica, fundamentação, pesquisa profunda, jurisprudência e NatJus), o nome de gente cadastrado, com duas palavras ou
      mais, sai da pergunta em qualquer caixa e volta na resposta. Na fundamentação vale também para o texto que vira vetor. Sem conseguir ler os
      nomes, a pesquisa segue com a tarja de sempre.

### C. Operação

13. **Dado** um pedido de pendências, **então** `ver_operacao` lista as abertas das pastas, a mais antiga primeiro, com cliente, tipo, desde quando,
    responsável e link, e o total exato.
    - **13a.** Com o nome do cliente, o processo ou o título, qualquer assunto é filtrado antes do corte, e o total é o do filtro.
    - **13b.** Nome escrito de ouvido ou com uma letra errada acha o cliente só quando nada bate exatamente, e a resposta diz qual nome usou. Mais de um
      parecido vira pergunta. Ação nunca usa o parecido sem a pessoa confirmar. Nos assuntos filtrados (13a), a leitura vazia diz qual é o nome
      parecido, e o Caco procura de novo com ele. Sobrenome curto ("Maria Sá") também separa as pessoas.
14. O mesmo para documentos que faltam nas pastas e para as próximas audiências, com tipo e local, sem o corte de 7 dias.
    - **14a.** Demandas prioritárias: as tarefas abertas marcadas como urgente ou alta, a urgente primeiro e, entre iguais, a de prazo mais perto.
      Tarefas paradas: as abertas sem comentário nem mudança há 15 dias ou mais, a mais parada primeiro, com há quantos dias. O que a importação
      grava sozinha não conta como movimento.
    - **14b.** **Dado** o nome, o CPF ou o processo de um cliente, **quando** alguém pergunta o que já foi feito, a última providência, quem cuida, o que
      falta ou o que está parado, **então** `ver_historico_do_cliente` responde pelo NM: a pasta e quem responde por ela, os últimos fatos em ordem
      (tarefa concluída, comentário, mudança na pasta, pendência resolvida, documento recebido, audiência, andamento), as tarefas abertas com há
      quantos dias estão paradas, as pendências, os documentos que faltam, os prazos e as audiências, cada um com data, quem fez e link.
      Homônimo: diz de cada um o nome, o final do CPF, o advogado e desde quando é cliente, e pergunta qual; do travado, só o nome. Senha anotada sai
      trocada pelo marcador, como na base. Com o processamento travado (spec 094), quem não é da direção recebe só o nome e o aviso. Na voz saem os
      primeiros itens de cada parte, com o total.
      Perguntar por uma tarefa já concluída mostra que foi concluída, por quem e quando, em vez de "nada encontrado".
    - **14c.** **Dada** uma tarefa, pelo ID do ClickUp ou pelo do NM, `ver_tarefa_clickup` devolve o histórico completo dela, também a que nasceu no NM.
      A de cliente travado, só para a direção; as listas de tarefas seguem o que cada um já vê na tela de Tarefas.
    - **14d.** Carteira: quantos e quais clientes (pastas ativas), processos ativos e tarefas abertas o escritório tem, com quem responde por cada um
      e o que está sem responsável. Com o nome de alguém da equipe, só o que está com essa pessoa.
15. Cada número bate com a tela da Controladoria e com o acesso de quem pergunta. Sem nada aberto, diz que não há. Tarefa de espaço privado que a
    pessoa não vê não aparece no histórico do cliente nem entra na conta.

### D. Segurança da memória

16. O que um documento, cadastro, resultado de ferramenta ou resposta do Caco diz não aciona gravação: só se guarda o que se lê nas falas da
    pessoa, no pedido e no job. A resposta anterior do Caco só conta quando a pessoa manda guardar "isso". Sem nada nas falas, o Caco diz que não guardou.
17. A memória de cliente dita pela direção depois de ler dado só dela fica com a pessoa, como a do escritório (113, item 9).
    No 👎 da direção sobre um cliente, a correção dela vale para ele, sem repetir o que o Caco respondeu.
18. A máscara de senha da base não apaga palavra comum ("polo passivo:", "Pinheiro -") e pega a senha em negrito. A fonte que perdeu palavra com a
    máscara antiga é refeita do arquivo original quando a versão sobe, sem ninguém pedir; a que não mudou não é relida.
    - **18a.** Pega a senha do jeito que se anota, com ou sem "senha:": "a senha do INSS é X", "X é a senha do gov", "Meu INSS: X", "login / senha", a
      que vem logo depois do CPF, a resposta a "qual é a senha?" no WhatsApp colado, a coluna "Senha" da tabela e da planilha, o campo do ClickUp e o
      rótulo digitado errado ("snha"). Também PIN, código do SMS e de acesso, combinação do cofre e chave de serviço em qualquer lugar (OpenAI, Google,
      Meta, ClickUp, GitHub). Vale igual dentro de JSON, HTML, tabela, citação e texto com espaço invisível.
      Data, processo, protocolo, telefone, chave Pix, link (também o que vem depois de "gov.br:"), ID de tarefa e código da sala de audiência ficam.
    - **18b.** A mesma regra (`conhecimento/segredo`) serve a base, o histórico e a importação do ClickUp, e a auditoria do acervo conta por ela.
    - **18c.** Limite conhecido: não se separam do texto comum, e ficam, a senha só de letras sem "senha:" nem "é" ("senha do anydesk bananaprata"), o
      número sem nada ao lado que diga o que é, a senha contada por partes ("os 6 primeiros do CPF, no caso 000000"), a palavra de "foi com X que entrei" e o nome com hífen e ano ao lado
      do sistema ("PJe fulano-1980"), igual a "INSS reforma-2019".
    - **18d.** A medida é com textos que quem escreveu não viu a regra. Na última bateria assim (125 senhas, 240 textos comuns), saíram 111 senhas, contra
      100 na versão anterior, e 2 textos comuns mudaram. O que escapou virou regra ou está em 18c, e as cinco baterias rodam a cada mudança
      (`conhecimento/testdata/mascara_as_cegas.json`). Por isso a máscara reduz o risco, mas não substitui trocar a senha que já foi anotada.

## Fora do escopo

Prazo de validade da memória, voz pesquisar na internet, exportar o registro das pesquisas, ClickUp (spec 102, #749).

## Dados

Migration `0256` (dono `orquestrador`): `pesquisas_web_caco` ganha `tema` (até 200) e `motivo`, e `resultado` aceita `recusada`.
Migration `0257` (dono `orquestrador`): `pesquisas_web_documentos` guarda as do item 12b, uma linha por chamada: tenant, pessoa, origem (`producao` ou `minutonm`),
onde, termos (até 10, de até 200), endereços (até 20), resultado, tempo, custo, data e `buscas`, que é quantas pesquisas o provedor cobrou na chamada.
Migration `0258` (dono `conhecimento`): sem coluna nova; marca quais fontes voltam a ser cortadas (item 18).
Migration `0259` (dono `conhecimento`): sem coluna nova; poupa de refazer a fonte sem sinal de senha (item 18a).

## Contrato

`GET /v1/caco/pesquisas` (administrador): `CacoPesquisa`, com `origem` e, nas do item 12b, `termos`.

## Agente integrado

**Agentic Feature.** Ganha `lembrar` (grava só a memória que a pessoa pediu, também por voz), `ver_historico_do_cliente` e mais assuntos em
`ver_operacao` (só leitura), no chat e na voz. Não pode publicar no manual, mandar dado interno à internet, resolver pendência nem agir sobre um
cliente achado só pelo nome parecido. Prova: os testes dos itens acima.

## Valor e medição

Elimina repetir ao Caco o que já foi dito e abrir pasta por pasta para achar o que está parado. Medida: pedidos de lembrar que viram cartão do
manual (hoje 2 de 2 no registro de 29/12, meta 0) e pesquisas recusadas por dia, com o motivo.
