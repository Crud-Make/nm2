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

Limites conhecidos: conta derivada (soma, porcentagem, número de páginas) só passa se coincidir com um número
devolvido (as linhas 1..N passam); nome no começo de frase pode escapar; com o modelo real, palavra comum com
maiúscula no meio da frase troca a resposta (falha segura: sai a montada).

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
- Chave: uma chave de teste da IA, em `NM_EVAL_CACO_CHAVE` (Caco) e `NM_EVAL_CLASSIFICADOR_CHAVE` (classificador),
  só na variável do shell, nunca em arquivo.
- Como: `TEST_DATABASE_URL=postgres://postgres@127.0.0.1:5434/nm_eval?sslmode=disable NM_EVAL_CACO_CHAVE=... NM_EVAL_CLASSIFICADOR_CHAVE=... scripts/eval-caco-registros.sh`
- O script recusa banco que não seja local (127.0.0.1, localhost, ::1) ou cujo nome não contenha `test`, `eval` ou `f2`.
- O eval (`registros/eval_real_test.go`) roda o mesmo roteiro (contagem, agrupamentos, filtros combinados, permissão
  do atendente, ambígua, mista, reconciliação negada) e confere que o total e a assinatura citados são os do módulo,
  que a ambígua cita as duas listas sem número e que a mista manda o conteúdo ao acervo. No CI e sem a chave, `t.Skip`.
