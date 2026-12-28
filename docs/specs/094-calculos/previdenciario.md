# Atrasados previdenciários (INSS) — regras vigentes em dez./2026

Pesquisa para a planilha de liquidação anexada a processo na Justiça Federal/JEF. Fonte-mestra: **Manual de
Orientação de Procedimentos para os Cálculos na Justiça Federal, edição aprovada pela Resolução CJF n. 990, de
3/7/2026** (sessão virtual de 17 a 19/6/2026; Nota Técnica n. 1/2026 da Comissão). PDF oficial republicado pelo TRF6:
https://portal.trf6.jus.br/wp-content/uploads/2026/07/Manual-de-Calculo-CJF-Resolucao-990-13jul2026.pdf
(página da comissão: https://www.cjf.jus.br/cjf/corregedoria-da-justica-federal/corregedoria-geral-da-justica-federal/comissao_manual_de_calculos).
Abaixo, "Manual 4.3.1.1" quer dizer o item do Manual.

> **A mudança mais importante:** desde **set./2025** a SELIC **deixou de valer** na fase anterior à expedição do
> requisitório. Para benefício previdenciário, o Manual 2026 manda **INPC + juros pela "taxa legal" calculada com a
> dedução do INPC**. O regime "IPCA + 2% a.a. limitado à SELIC" da EC 136/2025 **só vale da expedição do
> precatório/RPV até o pagamento**, e quem aplica é o tribunal. A planilha da petição não aplica esse regime.

---

## 1. Linha do tempo de correção e juros (benefício previdenciário, devedor INSS)

### 1.1 Tabela de regimes (Manual 4.3.1.1 e 4.3.2)

| Período (mês do índice) | Correção monetária | Juros de mora (a partir da citação) | Base legal citada pelo Manual |
|---|---|---|---|
| set./2006 – jun./2009 | INPC | 1,0% a.m. simples | Lei 10.741/2003, Lei 11.430/2006; DL 2.322/1987 |
| jul./2009 – abr./2012 | INPC | 0,5% a.m. simples | Lei 9.494/97, art. 1º-F (red. Lei 11.960/2009); Temas 810 STF / 905 STJ (índice continua INPC) |
| maio/2012 – nov./2021 | INPC | juros da poupança, simples: 0,5% a.m. se a meta SELIC for > 8,5% a.a.; senão 70% da meta SELIC a.a., mensalizada | art. 1º-F + Lei 8.177/91 c/ Lei 12.703/2012 |
| dez./2021 – ago./2025 | — (SELIC no lugar de tudo) | SELIC, **simples** (soma), sem nenhum índice ou juro além dela | EC 113/2021, art. 3º (redação original) |
| **a partir de set./2025** | **INPC** | **taxa legal com dedução do INPC**, simples (soma) | ARE 1.557.312/SP (Tema 1.419 STF); CC art. 406 (Lei 14.905/2024); Res. CMN 5.171/2024 |
| da expedição do RPV/precatório até o pagamento | IPCA | 2% a.a. simples; se IPCA + 2% passar da SELIC do mesmo período, vale a SELIC | EC 113, art. 3º, caput e §1º, na redação da EC 136/2025 |

Para o "antes de set./2006", o Manual 4.3.1.1 traz ORTN/OTN/BTN/IPC/INPC/IRSM/URV/IPC-R/IGP-DI. Isso só importa
para DIB muito antiga. Proposta: recusar DIB antes de 09/2006 no v1, ou carregar a tabela inteira.

### 1.2 Texto da EC 136/2025 (promulgada em 9/9/2025, vigente desde a publicação, art. 9º)

Fonte: https://www.planalto.gov.br/ccivil_03/constituicao/emendas/emc/emc136.htm, art. 3º (dá nova redação ao art. 3º
da EC 113/2021):

> "Art. 3º Nos requisitórios que envolvam a Fazenda Pública federal, **a partir da sua expedição até o efetivo
> pagamento**, a atualização monetária será feita pela variação do (IPCA), e, para fins de compensação da mora,
> incidirão juros simples de 2% a.a., vedada a incidência de juros compensatórios.
> § 1º Caso o percentual a ser aplicado a título de atualização monetária e juros de mora, apurado na forma do caput
> deste artigo, seja superior à variação da taxa (Selic) para o mesmo período, esta deve ser aplicada em substituição
> àquele. […] § 3º Durante o período previsto no § 5º do art. 100 [...] não incidem juros de mora sobre os
> precatórios que nele sejam pagos."

- Para estados e municípios a regra está no ADCT, art. 97, §§16 e 16-A, e vale "a partir de 1º de agosto de 2025".
  Não afeta o INSS.
- A EC 136 não diz nada sobre a fase anterior à expedição (conhecimento e liquidação). O Manual 2026 preenche essa
  lacuna (apresentação, item 1), aplicando o Código Civil a partir de set./2025. Para previdenciário, ficam os
  índices próprios (apresentação, item 2): "correção monetária pelo INPC/IBGE e juros de mora pela taxa legal
  apurada com a dedução do INPC, a partir de setembro de 2025".
- **Tema 1.419 STF** (ARE 1.557.312), tese: "A taxa Selic, prevista no art. 3º da EC 113/2021, é aplicável [...] em
  qualquer discussão ou condenação da Fazenda Pública [...]". Nos embargos (maio/2026), o STF esclareceu que a tese
  "tem aplicação restrita ao período de vigência da redação original do art. 3º da EC 113/2021, sem projeção
  automática [...] sobre o novo regime instituído pela EC 136/2025". *Fonte secundária, conferir no stf.jus.br:*
  https://www.pontonacurva.com.br/stjstf/stf-explica-alcance-de-tese-sobre-uso-da-selic-em-acoes-da-fazenda-publica/33193
- O SGS do BCB (https://www3.bcb.gov.br/sgspub/localizarseries/localizarSeries.do?method=prepararTelaLocalizarSeries)
  é a página para conferir os códigos das séries. Busca rápida por ADI contra a EC 136 sobre esse ponto: não achei
  nenhuma cautelar em vigor, mas a busca não foi exaustiva. Conferir.

### 1.3 Regras de aplicação mês a mês (tudo em base mensal, sem pro rata die)

| # | Regra | Fonte |
|---|---|---|
| R1 | A correção começa no **mês da competência**, não no mês do pagamento. O índice do próprio mês da competência entra no fator. | Manual 4.3.1.1, Nota 2; 4.1.2.4 b (índice percentual "reflete a inflação do próprio mês de competência") |
| R2 | Fator de correção da competência M para uma conta no mês X = produto dos índices de M até X−1, sem contar os meses de SELIC (dez./2021 a ago./2025). | Conferido no exemplo do Manual: a razão entre os coeficientes de jan./2020 e de fev./2020 (1,14201/1,13396) é o índice de jan./2020; a consolidação de dez./2021 usa o índice de nov./2021 (Nota 5a) |
| R3 | Deflação entra na conta, mas cada parcela nunca fica abaixo do valor nominal. | Manual 4.1.2.2 (REsp 1.265.580) |
| R4 | Juros contam **excluindo o mês de início e incluindo o mês da conta**. Incidem sobre o valor corrigido. Também incidem sobre parcelas vencidas antes da citação, a partir da citação. | Manual 4.1.3, Notas 4 e 5 |
| R5 | Início dos juros = citação válida (Súmula 204 STJ), salvo título em contrário. Para cada parcela, o início é o mês da citação ou o mês da competência, o que vier depois. | Manual 4.3.2; Súmula 204 STJ |
| R6 | A SELIC é **soma simples** das taxas mensais. Não pode acumular com juros nem com correção. A SELIC do mês k é computada em k+1, inclusive no mês da conta (a de dez./2021 conta em jan./2022). Para a competência M ≥ dez./2021, conta X: soma da SELIC de M até X−1. | Manual 4.3.1.1, Nota 4 |
| R7 | **Consolidação em dez./2021:** para parcelas até nov./2021, apurar principal corrigido (INPC até nov./2021, que foi 0,84%) e juros até 12/2021 (juros de dez./2021 = 0,4412%). Sobre **principal + juros** consolidados aplica-se a SELIC desde a de dez./2021 (computada em jan./2022). O resultado ("juros SELIC") soma-se aos juros. | Manual 4.3.1.1, Nota 5 a–c; Res. CNJ 303/2019, art. 22, §1º |
| R8 | **Transição em set./2025:** a última SELIC é a de ago./2025 (1,16%), computada em set./2025. A partir daí: (i) o INPC (de set./2025 até X−1) corrige **todo o saldo consolidado**, principal e juros acumulados; (ii) a taxa legal soma-se mês a mês e incide **só sobre o principal corrigido**, sem anatocismo. | Manual, exemplo 2 de 4.2.1 (colunas C×F% e "juros correção monetária"); 4.3.2, Nota 3 |
| R9 | **Taxa legal previdenciária** do mês de referência m: TLm = trunc6( max(0, (FatorSELICm ÷ (1 + INPCm−1/100) − 1) × 100) ). FatorSELICm é a SELIC acumulada do mês anterior (SGS 29541). A TL de m é **aplicada em m+1** (a TL de set./2025, 1,377047%, conta em out./2025). Acumula em juros simples (soma). Se der negativa, vale zero. | Manual 4.3.2, Nota 3 (tabela), 4.2.2 Nota 7; Res. CMN 5.171/2024, arts. 2º e 6º (https://www.bcb.gov.br/content/estabilidadefinanceira/especialnor/Resolu%C3%A7%C3%A3o5171.pdf); CC art. 406 §3º (zero se negativa, *conferir texto no planalto*) |
| R10 | Conferência da R9: refiz os 9 meses da tabela do Manual (set./25 a maio/26). Bate até a 6ª casa decimal, com truncamento (1,377048 calculado contra 1,377047 publicado). A soma dá 7,131795%. | cálculo próprio sobre a tabela do Manual |
| R11 | Benefício **assistencial** (BPC/LOAS) não segue esta tabela. Usa a das condenatórias em geral: IPCA-E até nov./2021, SELIC de dez./2021 a ago./2025, depois IPCA-15 + taxa legal com dedução do IPCA-15 (a série oficial do BCB). | Manual 4.3.1.1, Nota 3; 4.2.1.1 e 4.2.2 |
| R12 | Título judicial com outro índice: o indexador muda com a lei superveniente (Manual 4.1.2 Nota 2; 4.1.3 Nota 2, Tema 176 STJ). Na mera atualização de conta já homologada, mantém-se a metodologia (Nota 3). | Manual 4.1.2 e 4.1.3 |
| R13 | Arredondamento: o Manual trunca casas em cada etapa e admite diferença de R$ 0,01 entre o método detalhado e o resumido. | Manual, observação ao exemplo 1/2 de 4.2.1 |

---

## 2. Benefício mês a mês, 13º, prescrição, descontos, honorários, RPV

### 2.1 Reajuste anual (Lei 8.213/91, art. 41-A)
Fonte: https://www.planalto.gov.br/ccivil_03/leis/l8213cons.htm, art. 41-A:
> "O valor dos benefícios em manutenção será reajustado, anualmente, na mesma data do reajuste do salário mínimo,
> **pro rata, de acordo com suas respectivas datas de início** ou do último reajustamento, com base no INPC [...]".
> §1º: nenhum benefício reajustado pode passar do teto do salário de benefício.

- **Data:** 1º de janeiro, a mesma do salário mínimo. Em 2020 o mínimo mudou de novo em fev. e em 2023 de novo em
  maio, mas o reajuste do art. 41-A foi só em janeiro.
- **Primeiro reajuste após a DIB é proporcional:** usa o INPC acumulado do mês da DIB até dezembro. Cada ano sai uma
  tabela "DIB até/em mês X → %" na Portaria Interministerial MPS/MF. A de 2026 é a Portaria MPS/MF n. 13, de
  9/1/2026: 3,90% cheio
  (https://www.gov.br/previdencia/pt-br/assuntos/rpps/documentos/PortariaInterministerialMPSMF13de9dejaneirode2026.pdf).
  *Que o mês da DIB entra no acumulado é a prática das portarias (DIB em dez. → INPC de dez.). Conferir na tabela
  anexa da portaria.* Proposta: usar a tabela da portaria de cada ano e não recalcular.
- **Piso:** nenhum benefício substitutivo do salário de contribuição fica abaixo do salário mínimo (CF art. 201 §2º).
  Regra de cálculo: valor do mês = max(valor reajustado pelo INPC, salário mínimo **vigente no mês**). Assim pega a
  troca de fev./2020 e de maio/2023.
- **Sem piso** (corrigido em 28/12/2026; antes o piso valia sempre): o piso é só do benefício que substitui o salário
  (CF art. 201 §2º; Lei 8.213/91, art. 33). O auxílio-acidente é pago "como indenização" (art. 86) e pode ser menor que
  o mínimo, como o abono de permanência em serviço, o auxílio-suplementar, o salário-família e a parcela do RGPS na
  totalização por acordo internacional (Decreto 3.048/99, art. 42, par. único). O cálculo não pergunta a espécie; por
  isso a opção `podeSerMenorQueOMinimo`, desligada por padrão (D15). Ligada, a renda é só a RMI com o INPC e o teto.
- **Teto:** R$ 8.475,55 em 2026 (Portaria 13/2026, art. 2º).
- **Mês da DIB e mês final incompletos:** o INSS paga pro rata (dias/30). *Prática administrativa, fonte secundária,
  conferir.* O Manual não trata disso. Vira opção (§6).

### 2.2 Abono anual (13º) — art. 40 e parágrafo único
> "calculado, no que couber, da mesma forma que a Gratificação de Natal dos trabalhadores, tendo por base o valor da
> renda mensal do benefício do mês de dezembro de cada ano." (art. 40, par. único)

- Valor = renda de dezembro × (meses com benefício no ano)/12.
- Fração de 15 dias ou mais conta como mês inteiro (Lei 4.090/1962, art. 1º §2º, aplicada pelo "da mesma forma").
  *Conferir.*
- No ano da DIB: meses de benefício do mês da DIB a dezembro, contando o mês da DIB se tiver 15 dias ou mais.
- No ano final, se o benefício cessou ou a conta acaba na DIP: proporcional até o último mês devido, com base na renda
  desse mês.
- Não cabe 13º em benefício assistencial (BPC/LOAS): o art. 40 só lista os benefícios previdenciários.
- Competência para correção: dezembro do ano, com o 13º lançado como linha própria.
- **13º que o INSS já pagou** (corrigido em 28/12/2026; antes não havia onde informar e ele entrava inteiro): vai em
  `decimosRecebidos`, uma linha por ano com as parcelas somadas, e é abatido só do 13º daquele ano, no limite dele
  (§2.4). Volta como erro do campo: valor negativo, ano fora do período, ano repetido e ano que não tem 13º na conta.
  Ano com 13º e sem recebido informado entra inteiro, e o resultado avisa quais são; "0" diz que nada foi pago.

### 2.3 Prescrição quinquenal
- Lei 8.213, art. 103, par. único: prescrevem as prestações vencidas há mais de 5 anos, "salvo o direito dos menores,
  incapazes e ausentes".
- **Súmula 85 STJ:** em relação de trato sucessivo, prescrevem só as prestações vencidas antes do quinquênio anterior
  à propositura.
- Algoritmo: competência prescrita se a data de pagamento devida (mês seguinte à competência) for anterior a
  (ajuizamento − 5 anos).
- O requerimento administrativo suspende a prescrição enquanto tramita (Decreto 20.910/32, art. 4º). Vira opção.

### 2.4 Desconto de valores recebidos (Tema 1.207 STJ; Manual 4.3.1.1, Nota 6)
> A compensação de prestações recebidas administrativamente "deve ser feita **mês a mês**, no limite, para cada
> competência, do valor correspondente ao título judicial, não devendo ser apurado valor mensal ou final negativo".

Por competência: diferença = max(devido − recebido, 0). Só a diferença é corrigida e recebe juros. O 13º segue a mesma
regra na competência dele (§2.2): o que o INSS pagou a mais num mês ou num 13º não desce para outra linha.

### 2.5 Honorários (Súmula 111 STJ; Manual 4.3.3)
- A base são as parcelas vencidas **até a sentença**: vencimento anterior à data da sentença (Nota 2).
- Se o direito só foi reconhecido no tribunal, a base vai até o acórdão (Nota 3).
- Pagamento administrativo após a citação não reduz a base (Tema 1.050 STJ, Nota 4).
- O percentual vem do título.

### 2.6 RPV, renúncia e alçada do JEF (Lei 10.259/2001)
Fonte: https://www.planalto.gov.br/ccivil_03/leis/leis_2001/l10259.htm
- Art. 3º: o JEF julga causas até 60 salários mínimos. Com parcelas vincendas, a soma de 12 delas não pode passar
  desse valor (§2º). O STJ (Tema 1.030) admite renunciar ao excedente, vincendas incluídas. *Fonte secundária,
  conferir.*
- Art. 17 §1º: RPV até o mesmo limite de 60 SM. §3º: não se pode fracionar o valor. §4º: acima do limite paga-se por
  precatório, sendo "facultado à parte exequente a renúncia ao crédito do valor excedente".
- Com o SM de 2026 (R$ 1.621,00), o teto é **R$ 97.260,00**. Qual mínimo usar: o vigente na data da conta ou da
  requisição (Res. CJF de requisitórios). *Conferir.*
- Honorários contratuais destacados não somam ao teto do autor. Sucumbenciais são requisição autônoma. *Conferir.*

---

## 3. O que a implementação anterior (spec 035, A1–A18) fazia de errado ou desatualizado

Conta aposentada: a tela, a rota e o código dela saíram em 28/12/2026 (spec 094, cenário 16). A tabela fica como registro do que ela errava.

| Regra | O que o código faz | O que a regra vigente manda | Gravidade |
|---|---|---|---|
| A8/A10/A11 | SELIC de 12/2021 até a data final, sem limite | **SELIC só até ago./2025**; de set./2025 em diante, INPC + taxa legal (INPC) (Manual 2026). Toda conta com data final depois de 09/2025 sai errada | **crítica** |
| A9/A11 (SELIC) | SELIC **composta**: produto de (1+v) | SELIC **simples** (soma), Manual Nota 4a | alta |
| A9 (início) | Fator começa no mês seguinte ao do vencimento, que já é o 1º dia de M+1; na prática começa em M+2 | Começa no **índice do mês da competência M** (Nota 2). Faltam 2 meses de INPC em cada parcela | alta |
| A9 (fim) | Índice até o mês da data final, inclusive | Índice até X−1; SELIC/TL de k computada em k+1, inclusive no mês da conta | média |
| A10 | Corte em 09/12/2021 pela data de vencimento: competência nov./2021 fica sem INPC, dez./2021 começa a SELIC em fev./2022 | Corte **por competência**: nov./2021 leva o INPC de nov.; SELIC desde a competência dez./2021 | média |
| A11/A13 (base da SELIC) | SELIC só sobre o principal corrigido; juros até 2021 ficam fora | SELIC sobre **principal + juros consolidados em dez./2021** (Nota 5b) | alta |
| A13 (mês inicial) | Conta o mês da citação inteiro | **Exclui o mês de início**, inclui o mês da conta (4.1.3 Nota 5) | média |
| A13 (poupança) | Série "poupança" do banco, sem definir qual | Só a parte de juros da poupança: 0,5% ou 70% da meta SELIC mensalizada. Não é o rendimento com TR | média, conferir a série |
| A2 | Reajuste de janeiro sempre pelo INPC cheio de jan. a dez. | **Primeiro reajuste pro rata** desde o mês da DIB (art. 41-A); usar a tabela da Portaria | alta |
| A3 | Piso = razão entre os mínimos de janeiro | max(INPC, SM **do mês**). A razão falha em fev./2020 e maio/2023 | média |
| A1 | Mês da DIB e mês final integrais | Pro rata dias/30 (opção, §6) | média |
| A7 | 13º = 13 − mês da DIB avos, ignora o dia; só em dezembro | Regra dos 15 dias; 13º proporcional no ano final se cessou; sem 13º em BPC | média |
| A14 | "Já recebido" descontado do total, nominal, sem correção | **Mês a mês**, limitado ao devido da competência, nunca negativo; a diferença é que se corrige (Tema 1.207) | alta |
| A6 | Prescrição pelo vencimento antes de ajuizamento − 5 anos | Correto (Súmula 85). Faltam suspensão pelo processo administrativo e a exceção do incapaz | baixa |
| A15/A17 | Teto RPV com SM informado; padrão R$ 1.621,00 fixo | Cálculo certo; o SM deve vir da série e com data de referência. Falta opção de renúncia ao excedente | baixa |
| — | Sem distinção de benefício assistencial | BPC/LOAS usa IPCA-E / IPCA-15 + taxa legal (IPCA-15) (R11) | média |
| — | Sem honorários | Base da Súmula 111 é coluna obrigatória na prática | média |
| A4/item 7 | Arredonda ao centavo, meio para cima | Manual trunca em cada etapa; diferença de centavos aceita | baixa (opção) |
| A16 | Fundamentos fixos citam só a EC 113 | Citar Manual CJF/Res. 990/2026, EC 136/2025, Tema 1.419, Tema 1.207, Súmulas 85/111/204 | média |

---

## 4. Séries de dados

| Série | Fonte / código | Periodicidade | Uso |
|---|---|---|---|
| INPC variação % mensal | IBGE SIDRA tab. 1736 / BCB SGS **188** | mensal | correção previdenciária e reajuste; dedução da taxa legal previdenciária |
| IPCA variação % | SGS **433** | mensal | fase de requisitório (EC 136), informativo |
| IPCA-15 variação % | SGS **7478** | mensal | IPCA-E das condenatórias gerais (BPC) a partir de 2001 |
| SELIC acumulada no mês % | SGS **4390** | mensal | dez./2021 a ago./2025 |
| Meta SELIC % a.a. | SGS **432** | por reunião do Copom, converter para mensal | regra 0,5% ou 70% da poupança (05/2012 a 11/2021) |
| Fator SELIC p/ taxa legal | SGS **29541** (citado pelo TRF4) | mensal | numerador da taxa legal |
| Taxa legal (IPCA-15) e fator IPCA | SGS ~29542/29543 *(conferir códigos)* | mensal | BPC / condenatórias gerais |
| Taxa legal previdenciária (INPC) | **não publicada pelo BCB**; calcular pela R9 ou usar a tabela do CJF | mensal | juros desde set./2025 |
| Salário mínimo | SGS **1619** + decretos | mensal | piso e teto RPV |
| Reajuste INSS por mês da DIB | Portaria Interministerial anual (tabela anexa) | anual | primeiro reajuste pro rata |

Fonte das séries: BCB/SGS https://www3.bcb.gov.br/sgspub. TRF4 sobre a taxa legal:
https://www.trf4.jus.br/trf4/controlador.php?acao=pagina_visualizar&id_pagina=5220

**Salário mínimo 2019–2026**

| Vigência | Valor | Ato | Teto RPV (60 SM) |
|---|---|---|---|
| 01/01/2019 | R$ 998,00 | Decreto 9.661/2019 | R$ 59.880,00 |
| 01/01/2020 | R$ 1.039,00 | MP 916/2019 | R$ 62.340,00 |
| 01/02/2020 | R$ 1.045,00 | MP 919/2020 (Lei 14.013/2020) | R$ 62.700,00 |
| 01/01/2021 | R$ 1.100,00 | MP 1.021/2020 (Lei 14.158/2021) | R$ 66.000,00 |
| 01/01/2022 | R$ 1.212,00 | MP 1.091/2021 (Lei 14.358/2022) | R$ 72.720,00 |
| 01/01/2023 | R$ 1.302,00 | MP 1.143/2022 | R$ 78.120,00 |
| 01/05/2023 | R$ 1.320,00 | MP 1.172/2023 (Lei 14.663/2023) | R$ 79.200,00 |
| 01/01/2024 | R$ 1.412,00 | Decreto 11.864/2023 | R$ 84.720,00 |
| 01/01/2025 | R$ 1.518,00 | Decreto 12.342/2024 | R$ 91.080,00 |
| 01/01/2026 | R$ 1.621,00 | decreto de dez./2025 *(número a conferir)*; valor confirmado na Portaria MPS/MF 13/2026, art. 2º | R$ 97.260,00 |

Os valores de 2019 a 2025 e os números dos atos vêm de memória e precisam ser conferidos no planalto.gov.br. O
planalto não abriu direto nesta sessão, só pelo Firecrawl.

Reajustes INSS de janeiro (INPC do ano anterior, benefícios acima do piso): 2020 4,48%; 2021 5,45%; 2022 10,16%;
2023 5,93%; 2024 3,71%; 2025 4,77%; 2026 3,90% (Portaria 13/2026). *Os anteriores a 2026 são de memória; conferir nas
portarias.*

---

## 5. Exemplo numérico oficial (Manual 2026, item 4.2.1, Nota 6, exemplo 1, 2º caso)

O exemplo oficial é de condenação geral contra a Fazenda e usa IPCA-E/IPCA-15. Para previdenciário a **estrutura é
idêntica**; só troca o índice pelo INPC e a taxa legal pela versão INPC. Serve de teste de regressão para a
metodologia: um teste com IPCA-15 e TL-IPCA tem que bater este resultado.

Dados: parcelas de R$ 1.000,00 em jan./2020, fev./2020 e fev./2022; citação em jan./2021; conta em jun./2026.

| Comp. | Valor (A) | Coef. correção (B) | Principal (C=A×B) | Juros até 12/21 % (D) | SELIC % (E) | TL a partir de out./25 % (F) | Juros até 12/21 (G=C×D) | Juros SELIC (H=(C+G)×E) | Juros TL (I=C×F) | Total (C+G+H+I) |
|---|---|---|---|---|---|---|---|---|---|---|
| jan./20 | 1.000,00 | 1,1896586348 | 1.189,65 | 2,45 | 43,89 | 7,03 | 29,14 | 534,92 | 83,63 | 1.837,34 |
| fev./20 | 1.000,00 | 1,1812716064 | 1.181,27 | 2,45 | 43,89 | 7,03 | 28,94 | 531,16 | 83,04 | 1.824,41 |
| fev./22 | 1.000,00 | 1,0417234826 | 1.041,72 | — | 42,39 | 7,03 | — | 441,58 | 73,23 | 1.556,53 |
| **Total** | 3.000,00 | | 3.412,64 | | | | | | | **5.218,28** |

Como ler o exemplo:
- **B** = índice de jan./2020 a nov./2021 × índice de set./2025 a maio/2026. Os meses de SELIC não entram no
  coeficiente.
- **E** (43,89%) = soma das SELIC de dez./2021 a ago./2025.
- **E** (42,39%) para fev./2022 = SELIC de fev./2022 a ago./2025.
- **D** (2,45%) = juros da poupança de fev. a dez./2021: exclui o mês da citação e inclui dez./2021 (0,4412%).
- **F** = soma das TL aplicadas de out./2025 a jun./2026.
- **G e H também são corrigidos por B**: o Manual corrige "juros + correção" do saldo de set./2025 (no detalhado,
  R$ 1.503,02 × 1,0417 = R$ 1.565,73).
- O método detalhado dá R$ 5.218,27. A diferença de R$ 0,01 é aceita (truncamento).

Para o caso só SELIC (conta em jun./2022), o mesmo exemplo dá total de R$ 3.484,95, com E de 5,05% (dez./21–maio/22)
e 3,55% (fev.–maio/22). Também é bom caso de teste.

**Algoritmo previdenciário (determinístico), conta no mês X**
1. Para cada competência M de DIB a DFinal: renda(M) = reajuste pro rata no 1º janeiro, depois INPC cheio;
   max(SM(M), ·); min(teto, ·). Pro rata de dias nas pontas (opção). Linha do 13º em dezembro.
2. diferença(M) = max(renda(M) − recebido(M), 0) (Tema 1.207). Marcar prescrita se pagamento devido (1º dia de M+1)
   < ajuizamento − 5 anos (± suspensão).
3. **Fase INPC-1 (M ≤ nov./2021):**
   - Pre = dif × ∏ INPC[M..min(X−1, nov./2021)].
   - Juros J1 = Pre × Σ taxas mensais de (max(citação, M) + 1) até min(X, dez./2021).
4. **Fase SELIC (dez./2021 a ago./2025), se X ≥ jan./2022:**
   - S = Σ SELIC[max(M, dez./2021) .. min(X−1, ago./2025)].
   - Para M ≤ nov./2021: H = (Pre + J1) × S.
   - Para M ≥ dez./2021: H = dif × S, e Pre = dif.
   - A SELIC só incide após a citação. Se a citação for posterior a dez./2021, somar a SELIC a partir do mês seguinte
     à citação e, antes dela, usar só a correção. Não há regra expressa: fica como decisão D7.
5. **Fase INPC-2 (desde set./2025), se X ≥ out./2025:**
   - K = ∏ INPC[max(M, set./2025) .. X−1].
   - Principal = Pre × K; J1, H também × K.
   - J3 = Principal × Σ TL[ref max(M, set./2025, citação) .. X−1] (TL de ref r aplicada em r+1). Para M ≥ set./2025:
     Pre = dif, sem J1/H.
6. Total = Principal + J1·K + H·K + J3. Truncar (ou arredondar, conforme a opção) só na linha.
7. Somar as não prescritas. Base de honorários = vencidas até a sentença. Comparar com o teto RPV.

---

## 6. Decisões para o advogado (viram campos do formulário)

| # | Ponto | Opções | Padrão proposto |
|---|---|---|---|
| D1 | Regime depois de ago./2025 | (a) Manual CJF 2026: INPC + taxa legal-INPC; (b) manter SELIC (título/juízo que aplique o Tema 1.419 adiante); (c) IPCA + 2% limitado à SELIC já na liquidação (tese do autor ou do INSS) | **(a)** |
| D2 | Natureza do benefício | previdenciário (INPC) ou assistencial/BPC (IPCA-E/IPCA-15; sem 13º) | previdenciário |
| D3 | Termo inicial dos juros | citação (Súmula 204) / outra data do título / sem juros | citação |
| D4 | Mês da DIB e mês final | integral ou pro rata dias/30 | pro rata |
| D5 | 1º reajuste | pro rata pela tabela da Portaria ou INPC cheio | pro rata |
| D6 | Prescrição | 5 anos do ajuizamento; com suspensão pelo processo administrativo (DER → decisão); não corre contra incapaz | 5 anos do ajuizamento, campos opcionais para DER/decisão e incapaz |
| D7 | SELIC/taxa legal em parcela anterior à citação quando a citação for após dez./2021 | desde a competência (como o Manual faz para parcelas pós-citação) ou só após a citação | só após a citação; nota no documento |
| D8 | Desconto de valores recebidos | mês a mês, limitado (Tema 1.207), ou global | mês a mês |
| D9 | Honorários sucumbenciais | % e marco (sentença / acórdão de reforma) | Súmula 111, % digitado |
| D10 | Teto RPV | SM da data da conta ou outra data; renúncia ao excedente sim/não | SM do mês da conta; sem renúncia |
| D11 | Arredondamento | truncar (Manual) ou meio para cima | truncar na 2ª casa em cada linha |
| D12 | Deflação | considerar, com o nominal como piso (Manual) / ignorar | Manual |
| D13 | 13º no ano final | proporcional se cessou / só dezembro | proporcional se houver data de cessação |
| D14 | Observação livre ao Caco | texto para o rodapé de fundamentos | vazio |
| D15 | Piso do salário mínimo | aplicado mês a mês; ou "pode ser menor que o mínimo" (auxílio-acidente e os do Decreto 3.048/99, art. 42, par. único) | aplicado |

Índice que falta para algum mês: recusar a conta, nunca contar 0%. O código atual já faz isso (`ErroDeIndices`).
