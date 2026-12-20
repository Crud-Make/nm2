# Cálculos Trabalhistas — regras para o módulo de cálculos (pesquisa dez/2026)

> Escopo: liquidação/inicial de reclamação trabalhista. Fontes primárias citadas por URL + dispositivo.
> Marcação: **[1ª]** = fonte primária lida nesta pesquisa; **[1ª-conferir]** = dispositivo primário citado de memória, texto literal não reaberto agora; **[2ª — conferir]** = fonte secundária.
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
| Multa FGTS | 40% | não | não | **20%** (484-A I "b") | não (art. 479: indenização de metade, se rescisão antecipada pelo empregador) | 20% (Lei 8.036 art. 18 §2º) |
| Saque FGTS | 100% | não | não | até 80% (484-A §1º) | sim | sim |
| Seguro-desemprego | sim | não | não | **não** (484-A §2º) | não | — |

Fontes: CLT arts. 477, 484-A, 487, 479, 481 (planalto, CLT) **[1ª-conferir]**; Súmulas TST 14, 171, 261, 305 (jurisprudencia.tst.jus.br) **[1ª-conferir]**; Lei 8.036 arts. 15 e 18 §§1º-2º **[1ª-conferir]**; Lei 4.090 art. 3º (13º proporcional exceto justa causa) **[1ª-conferir]**.

### 2.2 Algoritmos

**A. Tempo de serviço e aviso proporcional** (Lei 12.506/2011, art. 1º e p.ú. **[1ª]**)
```
anos_completos = floor(meses_entre(admissao, data_dispensa) / 12)
dias_aviso = 30 + 3 * min(anos_completos, 20)      // teto 90
```
- Regra do MTE (Nota Técnica 184/2012/CGRT/SRT): ao completar 1 ano já soma 3 dias (1 ano = 33 dias) **[2ª — conferir]**. Implementar exatamente a fórmula acima (é a que gera 33 com 1 ano).
- Proporcionalidade é só em favor do empregado (TST; no pedido de demissão, 30 dias) **[2ª — conferir]** → ver §8.
- **Projeção**: o período do aviso, ainda que indenizado, integra o tempo de serviço (CLT art. 487 §1º; OJ 82 SDI-1: data de baixa na CTPS = término do aviso projetado) **[1ª-conferir]**.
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

**D. Férias** (CLT arts. 130, 134, 137, 142, 146, 147 e CF art. 7º XVII **[1ª-conferir]**)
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

**E. FGTS** (Lei 8.036 art. 15: 8% sobre remuneração, inclusive 13º; art. 18 §1º 40% / §2º 20%) **[1ª-conferir]**
```
fgts_rescisorio = 8% * (saldo + 13º_prop + aviso_indenizado)    // férias indenizadas + 1/3 NÃO (OJ 195 SDI-1)
base_multa = soma de todos os depósitos devidos do contrato (corrigidos/JAM) + fgts_rescisorio
multa = base_multa * {0.40 | 0.20}
diferenca_fgts = devido − depositado
```
- Aprendiz: 2% (Lei 8.036 art. 15 §7º) **[1ª-conferir]**.
- FGTS sobre férias gozadas + 1/3 incide; sobre férias indenizadas não (OJ 195) **[1ª-conferir]**.

**F. Multa art. 477 §8º** — prazo de 10 dias contados do término do contrato (art. 477 §6º, redação Lei 13.467/2017) **[1ª-conferir]**
```
se data_pagamento_rescisorias > data_dispensa + 10 dias → multa = 1 salário (base: salário contratual, sem médias — ver §8)
```
Não se aplica se o empregado deu causa à mora. Súmula 462 TST: reconhecimento do vínculo em juízo não afasta a multa **[1ª-conferir]**.

**G. Multa art. 467 CLT** — 50% das verbas rescisórias **incontroversas** não pagas na 1ª audiência **[1ª-conferir]**
```
multa_467 = 0.5 * soma(verbas rescisórias stricto sensu incontroversas)  // saldo, aviso, 13º, férias+1/3, multa 40% (praxe; ver §8)
```

---

## 3. Horas extras, noturno, insalubridade, periculosidade

### 3.1 Valor-hora e divisores
| Jornada | Divisor | Fonte |
|---|---|---|
| 44h semanais (8h/dia) | 220 | CF 7º XIII; prática / Súm. 431 a contrario **[1ª-conferir]** |
| 40h semanais | 200 | Súmula 431 TST **[1ª-conferir]** |
| 36h (6h × 6) | 180 | 36 × 5 = 180 (Súm. 431 lógica) **[2ª — conferir]** |
| 30h (6h × 5) | 150 | idem **[2ª — conferir]** |
| Bancário 6h | 180 | Súmula 124 I TST (redação após IRR Tema 2, 2016) **[1ª-conferir]** |
| Bancário 8h (art. 224 §2º) | 220 | Súmula 124 I "b" **[1ª-conferir]** |

```
base_hora = (salario + parcelas_salariais_habituais [Súm. 264] + adicional_insalub/peric [Súm. 139 / 132]) / divisor
valor_HE50  = base_hora * 1.5 * qtd_HE50
valor_HE100 = base_hora * 2.0 * qtd_HE100     // domingos/feriados não compensados: Lei 605/49 art. 9º; Súm. 146 TST
```
Adicional mínimo 50%: CF art. 7º XVI **[1ª-conferir]**; CLT 59 §1º. Norma coletiva pode fixar maior — campo editável.

### 3.2 Reflexos
| Reflexo | Regra | Fonte |
|---|---|---|
| DSR | `dsr = (valor_HE_mes / dias_uteis_mes) * (domingos + feriados do mês)` | Súmula 172 TST; Lei 605/49 art. 7º "a" **[1ª-conferir]** |
| DSR majorado → demais verbas | HE trabalhadas **até 19/03/2023**: o DSR sobre HE **não** reflete em férias, 13º, aviso, FGTS (OJ 394 antiga). **A partir de 20/03/2023**: reflete (OJ 394 nova, IRR Tema 9 — IncJulgRREmbRep-10169-57.2013.5.05.0024) | jurisprudencia.tst.jus.br, OJ 394 SDI-1 **[1ª-conferir]**; resumo em [2ª — conferir] volpi.adv.br |
| 13º | média física das HE do ano × valor-hora vigente em dezembro (ou na rescisão) /12 por avo | Súmula 45 TST; Súm. 347 (média física) **[1ª-conferir]** |
| Férias + 1/3 | média física do período aquisitivo × valor-hora atual | CLT 142 §5º; Súm. 347 **[1ª-conferir]** |
| Aviso prévio | média dos últimos 12 meses | CLT 487 §5º **[1ª-conferir]** |
| FGTS (8%) + multa 40% | sobre HE + DSR + reflexos em 13º e aviso (não sobre férias indenizadas) | Súmula 63 TST; OJ 195 **[1ª-conferir]** |

Algoritmo por competência:
```
para cada mes m:
   he_m   = valor_HE50 + valor_HE100
   dsr_m  = he_m / uteis_m * repousos_m
   base_reflexo_m = he_m + (dsr_m se m >= 2023-03 [ponderar o mês de mar/2023 pelos dias ≥20] senão 0)
media_qtd_12m, media_anual, media_aquisitivo calculadas em HORAS (média física) e valoradas pelo base_hora do mês de pagamento
fgts_m = 8% * (he_m + dsr_m)    // depósito mensal
```

### 3.3 Adicional noturno (CLT art. 73) **[1ª-conferir]**
| Item | Urbano | Rural (Lei 5.889/73 art. 7º) |
|---|---|---|
| Horário | 22h–5h | lavoura 21h–5h; pecuária 20h–4h |
| Adicional | 20% | 25% |
| Hora reduzida | 52'30" → fator 60/52,5 = 1,142857 | não há |
| Prorrogação após 5h | adicional devido (Súm. 60 II) | — |
```
horas_noturnas_fictas = horas_relogio_22_5 * 60/52.5
adic_noturno = base_hora * 0.20 * horas_noturnas_fictas
HE noturna = base_hora * 1.20 * 1.50 * qtd  (OJ 97 SDI-1: adicional noturno integra a base da HE) [1ª-conferir]
```
Reflexos: DSR, 13º, férias+1/3, aviso, FGTS (Súm. 60 I) **[1ª-conferir]**.

### 3.4 Insalubridade e periculosidade
| | Insalubridade | Periculosidade |
|---|---|---|
| Percentual | 10% / 20% / 40% (mínimo/médio/máximo) | 30% |
| Base | **salário-mínimo** (CLT 192; SV 4 STF veda indexação mas mantém SM até lei/norma — STF Rcl 6.266 MC) | salário-base, sem gratificações/prêmios/PLR (CLT 193 §1º; Súm. 191 TST) |
| Cumulação | não — empregado opta (CLT 193 §2º; IRR Tema 17 TST) | |
| Fontes | CLT 192 **[1ª-conferir]**; https://portal.stf.jus.br (SV 4) **[1ª-conferir]** | CLT 193 **[1ª-conferir]** |
| Reflexos | integra remuneração (Súm. 139): HE (base), 13º, férias+1/3, aviso, FGTS | Súm. 132 I: integra HE e reflexos |

Tabela necessária: **salário-mínimo nacional por vigência** (2024: R$ 1.412,00; 2025: R$ 1.518,00 — Decreto 12.342/2024; 2026: conferir decreto de dez/2025) **[2ª — conferir]**. Permitir piso regional/normativo se a norma coletiva previr.

---

## 4. Época própria (data de vencimento de cada parcela)
| Parcela | Vencimento (início da correção) | Fonte |
|---|---|---|
| Salário e parcelas mensais (HE, adicionais, DSR) | **1º dia do mês subsequente** ao da prestação (pagamento até 5º dia útil) | Súmula 381 TST; CLT 459 §1º **[1ª-conferir]** |
| 13º salário | 20/12 do ano (2ª parcela) | Lei 4.749/65 art. 1º **[1ª-conferir]** |
| Férias gozadas | 2 dias antes do início do gozo | CLT 145 **[1ª-conferir]** |
| Verbas rescisórias e multas 477/467, multa 40% | data limite de pagamento = término + 10 dias (art. 477 §6º) | **[1ª-conferir]** |
| FGTS mensal | dia 20 do mês seguinte (Lei 8.036 art. 15, red. Lei 14.438/2022) **[1ª-conferir]** | |
| Dano moral | correção a partir do arbitramento; juros a partir do ajuizamento (Súm. 439) — pós-ADC 58: SELIC/taxa legal desde ajuizamento (TRT9 OJ EX SE 06 V) | https://www.trt9.jus.br/portal/noticias.xhtml?id=8885889 **[1ª]** |

FGTS não recolhido, quando pago ao empregado via reclamação: segue os índices trabalhistas (OJ 302 SDI-1) **[1ª-conferir]**.

---

## 5. Atualização monetária e juros

### 5.1 Linha do tempo normativa
| Marco | Conteúdo | Fonte |
|---|---|---|
| ADC 58/59 + ADIs 5867/6021 (STF, 18/12/2020; ED 25/10/2021 troca "citação" por "ajuizamento") | Fase pré-judicial: **IPCA-E + juros do art. 39 caput Lei 8.177 (TRD)**; a partir do ajuizamento: **SELIC** (que engloba juros e correção). Modulação: pagamentos já feitos são válidos; coisa julgada com índice expresso é preservada | portal.stf.jus.br ADC 58 **[1ª-conferir]**; transcrito no acórdão TRT4 0020629-76.2016.5.04.0202 https://pesquisatextual.trt4.jus.br/pesquisas/rest/cache/acordao/pje/Esf4jG37WTYT8wWyv3uzEA **[1ª]** |
| Lei 14.905/2024 (publ. 01/07/2024; vigência dos arts. 389/406 em **30/08/2024**) | CC art. 389 p.ú.: correção pelo **IPCA**; art. 406 §1º: juros = **taxa legal = SELIC − IPCA**; §2º metodologia pelo CMN (Res. CMN 5.171/2024); §3º se negativa → **0** | planalto L14905 **[1ª-conferir]**; texto dos §§ transcrito no acórdão TRT4 acima **[1ª]** |
| TST SBDI-1, E-ED-RR-713-03.2010.5.04.0029 (Rel. Min. Alexandre Agra Belmonte, j. 17/10/2024, DEJT 25/10/2024) | a) **IPCA-E na fase pré-judicial + juros art. 39 caput Lei 8.177**; b) do **ajuizamento até 29/08/2024: SELIC**; c) **a partir de 30/08/2024: IPCA (CC 389 p.ú.) + juros = SELIC − IPCA (CC 406 p.ú.), podendo ser 0 (§3º)** | Ementa reproduzida por CNI https://conexaotrabalho.portaldaindustria.com.br/noticias/detalhe/trabalhista/-geral/tst-fixa-indices-de-correcao-dos-debitos-trabalhistas-na-fase-pre-judicial-e-depois-da-citacao/ **[2ª — conferir no inteiro teor: consultaprocessual.tst.jus.br, nº 713-03.2010.5.04.0029]** |
| TRT9 OJ EX SE 06, item XVI (DEJT jan/2025) | Desdobra a fase pré-judicial após 30/08/2024: **IPCA + juros TR** | https://www.trt9.jus.br/portal/noticias.xhtml?id=8885889 **[1ª]** |

### 5.2 Resolução da divergência "fase pré-judicial após 30/08/2024"
- O item (a) do acórdão da SBDI-1 fixa para a fase pré-judicial **IPCA-E + juros do art. 39 caput da Lei 8.177 (TR)**, **sem** recorte temporal; o recorte de 30/08/2024 (item c) foi enunciado para o período **posterior ao ajuizamento** ("a partir do ajuizamento da ação até 29/08/2024 … SELIC"; "a partir de 30/08/2024 … IPCA + SELIC−IPCA"). Fonte: ementa reproduzida (CNI) — [2ª — conferir no inteiro teor].
- O TRT9 (OJ EX SE 06, XVI, item 2.a, fonte primária) aplica para a fase pré-judicial após 30/08/2024 **IPCA (não mais IPCA-E) + juros TR**, mantendo o art. 39 caput porque a Lei 14.905 não alterou a CLT/Lei 8.177.
- Tese minoritária (alguns juízos/doutrina): aplicar taxa legal também na fase pré-judicial após 30/08/2024 [2ª — conferir].
- **Decisão para o código (default)**: fase pré-judicial = correção **IPCA-E até 29/08/2024 e IPCA a partir de 30/08/2024** + juros **TR acumulada (art. 39 caput)**; diferença IPCA-E × IPCA após 08/2024 é mínima. Expor opção `pre_judicial_pos_lei = {IPCAE_TR (literal SBDI-1), IPCA_TR (TRT9), IPCA_TAXALEGAL}`. Na prática a TR ≈ 0 em boa parte de 2017–2022 e ≈ 0,1–0,2% a.m. em 2023–2026 (série SGS) — exibir o valor na memória.
- **Coisa julgada**: se o título fixou índices expressamente, aplicam-se os do título (ADC 58 modulação; TRT9 XVI itens a/b) → campo `indices_fixados_no_titulo` que sobrepõe tudo.

### 5.3 Tabela de períodos (regime default `TST_SDI1_713`)
| Período da parcela | Correção monetária | Juros de mora | Composição |
|---|---|---|---|
| Vencimento → véspera do ajuizamento, até 29/08/2024 | IPCA-E mensal (fator acumulado) | TR acumulada (simples, soma) sobre o valor corrigido | `V × F_ipcae + V × F_ipcae × ΣTR` |
| Vencimento → véspera do ajuizamento, a partir de 30/08/2024 | IPCA (default) | TR (art. 39) | idem com IPCA |
| Ajuizamento → 29/08/2024 | **SELIC** (sem outro índice; não cumular) | incluída na SELIC | `V_aj × (1 + ΣSELIC)` |
| 30/08/2024 → data do cálculo | IPCA | taxa legal = SELIC − IPCA, mês negativo = 0 | `V × F_ipca + V × F_ipca × Σtaxa_legal` |
Notas de método:
- SELIC na JT: soma simples das taxas mensais (critério da Receita/art. 13 Lei 9.065 e PJe-Calc) e mês incompleto pro rata die **[2ª — conferir no manual PJe-Calc]**.
- Taxa legal: Res. CMN 5.171/2024 — BC divulga taxa mensal; aplicar acumulada de forma simples, mês incompleto proporcional (art. 6º) **[2ª — conferir]** (sijur.com.br).
- Juros TR (art. 39 caput): "TRD acumulada no período" — soma simples das TR mensais **[1ª-conferir]**.
- Parcela vencida **após** o ajuizamento (ex.: parcelas vincendas): começa direto na regra judicial a partir do seu vencimento.

### 5.4 Séries de dados (Banco Central — SGS, API `https://api.bcb.gov.br/dados/serie/bcdata.sgs.{codigo}/dados?formato=json&dataInicial=dd/MM/aaaa&dataFinal=dd/MM/aaaa`)
| Série | Código SGS | Uso |
|---|---|---|
| IPCA-E — variação mensal (%) | 10764 | correção pré-judicial até 29/08/2024 |
| IPCA — variação mensal (%) | 433 | correção a partir de 30/08/2024 |
| SELIC acumulada no mês (% a.m.) | 4390 | fase judicial até 29/08/2024 e cálculo da taxa legal |
| SELIC diária | 11 | pro rata die |
| TR mensal (% a.m., 1º dia do mês) | 7811 (diária: 226) | juros art. 39 caput |
| Taxa legal (% a.m., Res. CMN 5.171) | 29543 | juros a partir de 30/08/2024 |
Códigos 10764/433/4390/7811/29543 citados por sijur.com.br **[2ª — conferir no SGS https://www3.bcb.gov.br/sgspub]**; alternativamente importar a **tabela única de atualização do CSJT/TRT2** (Res. CSJT 380/2024) e checar contra ela.

Fórmulas:
```
F_indice(a,b) = Π_{m=a..b-1} (1 + i_m/100)          // correção por mês de competência
ΣTR(a,b)      = Σ tr_m (+ fração pro rata do mês parcial)
ΣSELIC(a,b)   = Σ selic_m (+ pro rata)
Σtaxa_legal   = Σ max(0, tl_m)                         // usar série oficial 29543 (já com piso zero) ou max(0, selic_m − ipca_m)
```

---

## 6. Descontos legais (INSS e IRRF) na liquidação

### 6.1 INSS (contribuição previdenciária)
| Regra | Fonte |
|---|---|
| Competência da JT para executar contribuições das sentenças que proferir (só sobre parcelas deferidas) | CF 114 VIII; Súmula 368 I TST **[1ª-conferir]** |
| Cálculo **mês a mês** (regime de competência), aplicando alíquotas e teto do salário-de-contribuição de cada competência, somando o que já foi recolhido no mês | Súmula 368 III; Lei 8.212 art. 43 §§2º-3º; Decreto 3.048 art. 276 §4º **[1ª-conferir]** |
| Fato gerador = prestação do serviço (para períodos a partir de 05/03/2009, MP 449/Lei 11.941) → juros/multa SELIC desde então sobre a cota; antes: a partir do pagamento | Súmula 368 IV-V **[1ª-conferir]** |
| Empregado: alíquotas progressivas 7,5/9/12/14% por faixa (EC 103/2019 art. 28; tabelas anuais de portaria MPS/MF) | **[1ª-conferir]** — tabela por ano no sistema |
| Empregador: 20% (Lei 8.212 art. 22 I) + RAT 1–3% (×FAP) + terceiros (~5,8%); Simples Nacional: isento da cota patronal (exceto Anexo IV) | **[1ª-conferir]** |
| Não incidem (indenizatórias): férias indenizadas + 1/3, aviso indenizado, multa 40% FGTS, multa 477, indenização art. 479, intervalo intrajornada pós-Reforma (art. 71 §4º), dano moral, FGTS | Lei 8.212 art. 28 §9º; CLT 71 §4º **[1ª-conferir]** |
| Incidem: saldo, HE, DSR, adicionais, 13º (inclusive sobre aviso indenizado — 13º em separado na competência 13) | **[1ª-conferir]** |
| Responsabilidade: cota do empregado é deduzida do crédito; empregador paga a sua (Súm. 368 II; OJ 363) | **[1ª-conferir]** |

### 6.2 IRRF
| Regra | Fonte |
|---|---|
| Retenção pela fonte pagadora no momento em que o crédito fica disponível | Lei 8.541/92 art. 46; Súmula 368 II **[1ª-conferir]** |
| Rendimentos de anos-calendário anteriores = **RRA**: tributação exclusiva, tabela progressiva mensal **multiplicada pelo nº de meses** a que se referem | Lei 7.713 art. 12-A §1º; IN RFB 1.500/2014 arts. 36 e ss.; Súmula 368 VI **[1ª-conferir]** |
| Parcelas do ano-calendário corrente: tabela mensal normal (ou RRA conforme IN — conferir) | IN RFB 1.500 **[1ª-conferir]** |
| 13º: tributação exclusiva, separada | Lei 7.713 art. 26; IN 1.500 **[1ª-conferir]** |
| Base exclui: juros de mora (OJ 400 SDI-1; STF Tema 808), férias indenizadas + 1/3 (Súm. 386 STJ), aviso indenizado, multa 40%, FGTS, dano moral, INSS do empregado | **[1ª-conferir]** |
| Dedução proporcional de honorários advocatícios pagos pelo reclamante (art. 12-A §2º) e de dependentes (multiplicados por meses) | **[1ª-conferir]** |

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
Tabelas necessárias (por vigência): INSS empregado (faixas/teto), IR mensal (faixas, parcela a deduzir, dedução por dependente, desconto simplificado). Ex.: a partir de 2026 vale a isenção até R$ 5.000 com redutor (Lei 15.270/2025) **[2ª — conferir no planalto]**.

---

## 7. Prescrição
| Regra | Fonte |
|---|---|
| Bienal: ação até **2 anos após a extinção** do contrato (projeção do aviso conta — OJ 83 SDI-1) | CF art. 7º XXIX; CLT art. 11 **[1ª-conferir]**; OJ 83 **[1ª-conferir]** |
| Quinquenal: só créditos dos **5 anos anteriores ao ajuizamento** (não à extinção) | Súmula 308 I TST **[1ª-conferir]** |
| FGTS: prescrição quinquenal (STF ARE 709.212, Tema 608, modulação: para contagem iniciada antes de 13/11/2014, o que ocorrer primeiro entre 30 anos do termo inicial e 5 anos da decisão) | Súmula 362 TST **[1ª-conferir]** |
| Interrupção pela ação anterior arquivada, para pedidos idênticos | CLT 11 §3º; Súm. 268 **[1ª-conferir]** |
| Intercorrente: 2 anos | CLT 11-A **[1ª-conferir]** |
| Menor de 18 anos: não corre | CLT 440 **[1ª-conferir]** |
```
se data_ajuizamento > data_projetada_fim + 2 anos → alerta "prescrição bienal total" (não bloquear, advogado decide)
marco_quinquenal = data_ajuizamento − 5 anos
descartar parcelas com vencimento < marco_quinquenal (FGTS: regra própria)
férias: o prazo de cada período conta do fim do período concessivo (CLT 149) [1ª-conferir]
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
