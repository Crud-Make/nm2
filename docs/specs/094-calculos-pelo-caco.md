# 094 — Planilhas de cálculo pelo Caco: formulário por tipo, regras vigentes e PDF, Word ou Excel

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026). Os pontos A DEFINIR seguem a proposta padrão.
- **Pedido (Thiago, 20/12/2026):** "agora quero aprimorar a parte dos cauculos, a ideia é fazer um local onde eu possa fazer planilhas de caculos para anexar nos processos judiciais, previdenciário desde a DIB para saber quanto o inss deve ao segurado, de alimentos, para saber quanto o pai deve de atrasados, quantos pagou deixou d epagar, criminla, trabalhista etc, quero que voce busque na web e já se eduque de acordo com a legislação atal como funciona cada cauculo, os pedidos serão feitos atraves do caco, vai ter uma especie de barema que vou preencher com as informações que precisa para fazer o caculo, se quiser pode colocar alguma observação para ele tmabém, e ele vai gerar em pdf, word ou excel, entendeu? primeiro quero que veja essa parte tecnica depois cuidamos do design"
- **Esta spec cuida só da parte técnica:** regras, motores, dados, contrato, Caco e arquivos. A tela fica para uma spec de design depois. Até lá, o formulário é montado de forma genérica a partir do catálogo (item 6), sem layout novo.
- **Anexos com as regras de cada área:** cada um traz a fonte oficial de cada regra e marca o que falta conferir.
  - [094-calculos/previdenciario.md](094-calculos/previdenciario.md): Manual CJF na edição da Res. 990/2026, EC 136/2025 e Lei 8.213/91.
  - [094-calculos/civel-e-alimentos.md](094-calculos/civel-e-alimentos.md): Lei 14.905/2024, Res. CMN 5.171/2024, Tema 1.368 do STJ, CPC e CC.
  - [094-calculos/trabalhista.md](094-calculos/trabalhista.md): CLT, ADC 58, E-ED-RR-713-03.2010.5.04.0029 da SBDI-1 e Lei 12.506/2011.
  - [094-calculos/criminal.md](094-calculos/criminal.md): LEP com as Leis 15.358/2026 e 15.402/2026, CP, ADIs 7966 a 7969 e Tema 1.354 do STJ.

## Definição do dono

- **Quem usa:** o advogado do escritório. Pede ao Caco e preenche o formulário do cálculo.
- **Por quê:** "planilhas de caculos para anexar nos processos judiciais".
- **A ideia:** "os pedidos serão feitos atraves do caco, vai ter uma especie de barema que vou preencher com as informações que precisa para fazer o caculo, se quiser pode colocar alguma observação para ele tmabém, e ele vai gerar em pdf, word ou excel".
- **O que a pessoa vê:** A DEFINIR, na spec de design. Proposta técnica:
  - o Caco abre o formulário do tipo pedido;
  - a pessoa preenche e escreve as observações;
  - o Caco calcula, explica o resultado em poucas linhas e devolve os três arquivos, com a opção de anexar ao processo.
- **Nome:** no repositório, "barema" já é a lista de documentos da pasta do cliente (spec 031-D). Aqui, para não confundir, o nome técnico é **formulário do cálculo** (`formulario` no código). Na tela pode aparecer "barema do cálculo", se o Thiago quiser.

## Problema

A conta errada vira valor errado no processo. O advogado assina a planilha e o juiz homologa.

- **O que existe hoje:** só duas contas em `/calculos` (spec 035), o prazo e os atrasados do INSS. Os arquivos da memória (PDF, Word e Excel) são gerados no navegador. O Caco calcula os atrasados, mas não gera nem anexa o arquivo.
- **O motor de atrasados está desatualizado.** A pesquisa em [previdenciario.md §3](094-calculos/previdenciario.md) achou estes erros:
  - **SELIC depois de ago./2025:** o motor segue aplicando a SELIC, mas desde set./2025 o Manual CJF 2026 manda INPC + taxa legal. **Toda conta com data final depois de set./2025 sai errada.**
  - **SELIC composta:** o motor acumula a SELIC por produto, e o Manual manda somar.
  - **Correção atrasada:** começa dois meses depois do que deveria.
  - **Juros acumulados até 2021:** a SELIC não incide sobre eles.
  - **Primeiro reajuste:** não é proporcional à DIB.
  - **Desconto do já recebido:** é feito no total, quando deveria ser mês a mês.
- **Áreas sem conta nenhuma:** alimentos, cível, trabalhista e criminal. Hoje essas contas saem de planilha manual ou de calculadora de terceiros, pagas à parte e sem trilha no processo.

## Regras gerais (valem para todo tipo)

1. **Número só do motor.** Todo valor, data e percentual sai de um motor em Go com aritmética exata (`big.Rat`), com teste de tabela. O Caco nunca calcula, nunca arredonda e nunca escreve um número que o motor não devolveu.
   - O que o Caco faz: transforma as observações em opções do formulário (item 9), chama o motor e explica o resultado.
2. **Regra datada.** Cada regra de índice, juros, percentual ou prazo é uma linha de tabela com vigência (de, até) e fonte (lei, artigo, URL).
   - O motor escolhe a linha pela data do fato, da competência ou do vencimento, conforme a área.
   - Toda planilha diz a **versão das regras** (`versaoRegras`, ex. `2026-12-20`) e lista as linhas usadas.
3. **O título manda.** Índice, juros, percentual ou termo inicial fixado na sentença ou no acordo vence a regra legal (coisa julgada).
   - Todo formulário tem o bloco "o título fixou outro critério?".
   - Quando o título fixa outra coisa, o motor usa o critério do título e registra "por força do título".
4. **Índice que falta recusa a conta.** Se um mês necessário não está na base, o motor devolve o erro dizendo qual série e qual mês, como `ErroDeIndices` faz hoje. Nunca conta 0%.
5. **Escolhas do advogado.** Cada ponto de divergência listado nos anexos (§6 ou §8 de cada um) vira um campo com o padrão já marcado.
   - A planilha mostra o quadro "Critérios adotados", com o escolhido e a fonte de cada um.
   - Mudar um padrão é escolha visível, nunca silenciosa.
6. **O que ainda não foi conferido não vira regra.** Regra marcada "conferir" nos anexos não entra no motor enquanto o texto oficial não for lido e a marca retirada (cenário 30).
   - Isso vale, por exemplo, para as súmulas citadas de memória, o método de dias do SEEU e os códigos SGS que faltam confirmar.
   - Enquanto isso, o motor usa o padrão confirmado ou recusa aquele ramo dizendo o que falta conferir.
7. **Aviso fixo em todo arquivo:** "Cálculo elaborado com os critérios do quadro 'Critérios adotados'; confira antes de protocolar". No criminal, acrescenta: "requisitos subjetivos (comportamento, exame criminológico) não avaliados".

## Comportamento esperado

### Catálogo e formulário

1. **Dado** o pedido de catálogo, **quando** a tela ou o Caco chama `listarTiposDeCalculo`, **então** volta cada tipo com:
   - `tipo`, nome, área e `versaoRegras`;
   - os campos (chave, rótulo, tipo de dado, obrigatório, padrão, opções, ajuda e condição de aparecer);
   - os grupos (dados do processo, parâmetros, lançamentos e critérios).
   O campo `observacoes` (texto livre, até 4.000 caracteres) é sempre o último.
2. **Tipos da v1:**

   | Tipo | O que calcula | Anexo |
   |---|---|---|
   | `previdenciario_atrasados` | atrasados do INSS desde a DIB: renda mês a mês, 13º, prescrição, desconto do já recebido, correção, juros, honorários e enquadramento em RPV ou precatório | previdenciario.md |
   | `alimentos_atrasados` | prestações devidas, pagas e em aberto; prescrição; imputação dos pagamentos; separação entre rito da prisão (3 últimas + vincendas) e penhora; atualização; honorários e multa por rito | civel-e-alimentos.md, parte B |
   | `civel_atualizacao` | atualização de débito judicial por parcela: correção, juros, pagamentos parciais, honorários e multa e honorários do art. 523 | civel-e-alimentos.md, parte A |
   | `trabalhista_rescisao_e_verbas` | verbas rescisórias por modalidade; horas extras e reflexos; adicionais; FGTS e multas; prescrição; correção e juros da ADC 58 e Lei 14.905; INSS e IRRF | trabalhista.md |
   | `criminal_execucao` | pena unificada; detração; remição; datas de progressão, livramento, saída temporária e término; efeito da falta grave | criminal.md, §§1–3 e 6–8 |
   | `criminal_prescricao` | prazo da prescrição (abstrata, retroativa, intercorrente e executória) entre os marcos, com status e próxima data | criminal.md, §5 |

3. **Dosimetria (`criminal_dosimetria`) fica para a v2.** Depende de frações que a lei não fixa (1/8 ou 1/6 por circunstância): a v1 calcula execução e prescrição, onde a lei fixa as frações.
4. **Dado** um campo obrigatório vazio, um tipo errado ou uma data impossível (DIB depois da data final, admissão depois da dispensa, fato depois da prisão), **quando** o motor recebe, **então** responde 422 apontando o campo (`campo`, `motivo`), sem calcular nada.
5. **Dado** um campo com `condicao` (ex.: "rendimentos mês a mês" só se a modalidade for "% dos rendimentos"), **quando** a condição é falsa, **então** o motor ignora o valor enviado e não o grava.

### Observações para o Caco

6. **Dado** o formulário com observações, **quando** o Caco recebe o pedido, **então** ele:
   - (a) lê as observações;
   - (b) mapeia o que der para os campos e critérios do formulário, por exemplo "o título fixou INPC + 1% ao mês" vira o critério "índice do título = INPC, juros = 1% a.m.";
   - (c) mostra a lista "Entendi assim:", com cada mudança e o texto que a motivou;
   - (d) só depois chama o motor.
7. **Dado** uma observação que não cabe em nenhum campo (ex.: "o juiz é rigoroso"), **quando** o Caco a lê, **então** nada muda no cálculo e ela vai para a seção "Observações" do arquivo, como texto, se a pessoa quiser.
8. **Dado** uma observação que pede o que a regra não permite (ex.: "conta 2% de juros ao mês" sem título que diga isso), **quando** o Caco a lê, **então** ele diz que a regra vigente é outra, cita a fonte e pergunta se o título fixou esse critério. Não aplica sem resposta.
9. As observações nunca mudam número direto. Só mudam **campos**, e o motor recalcula. O que o Caco mudou fica gravado em `ajustesDoCaco` (campo, de, para, trecho da observação) e aparece no arquivo.

### Previdenciário (`previdenciario_atrasados`)

10. **Dado** uma conta com data final a partir de out./2025, **quando** calculada, **então** a sequência de índices e juros é:
    - INPC e juros até nov./2021;
    - consolidação em dez./2021;
    - SELIC somada de dez./2021 a ago./2025;
    - de set./2025 em diante, INPC sobre o saldo e taxa legal-INPC somada sobre o principal corrigido.
    São as regras R1–R9 de [previdenciario.md §1.3](094-calculos/previdenciario.md).
11. **Dado** o exemplo oficial do Manual 2026 (item 4.2.1, Nota 6, exemplo 1), **quando** o motor roda com as séries das condenações gerais (IPCA-E/IPCA-15 e taxa legal-IPCA-15), **então** o total é R$ 5.218,28, com diferença de no máximo R$ 0,01 pelo truncamento. Com a conta em jun./2022, o total é R$ 3.484,95. São os dois testes de regressão obrigatórios.
12. **Dado** um benefício com DIB no meio do ano, **quando** chega o primeiro janeiro, **então** o reajuste é o proporcional da tabela da Portaria Interministerial daquele ano. O piso é o salário mínimo **do mês** (pega fev./2020 e maio/2023) e o teto é o da portaria. Com a opção "pode ser menor que o salário mínimo" (auxílio-acidente), o piso não entra (28/12/2026).
13. **Dado** valores já recebidos, **quando** lançados por competência, **então** a diferença é `max(devido − recebido, 0)` mês a mês (Tema 1.207 do STJ). Só a diferença é corrigida. O 13º já pago é lançado por ano e sai do 13º daquele ano; sem lançar nada, o resultado avisa que ele não foi abatido (28/12/2026).
14. **Dado** BPC/LOAS (`natureza = assistencial`), **quando** calculado, **então** não há 13º e a série passa a ser a das condenações gerais: IPCA-E, SELIC e IPCA-15 + taxa legal.
15. **Saídas:**
    - prescritas à parte (Súmula 85);
    - base de honorários até a sentença ou o acórdão (Súmula 111);
    - total, comparado ao teto da RPV (60 SM do mês da conta);
    - opção de renúncia ao excedente.
16. **Migração (refeita em 28/12/2026):** a tela anterior dos atrasados, a rota `POST /v1/calculos/atrasados-previdenciarios` e a ferramenta `calcular_atrasados_previdenciarios` saíram: ainda faziam a conta aposentada por esta spec. Os atrasados saem só do tipo `previdenciario_atrasados` (na tela e no Caco, por `fazer_calculo`). O que só a tela anterior tinha, preencher a DIB e a RMI a partir do documento do INSS, passou para a tela nova. Cálculo já gravado abre como foi feito; "Refazer" usa as regras de hoje.

### Alimentos (`alimentos_atrasados`)

17. **Dado** pensão em % do salário mínimo, vencimento no dia 10, de jan./2024 até hoje, e pagamentos informados, **quando** calculada, **então** sai, para cada mês:
    - o devido (% × SM do mês do vencimento);
    - o pago e onde foi imputado;
    - o saldo, corrigido e com juros desde cada vencimento: SELIC até 29/08/2024; depois, IPCA + taxa legal (SGS 29543), juros simples pro rata.
18. **Imputação sem indicação:** vai na prestação vencida mais antiga, primeiro nos juros e depois no capital (CC 354 e 355). O que sobrar passa para a seguinte.
19. **Prescrição:** 2 anos de cada vencimento (CC 206 §2º). Com a data de nascimento informada, não corre enquanto o alimentando for menor, sob poder familiar (CC 197 II e 198 I): o prazo começa aos 18 anos.
20. **Dado** a data do ajuizamento do cumprimento, **quando** separada por rito, **então**:
    - o bloco PRISÃO tem as 3 prestações vencidas antes do ajuizamento e as que vencerem no curso (CPC 528 §7º; Súmula 309);
    - o bloco PENHORA tem as anteriores não prescritas;
    - cada bloco traz os seus encargos: PRISÃO com honorários de 10% e sem multa (REsp 2.256.184/DF); PENHORA com multa de 10% e honorários de 10% do art. 523, quando escoado o prazo.
21. **Alimentos em % dos rendimentos:** incidem sobre o 13º e o 1/3 de férias (Tema 192), em parcelas próprias, salvo se o título disser outra coisa.

### Cível (`civel_atualizacao`)

22. **Dado** uma parcela com natureza e datas, **quando** calculada, **então**:
    - termos iniciais de juros e correção seguem o padrão da natureza (Súmulas 43, 54 e 362; CC 397 e 405);
    - antes de 30/08/2024, com juros correndo, só a SELIC, sem correção à parte (Tema 1.368);
    - a partir de 30/08/2024, IPCA + taxa legal, juros simples sobre o corrigido (Res. CMN 5.171, arts. 6º e 7º);
    - ago./2024 é dividido pro rata (dias 1 a 29 e 30 a 31).
23. **Dado** o exemplo ilustrativo de [civel-e-alimentos.md §A.7](094-calculos/civel-e-alimentos.md), **quando** o motor roda com as séries do exemplo, **então** o total é R$ 10.267,41 (teste unitário).
24. **Encargos:**
    - pagamentos parciais abatidos na data, juros primeiro;
    - honorários sobre o subtotal;
    - multa e honorários do art. 523 só com a data da intimação e o prazo escoado (15 dias úteis); só o pagamento feito no prazo reduz a base (§2º).

### Trabalhista (`trabalhista_rescisao_e_verbas`)

25. **Dado** o exemplo de [trabalhista.md §10](094-calculos/trabalhista.md) (sem justa causa, 02/05/2022 a 15/03/2025, salário de R$ 3.000), **quando** calculado, **então**:
    - aviso: 36 dias, R$ 3.600;
    - saldo de salário: R$ 1.500;
    - 13º: 4/12, R$ 1.000;
    - férias vencidas: R$ 3.000;
    - férias proporcionais: 12/12, R$ 3.000;
    - 1/3 de férias: R$ 2.000;
    - FGTS rescisório: R$ 488.
26. **Correção e juros** (regime padrão `TST_SDI1_713`):
    - antes do ajuizamento: IPCA-E até 29/08/2024 e IPCA depois, com juros pela TR somada;
    - do ajuizamento até 29/08/2024: só a SELIC;
    - a partir de 30/08/2024: IPCA + taxa legal.
    O índice da fase anterior ao ajuizamento depois de 30/08/2024 é escolha com três opções (trabalhista.md §5.2).
27. **DSR sobre horas extras:** reflete nas demais verbas só para as horas a partir de 20/03/2023 (OJ 394, nova redação). Ajuizamento depois de 2 anos do fim do contrato (com o aviso projetado) gera alerta de prescrição bienal, sem bloquear. Parcelas anteriores a 5 anos do ajuizamento saem como prescritas; as férias contam do fim do período concessivo ou, se acabou antes, do contrato (CLT art. 149).
28. **INSS e IRRF:**
    - INSS do empregado mês a mês, pela tabela progressiva da competência;
    - IRRF pelo RRA (art. 12-A), sem juros na base (OJ 400);
    - tabelas versionadas por vigência; ano sem tabela conferida recusa o desconto e avisa, em vez de estimar.
29. **Gabarito:** antes da entrega, 3 cálculos do PJe-Calc Cidadão (CSJT) viram testes de regressão, com diferença máxima de R$ 0,01 por verba. Sem esses gabaritos, o tipo sai marcado "em conferência" no catálogo e o Caco avisa isso a cada cálculo.

### Criminal (`criminal_execucao`, `criminal_prescricao`)

30. **Dado** o exemplo de [criminal.md §8](094-calculos/criminal.md) (roubo majorado, fato em 10/06/2026, pena de 9a4m, preso em 15/06/2026, 30 dias remidos), **quando** calculado no Modo A, **então**:
    - 1ª progressão: 12/09/2028;
    - 2ª progressão: 12/06/2030;
    - livramento: 24/06/2029;
    - término: 10/09/2035;
    - com falta grave em 01/03/2028, nova data: 16/01/2030; a remição posterior à falta adianta essa data dia a dia (LEP art. 128).
    O Modo A só vira padrão depois que o método do SEEU for conferido na fonte (regra geral 6). Até lá o padrão é o Modo B (calendário, CP arts. 10 e 11), e o Modo A sai como conferência.
31. **Percentual de progressão:** por condenação, na tabela datada de criminal.md §2.2. O motor testa cada versão vigente entre a data do fato e hoje e aplica, **inteira**, a mais benéfica (Tema 1.354; sem combinar trechos de leis diferentes). Na execução unificada, soma `floor(pct × pena)` por condenação.
32. **Lei 15.402/2026** (versão V4: caput de 1/6 e incisos I a III):
    - entra como linha da tabela, com a nota "ADIs 7966 a 7969 julgadas improcedentes (STF, 15/12/2026)";
    - primário sem violência com fato a partir de 08/05/2026: 1/6;
    - fatos anteriores mantêm os 16% (lei mais grave não retroage).
33. **Vedações e limites:**
    - livramento vedado quando a tabela vedar (hediondo com morte, feminicídio de primário, comando de organização criminosa ultraviolenta, crimes do art. 2º da Lei 15.358);
    - término limitado a 40 anos de cumprimento (30 para fatos anteriores a 23/01/2020);
    - os benefícios são calculados sobre a pena total (Súmula 715).
34. **Prescrição:** o exemplo do furto de criminal.md §8 dá prescrição retroativa consumada em 09/03/2024. A redução à metade não vale para crime com violência sexual contra a mulher com fato a partir de 04/07/2025 (Lei 15.160/2025). Crime sexual contra criança ou adolescente com fato desde 18/05/2012 (Lei 12.650/2012), e outro crime com violência com fato desde 09/07/2022 (Lei 14.344/2022), contam dos 18 anos da vítima, salvo ação já proposta (CP art. 111, V).

### Arquivos (PDF, Word, Excel)

35. **Dado** um cálculo salvo, **quando** se pede `exportarCalculo` com `formato = xlsx | docx | pdf`, **então** o servidor gera o arquivo a partir do resultado gravado. Não recalcula, para o arquivo ser igual ao que o advogado viu.
    - **Excel** tem as abas Resumo, Mensal (ou Prestações, Verbas, Condenações), Índices (mês, valor e código SGS de cada série usada), Critérios adotados e Observações.
    - **Word** tem o timbrado do escritório (o mesmo das minutas), o cabeçalho do processo, o quadro-resumo, as tabelas, a nota de critérios com fundamentos e o aviso.
    - **PDF** sai do Word pelo `soffice`, o mesmo das minutas. Sem `soffice`, 503 com a mensagem "PDF indisponível agora; baixe o Word".
36. **Excel e Word sem dependência nova:** os dois são ZIP com XML (OOXML), montados com `archive/zip` da biblioteca padrão.
    - O `.docx` reaproveita o gerador das minutas (`minutas.gerarDocx`), estendido para tabela, por interface ligada em `cmd/nm`.
    - O `.xlsx` usa um gerador mínimo novo em `calculo/planilha`, com números como número (não texto), datas como data e fórmulas de soma nos totais, para o advogado conferir no Excel.
    - Se o gerador próprio não der conta (estilos, por exemplo), a troca por biblioteca exige a decisão 034 antes.
37. **Dado** um cálculo de um processo, **quando** se pede `anexarCalculoAoProcesso` com o formato, **então** o arquivo vai para a pasta do cliente ligado ao processo (anexos da spec 031-D, ligado ao processo pela spec 077):
    - nome: `Cálculo <tipo> — <processo> — <data>.<ext>`;
    - tipo de documento: "cálculo", se a chave existir na lista `tipo_documento`.
    Repetir com a mesma `Idempotency-Key` não duplica.

## Cenários de falha

38. Série do Banco Central sem o mês necessário (o SGS publica com atraso): 422 com "falta <série> de <mês>; o Banco Central ainda não publicou". O Caco sugere a data final no último mês disponível.
39. Job de índices parado há mais de 40 dias: o catálogo marca `indicesDesatualizados: true` com a data do último mês, e o Caco avisa antes de calcular.
40. Formulário de um `versaoRegras` antigo reaberto: o recálculo usa as regras atuais e mostra "regras atualizadas desde o cálculo original" com a lista do que mudou. O arquivo antigo continua baixável como foi gerado.
41. Pedido do Caco para um processo de outro escritório ou sem permissão: 404 (decisão 001), sem dizer se existe.
42. Conta grande: o limite é de até 600 competências (50 anos) e até 30 condenações por cálculo. Acima disso, 422 com o limite.

## Fora do escopo

- Layout da tela e do formulário (spec de design seguinte).
- Dosimetria (v2, cenário 3).
- Cálculo tributário, bancário (revisional de juros de contrato) e de aluguel. Ficam para depois, se o Thiago pedir.
- Aplicação do regime EC 136 (IPCA + 2%) da expedição do RPV/precatório até o pagamento: quem aplica é o tribunal. A planilha só informa.
- Tabela Prática de cada TJ: não tem API oficial. Quando o título mandar usá-la, o advogado digita o fator do período, e o campo existe para isso.
- Requisitos subjetivos da execução penal: só uma lista de verificação no arquivo.

## Dados

- **`calculos`** (dono: módulo `calculo`), migração 0231. Colunas:
  - `id`, `tenant_id`, `tipo`, `versao_regras`;
  - `processo_id` e `cliente_id`, os dois nulos permitidos;
  - `formulario` jsonb (o que foi preenchido), `observacoes` text, `ajustes_do_caco` jsonb;
  - `resultado` jsonb (saída completa do motor, inclusive índices usados);
  - `criado_por`, `origem` (`tela` ou `caco`), `criado_em`.
  - **Índices:** `(tenant_id, processo_id, criado_em DESC)` e `(tenant_id, criado_em DESC)`.
  - **RLS por tenant**, como as demais tabelas.
  - **Imutável:** recalcular cria uma linha nova com `refaz_id` apontando para a anterior. O histórico fica, sem corrida de edição.
- **`calculo_arquivos`**: `calculo_id`, `formato`, `anexo_cliente_id` (quando anexado), `gerado_em`, mais `UNIQUE (tenant_id, calculo_id, formato, anexo_cliente_id)`. A idempotência do anexar é pela `Idempotency-Key`, que o módulo de anexos já trata.
- **`indices_economicos`**: o `CHECK` passa a aceitar as séries novas:

  | Série | Código SGS | Situação |
  |---|---|---|
  | `ipca` | 433 | conferir |
  | `ipca15` | 7478 | confirmado na API em 20/12/2026 |
  | `ipcae` | 10764 | conferir |
  | `tr` | 7811 | conferir |
  | `taxa_legal` | 29543 | confirmado |
  | `fator_selic_taxa_legal` | 29541 | conferir |
  | `meta_selic` | 432 | conferir |

  - O job `importa-indices-bacen` passa a importar as séries novas.
  - **Taxa legal previdenciária** (com dedução do INPC): o BCB não publica. É **calculada no motor** pela fórmula R9 (Manual 2026) a partir da 29541 e da 188; nada é gravado, para a conta ficar reproduzível pelas séries brutas. Do mesmo jeito, os juros da poupança (maio/2012 a nov./2021) saem da `meta_selic` (SGS 432, gravada como a meta vigente no dia 1º de cada mês): juros do mês m = 0,5% se a meta do dia 1º de m−1 passar de 8,5% a.a., senão (1 + 0,7 × meta)^(1/12) − 1. Conferido em 20/12/2026 contra o Manual: soma de fev. a dez./2021 = 2,4567% (o exemplo mostra 2,45, truncado), dez./2021 = 0,4412%.
  - O teste confere os 9 meses da tabela do Manual (set./2025 a maio/2026) até a 6ª casa.
- **Tabelas normativas versionadas** (no código, não no banco, para virem com teste e revisão em PR), em `calculo/regras/`:
  - salário mínimo por vigência;
  - reajustes INSS por mês da DIB (portarias anuais);
  - teto INSS;
  - tabelas INSS do empregado e do IRRF;
  - percentuais da LEP por versão;
  - prazos do art. 109 do CP;
  - feriados nacionais.
  Cada linha tem vigência e fonte. Valor marcado "conferir" nos anexos só entra depois de conferido (regra geral 6).

## API

Todas com `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente` e `x-externos: []`. O Banco Central é lido só pelo job, não na requisição.

| Operação | Caminho | Limites | Agente |
|---|---|---|---|
| `listarTiposDeCalculo` | `GET /v1/calculos/tipos` | 120/min, corpo 0 | `listar_tipos_de_calculo`, executar |
| `calcular` | `POST /v1/calculos` (`tipo`, `formulario`, `observacoes?`, `processoId?`, `clienteId?`) → 201 com `id`, `resultado` e `avisos` | 30/min, corpo 256 KiB, 30 s | `fazer_calculo`, executar |
| `obterCalculo` | `GET /v1/calculos/{id}` | 120/min | `ver_calculo`, executar |
| `listarCalculos` | `GET /v1/calculos?processoId=&clienteId=` | 120/min, até 100 itens | `listar_calculos`, executar |
| `exportarCalculo` | `GET /v1/calculos/{id}/arquivo?formato=pdf\|docx\|xlsx` | 20/min, 60 s | não (o Caco anexa ou entrega o link) |
| `anexarCalculoAoProcesso` | `POST /v1/calculos/{id}/anexar` (`formato`), com `Idempotency-Key` | 20/min, 60 s | `anexar_calculo_ao_processo`, **com-aprovacao** (a pessoa confirma antes de ir para a pasta) |

- `calcularAtrasadosPrevidenciarios` saiu do contrato em 28/12/2026 (cenário 16).
- Erros:
  - 422 com `campo` e `motivo` para formulário inválido;
  - 422 com `serie` e `mes` para índice que falta;
  - 503 para PDF indisponível.

## Agente integrado

**Tipo: Agent-Based Feature.** O Caco conduz o pedido de ponta a ponta. O motor faz a conta; o Caco escolhe o tipo, lê as observações, chama o motor, explica e entrega o arquivo.

- **Ferramentas novas:**
  - `listar_tipos_de_calculo`;
  - `fazer_calculo`;
  - `ver_calculo`;
  - `listar_calculos`;
  - `anexar_calculo_ao_processo` (propor).
  São geradas do `x-agente` por `pnpm gerar:ferramentas`.
- **Fluxo:**
  1. "faz os atrasados do João" → o Caco acha o processo do cliente da conversa e abre o formulário do tipo, já com o que sabe do processo (DIB, número, citação, se estiverem no cadastro) e marcando o que veio do cadastro.
  2. A pessoa confere, completa e escreve as observações.
  3. O Caco mostra "Entendi assim:" (cenário 6) e chama `fazer_calculo`.
  4. Responde com até 5 linhas (total, prescritas, RPV ou precatório, ou as datas da execução), os critérios que fogem do padrão e os botões PDF, Word e Excel.
  5. Oferece anexar ao processo.
- **O que o Caco não pode fazer:**
  - inventar ou ajustar número;
  - calcular de cabeça quando o motor recusa;
  - escolher critério divergente sem dizer;
  - anexar sem confirmação;
  - mandar dado do cliente para busca na web (decisão 019).
- **Testes que provam:**
  - (a) eval com 10 pedidos com observações: o mapeamento de observação para campo bate com o gabarito em pelo menos 9 de 10;
  - (b) teste de que todo número da resposta do Caco aparece no `resultado` do motor (comparação de strings dos valores monetários e das datas);
  - (c) teste de que `anexar_calculo_ao_processo` sem confirmação não grava.

## Ordem de entrega (um PR por etapa, cada um mesclável sozinho)

1. **Base:**
   - tabela `calculos`, catálogo, `calcular`, `obter` e `listar`;
   - séries novas e taxa legal-INPC;
   - motor previdenciário corrigido, com os testes do Manual (cenários 10 a 16);
   - exportação xlsx, docx e pdf, e o anexar;
   - ferramentas do Caco;
   - formulário genérico na tela atual de `/calculos`.
   É a etapa que entrega mais valor: corrige a conta que já está em uso.
2. **Alimentos e cível** (cenários 17 a 24): os dois compartilham o motor de correção e juros cíveis.
3. **Criminal**, execução e prescrição (cenários 30 a 34).
4. **Trabalhista** (cenários 25 a 29): a maior área e a única com gabarito externo (PJe-Calc) a montar.

Antes de cada etapa, a lista "conferir" do anexo daquela área é conferida no texto oficial e as marcas são retiradas. O que não puder ser conferido fica fora da etapa, dito no PR.

## Riscos

- **Regra errada vira valor errado no processo.**
  - Mitigação: testes com os exemplos oficiais (Manual CJF) e com os gabaritos do PJe-Calc; quadro de critérios e índices em todo arquivo; aviso de conferência.
  - Volta atrás: o cálculo é imutável e versionado; o arquivo diz a versão das regras.
- **Lei nova** (ex.: nova mudança no art. 112 da LEP): a tabela datada recebe uma linha nova por PR, e cálculos antigos continuam reproduzíveis pela versão.
- **Banco Central fora do ar:** o job tenta de novo, e o cálculo usa o que está gravado; se faltar o mês, avisa (cenário 38).
- **PDF:** depende do `soffice` do servidor, o mesmo risco das minutas; Word e Excel não dependem.

## Valor e medição

- **Loop de valor:** pedido ao Caco → formulário → cálculo → arquivo → anexado ao processo → reaberto e refeito quando muda a data.
- **Hipótese:** com o cálculo pelo Caco e anexado ao processo, o escritório deixa de usar planilha manual e calculadora paga para essas seis contas, porque o arquivo sai pronto para protocolar e fica na pasta.
- **Métrica principal:** cálculos anexados a processo por semana.
- **Métricas de proteção:** cálculos refeitos por erro apontado pela pessoa (devem tender a zero); recusas por índice faltando.
- **Eventos (com propósito, sem dado pessoal):** `calculo_feito` (tipo, origem, ajustes_do_caco > 0), `calculo_exportado` (formato) e `calculo_anexado`.
- **Linha de base:** primeira medição.
- **Comparar em:** 30 dias de uso, então manter, ajustar ou remover cada tipo.

## Como medir

- Contagem dos eventos acima por tipo.
- Divergência zero nos testes de regressão oficiais a cada PR, no CI.

## Decisões A DEFINIR (seguem a proposta padrão)

| # | Ponto | Proposta padrão |
|---|---|---|
| 1 | Nome na tela | "formulário do cálculo" (técnico); o texto da tela fica para a spec de design |
| 2 | Tipos da v1 | os seis do cenário 2; dosimetria na v2 |
| 3 | Padrões de cada área | os da coluna "Padrão" de cada anexo (previdenciario.md §6, civel-e-alimentos.md §A.8 e §B.8, trabalhista.md §8, criminal.md §6), com o Modo B como padrão no criminal até o SEEU ser conferido |
| 4 | Regime previdenciário depois de ago./2025 | Manual CJF 2026 (INPC + taxa legal-INPC); SELIC e IPCA + 2% como opções |
| 5 | Fase anterior ao ajuizamento no trabalhista depois de 30/08/2024 | IPCA + TR (TRT9, OJ EX SE 06); as outras duas como opções |
| 6 | Excel e Word | gerador próprio com a biblioteca padrão, sem dependência nova |
| 7 | Anexar pelo Caco | propor (pede confirmação) |
| 8 | Ordem das etapas | base com previdenciário, depois alimentos e cível, criminal e trabalhista |
