# Spec 094, Fase 2: validação da IA da consulta estruturada

## O que roda sempre (sem chave, sem custo)

`go test ./internal/agente/registros/ ./internal/orquestrador/` com `TEST_DATABASE_URL` de um banco de teste.
O `historico.Modulo` real carrega pela própria carga uma fotografia sintética de 12 tarefas (JSONL gerado no teste:
`api/internal/agente/registros/ambiente_db_test.go`), valida, torna referência e libera as permissões; as Fontes de
outros módulos são falsas só na fronteira. O modelo é falso e roteirizado, mas as ferramentas que ele pede rodam de
verdade no módulo. Sem `TEST_DATABASE_URL`, os testes de banco são pulados (no CI, falham).

## Conferência que impede inventar (`registros/conferir.go`)

Depois da resposta do modelo, o código confere o texto contra os resultados das ferramentas daquele pedido:

- **Número:** todo número tem de estar num resultado (total, total de grupo, contagem de valor, quantidade de itens,
  linha) ou ser o ano de uma data devolvida. Não contam: a assinatura e o sha256 da fotografia (inteiros ou um prefixo
  de 12 ou mais caracteres), todo texto devolvido com 4 ou mais caracteres e uma letra (ID, título, espaço, pasta, lista,
  status, rótulo, responsável, candidatos de nome ambíguo), ordinal de lista no começo da linha ("1.", "2)") e número
  colado em letra ("sha256", "t001").
- **Data:** dd/mm/aaaa, aaaa-mm-dd, aaaa-mm, mm/aaaa e "mês de aaaa" têm de estar nos prazos ou inícios devolvidos
  (no fuso de Brasília) ou nos meses do agrupamento `mes_prazo`.
- **Responsável:** nome é uma sequência de duas ou mais palavras com inicial maiúscula (de, da, do, dos, das no meio);
  a primeira palavra de uma frase não conta, mas a de item de lista ("-", "1.") conta. Cada nome tem de aparecer, sem
  acento e sem caixa, num texto devolvido pela ferramenta ou na pergunta da pessoa.
- **Falhou:** a resposta vira a versão montada pelo código (`registros/montar.go`): "Resposta montada a partir dos
  dados da consulta.", total, grupos com contagem, até 10 itens (ID, título, status, prazo), avisos e assinatura.
  Sem resultado de contagem ou lista: "Não consegui consultar os registros; tente de novo." A auditoria grava
  `conferir_resposta`, motivo `resposta_conferida_trocada` e só a categoria da falha (`numero`, `data`, `responsavel`,
  `sem_consulta`), nunca o texto do modelo.
- **Sem ferramenta chamada:** sempre troca por "Não consegui consultar os registros; tente de novo."

### Por papel (revisão da Fase 2, `conferir_papel.go`, `conferir_prazo.go`, `extenso.go`)

- **Contagem:** em frase com "há N", "são N", "existem N", "tem N", "total de N" ou "N tarefas/registros/itens", N tem
  de ser contagem devolvida (total da consulta, tamanho da página, total de grupo, de valor ou do resumo da
  reconciliação). Frase que fala do total ("total", "no total", "ao todo") exige o total da consulta, não o de um
  grupo: "Há 28 tarefas no total" com Bruno Lima = 28 e total 40 é trocada. Número por extenso de 0 a 999 ("quarenta e
  duas") é lido e conferido igual. Linha, ano e número dentro de título não provam contagem.
- **Responsável:** o nome depois de "responsável é/são/foi", "responsável:", "atribuída a", "a cargo de", "cuidada
  por" e "com", em qualquer caixa e com uma palavra só, tem de casar palavra a palavra com um responsável devolvido
  (responsáveis dos itens, rótulos agrupados por responsável, valores do filtro). "com Ana" vale para Ana Souza; "com
  Ana Lima", "com joana silva" e "a responsável é Joana" não.
- **Prazo relativo:** "amanhã", "depois de amanhã", "ontem", "anteontem", "semana que vem", "próxima semana", "esta
  semana", "em N dias", "daqui a N dias" e "nos próximos N dias" exigem um `prazoEm` devolvido no dia ou na semana,
  contados da hora da pergunta no fuso de Brasília. "hoje" só é conferido em frase de prazo ("vence hoje").
- **Injeção:** o resultado da ferramenta vai ao modelo entre `<dados_da_ferramenta confiavel="nao">` e
  `</dados_da_ferramenta>`, com a ordem de ignorar instrução dentro dele (o `json.Marshal` escapa `<` e `>`, então um
  título não fecha a marcação), e o prompt manda não seguir ordem nem número escrito em título ou campo. O número de
  contagem é conferido no texto antes de tirar os textos devolvidos: repetir um título "Total: 999 tarefas" não prova 999.
- **Chave desligada** (`orquestrador/interno_classificar.go`): pergunta com "quantas", "quantos", "quantidade",
  "total de", "número de", "contagem", "contar", "conte", "volume", "tantas", "quanto tem/há/falta/sobra de",
  "muita tarefa/coisa/pendência…", "mais de N" sai com aviso em qualquer domínio que o classificador escolher: no
  acervo, o aviso de amostra; nos outros e na conversa livre, "nenhum número desta resposta é contagem exata". As
  frases com `"contagem": true` em `orquestrador/testdata/classificador/registros.json` provam o detector.

Etapa complementar da Fase 2 (item 5): o que passou a ser pego (`conferir_lacunas_test.go`, cada caso falhava antes):
- **Conta derivada** (`conferir_conta.go`): porcentagem ("30%", "30 por cento", inteiro ou uma casa) só passa se for
  grupo/total de uma contagem e de um total devolvidos; soma ("somando dá", "juntos somam") só se for uma contagem ou a
  soma de duas; diferença ("16 a mais", "a menos", "diferença de") só se for a diferença de duas contagens. Outra
  conta (média, metade, três números) cai na regra antiga e, se o número não veio, troca a resposta.
- **Aproximação** ("umas", "cerca de", "aproximadamente", "quase", "por volta de", "mais de", "pelo menos"…) junto de
  número diferente de um: sempre recusa, mesmo que o número bata. Decisão: a consulta é exata, e "umas 40" com 40
  certo faz a pessoa ler estimativa onde há contagem; a resposta montada pelo código diz o número exato.
- **Nome sem gatilho** (`conferir_nome.go`): toda palavra com maiúscula fora do começo da frase, e a primeira da frase
  seguida de verbo de responsável ("Joana cuida", "Pedro ficou"), tem de estar no dicionário: palavras de todo texto
  devolvido (responsáveis, espaços, listas, status, clientes, títulos), da pergunta, as palavras comuns e as do CACO
  (ClickUp, NM, INSS…). "com Ana Souza e Joana" confere os dois nomes. Nome em posição de responsável (sujeito antes de
  verbo de responsável, "responsável pela c09 é", "é do <nome>." no fim da frase, "está com") só vale contra os
  responsáveis devolvidos, nunca contra título ou lista (auditoria da Fase 2 complementar: "Joana cuida disso" com Joana
  só no título e "com Marcos" com a lista "Equipe Marcos" passavam).
- **"com <palavra>"**: palavra de espaço, pasta, lista, status, prioridade ou rótulo de grupo devolvido não é nome
  ("com Protocolo pendente" passa); verbo comum depois de "e" encerra o nome.
- **Prazo** (`conferir_prazo.go`): dia da semana com "-feira" ou depois de "vence", "até", "na", "próxima" (a próxima
  ocorrência, ou a anterior para "venceu na sexta"; "próxima sexta" aceita esta ou a seguinte), "fim da semana",
  "fim do mês", "este mês", "mês que vem", "em cinco dias" por extenso; "hoje" é conferido sempre, menos na frase da
  base ("base atual de hoje").
- **Extenso** até 999.999 ("mil e duzentas", "dois mil e quinhentos"); número antes de "casos", "clientes",
  "processos", "pendências", "demandas", "atividades" (com um adjetivo no meio) conta como contagem.
- **Recusa com candidatos**: os candidatos de filtro ambíguo vão na mesma marcação `<dados_da_ferramenta>` dos
  resultados. Qualquer recusa do módulo (inclusive uma nova, que cai no texto genérico de erro) chega ao modelo com
  `Erro: true` e não acrescenta número nenhum ao que pode ser citado: com só recusas, nenhum número passa.

O que a conferência **não garante** (é heurística por palavras, não leitura do sentido):
- frase que cita um número devolvido no papel certo mas com sentido errado ("12 estão vencidas" quando 12 é o total
  da Ana) passa, se o número for uma contagem devolvida;
- conta com outro formato ("a Ana tem quase um terço", "metade", média, razão "1 para 2") não é lida como conta;
- nome sem maiúscula e sem gatilho ("joana cuida disso") escapa; "é do <nome>" no meio da frase ("A c01 é do Marcos,
  que vence amanhã") não é lido como responsável; só uma palavra do nome precisa estar no dicionário ("Souza" sozinha
  passa); rótulo só protege a frase se vier inteiro ou pelo começo ("Marcos tem 2 tarefas" com Marcos só na lista é
  recusada, falha segura);
- palavra comum com maiúscula no meio da frase que não está no dicionário troca a resposta (falha segura);
- prazo por data por extenso ("vinte e três de dezembro"), "dia 25", "daqui a duas semanas" e "semana passada" não
  são conferidos;
- o detector de contagem é por palavras: "a lista está cheia?" ou "tem bastante coisa?" não disparam o aviso.
Em todos os casos pegos o erro vai para o lado de recusar (sai a resposta montada pelo código), nunca de mostrar.

## Perguntas testadas (modelo falso, banco de teste) e o que cada uma prova

| Pergunta | Prova |
|---|---|
| quantas tarefas históricas do ClickUp temos? (duas vezes) | total = módulo; assinatura igual nas duas e igual à do módulo |
| tarefas por status / por responsável / por mês do prazo | grupos somam o total; responsável é multiValor; março de 2026 = 5 |
| quantas da Benefício Previdenciário em andamento vencem em março? | lista + status + prazo combinados = 2 |
| liste todas as tarefas do ClickUp | paginação de 5 até o fim: 12 itens distintos = total |
| quantas tarefas temos? (atendente) | atendente vê 8, admin 12; "12" na boca do atendente é trocado pelo 8 dele |
| reconcilie a fotografia | admin reconcilia; atendente negado `sem_acesso` sem chamar o módulo |
| quantas tarefas da lista Benefício? | ambíguo: pergunta qual das duas; chute com número é trocado |
| quantas da lista Trabalhista e o que diz o contrato da Maria Silva? | conta 3 e manda o conteúdo ao acervo; prazo inventado do contrato é trocado |
| número errado, responsável inexistente, prazo e mês inventados | trocados, com a auditoria sem o texto |
| resposta certa com ID, título com "2024", ordinais, datas e nomes devolvidos | mantida |
| resposta sem chamar ferramenta | "Não consegui consultar os registros; tente de novo." |

## Com o modelo real (preparado, não rodado aqui)

- Onde: só em máquina de desenvolvimento ou ambiente de teste autorizado pelo Thiago, com Postgres local de teste.
  Nunca contra produção, nunca com chave de produção.
- Chave: uma chave de teste da IA, num arquivo fora do repositório apontado por `NM_EVAL_CHAVE_ARQUIVO`; o script recusa a
  chave em variável, para não ficar no histórico do terminal.
- Como: `TEST_DATABASE_URL=postgres://postgres@127.0.0.1:5434/nm_eval?sslmode=disable NM_EVAL_CHAVE_ARQUIVO=/caminho/fora/do/repo/chave.txt scripts/eval-caco-registros.sh`; com `NM_EVAL_RESPOSTAS=1` (respostas do Caco) ou `NM_EVAL_CLASSIFICADOR=1` (classificador, intenção, internet e coordenador) roda só o pedido
- O script recusa banco que não seja local (127.0.0.1, localhost, ::1) ou cujo nome não contenha `test`, `eval` ou `f2`.
- O eval (`registros/eval_real_test.go`) roda o mesmo roteiro (contagem, agrupamentos, filtros combinados, permissão
  do atendente, ambígua, mista, reconciliação negada) e confere que o total e a assinatura citados são os do módulo,
  que a ambígua cita as duas listas sem número e que a mista manda o conteúdo ao acervo. No CI e sem a chave, `t.Skip`.
