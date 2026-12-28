# Cálculos Trabalhistas — regras para o módulo de cálculos (pesquisa dez/2026)

> Escopo: liquidação/inicial de reclamação trabalhista. Fontes primárias citadas por URL + dispositivo.
> Marcação: **[1ª]** = fonte primária lida nesta pesquisa; **[1ª-conferir]** = dispositivo primário citado de memória, texto literal não reaberto agora; **[2ª — conferir]** = fonte secundária.
> Conferência de 21/12/2026: os itens conferidos trazem "conferido em 21/12/2026 (URL)" e a frase literal curta; os que divergiram estão marcados **corrigido**; as tabelas por ano estão no §12. Livro de Súmulas e OJs do TST usado: edição 2025 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf).
> Ferramenta oficial de referência da JT: **PJe-Calc Cidadão** (CSJT) — os resultados do módulo devem ser conferíveis contra ele.

Links-base:
- CLT: https://www.planalto.gov.br/ccivil_03/decreto-lei/del5452.htm
- CF/88: https://www.planalto.gov.br/ccivil_03/constituicao/constituicao.htm
- Lei 12.506/2011 (aviso proporcional): https://www.planalto.gov.br/ccivil_03/_ato2011-2014/2011/lei/l12506.htm **[1ª]**
- Lei 8.036/1990 (FGTS): https://www.planalto.gov.br/ccivil_03/leis/l8036consol.htm
- Lei 4.090/1962 (13º): https://www.planalto.gov.br/ccivil_03/leis/l4090.htm
- Lei 14.905/2024 (IPCA + taxa legal no CC): https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2024/lei/L14905.htm
- Lei 8.177/1991 art. 39: https://www.planalto.gov.br/ccivil_03/leis/l8177.htm
- Lei 7.713/1988 art. 12-A (RRA): https://www.planalto.gov.br/ccivil_03/leis/l7713.htm
- Lei 8.212/1991 arts. 28 e 43: https://www.planalto.gov.br/ccivil_03/leis/l8212cons.htm
- Súmulas/OJs TST: https://jurisprudencia.tst.jus.br/ e livro de súmulas https://www.tst.jus.br/sumulas
- STF ADC 58/59: https://portal.stf.jus.br/processos/detalhe.asp?incidente=5948254 (ADC 58)
- PJe-Calc / tabelas: https://www.csjt.jus.br/web/csjt/pje-calc ; tabelas de atualização (Res. CSJT 380/2024 delega ao TRT2) — https://ww2.trt2.jus.br/ (tabelas de atualização) **[2ª — conferir]**

---

## 1. Barema (formulário que o advogado preenche)

### 1.1 Dados do contrato (obrigatórios)
| Campo | Tipo | Observação / validação |
|---|---|---|
| reclamante, reclamada, CNPJ/CPF, nº processo (opcional) | texto | cabeçalho do PDF/planilha |
| data_admissao | data | |
| data_dispensa (último dia trabalhado / data do aviso) | data | |
| modalidade_rescisao | enum | `sem_justa_causa`, `pedido_demissao`, `justa_causa`, `acordo_484A`, `termino_prazo`, `rescisao_antecipada_prazo_empregador`, `rescisao_indireta` (= sem justa causa), `culpa_reciproca` |
| aviso_previo | enum | `indenizado`, `trabalhado`, `dispensado_pelo_empregador`, `nao_cumprido_pelo_empregado` |
| data_ajuizamento | data | marco da fase judicial e da prescrição |
| data_citacao | data (opcional) | só informativo (ADC 58 ED usa ajuizamento) |
| data_calculo (atualizar até) | data | default = hoje |
| salario_base mensal + histórico salarial | tabela competência → valor | permitir evolução salarial mês a mês |
| outras parcelas salariais fixas (comissões médias, gratificações habituais) | tabela | entram na base de HE (Súmula 264) |
| jornada contratual semanal | 44/40/36/30 h | define divisor |
| categoria especial | enum | `comum`, `bancario_6h`, `bancario_8h`, `rural`, `domestico` |
| ferias_gozadas | lista de períodos aquisitivos + gozadas S/N + pagas S/N | para vencidas/dobro |
| faltas_injustificadas por período aquisitivo | inteiro | art. 130 CLT |
| 13º pagos | lista ano → valor pago | |
| FGTS depositado | valor total ou extrato | abatimento |
| verbas rescisórias já pagas (TRCT) | valor por rubrica | dedução |
| data_pagamento_rescisorias | data | multa 477 §8º |

### 1.2 Pedidos (cada um liga/desliga um bloco)
| Pedido | Campos adicionais |
|---|---|
| Horas extras | por competência: qtd HE 50%, qtd HE 100%; ou jornada-tipo (entrada/saída/intervalo, dias/semana) para o sistema apurar; dias úteis e DSR do mês (calendário + feriados municipais informáveis) |
| Intervalo intrajornada (art. 71 §4º, pós-Reforma: só o período suprimido, natureza indenizatória, +50%) | minutos suprimidos/dia |
| Adicional noturno | horas noturnas relógio/mês; urbano ou rural |
| Insalubridade | grau 10/20/40; período |
| Periculosidade | período (30% do salário-base) |
| Multa art. 477 §8º | automática se pagamento > 10 dias |
| Multa art. 467 | marcar se verbas rescisórias incontroversas não pagas na 1ª audiência |
| Danos morais (valor arbitrado) | valor + data do arbitramento |
| Diferenças de FGTS + multa | |
| Observações livres para o Caco | texto (ex.: "considerar feriado municipal 13/06", "reclamada é Simples") |

### 1.3 Parâmetros de liquidação (com defaults — ver §8)
| Campo | Default proposto |
|---|---|
| regime_correcao | `TST_SDI1_713` (ver §5) |
| aplicar_prescricao_quinquenal | sim |
| deduzir INSS empregado | sim (memória separada da cota patronal) |
| deduzir IRRF | sim, RRA art. 12-A |
| honorários sucumbenciais (art. 791-A CLT: 5–15%) | 10% sobre líquido |
| reflexo DSR majorado (OJ 394 nova) | sim para HE a partir de 20/03/2023 |

---

## 2. Verbas rescisórias por modalidade

### 2.1 Matriz de incidência
| Verba | Sem justa causa / rescisão indireta | Pedido de demissão | Justa causa | Acordo 484-A | Término prazo determinado | Culpa recíproca |
|---|---|---|---|---|---|---|
| Saldo de salário | sim | sim | sim | sim | sim | sim |
| Aviso prévio | indenizado ou trabalhado, proporcional | empregado deve 30 dias (se não cumprir, desconto — 487 §2º) | não | **metade** do indenizado (484-A I "a") | não (salvo cláusula assecuratória art. 481) | 50% (Súm. 14) |
| 13º proporcional | sim (+ projeção do aviso) | sim | **não** | sim (integral) | sim | 50% (Súm. 14) |
| Férias vencidas + 1/3 | sim | sim | sim | sim | sim | sim |
| Férias proporcionais + 1/3 | sim (+ projeção) | sim, mesmo < 1 ano (Súm. 261) | **não** (Súm. 171) | sim | sim | 50% (Súm. 14) |
| FGTS do mês + sobre aviso indenizado | sim (Súm. 305) | sim (só depósito) | sim (só depósito) | sim | sim | sim |
| Multa FGTS | 40% | não | não | **20%** (484-A I "b") | término no prazo: não. Rescisão antecipada pelo empregador, sem justa causa: **40%** (Decreto 99.684/1990 art. 14), além da metade do art. 479 | 20% (Lei 8.036 art. 18 §2º) |
| Saque FGTS | 100% | não | não | até 80% (484-A §1º) | sim | sim |
| Seguro-desemprego | sim | não | não | **não** (484-A §2º) | não | — |

Fontes: Decreto 99.684/1990 art. 14 — lido em 28/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto/d99684.htm): "No caso de contrato a termo, a rescisão antecipada, sem justa causa ou com culpa recíproca, equipara-se às hipóteses previstas nos §§ 1° e 2° do art. 9°, respectivamente, sem prejuízo do disposto no art. 479 da CLT" (art. 9º §1º: 40%; §2º: 20%). CLT arts. 477, 484-A, 487, 479 — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del5452.htm): 484-A "I - por metade: a) o aviso prévio, se indenizado; e b) a indenização sobre o saldo do Fundo de Garantia"; §1º "limitada até 80% (oitenta por cento) do valor dos depósitos"; §2º "não autoriza o ingresso no Programa de Seguro-Desemprego"; 479 "a titulo de indenização, e por metade, a remuneração a que teria direito até o termo do contrato". Art. 481 **[1ª-conferir]** (fora da lista desta conferência). Súmulas TST 14, 171, 261, 305 **[1ª-conferir]** (fora da lista). Lei 8.036 art. 18 §§1º-2º — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/l8036consol.htm): §1º "importância igual a quarenta por cento do montante de todos os depósitos realizados na conta vinculada durante a vigência do contrato de trabalho, atualizados monetariamente e acrescidos dos respectivos juros"; §2º "culpa recíproca ou força maior, reconhecida pela Justiça do Trabalho, o percentual de que trata o § 1º será de 20 (vinte) por cento". Lei 4.090 art. 3º **[1ª-conferir]** (fora da lista).

### 2.2 Algoritmos

**A. Tempo de serviço e aviso proporcional** (Lei 12.506/2011, art. 1º e p.ú. **[1ª]**; reaberto e conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/_ato2011-2014/2011/lei/l12506.htm): "serão acrescidos 3 (três) dias por ano de serviço prestado na mesma empresa, até o máximo de 60 (sessenta) dias, perfazendo um total de até 90 (noventa) dias")
```
anos_completos = floor(meses_entre(admissao, data_dispensa) / 12)
dias_aviso = 30 + 3 * min(anos_completos, 20)      // teto 90
```
- Regra do MTE (Nota Técnica 184/2012/CGRT/SRT): ao completar 1 ano já soma 3 dias (1 ano = 33 dias) **[2ª — conferir]**. Implementar exatamente a fórmula acima (é a que gera 33 com 1 ano).
- Proporcionalidade é só em favor do empregado (TST; no pedido de demissão, 30 dias) **[2ª — conferir]** → ver §8.
- **Projeção**: o período do aviso, ainda que indenizado, integra o tempo de serviço (CLT art. 487 §1º — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del5452.htm): "garantida sempre a integração desse período no seu tempo de serviço"; OJ 82 SDI-1 **[1ª-conferir]**, fora da lista).
- CLT 487 §2º — conferido em 21/12/2026: "A falta de aviso prévio por parte do empregado dá ao empregador o direito de descontar os salários correspondentes ao prazo respectivo"; §5º: "O valor das horas extraordinárias habituais integra o aviso prévio indenizado". **Corrigido**: o §3º fala só de salário "pago na base de tarefa" (média dos últimos 12 meses); a média de variáveis para o mensalista vem do §5º (HE) e da praxe, não do §3º.
```
data_projetada = data_dispensa + dias_aviso   (se indenizado; no 484-A projeta metade? → ver §8, default: projeta dias_aviso/2)
valor_aviso = (remuneracao_mensal / 30) * dias_aviso   (×0,5 no 484-A)
remuneracao_mensal = salario + médias de parcelas variáveis (HE, adicionais) dos últimos 12 meses (CLT 487 §§3º e 5º)
```

**B. Saldo de salário**
```
saldo = salario_mensal / 30 * dias_trabalhados_no_mes_da_dispensa
```
(divisor 30 para mensalista — CLT art. 64 p.ú. / prática PJe-Calc) **[2ª — conferir]**

**C. 13º proporcional** (Lei 4.090 art. 1º §2º: fração ≥ 15 dias conta como mês **[1ª-conferir]**)
```
para cada mês civil do ano da rescisão até data_projetada:
    conta 1/12 se dias_trabalhados_no_mes >= 15
avos_13 = soma
valor_13 = remuneracao_mensal / 12 * avos_13  − adiantamentos pagos
```

**D. Férias** (CLT art. 130 — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del5452.htm): "I - 30 (trinta) dias corridos, quando não houver faltado ao serviço mais de 5 (cinco) vezes"; "II - 24 ... de 6 (seis) a 14 (quatorze) faltas"; "III - 18 ... de 15 (quinze) a 23 (vinte e três) faltas"; "IV - 12 ... de 24 (vinte e quatro) a 32 (trinta e duas) faltas". Art. 142 caput e §5º conferido em 21/12/2026: "a remuneração que lhe for devida na data da sua concessão"; "Os adicionais por trabalho extraordinário, noturno, insalubre ou perigoso serão computados no salário que servirá de base ao cálculo da remuneração das férias". Arts. 134, 137, 146, 147 e CF 7º XVII **[1ª-conferir]**, fora da lista)
```
// dias de direito por faltas no período aquisitivo (art. 130)
faltas <=5 → 30 ; 6–14 → 24 ; 15–23 → 18 ; 24–32 → 12 ; >32 → 0
// vencidas: período aquisitivo completo não gozado
vencida_simples  = remuneracao/30 * dias_direito
se período concessivo (12 meses após aquisitivo) já esgotou na data_dispensa → em dobro (art. 137)
// proporcionais (art. 146 p.ú.): 1/12 por mês do período aquisitivo em curso ou fração > 14 dias,
// contando até data_projetada
avos_ferias = meses completos desde início do aquisitivo + (1 se fração >14 dias)
proporcional = remuneracao/12 * avos_ferias  (×dias_direito/30 se faltas reduzirem)
terco = (vencidas + proporcionais) / 3
```
Atenção: no 13º é "≥15 dias"; nas férias é "> 14 dias" — numericamente equivalentes, mas o mês das férias é contado a partir do dia da admissão (período aquisitivo), não mês civil.

**E. FGTS** (Lei 8.036 art. 15 — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/l8036consol.htm): "até o vigésimo dia de cada mês, em conta vinculada, a importância correspondente a 8% (oito por cento) da remuneração paga ou devida, no mês anterior, a cada trabalhador, incluídas na remuneração as parcelas de que tratam os arts. 457 e 458 da (CLT) ... e a Gratificação de Natal"; art. 18 §§1º-2º conferidos no §2.1)
```
fgts_rescisorio = 8% * (saldo + 13º_prop + aviso_indenizado)    // férias indenizadas + 1/3 NÃO (OJ 195 SDI-1)
base_multa = soma de todos os depósitos devidos do contrato (corrigidos/JAM) + fgts_rescisorio
multa = base_multa * {0.40 | 0.20}
diferenca_fgts = devido − depositado
```
- Aprendiz: 2% (Lei 8.036 art. 15 §7º) **[1ª-conferir]** — o parágrafo não saiu legível na cópia do planalto lida em 21/12/2026.
- FGTS sobre férias gozadas + 1/3 incide; sobre férias indenizadas não (OJ 195 SDI-1 — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "Não incide a contribuição para o FGTS sobre as férias indenizadas.").

**F. Multa art. 477 §8º** — prazo de 10 dias contados do término do contrato (art. 477 §6º, redação Lei 13.467/2017 — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del5452.htm): "deverão ser efetuados até dez dias contados a partir do término do contrato"; §8º: "multa a favor do empregado, em valor equivalente ao seu salário, devidamente corrigido pelo índice de variação do BTN, salvo quando, comprovadamente, o trabalhador der causa à mora")
```
se data_pagamento_rescisorias > data_dispensa + 10 dias → multa = 1 salário (base: salário contratual, sem médias — ver §8)
```
Não se aplica se o empregado deu causa à mora (§8º, conferido acima). Súmula 462 TST: reconhecimento do vínculo em juízo não afasta a multa **[1ª-conferir]** (fora da lista).

**G. Multa art. 467 CLT** — 50% das verbas rescisórias **incontroversas** não pagas na 1ª audiência (conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del5452.htm): "o empregador é obrigado a pagar ao trabalhador, à data do comparecimento à Justiça do Trabalho, a parte incontroversa dessas verbas, sob pena de pagá-las acrescidas de cinqüenta por cento")
```
multa_467 = 0.5 * soma(verbas rescisórias stricto sensu incontroversas)  // saldo, aviso, 13º, férias+1/3, multa 40% (praxe; ver §8)
```

---

## 3. Horas extras, noturno, insalubridade, periculosidade

### 3.1 Valor-hora e divisores
| Jornada | Divisor | Fonte |
|---|---|---|
| 44h semanais (8h/dia) | 220 | CF 7º XIII; prática / Súm. 431 a contrario **[1ª-conferir]** (a Súm. 431 só trata das 40h; o 220 é praxe) |
| 40h semanais | 200 | Súmula 431 TST — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "quando sujeitos a 40 horas semanais de trabalho, aplica-se o divisor 200 (duzentos) para o cálculo do valor do salário-hora" (reafirmada no IRR 260) |
| 36h (6h × 6) | 180 | 36 × 5 = 180 (Súm. 431 lógica) **[2ª — conferir]** |
| 30h (6h × 5) | 150 | idem **[2ª — conferir]** |
| Bancário 6h | 180 | Súmula 124 I "a" TST — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "a) 180, para os empregados submetidos à jornada de seis horas prevista no caput do art. 224 da CLT" (Res. 219/2017, após o IRR 849-83.2013.5.03.0138; item II ressalva decisões de 27/09/2012 a 21/11/2016) |
| Bancário 8h (art. 224 §2º) | 220 | Súmula 124 I "b" — conferido em 21/12/2026: "b) 220, para os empregados submetidos à jornada de oito horas, nos termos do § 2º do art. 224 da CLT" |

```
base_hora = (salario + parcelas_salariais_habituais [Súm. 264] + adicional_insalub/peric [Súm. 139 / 132]) / divisor
valor_HE50  = base_hora * 1.5 * qtd_HE50
valor_HE100 = base_hora * 2.0 * qtd_HE100     // domingos/feriados não compensados: Lei 605/49 art. 9º; Súm. 146 TST
```
Adicional mínimo 50%: CF art. 7º XVI **[1ª-conferir]** (fora da lista); CLT 59 §1º — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del5452.htm): "A remuneração da hora extra será, pelo menos, 50% (cinquenta por cento) superior à da hora normal." Base da HE: Súm. 264 — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "composta do valor da hora normal, integrado por parcelas de natureza salarial e acrescido do adicional previsto em lei, contrato, acordo, convenção coletiva ou sentença normativa" (reafirmada no IRR 280). Domingos e feriados: Súm. 146 — conferido em 21/12/2026: "deve ser pago em dobro, sem prejuízo da remuneração relativa ao repouso semanal". Adicional de insalubridade na base: Súm. 139 — conferido em 21/12/2026: "Enquanto percebido, o adicional de insalubridade integra a remuneração para todos os efeitos legais"; periculosidade: Súm. 132 I — conferido em 21/12/2026: "integra o cálculo de indenização e de horas extras". Norma coletiva pode fixar maior — campo editável.

### 3.2 Reflexos
| Reflexo | Regra | Fonte |
|---|---|---|
| DSR | `dsr = (valor_HE_mes / dias_uteis_mes) * (domingos + feriados do mês)` | Súmula 172 TST — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "Computam-se no cálculo do repouso remunerado as horas extras habitualmente prestadas" (reafirmada no IRR 256); Lei 605/49 art. 7º "a" — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/l0605.htm): "à de um dia de serviço, computadas as horas extraordinárias habitualmente prestadas". A fórmula por dias úteis é praxe (PJe-Calc), não texto de lei |
| DSR majorado → demais verbas | HE trabalhadas **até 19/03/2023**: o DSR sobre HE **não** reflete em férias, 13º, aviso, FGTS (OJ 394 antiga). **A partir de 20/03/2023**: reflete (OJ 394 nova, IRR Tema 9 — IncJulgRREmbRep-10169-57.2013.5.05.0024) | OJ 394 SDI-1 — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "I - A majoração do valor do repouso semanal remunerado, decorrente da integração das horas extras habituais, deve repercutir no cálculo, efetuado pelo empregador, das demais parcelas que têm como base de cálculo o salário ... II - O item I será aplicado às horas extras trabalhadas a partir de 20/3/2023." (nova redação, DEJT 31/03/2023) |
| 13º | média física das HE do ano × valor-hora vigente em dezembro (ou na rescisão) /12 por avo | Súmula 45 TST — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "A remuneração do serviço suplementar, habitualmente prestado, integra o cálculo da gratificação natalina"; Súm. 347 — conferido em 21/12/2026: "observará o número de horas efetivamente prestadas e a ele aplica-se o valor do salário-hora da época do pagamento daquelas verbas" |
| Férias + 1/3 | média física do período aquisitivo × valor-hora atual | CLT 142 §5º (conferido no §2.2 D); Súm. 347 (conferida acima) |
| Aviso prévio | média dos últimos 12 meses | CLT 487 §5º — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del5452.htm): "O valor das horas extraordinárias habituais integra o aviso prévio indenizado." O prazo de 12 meses não está no §5º (só no §3º, para tarefa): é praxe |
| FGTS (8%) + multa 40% | sobre HE + DSR + reflexos em 13º e aviso (não sobre férias indenizadas) | Súmula 63 TST — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "incide sobre a remuneração mensal devida ao empregado, inclusive horas extras e adicionais eventuais"; OJ 195 (conferida no §2.2 E) |

Algoritmo por competência:
```
para cada mes m:
   he_m   = valor_HE50 + valor_HE100
   dsr_m  = he_m / uteis_m * repousos_m
   base_reflexo_m = he_m + (dsr_m se m >= 2023-03 [ponderar o mês de mar/2023 pelos dias ≥20] senão 0)
media_qtd_12m, media_anual, media_aquisitivo calculadas em HORAS (média física) e valoradas pelo base_hora do mês de pagamento
fgts_m = 8% * (he_m + dsr_m)    // depósito mensal
```

### 3.3 Adicional noturno (CLT art. 73 — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del5452.htm): "sua remuneração terá um acréscimo de 20 % (vinte por cento), pelo menos"; §1º "A hora do trabalho noturno será computada como de 52 minutos e 30 segundos"; §2º "entre as 22 horas de um dia e as 5 horas do dia seguinte"; §5º "Às prorrogações do trabalho noturno aplica-se o disposto neste capítulo". Lei 5.889/73 art. 7º **[1ª-conferir]**, fora da lista)
| Item | Urbano | Rural (Lei 5.889/73 art. 7º) |
|---|---|---|
| Horário | 22h–5h | lavoura 21h–5h; pecuária 20h–4h |
| Adicional | 20% | 25% |
| Hora reduzida | 52'30" → fator 60/52,5 = 1,142857 | não há |
| Prorrogação após 5h | adicional devido (Súm. 60 II) | — |
```
horas_noturnas_fictas = horas_relogio_22_5 * 60/52.5
adic_noturno = base_hora * 0.20 * horas_noturnas_fictas
HE noturna = base_hora * 1.20 * 1.50 * qtd  (OJ 97 SDI-1, conferida em 21/12/2026: "O adicional noturno integra a base de cálculo das horas extras prestadas no período noturno"; reafirmada no IRR 288)
```
Reflexos: DSR, 13º, férias+1/3, aviso, FGTS (Súm. 60 — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): I "O adicional noturno, pago com habitualidade, integra o salário do empregado para todos os efeitos"; II "Cumprida integralmente a jornada no período noturno e prorrogada esta, devido é também o adicional quanto às horas prorrogadas").

### 3.4 Insalubridade e periculosidade
| | Insalubridade | Periculosidade |
|---|---|---|
| Percentual | 10% / 20% / 40% (mínimo/médio/máximo) | 30% |
| Base | **salário-mínimo** (CLT 192; SV 4 STF veda indexação mas mantém SM até lei/norma — STF Rcl 6.266 MC) | salário-base, sem gratificações/prêmios/PLR (CLT 193 §1º; Súm. 191 TST) |
| Cumulação | não — empregado opta (CLT 193 §2º; IRR Tema 17 TST) | |
| Fontes | CLT 192 — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del5452.htm): "adicional respectivamente de 40% (quarenta por cento), 20% (vinte por cento) e 10% (dez por cento) do salário-mínimo da região, segundo se classifiquem nos graus máximo, médio e mínimo"; SV 4 STF **[1ª-conferir]** (fora da lista) | CLT 193 §1º — conferido em 21/12/2026: "adicional de 30% (trinta por cento) sobre o salário sem os acréscimos resultantes de gratificações, prêmios ou participações nos lucros da empresa"; §2º "O empregado poderá optar pelo adicional de insalubridade que porventura lhe seja devido"; Súm. 191 I — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "incide apenas sobre o salário básico e não sobre este acrescido de outros adicionais" |
| Reflexos | integra remuneração (Súm. 139): HE (base), 13º, férias+1/3, aviso, FGTS | Súm. 132 I: integra HE e reflexos |

Tabela necessária: **salário-mínimo nacional por vigência** — conferida em 21/12/2026 nos atos do planalto, ver §12.3 (2024: R$ 1.412,00, Decreto 11.864/2023; 2025: R$ 1.518,00, Decreto 12.342/2024; 2026: R$ 1.621,00, Decreto 12.797/2025, art. 1º: "A partir de 1º de janeiro de 2026, o valor do salário mínimo será de R$ 1.621,00"). Permitir piso regional/normativo se a norma coletiva previr.

---

## 4. Época própria (data de vencimento de cada parcela)
| Parcela | Vencimento (início da correção) | Fonte |
|---|---|---|
| Salário e parcelas mensais (HE, adicionais, DSR) | **1º dia do mês subsequente** ao da prestação (pagamento até 5º dia útil) | Súmula 381 TST — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "Se essa data limite for ultrapassada, incidirá o índice da correção monetária do mês subseqüente ao da prestação dos serviços, a partir do dia 1º"; CLT 459 §1º — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del5452.htm): "deverá ser efetuado, o mais tardar, até o quinto dia útil do mês subsequente ao vencido" |
| 13º salário | 20/12 do ano (2ª parcela) | Lei 4.749/65 art. 1º **[1ª-conferir]** |
| Férias gozadas | 2 dias antes do início do gozo | CLT 145 — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del5452.htm): "serão efetuados até 2 (dois) dias antes do início do respectivo período" |
| Verbas rescisórias e multas 477/467, multa 40% | data limite de pagamento = término + 10 dias (art. 477 §6º) | conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del5452.htm), texto no §2.2 F |
| FGTS mensal | **corrigido**: dia 7 do mês seguinte até a entrada do FGTS Digital; dia 20 do mês seguinte para fatos geradores a partir dela (Lei 8.036 art. 15, red. MP 1.107/2022 e Lei 14.438/2022) | conferido em 21/12/2026: redação antiga "até o dia 7 (sete) de cada mês" e atual "até o vigésimo dia de cada mês" (https://www.planalto.gov.br/ccivil_03/leis/l8036consol.htm); Lei 14.438 art. 19 I "b" 1 (https://www.planalto.gov.br/ccivil_03/_Ato2019-2022/2022/Lei/L14438.htm): efeitos "a partir da data de início da arrecadação por meio da prestação dos serviços digitais de geração de guias ... para fatos geradores ocorridos a partir da data prevista neste inciso ... quanto às alterações promovidas nos arts. 15 e 23, exceto em relação ao caput". A data de início do FGTS Digital (praxe: competência 02/2024, recolhida em 03/2024) **não conferida** — vem de ato do MTE não lido; a ressalva "exceto em relação ao caput" é ambígua (caput do art. 23, pela leitura corrente) |
| Dano moral | **corrigido**: a Súm. 439 (correção do arbitramento, juros do ajuizamento) foi **cancelada** — Res. 225/2025, DEJT 30/06/2025, "cancelada por perda de eficácia considerando a decisão da ADI 5867, ADI 6012, ADC 58 e ADC 59, a partir da publicação da ata de julgamento dos embargos de declaração em 09/12/2021". Regra nova: SELIC desde o ajuizamento (engloba juros e correção) até 29/08/2024; a partir de 30/08/2024, IPCA + taxa legal (TRT9 OJ EX SE 06 V "a", red. RA 01/2024, DEJT 16/12/2024: "aplicando-se a SELIC a partir do ajuizamento da ação, a qual engloba juros e correção monetária. Nestas condenações, para o período a partir de 30/08/2024, deve ser aplicada a Lei 14.905/24") | https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf (Súm. 439); https://www.trt9.jus.br/bancojurisprudencia/api/v1/orientacoesjurisprudenciais/pdf-oj (OJ EX SE 06 V), conferido em 21/12/2026 |

FGTS não recolhido, quando pago ao empregado via reclamação: segue os índices trabalhistas (OJ 302 SDI-1 — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "serão corrigidos pelos mesmos índices aplicáveis aos débitos trabalhistas").

---

## 5. Atualização monetária e juros

### 5.1 Linha do tempo normativa
| Marco | Conteúdo | Fonte |
|---|---|---|
| ADC 58/59 + ADIs 5867/6021 (STF, 18/12/2020; ED 25/10/2021 troca "citação" por "ajuizamento") | Fase pré-judicial: **IPCA-E + juros do art. 39 caput Lei 8.177 (TRD)**; a partir do ajuizamento: **SELIC** (que engloba juros e correção). Modulação: pagamentos já feitos são válidos; coisa julgada com índice expresso é preservada | Tese com a redação dos ED de 25/10/2021 conferido em 21/12/2026 por transcrição no acórdão TRT4 0020629-76.2016.5.04.0202 (https://pesquisatextual.trt4.jus.br/pesquisas/rest/cache/acordao/pje/Esf4jG37WTYT8wWyv3uzEA): "já considerada a redação conferida após acolhidos embargos de declaração da AGU em 25/10/2021 ... a incidência do IPCA-E na fase pré-judicial e, a partir do ajuizamento da ação, a incidência da taxa SELIC (art. 406 do Código Civil)". A página do STF (https://portal.stf.jus.br/processos/detalhe.asp?incidente=5948254) foi aberta e mostra "Processo com decisão definitiva", mas o acórdão não saiu legível no scrape: **não conferido no STF** (motivo: PDF da peça não extraído). Ata dos ED publicada em 09/12/2021 (citada na Res. TST 225/2025, que cancelou a Súm. 439) |
| Lei 14.905/2024 (publ. 01/07/2024; vigência dos arts. 389/406 em **30/08/2024**) | CC art. 389 p.ú.: correção pelo **IPCA**; art. 406 §1º: juros = **taxa legal = SELIC − IPCA**; §2º metodologia pelo CMN (Res. CMN 5.171/2024); §3º se negativa → **0** | planalto L14905 **[1ª-conferir]** (fora da lista); texto dos §§ transcrito no acórdão TRT4 acima **[1ª]**. Metodologia BCB conferido em 21/12/2026 (https://www3.bcb.gov.br/CALCIDADAO/publico/metodologiaCorrigirPelaTaxaLegal.do?method=metodologiaCorrigirPelaTaxaLegal): "A Taxa Legal mensal é determinada pela diferença entre a taxa Selic mensal e a taxa de variação do Índice Nacional de Preços ao Consumidor Amplo 15 (IPCA-15), ambos do mês anterior ao de referência. No caso de valores negativos, a Taxa Legal do mês será definida como zero" |
| TST SBDI-1, E-ED-RR-713-03.2010.5.04.0029 (Rel. Min. Alexandre Agra Belmonte, j. 17/10/2024, DEJT 25/10/2024) | a) **IPCA-E na fase pré-judicial + juros art. 39 caput Lei 8.177**; b) do **ajuizamento até 29/08/2024: SELIC**; c) **a partir de 30/08/2024: IPCA (CC 389 p.ú.) + juros = SELIC − IPCA (CC 406 p.ú.), podendo ser 0 (§3º)** | conferido em 21/12/2026 pela ementa transcrita no acórdão TRT4 (https://pesquisatextual.trt4.jus.br/pesquisas/rest/cache/acordao/pje/Esf4jG37WTYT8wWyv3uzEA): "(Processo:E-ED-RR - 713-03.2010.5.04.0029; SDI-I do TST. Relator: Min. Alexandre de Souza Agra Belmonte. Julgamento: 17/10/2024. Publicação: 25/10/2024)", com o item c: "a partir de 30/08/2024, no cálculo da atualização monetária, será utilizado o IPCA (art. 389, parágrafo único, do Código Civil); os juros de mora corresponderão ao resultado da subtração SELIC - IPCA (art. 406, parágrafo único, do Código Civil), com a possibilidade de não incidência (taxa 0)". Mesma ementa na CNI (https://conexaotrabalho.portaldaindustria.com.br/noticias/detalhe/trabalhista/-geral/tst-fixa-indices-de-correcao-dos-debitos-trabalhistas-na-fase-pre-judicial-e-depois-da-citacao/). Inteiro teor no TST não aberto (consulta processual exige navegação) |
| TRT9 OJ EX SE 06, item XVI (**corrigido**: redação pela RA 01/2024, DEJT divulgado em 16/12/2024, não jan/2025) | Desdobra a fase pré-judicial após 30/08/2024: **IPCA + juros TR** (item XVI "e", 2.a) | conferido em 21/12/2026 (https://www.trt9.jus.br/bancojurisprudencia/api/v1/orientacoesjurisprudenciais/pdf-oj): "No período a partir de 30/08/2024 2.a. na fase pré-judicial: a correção monetária pelo índice IPCA e os juros pela TR; 2.b. na fase judicial: a correção monetária pelo IPCA e os juros pela taxa legal (SELIC - IPCA)"; notícia https://www.trt9.jus.br/portal/noticias.xhtml?id=8885889 **[1ª]** |

### 5.2 Resolução da divergência "fase pré-judicial após 30/08/2024"
- O item (a) do acórdão da SBDI-1 fixa para a fase pré-judicial **IPCA-E + juros do art. 39 caput da Lei 8.177 (TR)**, **sem** recorte temporal; o recorte de 30/08/2024 (item c) foi enunciado para o período **posterior ao ajuizamento**. conferido em 21/12/2026 pela ementa transcrita no TRT4 (https://pesquisatextual.trt4.jus.br/pesquisas/rest/cache/acordao/pje/Esf4jG37WTYT8wWyv3uzEA). A mesma leitura foi repetida pela SBDI-1 no E-RR-671-90.2011.5.04.0231 (Rel. Min. Evandro Valadão, j. 14/11/2024, DEJT 22/11/2024), transcrito no mesmo acórdão: "(i) do IPCA-E na fase pré-judicial, acrescido dos juros de mora (art. 39, caput , da Lei 8.177, de 1991); (ii) da taxa SELIC, do ajuizamento da ação até o dia 29/08/2024; (iii) do IPCA, a partir do dia 30/8/2024, acrescido da \"taxa legal\"".
- O TRT9 (OJ EX SE 06, XVI, item "e", 2.a — conferido em 21/12/2026, https://www.trt9.jus.br/bancojurisprudencia/api/v1/orientacoesjurisprudenciais/pdf-oj) aplica para a fase pré-judicial após 30/08/2024 **IPCA (não mais IPCA-E) + juros TR**, mantendo o art. 39 caput porque a Lei 14.905 não alterou a CLT/Lei 8.177.
- **Resolução da divergência (21/12/2026):** as duas leituras estão confirmadas na fonte; não há contradição de fato, e sim duas regras de tribunais diferentes. A SBDI-1 (uniformiza o TST) mantém IPCA-E na fase pré-judicial sem recorte, e o fez duas vezes (17/10/2024 e 14/11/2024); o TRT9 troca o índice para IPCA a partir de 30/08/2024. O default do código segue o que está decidido na spec (decisão 5: IPCA + TR depois de 30/08/2024, que é o TRT9) e o cenário 26; a opção `IPCAE_TR` reproduz a SBDI-1 literal e deve ser a sugerida quando o processo não for do TRT9. Para parcelas vencidas antes de 30/08/2024 as duas regras dão o mesmo resultado; a diferença só aparece em parcelas pré-judiciais vencidas depois de 30/08/2024 (a distância IPCA-E × IPCA é pequena, mas não é zero).
- **Coisa julgada no TRT9 (item XVI "c", conferido em 21/12/2026):** havendo índices fixados no título, aplicam-se esses índices "inclusive para o período posterior à vigência da Lei 14.905/2024, não sendo aplicáveis juros pela TR na fase pré-judicial". Ou seja, com `indices_fixados_no_titulo`, não somar juros TR na fase pré-judicial.
- Tese minoritária (alguns juízos/doutrina): aplicar taxa legal também na fase pré-judicial após 30/08/2024 [2ª — conferir].
- **Decisão para o código (default)**: fase pré-judicial = correção **IPCA-E até 29/08/2024 e IPCA a partir de 30/08/2024** + juros **TR acumulada (art. 39 caput)**; diferença IPCA-E × IPCA após 08/2024 é mínima. Expor opção `pre_judicial_pos_lei = {IPCAE_TR (literal SBDI-1), IPCA_TR (TRT9), IPCA_TAXALEGAL}`. Na prática a TR ≈ 0 em boa parte de 2017–2022 e ≈ 0,1–0,2% a.m. em 2023–2026 (série SGS) — exibir o valor na memória.
- **Coisa julgada**: se o título fixou índices expressamente, aplicam-se os do título (ADC 58 modulação; TRT9 XVI itens a/b/c, conferido em 21/12/2026) → campo `indices_fixados_no_titulo` que sobrepõe tudo, sem juros TR na fase pré-judicial (item c).

### 5.3 Tabela de períodos (regime default `TST_SDI1_713`)
| Período da parcela | Correção monetária | Juros de mora | Composição |
|---|---|---|---|
| Vencimento → véspera do ajuizamento, até 29/08/2024 | IPCA-E mensal (fator acumulado) | TR acumulada (simples, soma) sobre o valor corrigido | `V × F_ipcae + V × F_ipcae × ΣTR` |
| Vencimento → véspera do ajuizamento, a partir de 30/08/2024 | IPCA (default) | TR (art. 39) | idem com IPCA |
| Ajuizamento → 29/08/2024 | **SELIC** (sem outro índice; não cumular) | incluída na SELIC | `V_aj × (1 + ΣSELIC)` |
| 30/08/2024 → data do cálculo | IPCA | taxa legal = SELIC − IPCA, mês negativo = 0 | `V × F_ipca + V × F_ipca × Σtaxa_legal` |
Notas de método:
- SELIC na JT: soma simples das taxas mensais (critério da Receita/art. 13 Lei 9.065 e PJe-Calc) e mês incompleto pro rata die **[2ª — conferir no manual PJe-Calc]**.
- Taxa legal: Res. CMN 5.171/2024 — conferido em 21/12/2026 na metodologia do BCB (https://www3.bcb.gov.br/CALCIDADAO/publico/metodologiaCorrigirPelaTaxaLegal.do?method=metodologiaCorrigirPelaTaxaLegal): "utiliza a metodologia de juros simples, com acumulação das taxas mensais e a apuração de juros proporcionais (fração pro rata) com 6 (seis) casas decimais"; o pro rata é "a razão entre a Taxa Legal do mês de referência e o respectivo número de dias corridos do mês de referência, pelo número de dias corridos a ser apropriado". O número do artigo da resolução não foi conferido.
- Juros TR (art. 39 caput): "TRD acumulada no período" — soma simples das TR mensais **[1ª-conferir]**.
- Parcela vencida **após** o ajuizamento (ex.: parcelas vincendas): começa direto na regra judicial a partir do seu vencimento.

### 5.4 Séries de dados (Banco Central — SGS, API `https://api.bcb.gov.br/dados/serie/bcdata.sgs.{codigo}/dados?formato=json&dataInicial=dd/MM/aaaa&dataFinal=dd/MM/aaaa`)
| Série | Código SGS | Uso |
|---|---|---|
| IPCA-E — variação mensal (%) | 10764 | correção pré-judicial até 29/08/2024 |
| IPCA — variação mensal (%) | 433 | correção a partir de 30/08/2024 |
| SELIC acumulada no mês (% a.m.) | 4390 | fase judicial até 29/08/2024 (atenção: a API devolve o mês corrente ainda aberto — em 21/12/2026 trouxe "01/12/2026" = 0.71; não usar o mês corrente como mês cheio) |
| SELIC diária | 11 | pro rata die |
| TR mensal (% a.m., 1º dia do mês) | 7811 (diária: 226) | juros art. 39 caput |
| Taxa legal (% a.m., Res. CMN 5.171) | 29543 | juros a partir de 30/08/2024 |
Códigos 10764/433/4390/7811/29543 — conferido em 21/12/2026 na API pública (https://api.bcb.gov.br/dados/serie/bcdata.sgs.{codigo}/dados/ultimos/3?formato=json): as cinco séries existem e respondem com valores do tipo esperado. Últimos valores lidos: 10764 → 01/07/2026 0.06, 01/08/2026 -0.40, 01/09/2026 0.70 (série atrasada: último mês 09/2026); 433 → 01/09/2026 0.82, 01/10/2026 0.14, 01/11/2026 0.36; 4390 → 01/10/2026 1.07, 01/11/2026 0.97, 01/12/2026 0.71 (mês aberto); 7811 → 01/10/2026 0.1616, 01/11/2026 0.1196, 01/12/2026 0.1705; 29543 → 01/10/2026 0.379020, 01/11/2026 0.749583, 01/12/2026 0.747751 (6 casas, como manda a Res. CMN 5.171). A API não devolve o nome da série; o nome de cada código não foi lido no SGS (motivo: o endpoint de dados não traz metadados) — a correspondência código → nome continua apoiada na fonte secundária (sijur.com.br) e na plausibilidade dos valores. Alternativamente importar a **tabela única de atualização do CSJT/TRT2** (Res. CSJT 380/2024) e checar contra ela.

Fórmulas:
```
F_indice(a,b) = Π_{m=a..b-1} (1 + i_m/100)          // correção por mês de competência
ΣTR(a,b)      = Σ tr_m (+ fração pro rata do mês parcial)
ΣSELIC(a,b)   = Σ selic_m (+ pro rata)
Σtaxa_legal   = Σ max(0, tl_m)                         // usar série oficial 29543 (já com piso zero). **Corrigido**: o substituto, se a série faltar, é max(0, selic_{m-1} − ipca15_{m-1}) — SELIC e IPCA-15 do mês ANTERIOR (metodologia BCB, conferida em 21/12/2026), não selic_m − ipca_m
```

---

## 6. Descontos legais (INSS e IRRF) na liquidação

### 6.1 INSS (contribuição previdenciária)
| Regra | Fonte |
|---|---|
| Competência da JT para executar contribuições das sentenças que proferir (só sobre parcelas deferidas) | CF 114 VIII **[1ª-conferir]** (fora da lista); Súmula 368 I TST — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "limita-se às sentenças condenatórias em pecúnia que proferir e aos valores, objeto de acordo homologado, que integrem o salário de contribuição" |
| Cálculo **mês a mês** (regime de competência), aplicando alíquotas e teto do salário-de-contribuição de cada competência, somando o que já foi recolhido no mês | Súmula 368 III — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "devem ser calculados mês a mês, de conformidade com o art. 276, § 4º, do Decreto n º 3.048/1999 ... aplicando-se as alíquotas previstas no art. 198, observado o limite máximo do salário de contribuição"; Lei 8.212 art. 43 e Decreto 3.048 **[1ª-conferir]** (fora da lista) |
| Fato gerador = prestação do serviço (para períodos a partir de 05/03/2009, MP 449/Lei 11.941) → juros/multa SELIC desde então sobre a cota; antes: a partir do pagamento | Súmula 368 IV-V — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): V "Para o labor realizado a partir de 5.3.2009, considera-se fato gerador ... a data da efetiva prestação dos serviços. Sobre as contribuições previdenciárias não recolhidas a partir da prestação dos serviços incidem juros de mora e, uma vez apurados os créditos previdenciários, aplica-se multa a partir do exaurimento do prazo de citação para pagamento ... observado o limite legal de 20%". **Corrigido**: a multa não corre desde a prestação, só depois do prazo da citação |
| Empregado: alíquotas progressivas 7,5/9/12/14% por faixa (EC 103/2019 art. 28; tabelas anuais de portaria MPS/MF) | conferido em 21/12/2026: tabelas de 01/2020 a 2026 no §12.1. **Corrigido**: jan e fev/2020 ainda usam a tabela antiga (8/9/11%, alíquota única sobre o total); a progressiva vale a partir da competência 03/2020 |
| Empregador: 20% (Lei 8.212 art. 22 I) + RAT 1–3% (×FAP) + terceiros (~5,8%); Simples Nacional: isento da cota patronal (exceto Anexo IV) | **[1ª-conferir]** |
| Não incidem (indenizatórias): férias indenizadas + 1/3, aviso indenizado, multa 40% FGTS, multa 477, indenização art. 479, intervalo intrajornada pós-Reforma (art. 71 §4º), dano moral, FGTS | Lei 8.212 art. 28 §9º — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/l8212cons.htm): alínea d "as importâncias recebidas a título de férias indenizadas e respectivo adicional constitucional, inclusive o valor correspondente à dobra da remuneração de férias de que trata o art. 137"; alínea e, itens 1 (multa do art. 10, I, ADCT = 40% FGTS) e 3 "recebidas a título da indenização de que trata o art. 479 da CLT". **Corrigido (fundamento)**: aviso prévio indenizado, multa 477, dano moral e intervalo não estão na lista do §9º; a não incidência sobre o aviso indenizado vem da jurisprudência do STJ (não conferida aqui), e a do intervalo vem da CLT 71 §4º — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del5452.htm): "implica o pagamento, de natureza indenizatória, apenas do período suprimido, com acréscimo de 50% (cinquenta por cento) sobre o valor da remuneração da hora normal de trabalho" |
| Incidem: saldo, HE, DSR, adicionais, 13º (inclusive sobre aviso indenizado — 13º em separado na competência 13) | **[1ª-conferir]** (decorre do art. 28 I e §7º da Lei 8.212, não reabertos nesta conferência) |
| Responsabilidade: cota do empregado é deduzida do crédito; empregador paga a sua (Súm. 368 II) | conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "não exime a responsabilidade do empregado pelos pagamentos do imposto de renda devido e da contribuição previdenciária que recaia sobre sua quota-parte". **Corrigido**: a OJ 363 foi aglutinada à Súm. 368 II (Res. 219/2017); não citar a OJ em separado |

### 6.2 IRRF
| Regra | Fonte |
|---|---|
| Retenção pela fonte pagadora no momento em que o crédito fica disponível | Lei 8.541/92 art. 46 **[1ª-conferir]** (fora da lista); Súmula 368 II (conferida no §6.1) |
| Rendimentos de anos-calendário anteriores = **RRA**: tributação exclusiva, tabela progressiva mensal **multiplicada pelo nº de meses** a que se referem | Lei 7.713 art. 12-A — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/l7713.htm): caput "quando correspondentes a anos-calendário anteriores ao do recebimento, serão tributados exclusivamente na fonte, no mês do recebimento ou crédito, em separado dos demais rendimentos recebidos no mês"; §1º "tabela progressiva resultante da multiplicação da quantidade de meses a que se refiram os rendimentos pelos valores constantes da tabela progressiva mensal correspondente ao mês do recebimento ou crédito". Súm. 368 VI — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf), mesma regra, "observado o procedimento previsto nas Instruções Normativas da Receita Federal". IN RFB 1.500/2014 **[1ª-conferir]** (fora da lista) |
| Parcelas do ano-calendário corrente: **corrigido** — tabela mensal normal, somadas aos demais rendimentos do mês do pagamento; o RRA do art. 12-A não as alcança | caput do art. 12-A, conferido acima ("anos-calendário anteriores ao do recebimento"); detalhe operacional da IN RFB 1.500 não conferido |
| 13º: tributação exclusiva, separada | Lei 7.713 art. 26; IN 1.500 **[1ª-conferir]** |
| Base exclui: juros de mora (OJ 400 SDI-1; STF Tema 808), férias indenizadas + 1/3 (Súm. 386 STJ), aviso indenizado, multa 40%, FGTS, dano moral, INSS do empregado | OJ 400 — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "Os juros de mora decorrentes do inadimplemento de obrigação de pagamento em dinheiro não integram a base de cálculo do imposto de renda, independentemente da natureza jurídica da obrigação inadimplida"; Súm. 386 STJ — conferido em 21/12/2026 (https://scon.stj.jus.br/SCON/pesquisar.jsp?b=SUMU&sumula=386): "São isentas de imposto de renda as indenizações de férias proporcionais e o respectivo adicional." (1ª Seção, j. 26/08/2009). A súmula fala de férias **proporcionais**; vencidas indenizadas seguem a mesma lógica na prática da Receita, não conferida. STF Tema 808 e as demais exclusões **[1ª-conferir]** (fora da lista) |
| Dedução proporcional de honorários advocatícios pagos pelo reclamante (art. 12-A §2º) e de dependentes (multiplicados por meses) | art. 12-A §2º conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/l7713.htm): "Poderão ser excluídas as despesas, relativas ao montante dos rendimentos tributáveis, com ação judicial necessárias ao seu recebimento, inclusive de advogados"; dependente R$ 189,59/mês (Lei 9.250 art. 4º III "i", conferido, §12.2); a multiplicação dos dependentes por meses no RRA **[1ª-conferir]** (IN RFB) |

Algoritmo simplificado (default):
```
// INSS
para cada competência c: sc = parcelas_salariais_deferidas_c + salario_ja_pago_c (informado)
   inss_devido_c = progressivo(sc limitado ao teto_c) − inss_ja_retido_c
   atualizar inss_c pelos critérios de §5 até a data do cálculo (para dedução do crédito) — memória separada da SELIC previdenciária (Súm. 368 V) se o usuário quiser
// IRRF (RRA)
base_tributavel = Σ parcelas tributáveis corrigidas (sem juros) − INSS empregado − honorários proporcionais
n_meses = nº de competências distintas das parcelas tributáveis
ir = tabela_mensal_vigente_no_pagamento aplicada com faixas e parcela a deduzir × n_meses
```
Tabelas necessárias (por vigência): INSS empregado (faixas/teto), IR mensal (faixas, parcela a deduzir, dedução por dependente, desconto simplificado) — conferidas em 21/12/2026, ver §12. A partir de 2026 vale a redução do imposto mensal até R$ 5.000 (zera o imposto) com redutor decrescente até R$ 7.350 — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2025/lei/L15270.htm, art. 2º, que inclui o art. 3º-A na Lei 9.250): "A partir do mês de janeiro do ano-calendário de 2026, será concedida redução do imposto sobre os rendimentos tributáveis sujeitos à incidência mensal". Como a redução se aplica no RRA (multiplicar pelo nº de meses ou não) **não conferido** (motivo: a lei não trata do RRA; depende de IN RFB não localizada) — até lá, RRA com competência de pagamento em 2026 sai marcado "em conferência".

---

## 7. Prescrição
| Regra | Fonte |
|---|---|
| Bienal: ação até **2 anos após a extinção** do contrato (projeção do aviso conta — OJ 83 SDI-1) | CF art. 7º XXIX **[1ª-conferir]** (fora da lista); CLT art. 11 — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del5452.htm): "prescreve em cinco anos para os trabalhadores urbanos e rurais, até o limite de dois anos após a extinção do contrato de trabalho"; OJ 83 — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "A prescrição começa a fluir no final da data do término do aviso prévio. Art. 487, § 1º, CLT." |
| Quinquenal: só créditos dos **5 anos anteriores ao ajuizamento** (não à extinção) | Súmula 308 I TST — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "concerne às pretensões imediatamente anteriores a cinco anos, contados da data do ajuizamento da reclamação e, não, às anteriores ao qüinqüênio da data da extinção do contrato" |
| FGTS: prescrição quinquenal (STF ARE 709.212, Tema 608, modulação: para contagem iniciada antes de 13/11/2014, o que ocorrer primeiro entre 30 anos do termo inicial e 5 anos da decisão) | Súmula 362 TST — conferido em 21/12/2026 (https://www.tst.jus.br/documents/d/guest/livrointernet-12-pdf): "I – Para os casos em que a ciência da lesão ocorreu a partir de 13.11.2014, é quinquenal ... observado o prazo de dois anos após o término do contrato; II – Para os casos em que o prazo prescricional já estava em curso em 13.11.2014, aplica-se o prazo prescricional que se consumar primeiro: trinta anos, contados do termo inicial, ou cinco anos, a partir de 13.11.2014" |
| Interrupção pela ação anterior arquivada, para pedidos idênticos | CLT 11 §3º; Súm. 268 **[1ª-conferir]** (fora da lista) |
| Intercorrente: 2 anos | CLT 11-A **[1ª-conferir]** |
| Menor de 18 anos: não corre | CLT 440 **[1ª-conferir]** |
```
se data_ajuizamento > data_projetada_fim + 2 anos → alerta "prescrição bienal total" (não bloquear, advogado decide)
marco_quinquenal = data_ajuizamento − 5 anos
descartar parcelas com vencimento < marco_quinquenal (FGTS: regra própria)
férias: o prazo de cada período conta do fim do período concessivo (CLT 149, conferido em 21/12/2026: "é contada do término do prazo mencionado no art. 134 ou, se for o caso, da cessação do contrato de trabalho"; relido em 28/12/2026)
  o 1/3 prescreve com o período; férias prescritas saem da base da multa do art. 467; o pago no TRCT quita primeiro as férias que ainda podem ser cobradas [DEC]
```

---

## 8. Pontos que o advogado decide (com default proposto)
| # | Questão | Default | Alternativas |
|---|---|---|---|
| 1 | Fase pré-judicial após 30/08/2024 | IPCA + TR (TRT9 OJ EX SE 06) | IPCA-E + TR (literal SBDI-1); IPCA + taxa legal |
| 2 | Índices fixados no título transitado | usar os do título se informados | — |
| 3 | Juros sobre valor corrigido vs principal | sobre valor corrigido | — |
| 4 | Aviso proporcional no pedido de demissão | 30 dias fixos | proporcional |
| 5 | Projeção do aviso no acordo 484-A | metade dos dias | dias integrais |
| 6 | Base da multa 477 §8º | salário contratual | remuneração (com médias) |
| 7 | Multa 467 inclui multa de 40%? | sim | não |
| 8 | Divisor | por jornada (§3.1) | manual |
| 9 | Reflexo do DSR majorado | sim a partir de 20/03/2023 | nunca / sempre (se título disser) |
| 10 | Base da insalubridade | salário-mínimo | piso normativo / salário-base (se título) |
| 11 | Mês de HE: média física x valor | média física × valor-hora atual | média de valores corrigidos |
| 12 | INSS cota patronal na planilha | mostrar em memória separada | omitir |
| 13 | IRRF | RRA art. 12-A | sem IR (estimativa bruta) |
| 14 | Honorários sucumbenciais | 10% sobre líquido de liquidação (OJ 348 SDI-1 base = líquido) | 5–15% |
| 15 | Prescrição bienal reconhecida | apenas alerta | aplicar |
| 16 | Feriados municipais/estaduais | nacionais apenas | lista informada |
| 17 | Pro rata do mês parcial (SELIC/TR/taxa legal) | pro rata die | mês cheio |

---

## 9. Colunas da planilha (Excel)

### 9.1 Aba "Resumo"
| Verba | Valor histórico | Correção | Juros | Total atualizado | INSS empregado | IRRF | Líquido | Fundamento |

### 9.2 Aba "Mensal" (uma linha por competência)
| Competência | Salário base | Parcelas salariais | Divisor | Valor-hora | Qtd HE 50% | Qtd HE 100% | Valor HE | Dias úteis | Repousos | DSR s/ HE | Reflete DSR? (≥20/03/23) | Adic. noturno | Insalub./Peric. | Devido no mês | Pago no mês | Diferença | FGTS 8% | Vencimento (época própria) | Índice correção acumulado | Fase (pré/judicial/pós-14.905) | Valor corrigido | Juros % | Juros R$ | Total | Base INSS | INSS emp. | Prescrito? |

### 9.3 Aba "Rescisórias"
| Rubrica | Base | Avos/dias | Fórmula | Valor | Pago TRCT | Diferença | Vencimento | Atualizado |

### 9.4 Aba "Índices"
| Mês | IPCA-E % | IPCA % | TR % | SELIC % | Taxa legal % | Fator acumulado até data do cálculo | Fonte/SGS |

### 9.5 Aba "Parâmetros e fundamentação"
lista de todos os defaults do §8 escolhidos + citações → vira o texto da "nota de cálculo" do PDF/Word.

---

## 10. Exemplo numérico ilustrativo (construído aqui; **não oficial** — validar no PJe-Calc)
> Refeito à mão em 21/12/2026: **bate** em todas as linhas (36 dias; R$ 3.600; 20/04/2025; R$ 1.500; 4/12 = R$ 1.000; R$ 3.000 simples, concessivo até 01/05/2025; 12/12 = R$ 3.000; R$ 2.000; 8% × 6.100 = R$ 488; prazo da multa 477 = 25/03/2025). Convenções que o resultado depende e o código deve fixar: o aviso começa a contar no dia seguinte à dispensa (16/03 é o 1º dia, então o 36º é 20/04; contando o próprio dia 15/03 daria 19/04, sem mudar avos); os 10 dias do art. 477 §6º contam da data da dispensa, não do fim do aviso projetado. Como a parcela vence depois de 30/08/2024 e antes do ajuizamento, o regime padrão (IPCA + TR) e a SBDI-1 literal (IPCA-E + TR) dão valores diferentes na linha de atualização pré-judicial (§5.2).
Contrato 02/05/2022 → dispensa sem justa causa 15/03/2025, aviso indenizado, salário R$ 3.000,00, sem faltas, férias 2022/23 gozadas, 2023/24 não gozadas, 13º/2024 pago. Ajuizamento 10/06/2025.
| Passo | Cálculo | Valor |
|---|---|---|
| Anos completos | 02/05/2022→15/03/2025 = 2 anos | 2 |
| Dias de aviso | 30 + 3×2 | 36 dias |
| Aviso indenizado | 3.000/30×36 | R$ 3.600,00 |
| Data projetada | 15/03/2025 + 36 dias | 20/04/2025 |
| Saldo de salário | 3.000/30×15 | R$ 1.500,00 |
| 13º proporcional 2025 | jan, fev, mar, abr (20 dias ≥15) = 4/12 | R$ 1.000,00 |
| Férias vencidas 2023/24 (concessivo até 01/05/2025 — ainda não esgotado em 15/03/2025 → simples) | 3.000 | R$ 3.000,00 |
| Férias proporcionais 2024/25 (02/05/2024→20/04/2025: 11 meses + 19 dias >14 → 12/12) | 3.000×12/12 | R$ 3.000,00 |
| 1/3 sobre férias | (3.000+3.000)/3 | R$ 2.000,00 |
| FGTS rescisório | 8%×(1.500+1.000+3.600) | R$ 488,00 |
| Multa 40% | 40% × (saldo FGTS do contrato + 488) | depende do extrato |
| Multa 477 §8º (se pago após 25/03/2025) | 1 salário | R$ 3.000,00 |
| Atualização (vencimento 25/03/2025 → 09/06/2025 pré-judicial) | ×F_IPCA × (1+ΣTR) | séries SGS |
| (10/06/2025 → data do cálculo) | ×F_IPCA + juros Σtaxa legal | séries SGS |
Observação: 12/12 de férias proporcionais coincide com novo período completo pela projeção — tratar como "vencida simples" do 2º período; a planilha deve rotular corretamente.

---

## 11. Checklist de implementação
1. Calendário com feriados nacionais (Lei 662/49, Lei 6.802/80, Lei 14.759/2023 — 20/11 Consciência Negra desde 2024) **[1ª-conferir]** + feriados locais informáveis.
2. Tabelas versionadas: salário-mínimo, INSS (faixas/teto), IR mensal, séries SGS (cache local com data da consulta).
3. Todo resultado guarda "memória de cálculo" (fórmula + fonte) para gerar PDF/Word/Excel.
4. Testes de regressão contra 3–5 cálculos do PJe-Calc Cidadão (baixar em csjt.jus.br) — único "gabarito oficial" disponível.
5. Aviso no documento: "cálculo estimativo; parâmetros conforme §8; não substitui liquidação judicial".

---

## 12. Tabelas conferidas (21/12/2026)

### 12.1 INSS do segurado empregado (salário de contribuição mensal; teto = limite da última faixa)
| Vigência (competência) | Faixas e alíquotas | Teto | Ato | Fonte (URL) |
|---|---|---|---|---|
| 01/2020–02/2020 | até 1.830,29 → 8%; 1.830,30–3.050,52 → 9%; 3.050,53–6.101,06 → 11% (**alíquota única sobre o total, não progressiva**) | 6.101,06 | Portaria SEPRT 914/2020 | https://www.gov.br/esocial/pt-br/noticias/liberado-envio-folha-de-janeiro-2020-do-esocial ("De 01/01/2020 a 29/02/2020 ... até 1.830,29 8%") |
| 03/2020–12/2020 | até 1.045,00 → 7,5%; 1.045,01–2.089,60 → 9%; 2.089,61–3.134,40 → 12%; 3.134,41–6.101,06 → 14% (progressiva, EC 103) | 6.101,06 | Portaria SEPRT 3.659/2020 (troca a 1ª faixa de 1.039,00 da Port. 914 para 1.045,00) | eSocial acima (tabela "A partir de 01/03/2020" ainda com 1.039,00); 1.045,00 lido só no excerto do comunicado oficial do Governo do PR: https://www.administracao.pr.gov.br/sites/default/arquivos_restritos/files/documento/2026-09/comunicado_009_2020_portaria_no_3.659_de_10-02-2020_-_seprt.pdf ("R$ 2.089,60 – R$ 1.045,00 = R$ 1.044,60 sobre o qual incide 9"). Texto da portaria no DOU **não lido** (motivo: in.gov.br redireciona para a página inicial) |
| 2021 | até 1.100,00 → 7,5%; 1.100,01–2.203,48 → 9%; 2.203,49–3.305,22 → 12%; 3.305,23–6.433,57 → 14% | 6.433,57 | Portaria SEPRT/ME 477/2021 | https://www.gov.br/esocial/pt-br/noticias/liberado-o-envio-de-eventos-de-folha-para-o-esocial-apos-publicacao-de-portaria-que-reajusta-valores-previdenciarios ("de 3.305,23 até 6.433,57 14%"). DOU **não lido** (mesmo motivo) |
| 2022 | até 1.212,00 → 7,5%; 1.212,01–2.427,35 → 9%; 2.427,36–3.641,03 → 12%; 3.641,04–7.087,22 → 14% | 7.087,22 | Port. Interm. MTP/ME 12/2022, Anexo II | https://www.gov.br/previdencia/pt-br/assuntos/rpps/legislacao-dos-rpps/arquivos/2025/PortariaInterministerialMTPMEn12de17jan2022Revogada.pdf |
| 01/2023–04/2023 | até 1.302,00 → 7,5%; 1.302,01–2.571,29 → 9%; 2.571,30–3.856,94 → 12%; 3.856,95–7.507,49 → 14% | 7.507,49 | Port. Interm. MPS/MF 26/2023, Anexo II ("competência janeiro de 2023 até a competência abril de 2023") | https://www.gov.br/previdencia/pt-br/assuntos/rpps/legislacao-dos-rpps/arquivos/2025/PortariaInterministerialMPSMFn26de10jan2023atualizadaem08mai2023Revogada.pdf |
| 05/2023–12/2023 | até 1.320,00 → 7,5%; 1.320,01–2.571,29 → 9%; 2.571,30–3.856,94 → 12%; 3.856,95–7.507,49 → 14% | 7.507,49 | Port. Interm. MPS/MF 27/2023, Anexo II-A ("a partir da competência maio de 2023") | https://www.gov.br/previdencia/pt-br/assuntos/rpps/legislacao-dos-rpps/arquivos/2025/PortariaInterministerialMPSMFn27de04mai2023Revogada.pdf |
| 2024 | até 1.412,00 → 7,5%; 1.412,01–2.666,68 → 9%; 2.666,69–4.000,03 → 12%; 4.000,04–7.786,02 → 14% | 7.786,02 | Port. Interm. MPS/MF 2/2024, Anexo II | https://www.gov.br/previdencia/pt-br/assuntos/rpps/legislacao-dos-rpps/arquivos/2025/PortariaInterministerialMPSMFn2de11jan2024Revogada.pdf |
| 2025 | até 1.518,00 → 7,5%; 1.518,01–2.793,88 → 9%; 2.793,89–4.190,83 → 12%; 4.190,84–8.157,41 → 14% | 8.157,41 | Port. Interm. MPS/MF 6/2025, Anexo II | https://www.gov.br/previdencia/pt-br/assuntos/rpps/legislacao-dos-rpps/arquivos/2025/copy_of_PortariaInterministerialMPSMFn6de10jan2025Revogada.pdf |
| 2026 | até 1.621,00 → 7,5%; 1.621,01–2.902,84 → 9%; 2.902,85–4.354,27 → 12%; 4.354,28–8.475,55 → 14% | 8.475,55 | Port. Interm. MPS/MF 13/2026, art. 7º e Anexo II ("relativamente aos fatos geradores que ocorrerem a partir da competência janeiro de 2026"); art. 2º "nem superiores a R$ 8.475,55" | https://www.gov.br/previdencia/pt-br/assuntos/rpps/documentos/PortariaInterministerialMPSMF13de9dejaneirode2026.pdf |

### 12.2 IRRF — tabela progressiva mensal (Lei 11.482/2007 art. 1º, consolidada)
Fonte de todas as linhas: https://www.planalto.gov.br/ccivil_03/_ato2007-2010/2007/lei/l11482.htm (incisos IX a XII do art. 1º), conferida com as páginas da Receita https://www.gov.br/receitafederal/pt-br/assuntos/meu-imposto-de-renda/tabelas/2023 , /2025 e /2026.
| Vigência | Faixas (base → alíquota / parcela a deduzir) | Dependente/mês | Desconto simplificado/mês | Ato |
|---|---|---|---|---|
| 04/2015–04/2023 | até 1.903,98 → isento; 1.903,99–2.826,65 → 7,5% / 142,80; 2.826,66–3.751,05 → 15% / 354,80; 3.751,06–4.664,68 → 22,5% / 636,13; acima → 27,5% / 869,36 | 189,59 | não havia | Lei 13.149/2015 (inciso IX) |
| 05/2023–01/2024 | até 2.112,00 → isento; 2.112,01–2.826,65 → 7,5% / 158,40; 15% / 370,40; 22,5% / 651,73; 27,5% / 884,96 | 189,59 | 528,00 | Lei 14.663/2023 (inciso X) |
| 02/2024–04/2025 | até 2.259,20 → isento; 2.259,21–2.826,65 → 7,5% / 169,44; 15% / 381,44; 22,5% / 662,77; 27,5% / 896,00 | 189,59 | 564,80 | Lei 14.848/2024 (inciso XI, red. Lei 15.191/2025) |
| a partir de 05/2025 (vale em 2026) | até 2.428,80 → isento; 2.428,81–2.826,65 → 7,5% / 182,16; 15% / 394,16; 22,5% / 675,49; 27,5% / 908,73 | 189,59 | 607,20 | Lei 15.191/2025 (inciso XII) |
| redução a partir de 01/2026 | rendimento tributável mensal até 5.000,00 → redução de até 312,89 ("de modo que o imposto devido seja zero"); de 5.000,01 a 7.350,00 → redução = 978,62 − (0,133145 × rendimentos tributáveis); acima de 7.350,00 → sem redução | — | — | Lei 15.270/2025, art. 3º-A da Lei 9.250 (https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2025/lei/L15270.htm); efeitos "a partir de 1º de janeiro de 2026" (art. 8º) |

- Dependente: Lei 9.250 art. 4º III "i" — conferido em 21/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/l9250.htm): "R$ 189,59 ... a partir do mês de abril do ano-calendário de 2015".
- Desconto simplificado: Lei 9.250 art. 4º §2º — conferido em 21/12/2026: "Alternativamente às deduções de que trata o caput deste artigo, poderá ser utilizado desconto simplificado mensal, correspondente a 25% (vinte e cinco por cento) do valor máximo da faixa com alíquota zero da tabela progressiva mensal, caso seja mais benéfico ao contribuinte". Seu uso no RRA **não conferido** (motivo: o art. 12-A e a lei não tratam disso; depende de IN RFB não lida).
- 65 anos ou mais (aposentadoria/pensão): parcela isenta de R$ 1.903,98 (Receita, tabelas 2023–2026).

### 12.3 Salário mínimo nacional
| Vigência | Valor | Ato | Fonte (URL) e frase |
|---|---|---|---|
| 01/2020 | 1.039,00 | MP 916/2019; Lei 14.013/2020 art. 1º | https://www.planalto.gov.br/ccivil_03/_ato2019-2022/2020/lei/L14013.htm — "salário-mínimo será de R$ 1.039,00" |
| 02/2020–12/2020 | 1.045,00 | Lei 14.013/2020 art. 2º | idem — "A partir de 1º de fevereiro de 2020, o salário-mínimo será de R$ 1.045,00" |
| 2021 | 1.100,00 | Lei 14.158/2021 | https://www.planalto.gov.br/ccivil_03/_ato2019-2022/2021/lei/L14158.htm — "A partir de 1º de janeiro de 2021, o salário-mínimo será de R$ 1.100,00" |
| 2022 | 1.212,00 | Lei 14.358/2022 | https://www.planalto.gov.br/ccivil_03/_ato2019-2022/2022/lei/L14358.htm — "A partir de 1º de janeiro de 2022, o salário-mínimo será de R$ 1.212,00" |
| 01/2023–04/2023 | 1.302,00 | MP 1.143/2022 (revogada pela Lei 14.663/2023) | https://www.planalto.gov.br/ccivil_03/_ato2019-2022/2022/mpv/mpv1143.htm — "A partir de 1º de janeiro de 2023" (valor diário R$ 43,40 = 1.302/30) |
| 05/2023–12/2023 | 1.320,00 | Lei 14.663/2023 | https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2023/lei/L14663.htm — "R$ 1.320,00 (mil trezentos e vinte reais) a partir de 1º de maio de 2023" |
| 2024 | 1.412,00 | Decreto 11.864/2023 | https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2023/decreto/D11864.htm — "1º de janeiro de 2024, o valor do salário mínimo será de R$ 1.412,00" |
| 2025 | 1.518,00 | Decreto 12.342/2024 | https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2024/decreto/D12342.htm — "A partir de 1º de janeiro de 2025, o valor do salário mínimo será de R$ 1.518,00" |
| 2026 | 1.621,00 | Decreto 12.797/2025 | https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2025/decreto/D12797.htm — "A partir de 1º de janeiro de 2026, o valor do salário mínimo será de R$ 1.621,00" |

### 12.4 O que ficou sem conferir nesta rodada (e por quê)
- Texto no DOU das Portarias SEPRT 914/2020, 3.659/2020 e 477/2021: in.gov.br redireciona para a página inicial; valores conferidos em páginas do gov.br/eSocial e (3.659) em excerto de comunicado do Gov. PR.
- Inteiro teor dos ED na ADC 58 no portal do STF: a peça em PDF não foi extraída; tese conferida por transcrição em acórdão do TRT4.
- Inteiro teor do E-ED-RR-713-03.2010.5.04.0029 no TST: ementa conferida por transcrição no TRT4 e na CNI.
- Nome das séries SGS (só dados, sem metadados na API).
- Lei 8.036 art. 15 §7º (aprendiz 2%): parágrafo ilegível na cópia lida.
- Redução da Lei 15.270 e desconto simplificado aplicados ao RRA: sem norma lida.
- Itens fora da lista desta conferência continuam com a marca original ([1ª-conferir] / [2ª — conferir]).
