# Pesquisa técnica — Calculadoras Cível (débito judicial) e Alimentos em atraso
Data da pesquisa: 20/12/2026. Fontes primárias marcadas com URL; o que não foi lido na fonte nesta sessão está marcado **"fonte secundária — conferir"** ou **"memória — conferir"**.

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
| F11 | Súmulas STJ (43, 54, 309, 362) | https://scon.stj.jus.br/SCON/sumstj/ |
| F12 | API SGS/BCB (séries conferidas em 20/12/2026) | https://api.bcb.gov.br/dados/serie/bcdata.sgs.{codigo}/dados?formato=json |

Obs.: artigos do CC/CPC e textos de súmulas abaixo citados com âncora de F9/F10/F11; o texto da Lei 14.905 (F1), da Res. 5.171 (F2) e as teses F3–F5 foram lidos na fonte nesta sessão. Textos de CC 352–355, 197, 198, 206 e CPC 85, 523, 528 e das súmulas foram transcritos **de memória — conferir** na fonte antes de colar em petição.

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
| Termo inicial dos juros — responsabilidade extracontratual | **Evento danoso** (Súmula 54 STJ) | F11 (memória — conferir) |
| Termo inicial dos juros — responsabilidade contratual, obrigação ilíquida | **Citação** (CC art. 405) | F9 #art405 |
| Termo inicial dos juros — obrigação positiva e líquida a termo | **Vencimento** (mora ex re, CC art. 397 caput) | F9 #art397 |
| Correção — ato ilícito (dano material) | Desde o **efetivo prejuízo** (Súmula 43 STJ) | F11 (memória — conferir) |
| Correção — dano moral | Desde o **arbitramento** (sentença/acórdão que fixou ou majorou) (Súmula 362 STJ) | F11 (memória — conferir) |
| Multa no cumprimento | Não pago em 15 dias úteis após intimação: **multa 10% + honorários 10%** (CPC 523 §1º); pagamento parcial → multa e honorários sobre o **restante** (§2º) | F10 #art523 |
| Multa — condição | Exige intempestividade ou resistência do devedor | F6 |
| Honorários sucumbenciais | 10% a 20% sobre condenação/proveito/valor da causa (CPC 85 §2º); devidos também no cumprimento (85 §1º). Base usual: condenação **atualizada** (principal + correção + juros) | F10 #art85 |
| Ordem 523 | Multa e honorários do cumprimento incidem sobre o débito atualizado na data de vencimento do prazo de 15 dias (prática) — **conferir título/decisão** | prática — conferir |

### Tabelas práticas dos TJs (ex.: Tabela Prática TJSP)
- Antes de 30/08/2024: era o padrão para **correção monetária** cível (fator acumulado mensal; TJSP historicamente baseado no INPC) — **fonte secundária — conferir** no site do TJ (https://www.tjsp.jus.br/).
- Depois de 30/08/2024: para débitos sem índice no título/contrato, **o índice é o IPCA por lei** (F1). As tabelas continuam relevantes (i) para o período anterior quando o título manda aplicá-las, (ii) para títulos que expressamente fixaram "Tabela Prática", e (iii) porque vários TJs passaram a publicar tabela/fator com IPCA a partir de 30/08/2024 — **fonte secundária — conferir**.
- Regra de ouro do sistema: **o título executivo prevalece** (coisa julgada). A calculadora deve permitir que o índice/taxa seja escolhido pelo título por período, com o padrão legal abaixo como default.

## A.2 Tabela de períodos (default quando o título for omisso)

| Período | Correção monetária | Juros de mora | Cumula? | Fonte |
|---|---|---|---|---|
| Antes de 11/01/2003 (CC/1916) | Índice do título / tabela TJ | 0,5% a.m. simples (CC/1916 art. 1.062) | Sim | memória — conferir |
| 11/01/2003 a 29/08/2024 — **antes** do termo inicial dos juros | Índice do título / tabela TJ (INPC/IPCA-E etc.) | — | — | F3 + prática |
| 11/01/2003 a 29/08/2024 — **depois** do termo inicial dos juros | **Nenhuma à parte** (embutida na SELIC) | **SELIC** mensal (SGS 4390), soma simples (prática STJ) — conferir | Não | F3 |
| A partir de 30/08/2024 — antes do termo inicial dos juros | **IPCA** (SGS 433) | — | — | F1 |
| A partir de 30/08/2024 — depois do termo inicial dos juros | **IPCA** (SGS 433) | **Taxa legal** (SGS 29543), soma simples, piso 0, sobre valor corrigido | Sim | F1, F2 |

Nota: muitos juízos, antes de 2024, aplicavam 1% a.m. (CTN 161 §1º) + índice; com o Tema 1.368 isso foi superado para títulos omissos, mas **títulos transitados com 1% a.m. devem ser respeitados** (ponto que o advogado decide).

## A.3 Séries de dados

| Série | Código | Periodicidade | Uso |
|---|---|---|---|
| Taxa legal (CC art. 406) | **SGS 29543** (BCB; confirmado na API em 20/12/2026, último valor = 01/12/2026) | mensal, % ao mês, 6 casas | juros pós-30/08/2024 |
| SELIC acumulada no mês | **SGS 4390** (confirmado na API) | mensal, % | juros 2003–ago/2024 |
| SELIC diária | SGS 11 | diária | pro rata diário / auditoria TL |
| IPCA variação mensal | **SGS 433** (BCB) / IBGE SIDRA tabela 1737 (var. 63) | mensal | correção pós-30/08/2024 |
| IPCA-15 variação mensal | SGS 7478 (confirmado na API) | mensal | só para auditar a TL |
| INPC variação mensal | SGS 188 / SIDRA tabela 1736 | mensal | tabelas TJ / títulos antigos |
| IPCA-E | SGS 10764 — conferir | mensal | títulos que o fixaram |
| Tabela Prática TJ (fator) | site do TJ (não há API oficial) | mensal | período anterior se o título mandar |
Códigos 11, 188, 10764 e SIDRA: memória — conferir antes de codificar.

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
7. **Art. 523 §1º** (se marcado): multa 10% e honorários 10% sobre (subtotal + honorários sucumbenciais) — base: **conferir entendimento do juízo** (há divergência se honorários sucumbenciais integram a base). Pagamento parcial no prazo → incidem só sobre o restante (§2º).
8. **Total** = subtotal + honorários + multa + honorários 523.

## A.6 Colunas da planilha (saída)
`Parcela | Descrição | Valor original | Data-base correção | Índice(s) | Fator acumulado | Valor corrigido | Início juros | Taxa(s) | Juros % acumulado | Juros R$ | Corrigido + juros | Pagamentos abatidos | Saldo`
Rodapé: Subtotal | Honorários sucumbenciais (x%) | Multa 523 (10%) | Honorários 523 (10%) | Custas | **TOTAL**. Anexo: tabela mês a mês dos índices usados com código SGS e data de consulta; nota metodológica citando CC 389/406, Res. CMN 5.171, Tema 1.368.

## A.7 Exemplo numérico
A Res. CMN 5.171 não traz exemplo numérico; o BCB oferece aplicação interativa (Lei 14.905 art. 4º; "Calculadora do Cidadão" — https://www3.bcb.gov.br/CALCIDADAO/ — **conferir se já inclui taxa legal**). Exemplo **ilustrativo** (números fictícios, não oficial): V0 = R$ 10.000,00 em 01/10/2024, juros desde 01/10/2024, cálculo em 01/01/2025, IPCA out/nov/dez = 0,50%/0,40%/0,50%; TL out/nov/dez = 0,40%/0,45%/0,40%.
- Fator = 1,005×1,004×1,005 = 1,014070 → VC = 10.140,70
- J% = 0,40+0,45+0,40 = 1,25% → juros = 126,76 → Total = 10.267,46.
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
| Vencimento | Cada prestação vence na data fixada no título (ex.: dia 10); a mora é **ex re** (CC 397) → juros e correção **desde cada vencimento** | F9 #art397 (memória — conferir) |
| Índice de correção | O do título; se omisso, **IPCA** (CC 389 par. ún.) a partir de 30/08/2024 | F1 |
| Juros de mora | Do título; se omisso: SELIC até 29/08/2024 (Tema 1.368) e **taxa legal** desde 30/08/2024 (CC 406). A Lei 14.905 não excepciona alimentos → aplica-se (inferência; **conferir jurisprudência do TJ local**) | F1, F3 |
| Alimentos em % do salário mínimo | O valor de cada parcela = % × SM vigente **no mês de vencimento**; a correção corre a partir do vencimento | F8 (SM como base); memória — conferir |
| Alimentos em % dos rendimentos | Parcela = % × base (líquida ou bruta, conforme título) do mês; **incidem sobre 13º salário e terço de férias** (Tema 192 STJ); PLR na base conforme o caso | F4, F8 |
| 13º quando fixados em SM (desempregado/autônomo) | Não há tese vinculante localizada; prevalece o título. Entendimento corrente: só há 13ª parcela se o título prever — **fonte secundária — conferir** | — |
| Prescrição | **2 anos** de cada vencimento (CC 206 §2º) | F9 #art206 (memória — conferir) |
| Suspensão | **Não corre** entre ascendentes e descendentes durante o poder familiar (CC 197 II) nem contra absolutamente incapaz/menor de 16 (CC 198 I c/c art. 3º) → para filho menor, conta só a partir dos 18 anos (fim do poder familiar) | F9 #art197, #art198 (memória — conferir) |
| Rito da prisão | Só o débito das **3 prestações anteriores ao ajuizamento + as que vencerem no curso** (CPC 528 §7º; Súmula 309 STJ); prisão 1 a 3 meses, regime fechado (528 §3º) | F10 #art528; F11 |
| Rito da penhora | Demais prestações (mais antigas) pelo cumprimento comum (CPC 528 §8º, remete ao art. 523 e ss.); vedada prisão nessa via | F10 #art528 |
| Cumulação | Possível pedir prisão (3 últimas) e penhora (anteriores) no mesmo procedimento | F7 |
| Honorários — rito da prisão | **10% por analogia ao 523**, só se não pagar integralmente em 3 dias; pagamento parcial tempestivo → sobre o saldo | F5 |
| Multa 10% — rito da prisão | **Inaplicável** (existe a coerção da prisão) | F5 |
| Multa 10% — rito da penhora | Aplicável (528 §8º → 523 §1º), escoado o prazo de 15 dias úteis | F10; F6 |
| Imputação de pagamento | Devedor indica qual prestação paga (CC 352); se não, credor na quitação (353); havendo capital e juros, **primeiro nos juros vencidos, depois no capital** (354); sem indicação, **nas dívidas líquidas e vencidas em primeiro lugar** (= mais antigas); se todas iguais, na mais onerosa (355) | F9 #art352–355 (memória — conferir) |

## B.2 Tabela de períodos (default, título omisso)
Mesma da A.2, com termo inicial de correção **e** juros = data de vencimento de cada prestação.

| Vencimento/período | Correção | Juros |
|---|---|---|
| até 29/08/2024 | nenhuma à parte | SELIC (SGS 4390) |
| desde 30/08/2024 | IPCA (SGS 433) | taxa legal (SGS 29543), simples |
Alternativa frequente nos títulos/TJs: INPC + 1% a.m. — selecionável.

## B.3 Séries de dados
As da A.3 + **Salário mínimo nacional** (valor mensal): SGS 1619 — **memória — conferir**; fonte normativa: decretos anuais do SM em planalto.gov.br. Se % dos rendimentos: o advogado informa a base mês a mês (contracheques).

## B.4 Inputs ("barema" Alimentos)
| Campo | Tipo | Obrigatório | Observação |
|---|---|---|---|
| Processo, alimentante, alimentando(s), data nasc. do alimentando | texto/data | sim | data nasc. → prescrição (CC 197/198) |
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
2. **Prescrição**: data_limite = max(vencimento, data em que o alimentando completou 18 anos [CC 197 II/198 I]) + 2 anos; se `data_limite < data do ajuizamento` → marcar **prescrita** (excluir do total, listar à parte).
3. **Imputação dos pagamentos** (ordem cronológica dos pagamentos):
   a. se o pagamento indica a prestação → aplica nela (CC 352);
   b. senão → na prestação vencida mais antiga em aberto (CC 355);
   c. dentro da prestação, atualizar até a data do pagamento e abater **juros primeiro, depois principal corrigido** (CC 354);
   d. excedente passa à próxima prestação mais antiga; pagamento antes do vencimento abate a prestação do mês sem encargos.
4. **Atualizar cada saldo em aberto** do vencimento até a data do cálculo: correção (fator composto mensal) e juros (soma simples, pro rata dia nos meses parciais) — regras de A.5 passos 2–3 com `d0_corr = d0_juros = vencimento`.
5. **Separar por rito** (CPC 528 §7º / Súm. 309): prestações com vencimento nos **3 meses anteriores à data de ajuizamento** + vincendas no curso → bloco PRISÃO; anteriores não prescritas → bloco PENHORA.
6. **Encargos**: PRISÃO → honorários 10% (se não pago em 3 dias), sem multa (F5). PENHORA → multa 10% + honorários 10% se escoados 15 dias úteis (523 §1º).
7. **Totais**: devido nominal, pago, saldo nominal, saldo atualizado, por bloco e geral.

## B.6 Colunas da planilha
`Competência | Vencimento | Base (SM ou rendimento) | % | Valor devido | Valor pago | Data pgto | Imputado em | Saldo nominal | Fator correção | Saldo corrigido | Juros % | Juros R$ | Saldo atualizado | Situação (paga / parcial / em aberto / prescrita) | Rito (prisão/penhora)`
Resumo: Total devido | Total pago | % adimplido | Nº prestações em aberto | Saldo atualizado PRISÃO | Saldo atualizado PENHORA | Honorários | Multa | **Total a executar**.

## B.7 Exemplo numérico
Não foi localizado exemplo oficial (CNJ/STJ/BCB) para alimentos. Ilustrativo (regra de separação): 30% do SM, vencimento dia 10, ajuizamento em 15/12/2026 → bloco PRISÃO = 10/10, 10/11 e 10/12/2026 (as 3 últimas com vencimento ≤ data do ajuizamento) + as que vencerem no curso (10/01/2027…); vencimentos até 10/09/2026 (não prescritos) → bloco PENHORA. Regra de código: ordenar vencimentos ≤ ajuizamento e pegar os 3 últimos.

## B.8 Pontos que o advogado decide (default)
| Ponto | Default |
|---|---|
| Índice/juros | Do título; omisso → IPCA + taxa legal (≥30/08/2024), SELIC antes |
| 13º/férias | Sim se % rendimentos (Tema 192); não se % SM, salvo título |
| Base líquida × bruta | Conforme título; omisso → líquida (descontos obrigatórios: INSS e IR) — conferir |
| Imputação de pagamento sem indicação | Mais antiga primeiro; juros antes do capital |
| Prescrição | Aplicar com suspensão até 18 anos do alimentando |
| Rito | Ambos (prisão p/ 3 últimas + vincendas; penhora p/ restante) |
| Pagamentos “in natura” (escola, plano) | Não abatidos por padrão (STJ admite só excepcionalmente) — fonte secundária — conferir |
| Multa 10% | Só no bloco penhora |

---
## Pendências para conferir antes de produção
1. Número do processo do STF que "chancelou" a SELIC (F3 só menciona).
2. Textos literais de CC 352–355, 197, 198, 206 §2º, 397, 405; CPC 85, 523, 528; Súmulas 43, 54, 309, 362 (transcrever de F9/F10/F11).
3. Códigos SGS 11, 188, 10764, 1619 (29543, 4390, 7478 já confirmados na API).
4. Tabela Prática do TJ do foro após 30/08/2024.
5. Validar algoritmo contra a aplicação oficial do BCB (Lei 14.905 art. 4º).
