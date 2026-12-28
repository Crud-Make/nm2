# Pesquisa técnica — Calculadoras Cível (débito judicial) e Alimentos em atraso
Data da pesquisa: 20/12/2026. Fontes primárias marcadas com URL; o que não foi lido na fonte nesta sessão está marcado **"fonte secundária — conferir"** ou **"memória — conferir"**.
Conferência de fontes (20/12/2026, branch `docs/calculos-fontes-civel`): artigos do CC/CPC lidos no planalto, súmulas no SCON/STJ, séries na API SGS. Marcas: **"conferido em 20/12/2026 (URL)"** = lido na fonte oficial; **"corrigido"** = a regra mudou depois da leitura. Ver a seção "Conferência de fontes" no fim.

## 0. Fontes primárias usadas
| # | Fonte | URL |
|---|---|---|
| F1 | Lei 14.905/2024 (altera CC arts. 389, 395, 404, 406, 418, 591, 772, 1.336) | https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2024/lei/l14905.htm |
| F2 | Resolução CMN 5.171/2024 (metodologia da taxa legal) | https://www.bcb.gov.br/content/estabilidadefinanceira/especialnor/Resolu%C3%A7%C3%A3o5171.pdf |
| F3 | STJ, Tema Repetitivo 1.368 (REsp 2.199.164 e REsp 2.070.882) — notícia de 29/10/2025 | https://www.stj.jus.br/sites/portalp/Paginas/Comunicacao/Noticias/2025/29102025-Tese-sobre-aplicacao-da-Selic-a-dividas-civis-passa-a-ter-os-efeitos-do-recurso-repetitivo.aspx |
| F4 | STJ, Tema Repetitivo 192 (alimentos incidem sobre 13º e 1/3 de férias) | https://scon.stj.jus.br/SCON/pesquisar.jsp?O=RR&b=ACOR&p=true&preConsultaPP=5720%2F0&thesaurus=JURIDICO&tp=T |
| F5 | STJ, REsp 2.256.184/DF (DJe 22/09/2026) — alimentos pelo rito da prisão: honorários 10% por analogia ao 523; multa 10% inaplicável | https://scon.stj.jus.br/SCON/GetInteiroTeorDoAcordao?num_registro=202600327477&dt_publicacao=22/09/2026 |
| F6 | STJ, notícia 24/08/2020 — multa do 523 §1º exige intempestividade/resistência | https://www.stj.jus.br/sites/portalp/Paginas/Comunicacao/Noticias/24082020-Multa-de-10--no-cumprimento-de-sentenca-exige-intempestividade-ou-efetiva-resistencia-do-devedor.aspx |
| F7 | STJ, notícia 30/08/2022 — cumulação prisão + penhora no mesmo procedimento | https://www.stj.jus.br/sites/portalp/Paginas/Comunicacao/Noticias/30082022-E-possivel-cumular-pedidos-de-prisao-e-de-penhora-no-mesmo-procedimento-para-execucao-de-divida-alimentar.aspx |
| F8 | STJ, REsp 2.204.757/SP (DJe 11/06/2026) — alimentos em % dos rendimentos líquidos e % do SM no desemprego; PLR na base | https://scon.stj.jus.br/SCON/GetInteiroTeorDoAcordao?num_registro=202501027432&dt_publicacao=11/06/2026 |
| F9 | Código Civil (texto compilado) | https://www.planalto.gov.br/ccivil_03/leis/2002/l10406compilada.htm |
| F10 | CPC/2015 | https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2015/lei/l13105.htm |
| F11 | Súmulas STJ (43, 54, 309, 362) | https://scon.stj.jus.br/SCON/sumstj/toc.jsp?b=SUMU&livre=@num=%2243%22+ou+@num=%2254%22+ou+@num=%22309%22+ou+@num=%22362%22 |
| F12 | API SGS/BCB (séries conferidas em 20/12/2026) | https://api.bcb.gov.br/dados/serie/bcdata.sgs.{codigo}/dados?formato=json |
| F13 | Código Civil de 1916 (Lei 3.071/1916) | https://www.planalto.gov.br/ccivil_03/leis/l3071.htm |
| F14 | Decreto 12.797/2025 (salário mínimo de 2026) | https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2025/decreto/d12797.htm |
| F15 | IBGE, API de agregados (SIDRA 1737 v63 IPCA; 1736 v44 INPC) | https://servicodados.ibge.gov.br/api/v3/agregados/1737/periodos/-3/variaveis/63?localidades=N1[all] |

Obs.: artigos do CC/CPC e textos de súmulas abaixo citados com âncora de F9/F10/F11; o texto da Lei 14.905 (F1), da Res. 5.171 (F2) e as teses F3–F5 foram lidos na fonte nesta sessão. Textos de CC 3º, 197, 198, 206, 352–355, 397, 405, 1.630, 1.635, 2.044, CPC 85, 523, 528 e das Súmulas 43, 54, 309, 362: **conferido em 20/12/2026** em F9/F10/F11 (frases literais na seção "Conferência de fontes").

---

# PARTE A — Atualização de débito judicial cível

## A.1 Regras legais e jurisprudenciais

| Tema | Regra | Fonte |
|---|---|---|
| Correção monetária legal (sem índice convencionado/legal específico) | **IPCA/IBGE** (CC art. 389, par. ún., red. Lei 14.905) | F1, art. 2º |
| Juros legais (não convencionados, sem taxa, ou decorrentes da lei) | **Taxa legal = SELIC − IPCA**; se negativa, **= 0** no período (CC art. 406 §§1º e 3º) | F1, art. 2º |
| Metodologia | CMN define; BCB divulga (CC art. 406 §2º) → Res. CMN 5.171/2024 | F1, F2 |
| Vigência | Publicação DOU **01/07/2024**; §2º do art. 406 vigente na publicação; demais dispositivos **60 dias depois → 30/08/2024** (art. 5º). A Res. 5.171 (art. 8º, par. ún.) confirma: taxa legal aplicável em **30 e 31/08/2024** = a divulgada para agosto/2024 | F1 art. 5º; F2 art. 8º |
| Fórmula TL | TL_m = Max[(Fator Selic_m / Fator IPCA_m) − 1 ; 0] × 100, mensal, 6 casas (NBR 5891) | F2 art. 2º |
| Fator Selic_m | Produto dos fatores diários da SELIC **do mês anterior** (m−1): (1+Selic_t/100)^(1/252), 8 casas | F2 arts. 3º e 4º |
| Fator IPCA_m | **1 + IPCA-15 do mês anterior**/100 (4 casas) — atenção: a taxa legal usa **IPCA-15**, não o IPCA cheio | F2 art. 5º |
| Regime | **Juros simples**: taxas mensais **somam-se**; fração pro rata = (TL_m / dias corridos do mês) × dias corridos | F2 art. 6º |
| Base dos juros | Havendo correção, os juros incidem sobre o **valor corrigido** | F2 art. 7º |
| Antes da Lei 14.905 (até 29/08/2024) | CC 406 (redação original) = **SELIC** como juros de mora das dívidas civis; a SELIC **abrange juros + correção** (não cumular com outro índice no mesmo período). Tese vinculante (CPC 927 III); "chancelada posteriormente pelo STF" (segundo o STJ) | F3 (Tema 1.368; REsp 1.795.982 Corte Especial) |
| Decisão do STF sobre SELIC (2025) | O STJ afirma que o STF chancelou a tese; número do processo do STF **não localizado nesta pesquisa — conferir** | F3 (menção) |
| Termo inicial dos juros — responsabilidade extracontratual | **Evento danoso** (Súmula 54 STJ: "Os juros moratórios fluem a partir do evento danoso, em caso de responsabilidade extracontratual.") | F11 — conferido em 20/12/2026 (https://scon.stj.jus.br/SCON/sumstj/toc.jsp?b=SUMU&livre=@num=%2243%22+ou+@num=%2254%22+ou+@num=%22309%22+ou+@num=%22362%22) |
| Termo inicial dos juros — responsabilidade contratual, obrigação ilíquida | **Citação** (CC art. 405: "Contam-se os juros de mora desde a citação inicial.") | F9 — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/2002/l10406compilada.htm#art405) |
| Termo inicial dos juros — obrigação positiva e líquida a termo | **Vencimento** (mora ex re, CC art. 397 caput: "O inadimplemento da obrigação, positiva e líquida, no seu termo, constitui de pleno direito em mora o devedor."; sem termo, a mora exige interpelação — par. ún.) | F9 — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/2002/l10406compilada.htm#art397) |
| Correção — ato ilícito (dano material) | Desde o **efetivo prejuízo** (Súmula 43 STJ: "Incide correção monetária sobre dívida por ato ilícito a partir da data do efetivo prejuízo.") | F11 — conferido em 20/12/2026 (https://scon.stj.jus.br/SCON/sumstj/toc.jsp?b=SUMU&livre=@num=%2243%22+ou+@num=%2254%22+ou+@num=%22309%22+ou+@num=%22362%22) |
| Correção — dano moral | Desde o **arbitramento** (sentença/acórdão que fixou ou majorou) (Súmula 362 STJ: "A correção monetária do valor da indenização do dano moral incide desde a data do arbitramento.") | F11 — conferido em 20/12/2026 (https://scon.stj.jus.br/SCON/sumstj/toc.jsp?b=SUMU&livre=@num=%2243%22+ou+@num=%2254%22+ou+@num=%22309%22+ou+@num=%22362%22) |
| Multa no cumprimento | Não pago em 15 dias úteis após intimação: **multa 10% + honorários 10%** (CPC 523 §1º: "o débito será acrescido de multa de dez por cento e, também, de honorários de advogado de dez por cento"); pagamento parcial → "a multa e os honorários previstos no § 1º incidirão sobre o restante" (§2º) | F10 — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2015/lei/l13105.htm#art523) |
| Multa — condição | Exige intempestividade ou resistência do devedor | F6 |
| Honorários sucumbenciais | 10% a 20% sobre condenação/proveito/valor da causa (CPC 85 §2º: "entre o mínimo de dez e o máximo de vinte por cento sobre o valor da condenação, do proveito econômico obtido ou, não sendo possível mensurá-lo, sobre o valor atualizado da causa"); devidos também no cumprimento (85 §1º: "São devidos honorários advocatícios [...] no cumprimento de sentença, provisório ou definitivo"). Base usual: condenação **atualizada** (principal + correção + juros) — a parte "base usual" é prática, não texto de lei | F10 — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2015/lei/l13105.htm#art85) |
| Ordem 523 | Multa e honorários do cumprimento incidem sobre o débito atualizado na data de vencimento do prazo de 15 dias (prática) — **conferir título/decisão**. A multa **não** entra na base dos honorários do 523 (ambos sobre a mesma base: dívida + custas) — STJ, REsp 1.757.033/DF, 3ª T., DJe 15/10/2018, lido em fonte secundária (https://www.jusbrasil.com.br/jurisprudencia/stj/638027816/inteiro-teor-638027846; https://www.legalcalculo.com.br/artigos/artigo/2), **acórdão no STJ não lido** (a busca do SCON não abre por URL nesta rede). Se os honorários sucumbenciais da fase de conhecimento entram na base: **não achei fonte** (ver item 6 da conferência) | prática; REsp 1.757.033 (fonte secundária — conferir) |

### Tabelas práticas dos TJs (ex.: Tabela Prática TJSP)
- Antes de 30/08/2024: era o padrão para **correção monetária** cível (fator acumulado mensal; TJSP historicamente baseado no INPC) — **fonte secundária — conferir** no site do TJ (https://www.tjsp.jus.br/).
- Depois de 30/08/2024: para débitos sem índice no título/contrato, **o índice é o IPCA por lei** (F1). As tabelas continuam relevantes (i) para o período anterior quando o título manda aplicá-las, (ii) para títulos que expressamente fixaram "Tabela Prática", e (iii) porque vários TJs passaram a publicar tabela/fator com IPCA a partir de 30/08/2024 — **fonte secundária — conferir**.
- Regra de ouro do sistema: **o título executivo prevalece** (coisa julgada). A calculadora deve permitir que o índice/taxa seja escolhido pelo título por período, com o padrão legal abaixo como default.

## A.2 Tabela de períodos (default quando o título for omisso)

| Período | Correção monetária | Juros de mora | Cumula? | Fonte |
|---|---|---|---|---|
| Antes de 11/01/2003 (CC/1916) | Índice do título / tabela TJ | 0,5% a.m. simples (CC/1916 art. 1.062: "A taxa dos juros moratórios, quando não convencionada (art. 1.262), será de seis por cento ao ano."; art. 1.063: também 6% a.a. os juros "devidos por força de lei") | Sim | F13 — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/l3071.htm). O texto diz 6% **ao ano**; 0,5% a.m. é a divisão simples por 12 (juros simples). Marco 11/01/2003: CC/2002 art. 2.044 "entrará em vigor 1 (um) ano após a sua publicação" (conferido em 20/12/2026, https://www.planalto.gov.br/ccivil_03/leis/2002/l10406compilada.htm#art2044) + publicação no DOU de 11/01/2002 (lida na cópia do Senado, https://legis.senado.leg.br/sdleg-getter/documento?dm=586127&disposition=inline, e do MPDFT; o rodapé do planalto não foi lido) |
| 11/01/2003 a 29/08/2024 — **antes** do termo inicial dos juros | Índice do título / tabela TJ (INPC/IPCA-E etc.) | — | — | F3 + prática |
| 11/01/2003 a 29/08/2024 — **depois** do termo inicial dos juros | **Nenhuma à parte** (embutida na SELIC) | **SELIC** mensal (SGS 4390 — código conferido em 20/12/2026), soma simples (prática STJ — a soma simples **não** foi conferida em fonte oficial) | Não | F3 |
| A partir de 30/08/2024 — antes do termo inicial dos juros | **IPCA** (SGS 433) | — | — | F1 |
| A partir de 30/08/2024 — depois do termo inicial dos juros | **IPCA** (SGS 433) | **Taxa legal** (SGS 29543), soma simples, piso 0, sobre valor corrigido | Sim | F1, F2 |

Nota: muitos juízos, antes de 2024, aplicavam 1% a.m. (CTN 161 §1º) + índice; com o Tema 1.368 isso foi superado para títulos omissos, mas **títulos transitados com 1% a.m. devem ser respeitados** (ponto que o advogado decide).

## A.3 Séries de dados

| Série | Código | Periodicidade | Uso |
|---|---|---|---|
| Taxa legal (CC art. 406) | **SGS 29543** — conferido em 20/12/2026 (https://api.bcb.gov.br/dados/serie/bcdata.sgs.29543/dados/ultimos/3?formato=json): 01/10/2026 = 0,379020; 01/11/2026 = 0,749583; 01/12/2026 = 0,747751. Nome oficial **não lido** (a série não está no catálogo dadosabertos.bcb.gov.br e o SGS www3 responde 403 nesta rede); a identidade vem dos 6 decimais e da Res. 5.171 | mensal, % ao mês, 6 casas | juros pós-30/08/2024 |
| SELIC acumulada no mês | **SGS 4390** — conferido em 20/12/2026: nome oficial "Taxa de juros - Selic acumulada no mês", "Percentual ao mês" (https://dadosabertos.bcb.gov.br/dataset/4390-taxa-de-juros---selic-acumulada-no-mes); últimos: 10/2026 = 1,07; 11/2026 = 0,97; **12/2026 = 0,71 em 20/12/2026 — o mês corrente vem parcial** (**corrigido**, regra nova: o motor não pode tratar o valor do mês em curso como fechado) | mensal, % | juros 2003–ago/2024 |
| SELIC diária | **SGS 11** — conferido em 20/12/2026: nome oficial "Taxa de juros - Selic", "Percentual ao dia" (https://dadosabertos.bcb.gov.br/dataset/11-taxa-de-juros---selic); 16, 17 e 18/12/2026 = 0,050788. A API exige filtro de datas em consultas longas de séries diárias (aviso do BCB, desde 26/03/2025) | diária | pro rata diário / auditoria TL |
| IPCA variação mensal | **SGS 433** — conferido em 20/12/2026: 09/2026 = 0,82; 10/2026 = 0,14; 11/2026 = 0,36, **iguais** aos do IBGE SIDRA 1737 v63 "IPCA - Variação mensal" (F15). Nome no SGS não lido (fora do catálogo; SGS www3 com 403) | mensal | correção pós-30/08/2024 |
| IPCA-15 variação mensal | SGS 7478 (API, 20/12/2026: 06/2026 = 0,41; 07 = 0,06; 08 = −0,40; 09 = 0,70; 10 = 0,32; 11 = 0,22) | mensal | só para auditar a TL |
| INPC variação mensal | **SGS 188** — conferido em 20/12/2026: 09/2026 = 0,82; 10 = 0,22; 11 = 0,41, **iguais** ao IBGE SIDRA 1736 v44 "INPC - Variação mensal" (F15) | mensal | tabelas TJ / títulos antigos |
| IPCA-E | **SGS 10764** — conferido em 20/12/2026 (https://api.bcb.gov.br/dados/serie/bcdata.sgs.10764/dados/ultimos/3?formato=json): 07/2026 = 0,06; 08 = −0,40; 09 = 0,70 — **iguais ao IPCA-15 (7478)** nos mesmos meses, e a série **para em 09/2026** enquanto a 7478 já tem 10 e 11/2026. **Corrigido**: a 10764 sai por trimestre fechado, com até ~3 meses de atraso; o motor precisa tratar mês sem dado (não pode supor publicação mensal). Nome oficial não lido (fora do catálogo; SGS www3 com 403) | mensal (publicação trimestral) | títulos que o fixaram |
| Tabela Prática TJ (fator) | site do TJ (não há API oficial) | mensal | período anterior se o título mandar |
Códigos 11, 188, 10764, 433, 1619, 4390 e 29543: conferidos na API em 20/12/2026 (detalhes na linha de cada um). Nomes oficiais lidos só para 4390 e 11 (catálogo de dados abertos); os demais foram identificados pelo valor (IBGE para 433/188, decreto para 1619, IPCA-15 para 10764).

## A.4 Inputs do formulário ("barema" Cível)
| Campo | Tipo | Obrigatório | Observação |
|---|---|---|---|
| Nº processo, vara, partes | texto | sim | cabeçalho |
| Natureza | enum: contratual líquida / contratual ilíquida / extracontratual / dano moral / título extrajudicial | sim | define termos iniciais default |
| Parcelas (1..n): descrição, valor original, data-base do valor | lista | sim | cada verba (material, moral, lucros cessantes…) |
| Termo inicial da correção por parcela | data | sim (default por natureza) | Súm. 43 / 362 / vencimento |
| Termo inicial dos juros por parcela | data | sim (default por natureza) | Súm. 54 / citação / vencimento |
| Data da citação | data | condicional | |
| Índice de correção fixado no título (por período) | enum + datas | não (default A.2) | |
| Juros fixados no título (taxa e período) | enum: legal / SELIC / 1% a.m. / contratual X% | não (default A.2) | |
| Capitalização contratual? | bool | não | default não (juros simples) |
| Data final do cálculo | data | sim | normalmente o mês do protocolo |
| Pagamentos/depósitos parciais (data, valor) | lista | não | abatimento — CC 354 |
| Honorários sucumbenciais (% e base: condenação / causa / proveito) | % + enum | não | CPC 85 |
| Valor da causa + data (se base = causa) | moeda + data | condicional | corrigir pelo mesmo índice |
| Incluir multa 10% e honorários 10% do art. 523? | bool + data da intimação | não | só se escoado o prazo |
| Custas/despesas a ressarcir (data, valor) | lista | não | corrigidas desde o desembolso |
| Observações para o Caco | texto livre | não | |

## A.5 Algoritmo (por parcela)
1. **Normalizar datas** para mês/ano de competência; definir `d0_corr`, `d0_juros`, `dF`.
2. **Correção** (fator acumulado, composto): para cada mês m de `d0_corr` até `dF`:
   - se m < 30/08/2024 e m ≥ `d0_juros` → fator 1 (SELIC já corrige; F3);
   - se m < 30/08/2024 e m < `d0_juros` → fator = 1 + índice_título(m) (ou fator da tabela TJ);
   - se m ≥ 30/08/2024 → fator = 1 + IPCA(m)/100 (F1).
   - Mês parcial (início/fim): aplicar pro rata die **só se o título mandar**; default = mês cheio para correção (prática das tabelas) — conferir.
   - `VC = V0 × Π fatores` (arredondar só no final, 2 casas).
3. **Juros** (simples, Res. 5.171 art. 6º): `J% = Σ taxa_m` de `d0_juros` até `dF`, onde
   - m em [11/01/2003, 29/08/2024]: taxa_m = SELIC mensal (SGS 4390);
   - m ≥ 30/08/2024: taxa_m = max(TL_m, 0) (SGS 29543; o BCB já publica com piso);
   - meses parciais: taxa_m × dias_corridos_usados / dias_corridos_do_mês (F2 art. 6º par. ún.);
   - agosto/2024 se divide: 01–29/08 SELIC pro rata; 30–31/08 = TL de agosto × 2/31 (F2 art. 8º par. ún.).
   - Base: `JUROS = VC × J%/100` (F2 art. 7º — sobre o valor corrigido). Observação técnica: no trecho SELIC pré-2024 a base é o valor corrigido até `d0_juros` (pois daí em diante não há correção à parte).
4. **Abatimento de pagamentos** (CC 354): na data de cada pagamento, atualizar o débito até ela; abater primeiro dos **juros vencidos**, depois do **principal**; o saldo segue atualizado.
5. **Subtotal** = Σ (VC + JUROS) das parcelas + custas corrigidas.
6. **Honorários sucumbenciais** = % × base atualizada (subtotal, ou valor da causa corrigido).
7. **Art. 523 §1º** (se marcado): multa 10% e honorários 10% sobre (subtotal + honorários sucumbenciais) — base: **conferir entendimento do juízo** (há divergência se honorários sucumbenciais integram a base). Pagamento parcial no prazo → incidem só sobre o restante (§2º: "Efetuado o pagamento parcial no prazo previsto no caput, a multa e os honorários previstos no § 1º incidirão sobre o restante", relido em 28/12/2026). Pagamento depois do prazo abate a dívida, mas **não** reduz a base: a parte paga volta a ela só com a correção desde o pagamento, sem juros [DEC].
8. **Total** = subtotal + honorários + multa + honorários 523.

## A.6 Colunas da planilha (saída)
`Parcela | Descrição | Valor original | Data-base correção | Índice(s) | Fator acumulado | Valor corrigido | Início juros | Taxa(s) | Juros % acumulado | Juros R$ | Corrigido + juros | Pagamentos abatidos | Saldo`
Rodapé: Subtotal | Honorários sucumbenciais (x%) | Multa 523 (10%) | Honorários 523 (10%) | Custas | **TOTAL**. Anexo: tabela mês a mês dos índices usados com código SGS e data de consulta; nota metodológica citando CC 389/406, Res. CMN 5.171, Tema 1.368.

## A.7 Exemplo numérico
A Res. CMN 5.171 não traz exemplo numérico; o BCB oferece aplicação interativa (Lei 14.905 art. 4º; "Calculadora do Cidadão" — https://www3.bcb.gov.br/CALCIDADAO/ — **conferir se já inclui taxa legal**). Exemplo **ilustrativo** (números fictícios, não oficial): V0 = R$ 10.000,00 em 01/10/2024, juros desde 01/10/2024, cálculo em 01/01/2025, IPCA out/nov/dez = 0,50%/0,40%/0,50%; TL out/nov/dez = 0,40%/0,45%/0,40%.
- Fator = 1,005×1,004×1,005 = 1,0140651 → VC = 10.140,65 (corrigido em 20/12/2026; antes 1,014070 e 10.140,70)
- J% = 0,40+0,45+0,40 = 1,25% → juros = 10.140,65 × 1,25% = 126,76 → Total = 10.267,41 (corrigido em 20/12/2026; antes 10.267,46).
(Usado só como teste unitário do algoritmo; validar contra a calculadora oficial do BCB com dados reais.)

## A.8 Pontos que o advogado decide (default proposto)
| Ponto | Default |
|---|---|
| Índice/juros do título prevalecem sobre a regra legal? | Sim, sempre que o título fixar (coisa julgada) |
| Período pré-30/08/2024 com título omisso | SELIC a partir do termo inicial dos juros, sem correção à parte (Tema 1.368) |
| Índice antes do termo inicial dos juros (pré-2024) | Tabela do TJ do foro (configurável) |
| Pro rata no mês inicial/final | Juros: pro rata dias corridos; correção: mês cheio |
| Incluir multa/honorários do 523 | Só se intimado e escoado o prazo de 15 dias úteis |
| Base dos honorários do 523 | Débito atualizado sem honorários sucumbenciais (opção alternativa disponível) |
| Capitalização | Não (juros simples) salvo contrato |

---

# PARTE B — Pensão alimentícia em atraso

## B.1 Regras

| Tema | Regra | Fonte |
|---|---|---|
| Vencimento | Cada prestação vence na data fixada no título (ex.: dia 10); a mora é **ex re** (CC 397: "O inadimplemento da obrigação, positiva e líquida, no seu termo, constitui de pleno direito em mora o devedor.") → juros e correção **desde cada vencimento** | F9 — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/2002/l10406compilada.htm#art397) |
| Índice de correção | O do título; se omisso, **IPCA** (CC 389 par. ún.) a partir de 30/08/2024 | F1 |
| Juros de mora | Do título; se omisso: SELIC até 29/08/2024 (Tema 1.368) e **taxa legal** desde 30/08/2024 (CC 406). A Lei 14.905 não excepciona alimentos → aplica-se (inferência; **conferir jurisprudência do TJ local**) | F1, F3 |
| Alimentos em % do salário mínimo | O valor de cada parcela = % × SM vigente **no mês de vencimento**; a correção corre a partir do vencimento | F8 (SM como base); a regra "SM do mês de vencimento" **não foi conferida** em fonte oficial nesta sessão (prática; o título prevalece) |
| Alimentos em % dos rendimentos | Parcela = % × base (líquida ou bruta, conforme título) do mês; **incidem sobre 13º salário e terço de férias** (Tema 192 STJ); PLR na base conforme o caso | F4, F8 |
| 13º quando fixados em SM (desempregado/autônomo) | Não há tese vinculante localizada; prevalece o título. Entendimento corrente: só há 13ª parcela se o título prever — **fonte secundária — conferir** | — |
| Prescrição | **2 anos** de cada vencimento (CC 206 §2º: "Em dois anos, a pretensão para haver prestações alimentares, a partir da data em que se vencerem.") | F9 — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/2002/l10406compilada.htm#art206) |
| Suspensão | **Não corre** "entre ascendentes e descendentes, durante o poder familiar" (CC 197 II) nem "contra os incapazes de que trata o art. 3º" (CC 198 I; art. 3º: "São absolutamente incapazes [...] os menores de 16 (dezesseis) anos"). **Corrigido**: o poder familiar é só dos pais (CC 1.630: "Os filhos estão sujeitos ao poder familiar, enquanto menores") e se extingue também pela emancipação, adoção, morte ou decisão judicial (CC 1.635 I–V), não só pela maioridade. Logo: devedor **pai/mãe** com poder familiar → prazo corre do fim do poder familiar (default 18 anos; data da emancipação/extinção se informada); devedor que **não** detém o poder familiar (avô, outro parente, pai destituído) → só a suspensão do 198 I, até o alimentando completar **16 anos** | F9 — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/2002/l10406compilada.htm#art197, #art198, #art3, #art1630, #art1635) |
| Rito da prisão | Só o débito das **3 prestações anteriores ao ajuizamento + as que vencerem no curso** (CPC 528 §7º: "compreende até as 3 (três) prestações anteriores ao ajuizamento da execução e as que se vencerem no curso do processo"; Súmula 309 STJ, mesma redação desde 22/03/2006 — a redação de 2005 dizia "anteriores à citação"); prisão "pelo prazo de 1 (um) a 3 (três) meses" (528 §3º); regime fechado é o **§4º** (**corrigido** a remissão) | F10 — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2015/lei/l13105.htm#art528); F11 — conferido em 20/12/2026 (https://scon.stj.jus.br/SCON/sumstj/toc.jsp?b=SUMU&livre=@num=%2243%22+ou+@num=%2254%22+ou+@num=%22309%22+ou+@num=%22362%22) |
| Rito da penhora | Demais prestações (mais antigas) pelo cumprimento comum (CPC 528 §8º: o exequente "pode optar por promover o cumprimento da sentença [...] nos termos do disposto neste Livro, Título II, Capítulo III, caso em que não será admissível a prisão do executado"); a remissão ao 523 é pelo Capítulo III, não nominal | F10 — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2015/lei/l13105.htm#art528) |
| Cumulação | Possível pedir prisão (3 últimas) e penhora (anteriores) no mesmo procedimento | F7 |
| Honorários — rito da prisão | **10% por analogia ao 523**, só se não pagar integralmente em 3 dias; pagamento parcial tempestivo → sobre o saldo | F5 |
| Multa 10% — rito da prisão | **Inaplicável** (existe a coerção da prisão) | F5 |
| Multa 10% — rito da penhora | Aplicável (528 §8º → 523 §1º), escoado o prazo de 15 dias úteis | F10; F6 |
| Imputação de pagamento | Devedor indica qual prestação paga, "se todos forem líquidos e vencidos" (CC 352); se não indicou e aceitou a quitação de uma, não reclama da imputação do credor, salvo violência ou dolo (353); "Havendo capital e juros, o pagamento imputar-se-á primeiro nos juros vencidos, e depois no capital, salvo estipulação em contrário, ou se o credor passar a quitação por conta do capital" (354 — **corrigido**: as duas exceções entram como opção do lançamento); sem indicação e quitação omissa, "nas dívidas líquidas e vencidas em primeiro lugar" (= mais antigas); "Se as dívidas forem todas líquidas e vencidas ao mesmo tempo, a imputação far-se-á na mais onerosa" (355) | F9 — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/2002/l10406compilada.htm#art352 a #art355) |

## B.2 Tabela de períodos (default, título omisso)
Mesma da A.2, com termo inicial de correção **e** juros = data de vencimento de cada prestação.

| Vencimento/período | Correção | Juros |
|---|---|---|
| até 29/08/2024 | nenhuma à parte | SELIC (SGS 4390) |
| desde 30/08/2024 | IPCA (SGS 433) | taxa legal (SGS 29543), simples |
Alternativa frequente nos títulos/TJs: INPC + 1% a.m. — selecionável.

## B.3 Séries de dados
As da A.3 + **Salário mínimo nacional** (valor mensal): **SGS 1619** — conferido em 20/12/2026 (https://api.bcb.gov.br/dados/serie/bcdata.sgs.1619/dados/ultimos/3?formato=json): 10, 11 e 12/2026 = 1621.00, igual ao Decreto 12.797/2025, "salário mínimo será de R$ 1.621,00" a partir de 1º/01/2026 (F14). Nome oficial no SGS não lido (fora do catálogo; SGS www3 com 403). Se % dos rendimentos: o advogado informa a base mês a mês (contracheques).

## B.4 Inputs ("barema" Alimentos)
| Campo | Tipo | Obrigatório | Observação |
|---|---|---|---|
| Processo, alimentante, alimentando(s), data nasc. do alimentando, vínculo do alimentante (pai/mãe com poder familiar ou outro) e data de emancipação/extinção do poder familiar se houver | texto/data/enum | sim (emancipação: não) | data nasc. + vínculo → prescrição (CC 197 II/198 I, 1.635; corrigido) |
| Título (sentença/acordo/decisão), data | texto/data | sim | |
| Modalidade | enum: valor fixo R$ / % SM / % rendimentos (líquidos/brutos) / misto (% rendimentos com piso em % SM) | sim | |
| Valor ou percentual | número | sim | |
| Regra de reajuste do valor fixo | enum: nenhum / índice anual (qual, mês) | condicional | |
| Dia de vencimento | 1–31 | sim | |
| Incide 13º? férias +1/3? PLR? | bool | condicional | default: sim p/ % rendimentos (Tema 192); não p/ % SM |
| Rendimentos mês a mês (se %) | lista mês/valor | condicional | |
| Período devido: início e fim | data | sim | início = citação/fixação; fim = data do cálculo |
| Pagamentos efetuados (data, valor, prestação indicada?) | lista | não | imputação CC 352–355 |
| Data de ajuizamento (ou previsto) do cumprimento | data | sim | separa prisão × penhora |
| Rito(s) pretendido(s) | enum: prisão / penhora / ambos | sim | |
| Correção/juros do título | enum | não (default B.2) | |
| Aplicar prescrição? | bool | default sim | |
| Honorários (rito prisão 10%) / multa + honorários (rito penhora) | bool | não | |
| Observações para o Caco | texto | não | |

## B.5 Algoritmo
1. **Gerar o cronograma de prestações** de `inicio` a `fim`: para cada mês, data de vencimento (ajustar ao último dia se o mês não tiver o dia). Valor nominal:
   - fixo: valor (com reajuste se o título previr);
   - % SM: % × SM vigente no mês do vencimento;
   - % rendimentos: % × base informada; criar **parcelas extras** de 13º (vencimento: mês do pagamento do 13º, default dezembro) e de 1/3 férias (mês informado) se marcados.
2. **Prescrição** (corrigido): `fim_suspensao` = se o devedor é pai/mãe com poder familiar → data em que o poder familiar acabou (default: 18 anos do alimentando; emancipação/outra extinção se informada) [CC 197 II, 1.630, 1.635]; senão → 16 anos do alimentando [CC 198 I c/c 3º]. data_limite = max(vencimento, fim_suspensao) + 2 anos [CC 206 §2º]; se `data_limite < data do ajuizamento` → marcar **prescrita** (excluir do total, listar à parte).
3. **Imputação dos pagamentos** (ordem cronológica dos pagamentos):
   a. se o pagamento indica a prestação → aplica nela (CC 352);
   b. senão → na prestação vencida mais antiga em aberto (CC 355);
   c. dentro da prestação, atualizar até a data do pagamento e abater **juros primeiro, depois principal corrigido** (CC 354), salvo se o lançamento marcar "estipulação em contrário" ou "quitação por conta do capital" (exceções do próprio 354 — corrigido);
   d. excedente passa à próxima prestação mais antiga; pagamento antes do vencimento abate a prestação do mês sem encargos.
4. **Atualizar cada saldo em aberto** do vencimento até a data do cálculo: correção (fator composto mensal) e juros (soma simples, pro rata dia nos meses parciais) — regras de A.5 passos 2–3 com `d0_corr = d0_juros = vencimento`.
5. **Separar por rito** (CPC 528 §7º / Súm. 309): as **3 últimas prestações com vencimento anterior à data de ajuizamento** + as que vencerem no curso → bloco PRISÃO; anteriores não prescritas → bloco PENHORA. (Corrigido: o texto diz "3 prestações anteriores", não "3 meses"; ver a nota do item 2 da conferência sobre a prestação que vence no próprio dia do ajuizamento.)
6. **Encargos**: PRISÃO → honorários 10% (se não pago em 3 dias), sem multa (F5). PENHORA → multa 10% + honorários 10% se escoados 15 dias úteis (523 §1º).
7. **Totais**: devido nominal, pago, saldo nominal, saldo atualizado, por bloco e geral.

## B.6 Colunas da planilha
`Competência | Vencimento | Base (SM ou rendimento) | % | Valor devido | Valor pago | Data pgto | Imputado em | Saldo nominal | Fator correção | Saldo corrigido | Juros % | Juros R$ | Saldo atualizado | Situação (paga / parcial / em aberto / prescrita) | Rito (prisão/penhora)`
Resumo: Total devido | Total pago | % adimplido | Nº prestações em aberto | Saldo atualizado PRISÃO | Saldo atualizado PENHORA | Honorários | Multa | **Total a executar**.

## B.7 Exemplo numérico
Não foi localizado exemplo oficial (CNJ/STJ/BCB) para alimentos. Ilustrativo (regra de separação): 30% do SM, vencimento dia 10, ajuizamento em 15/12/2026 → bloco PRISÃO = 10/10, 10/11 e 10/12/2026 (as 3 últimas com vencimento anterior ao ajuizamento) + as que vencerem no curso (10/01/2027…); vencimentos até 10/09/2026 (não prescritos) → bloco PENHORA. Regra de código (corrigido): ordenar vencimentos **< ajuizamento** e pegar os 3 últimos; vencimento **≥ ajuizamento** entra como "no curso". O CPC 528 §7º e a Súmula 309 dizem "anteriores ao ajuizamento"; a prestação que vence no próprio dia do ajuizamento não é "anterior" na letra da lei — leitura literal, sem acórdão lido sobre esse caso de borda.

## B.8 Pontos que o advogado decide (default)
| Ponto | Default |
|---|---|
| Índice/juros | Do título; omisso → IPCA + taxa legal (≥30/08/2024), SELIC antes |
| 13º/férias | Sim se % rendimentos (Tema 192); não se % SM, salvo título |
| Base líquida × bruta | Conforme título; omisso → líquida (descontos obrigatórios: INSS e IR) — conferir |
| Imputação de pagamento sem indicação | Mais antiga primeiro; juros antes do capital |
| Prescrição | Aplicar com suspensão até 18 anos do alimentando se o devedor é pai/mãe com poder familiar; senão até 16 anos (corrigido, CC 197 II / 198 I) |
| Rito | Ambos (prisão p/ 3 últimas + vincendas; penhora p/ restante) |
| Pagamentos “in natura” (escola, plano) | Não abatidos por padrão (STJ admite só excepcionalmente) — fonte secundária — conferir |
| Multa 10% | Só no bloco penhora |

---
## Pendências para conferir antes de produção
1. Número do processo do STF que "chancelou" a SELIC (F3 só menciona).
2. ~~Textos literais de CC 352–355, 197, 198, 206 §2º, 397, 405; CPC 85, 523, 528; Súmulas 43, 54, 309, 362~~ — conferidos em 20/12/2026 (seção "Conferência de fontes").
3. ~~Códigos SGS 11, 188, 10764, 1619~~ — conferidos na API em 20/12/2026. Falta ler o **nome oficial** de 433, 10764, 1619, 29543, 188 e 7478 (fora do catálogo de dados abertos; o SGS www3 respondeu 403 pelo Firecrawl).
6. Base da multa e dos honorários do 523 com ou sem honorários sucumbenciais da fase de conhecimento: sem fonte encontrada (item 6 da conferência).
7. Ler o acórdão do REsp 1.757.033/DF no STJ (hoje só em fonte secundária).
4. Tabela Prática do TJ do foro após 30/08/2024.
5. Validar algoritmo contra a aplicação oficial do BCB (Lei 14.905 art. 4º).

---
## Conferência de fontes (20/12/2026)
Regra geral 6 da spec: o que segue "conferir" não vira regra. Lido pelo Firecrawl (provedor `planalto-gov-br/legislation/get_statute` para os artigos, scrape do SCON para as súmulas, scrape da API SGS para as séries).

| # | Item | Situação | Fonte |
|---|---|---|---|
| 1 | CC 197 II, 198 I (+ art. 3º, 1.630, 1.635), 206 §2º, 352, 353, 354, 355, 397, 405 | conferido; **corrigido** 197/198 (suspensão até 18 só com pai/mãe no poder familiar; senão até 16) e 354 (duas exceções) | https://www.planalto.gov.br/ccivil_03/leis/2002/l10406compilada.htm |
| 2 | CPC 85 §§1º–2º, 523 §§1º–2º, 528 §§3º, 7º, 8º | conferido; **corrigido** remissão do regime fechado (528 §4º, não §3º) e separação do rito ("3 prestações anteriores", vencimento < ajuizamento) | https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2015/lei/l13105.htm |
| 3 | Súmulas STJ 43, 54, 309, 362 | conferido (texto bate com as regras) | https://scon.stj.jus.br/SCON/sumstj/toc.jsp?b=SUMU&livre=@num=%2243%22+ou+@num=%2254%22+ou+@num=%22309%22+ou+@num=%22362%22 |
| 4 | SGS 433, 10764, 1619, 4390, 29543, 11 (+188, 7478) | códigos e últimos valores conferidos; nomes oficiais só de 4390 e 11; **corrigido**: 10764 sai trimestral (último 09/2026) e 4390 traz o mês corrente parcial | https://api.bcb.gov.br/dados/serie/bcdata.sgs.{codigo}/dados/ultimos/3?formato=json; https://dadosabertos.bcb.gov.br/ |
| 5 | CC/1916 art. 1.062 (6% a.a. = 0,5% a.m. simples); vigência do CC/2002 em 11/01/2003 | conferido (art. 1.062, 1.063, 2.044); data do DOU (11/01/2002) lida em cópia do Senado, não no planalto | https://www.planalto.gov.br/ccivil_03/leis/l3071.htm; https://legis.senado.leg.br/sdleg-getter/documento?dm=586127&disposition=inline |
| 6 | Base da multa/honorários do 523 com ou sem honorários sucumbenciais | **não conferido**: não achei acórdão do STJ nem de TJ sobre esse ponto. Achado lateral: a multa do 523 não entra na base dos honorários do 523 (REsp 1.757.033/DF, fonte secundária). Texto oficial relacionado: CPC 85 §13, "As verbas de sucumbência arbitradas [...] em fase de cumprimento de sentença serão acrescidas no valor do débito principal, para todos os efeitos legais" (trata das verbas do cumprimento, não das da fase de conhecimento). O default de A.8 (sem honorários sucumbenciais, com opção alternativa) segue como ponto que o advogado decide | CPC: https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2015/lei/l13105.htm#art85; REsp: https://www.jusbrasil.com.br/jurisprudencia/stj/638027816/inteiro-teor-638027846 |

Notas:
- Item 2, caso de borda: prestação que vence no mesmo dia do ajuizamento. A letra ("anteriores ao ajuizamento") a deixa fora das 3 anteriores; ela entra como "vencida no curso". Não li acórdão sobre isso.
- A.5 passo 7 e A.8 divergem entre si (passo 7 põe os honorários sucumbenciais na base; A.8 tira). Sem fonte para decidir, fica valendo o default de A.8, com o passo 7 como opção.
- Não conferido nesta sessão (continua marcado): Tabela Prática TJSP; soma simples da SELIC mensal; "SM do mês de vencimento"; 13º em alimentos fixados em SM; base líquida × bruta; pagamentos in natura; número do processo do STF sobre a SELIC.
