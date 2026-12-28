# Cálculos criminais — especificação técnica (pesquisa em 20/12/2026)

Escopo: (A) cálculo de pena / execução penal, (B) dosimetria, (C) prescrição.
Fontes primárias consultadas hoje (maxAge 0):
- LEP compilada — https://www.planalto.gov.br/ccivil_03/leis/l7210.htm
- CP compilado — https://www.planalto.gov.br/ccivil_03/decreto-lei/del2848compilado.htm
- Lei 15.358/2026 — https://www.planalto.gov.br/ccivil_03/_Ato2023-2026/2026/Lei/L15358.htm (24/03/2026, DOU 25/03/2026, vigência na publicação — art. 44)
- Lei 15.402/2026 — https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2026/lei/l15402.htm (promulgada 08/05/2026 após derrubada de veto total, DOU 08/05/2026 ed. extra, vigência na publicação — art. 3º)
- STF, ADIs 7966/7967/7968/7969 — https://noticias.stf.jus.br/postsnoticias/stf-valida-lei-da-dosimetria-e-entende-que-norma-nao-concede-anistia-para-crimes-contra-a-democracia/ (julgamento virtual 04–15/12/2026, improcedência 7x2)
- STJ, Tema 1.354 (REsp 2.037.377 e 2.037.447) — https://www.stj.jus.br/sites/portalp/Paginas/Comunicacao/Noticias/2026/14072026-Repetitivo-admite-retroatividade-do-Pacote-Anticrime-em-execucao-penal-unificada.aspx
- CNJ Resolução 391/2021 (remição por práticas educativas/leitura) — https://atos.cnj.jus.br/atos/detalhar/3918
- Lei 15.160/2025 (03/07/2025, DOU 04/07/2025, vigência na publicação — art. 3º) — alterou CP arts. 65, I e 115 — https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2025/lei/L15160.htm
- Lei 15.397/2026 (30/04/2026, DOU 04/05/2026, vigência na publicação — art. 4º) — aumentou penas de furto (155: 1 a 6 anos), roubo (157: 6 a 10 anos), estelionato, receptação — https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2026/lei/l15397.htm
- Lei 14.994/2024 (09/10/2024, DOU 10/10/2024, vigência na publicação — art. 10) — https://www.planalto.gov.br/ccivil_03/_Ato2023-2026/2024/Lei/L14994.htm
- Lei 14.843/2024 (11/04/2024, DOU 11/04/2024 ed. extra; partes vetadas promulgadas, DOU 13/06/2024) — https://www.planalto.gov.br/ccivil_03/_Ato2023-2026/2024/Lei/L14843.htm
- Lei 13.964/2019 (DOU 24/12/2019 ed. extra; art. 20: "entra em vigor após decorridos 30 (trinta) dias de sua publicação oficial" → 23/01/2020) — https://www.planalto.gov.br/ccivil_03/_Ato2019-2022/2019/Lei/L13964.htm
- Lei 11.464/2007 (DOU 29/03/2007 ed. extra, vigência na publicação) — https://www.planalto.gov.br/ccivil_03/_Ato2007-2010/2007/Lei/L11464.htm
- Lei 12.234/2010 (05/05/2010, DOU 06/05/2010, vigência na publicação) — https://www.planalto.gov.br/ccivil_03/_ato2007-2010/2010/lei/l12234.htm
- Súmulas STF: https://jurisprudencia.stf.jus.br/pages/search/seq-sumulaNNN/false (NNN = número; SV 26 = seq-sumula775). Súmulas STJ: https://scon.stj.jus.br/SCON/getFile?url=/docs_internet/jurisprudencia/tematica/download/SU/Verbetes/VerbetesSTJ_asc.pdf

Convenção: "[FS]" = fonte secundária — conferir. "[DEC]" = ponto que o advogado decide (com default). "conferido em 20/12/2026 (URL)" = lido no texto oficial nessa data, com a frase literal; "**corrigido**" = a regra anterior divergia da fonte oficial e foi trocada.

**Conferência de 20/12/2026 (etapa 3).** Os textos dos itens abaixo foram lidos nas fontes oficiais (Planalto, STF, STJ, CNJ). O que continua "[FS]" não foi lido no texto oficial e não entra no motor (regra geral 6); o motivo está ao lado.

---

## 0. Princípios que o motor deve aplicar

| Regra | Fonte |
|---|---|
| Lei penal mais grave não retroage; mais benéfica retroage | CF art. 5º XL; CP art. 2º e parágrafo único |
| Normas de progressão/livramento são de direito material → regem-se pela **data do fato** (cada crime) | CP art. 2º; STJ Tema 1.354 |
| Em execução unificada, aplica-se percentual **distinto por condenação**, cada fato sob a lei integral mais favorável (sem *lex tertia*) | STJ Tema 1.354 (tese literal, notícia STJ 14/07/2026) |
| Dia do começo inclui-se; dias/meses/anos pelo calendário comum | CP art. 10 |
| Desprezam-se frações de dia na PPL e PRD | CP art. 11 |
| Limite de cumprimento: 40 anos (fatos ≥ 23/01/2020); 30 anos (fatos anteriores) | CP art. 75 (red. Lei 13.964/2019) — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del2848compilado.htm): "não pode ser superior a 40 (quarenta) anos". A data 23/01/2020 não está no art. 75: vem da vigência da Lei 13.964 (art. 20, 30 dias da publicação no DOU de 24/12/2019) e da irretroatividade da lei mais grave (CP art. 2º) |
| Limite do art. 75 **não** é base para benefícios (calcula-se sobre a pena total) | Súmula 715 STF — conferido em 20/12/2026 (https://jurisprudencia.stf.jus.br/pages/search/seq-sumula715/false): "A pena unificada para atender ao limite de trinta anos de cumprimento, determinado pelo art. 75 do Código Penal, não é considerada para a concessão de outros benefícios". O enunciado fala em 30 anos (é de 2003); aplicá-lo ao limite de 40 anos é extensão |
| Nova condenação por fato posterior ao início: nova unificação desprezando o já cumprido | CP art. 75 §2º |
| Regime na unificação: soma/unificação, observada detração/remição; condenação superveniente soma-se ao restante | LEP art. 111 e parágrafo único |

---

## 1. Formulário ("barema") — entradas

### 1.1 Por condenação (repetir N vezes)
| Campo | Tipo | Obs. |
|---|---|---|
| processo, vara, data do trânsito | texto/data | |
| tipo penal (artigo) | texto + lista | usado para classificar |
| **data do fato** (início e fim se permanente/continuado) | data | define versão de lei |
| pena: anos, meses, dias | int | por crime, já dosada |
| reclusão/detenção | enum | CP art. 33 caput |
| violência ou grave ameaça à pessoa? | bool | art. 112 LEP |
| hediondo/equiparado? (Lei 8.072 art. 1º; tortura, tráfico, terrorismo) | bool | tráfico privilegiado (art. 33 §4º Lei 11.343) **não** é hediondo — LEP art. 112 §5º |
| resultado morte? | bool | |
| feminicídio? / comando de org. criminosa (ultraviolenta)? / milícia privada? | bool | |
| crime do Título XII da Parte Especial do CP (Estado Democrático de Direito, arts. 359-I a 359-T)? | bool | Lei 15.402 |
| crime da Lei 15.358 art. 2º (domínio social estruturado)? | bool | vedado LC (art. 2º §4º III) |
| reincidente? / reincidente **específico** (hediondo, crime violento)? | enum | [DEC] ver §6 |
| bons antecedentes? | bool | CP art. 83 I |

### 1.2 Da execução
| Campo | Obs. |
|---|---|
| data de início do cumprimento (prisão) e regime atual | data-base inicial |
| períodos de prisão provisória/administrativa/internação (início–fim) | detração — CP art. 42 |
| interrupções (fuga: data evasão – data recaptura) | não contam como pena cumprida |
| datas de progressões já obtidas | nova data-base |
| faltas graves (data, homologada?) | interrompe progressão |
| dias de trabalho; horas de estudo; conclusão de ensino (nível, data); obras lidas | remição |
| dias remidos já declarados e eventual perda (até 1/3) | LEP arts. 126–127 |
| mulher gestante/mãe/responsável por criança ou PcD? | progressão especial 1/8 |
| data de referência do cálculo ("hoje") e observações livres | |

---

## 2. Tabela datada — requisito objetivo da progressão (LEP art. 112 e Lei 8.072)

Escolha da linha: pela **data do fato** de cada condenação. Se uma versão posterior for mais benéfica para aquele perfil, aplica-se a posterior (retroatividade). Implementar: calcular o percentual em todas as versões vigentes de [data do fato → hoje] e escolher o **menor** (mas a versão escolhida deve ser aplicada inteira, inclusive vedações; Tema 1.354).

### 2.1 Linhas do tempo
| Versão | Vigência (fatos de … a …) | Fonte |
|---|---|---|
| V0 – LEP orig./Lei 10.792/2003 (comum 1/6) + Lei 8.072 orig. (hediondo: regime integralmente fechado) | até 28/03/2007 | LEP art. 112 (texto riscado no compilado, https://www.planalto.gov.br/ccivil_03/leis/l7210.htm): red. Lei 10.792/2003 "quando o preso tiver cumprido ao menos um sexto da pena no regime anterior e ostentar bom comportamento carcerário". Fechado integral declarado inconstitucional (STF HC 82.959; Súmula Vinculante 26 — conferido em 20/12/2026 (https://jurisprudencia.stf.jus.br/pages/search/seq-sumula775/false): "o juízo da execução observará a inconstitucionalidade do art. 2º da Lei nº 8.072") → hediondo com fato < 29/03/2007 progride com **1/6** (Súmula 471 STJ — conferido em 20/12/2026 (VerbetesSTJ): "Os condenados por crimes hediondos ou assemelhados cometidos antes da vigência da Lei n. 11.464/2007 sujeitam-se ao disposto no art. 112 da Lei n. 7.210/1984") |
| V1 – Lei 11.464/2007 (art. 2º §2º Lei 8.072: 2/5 primário, 3/5 reincidente) | 29/03/2007 a 22/01/2020 | Lei 8.072 art. 2º §2º (revogado pela Lei 13.964) — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/_Ato2007-2010/2007/Lei/L11464.htm): "dar-se-á após o cumprimento de 2/5 (dois quintos) da pena, se o apenado for primário, e de 3/5 (três quintos), se reincidente"; DOU 29/03/2007, vigência na publicação |
| V2 – Lei 13.964/2019 (Pacote Anticrime) | 23/01/2020 a 09/10/2024 | LEP art. 112 I–VIII — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/l7210.htm): I 16%, II 20%, III 25%, IV 30%, V 40%, VI 50% (a, b, c), VII 60%, VIII 70% "vedado o livramento condicional" (VI a também veda LC); vigência 23/01/2020 (art. 20 Lei 13.964, DOU 24/12/2019) |
| V2b – Lei 14.994/2024 (cria VI-A: feminicídio primário 55%, vedado LC) | 10/10/2024 a 24/03/2026 | LEP art. 112 VI-A (riscado) — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/_Ato2023-2026/2024/Lei/L14994.htm): "VI-A – 55% (cinquenta e cinco por cento) da pena, se o apenado for condenado pela prática de feminicídio, se for primário, vedado o livramento condicional"; lei de 09/10/2024, DOU 10/10/2024, art. 10 vigência na publicação |
| V3 – Lei 15.358/2026 (hediondos 70/75/80/85; feminicídio → VI "d"; VI-A revogado) | 25/03/2026 a 07/05/2026 | LEP art. 112 V–VIII; Lei 15.358 art. 35 — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/_Ato2023-2026/2026/Lei/L15358.htm): V 70%, VI 75% (b "organização criminosa ultraviolenta ... vedado o livramento condicional"; d "feminicídio, se for primário, vedado o livramento condicional"), VII 80%, VIII 85% "vedado o livramento condicional"; lei de 24/03/2026, DOU 25/03/2026, art. 44 vigência na publicação |
| V4 – Lei 15.402/2026 (caput volta a 1/6 + exceções I–III) | a partir de 08/05/2026 | LEP art. 112 caput, I–III; Lei 15.402 art. 1º — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2026/lei/l15402.htm): caput "ao menos 1/6 (um sexto) da pena no regime anterior e seu mérito indicar a progressão, observadas as seguintes exceções"; I 25% primário "crime mediante o exercício de violência ou grave ameaça, salvo em relação aos crimes previstos no Título XII"; II 30% reincidente, mesma ressalva; III 20% "reincidente em crime diverso dos crimes referidos nos incisos I e II". **corrigido** (descrição): na Lei 15.402 os incisos IV a X constam "(VETADO)", mas o compilado do Planalto mantém **vigentes** o IV (30%, red. Lei 13.964) e o V a VIII (red. Lei 15.358); só IX e X (novos) ficam vetados. Promulgada 08/05/2026 (derrubada do veto total), DOU 08/05/2026 ed. extra, art. 3º vigência na publicação |

Obs. V4: o relator (Min. Alexandre de Moraes) havia suspendido a aplicação da Lei 15.402 nas execuções até o julgamento; ADIs julgadas improcedentes em 15/12/2026 — conferido em 20/12/2026 (https://noticias.stf.jus.br/postsnoticias/stf-valida-lei-da-dosimetria-e-entende-que-norma-nao-concede-anistia-para-crimes-contra-a-democracia/, notícia de 16/12/2026): "O julgamento teve início na sexta-feira (4), em sessão virtual, e foi concluído nesta terça-feira (15)"; "Os sete votaram pela improcedência das ações" (vencidos Fachin, em parte, e Fux). As ADIs 7966, 7967, 7968 e 7969 existem (links no portal: incidentes 7587580, 7587582, 7587896, 7587897). A ata e o acórdão não foram lidos → [DEC] verificar a publicação da ata para a eficácia.

### 2.2 Percentuais por perfil e versão
"P" = primário; "R" = reincidente. Frações: 1/6=16,667%; 2/5=40%; 3/5=60%.

| Perfil | V0 (≤28/03/2007) | V1 (29/03/2007–22/01/2020) | V2/V2b (23/01/2020–24/03/2026) | V3 (25/03–07/05/2026) | V4 (≥08/05/2026) |
|---|---|---|---|---|---|
| Comum, sem violência, P | 1/6 | 1/6 | 16% (I) | 16% (I) | **1/6** (caput) — pior que 16% → fatos anteriores mantêm 16% (ultratividade) |
| Comum, sem violência, R | 1/6 | 1/6 | 20% (II) | 20% (II) | 20% (III) |
| Comum, com violência/grave ameaça, P | 1/6 | 1/6 | 25% (III) | 25% (III) | 25% (I) |
| Comum, com violência/grave ameaça, R | 1/6 | 1/6 | 30% (IV) | 30% (IV) | 30% (II; IV mantido) |
| Título XII CP (Estado Democrático), P | — | — | 16% ou 25% conforme violência | idem | **1/6** (excluído de I e II) |
| Título XII CP, R | — | — | 20% ou 30% | idem | 20% (III – "crime diverso") [DEC: interpretação literal] |
| Hediondo/equiparado, P | 1/6 | 2/5 | 40% (V) | 70% (V) | 70% (V, Lei 15.358 — não alterado pela 15.402) |
| Hediondo c/ morte, P (vedado LC) | 1/6 | 2/5 | 50% (VI a) | 75% (VI a) | 75% |
| Comando org. criminosa p/ hediondo | 1/6 | 2/5 ou 3/5 | 50% (VI b) | 75% (VI b, "ultraviolenta", vedado LC) | 75% |
| Milícia privada | 1/6 | 1/6 (não hediondo então) | 50% (VI c) | 75% (VI c) | 75% |
| Feminicídio, P (vedado LC) | 1/6 | 2/5 | 50% (VI a, se hediondo c/ morte); 55% (VI-A) p/ fatos ≥10/10/2024 | 75% (VI d) | 75% |
| Hediondo, R | 1/6 | 3/5 | 60% (VII) | 80% (VII) | 80% |
| Hediondo c/ morte, R (vedado LC) | 1/6 | 3/5 | 70% (VIII) | 85% (VIII) | 85% |
| Mulher gestante/mãe/resp. (requisitos cumulativos §3º) | — | 1/8 (fatos ≥ 20/12/2018, Lei 13.769) | 1/8 | 1/8 | 1/8 |

Notas:
- Tráfico privilegiado (art. 33 §4º Lei 11.343): não hediondo → linha "comum sem violência" (LEP art. 112 §5º).
- STJ Tema 1.084 — conferido em 20/12/2026 (https://processo.stj.jus.br/repetitivos/temas_repetitivos/pesquisa.jsp?novaConsulta=true&tipo_pesquisa=T&cod_tema_inicial=1084&cod_tema_final=1084, transitado em julgado): "É reconhecida a retroatividade do patamar estabelecido no art. 112, V, da Lei n. 13.964/2019, àqueles apenados que, embora tenham cometido crime hediondo ou equiparado sem resultado morte, não sejam reincidentes em delito de natureza semelhante." **corrigido**: a tese cobre **só o inciso V (40%, sem resultado morte)**. Antes o anexo dizia "40% / 50% c/ morte"; aplicar o VI a (50%) ao reincidente não específico em hediondo **com** morte é jurisprudência não vinculante → [DEC; default VI a, por ser mais favorável, com nota]. Por analogia muitos juízos aplicam o mesmo para o inciso IV (30%) quando a reincidência não é em crime violento [DEC; default: exigir reincidência específica para VII/VIII; para IV seguir literal "reincidente em crime cometido com violência"].
- Fato continuado/permanente que atravessa duas versões: Súmula 711 STF — conferido em 20/12/2026 (https://jurisprudencia.stf.jus.br/pages/search/seq-sumula711/false): "A lei penal mais grave aplica-se ao crime continuado ou ao crime permanente, se a sua vigência é anterior à cessação da continuidade ou da permanência."
- Requisito subjetivo (não calculável): boa conduta + exame criminológico (LEP art. 112 §1º, red. Lei 14.843/2024, vigente desde 11/04/2024 — conferido em 20/12/2026: "e pelos resultados do exame criminológico"); crimes contra a dignidade sexual: art. 119-A (Lei 15.280/2025 — texto lido no compilado da LEP; a lei em si não foi lida). Registrar como pendência, não bloquear o cálculo.

---

## 3. Algoritmos de data (implementáveis)

### 3.1 Representação da pena
- Guardar pena como (anos, meses, dias). Somatórias: somar componentes; normalizar dias→meses (30) e meses→anos (12).
- **Dois modos** [DEC]. **corrigido**: o default é o **Modo B** (calendário, CP arts. 10 e 11), e o Modo A sai só como conferência (cenário 30; regra geral 6).
  - **Modo A (dias corridos – "SEEU")**: `total_dias = anos*365 + meses*30 + dias`; frações: `floor(total_dias * pct)`; datas: somar dias ao calendário. **Não conferido** em 20/12/2026: não há fonte oficial do CNJ/SEEU para "1 ano = 365, 1 mês = 30, floor". Os manuais de https://docs.seeu.pje.jus.br (comutação, cômputo diferenciado) respondem 403 sem login, e as páginas públicas não descrevem a conversão. A convenção vem só de calculadoras privadas (ex. buscacdp.com.br). Não pode ser padrão.
  - Fonte oficial que existe: a calculadora penal pública do CNJ — conferido em 20/12/2026 (https://www.cnj.jus.br/wp-content/uploads/calculadoras/calculadora_prescricao_prentensao_punitiva.html, código JS). Em `calcularFracao`, "qtdDia = ano * 360.0 + mes * 30.0 + dia", multiplica pela fração, `Math.floor` nos dias e volta para anos/meses/dias (30 e 12). Em `somarAnoMesDiaAData`, soma anos e meses pelo calendário e depois os dias; se o dia do mês não existir no mês final, vai para o dia 1 do mês seguinte ("31/12/2000 + 2M = ... pela lei penal deve ser dia 01/03/2001"). Ou seja: **ano = 360, não 365**, e soma pelo calendário, o que bate com o Modo B. Ressalva: é a calculadora antiga do CNJ, não o SEEU.
  - **Modo B (calendário – CP art. 10) — padrão**: converter para meses (`anos*12+meses`) e dias; fração aplicada aos meses, resto em dias (resto de mês ×30) e dias×pct; descartar frações de dia (CP art. 11); somar ao calendário: data-base + X anos + Y meses + Z dias − 1 dia. Equivale à fração da calculadora do CNJ (`floor((a*360 + m*30 + d) × pct)` convertido para a/m/d). Para o fim de mês, usar a regra da calculadora do CNJ (dia inexistente → dia 1 do mês seguinte). CP art. 10 — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del2848compilado.htm): "O dia do começo inclui-se no cômputo do prazo. Contam-se os dias, os meses e os anos pelo calendário comum."; art. 11: "Desprezam-se, nas penas privativas de liberdade e nas restritivas de direitos, as frações de dia".
- Os dois modos divergem em 1–3 dias; o PDF deve informar o modo usado.

### 3.2 Contagem de período (art. 10 CP)
`data_fim(base, n_dias) = base + (n_dias − 1)` (o dia do começo conta). Pena cumprida entre d1 e d2 inclusive = `d2 − d1 + 1`.

### 3.3 Detração (CP art. 42; CPP art. 387 §2º)
CP art. 42 — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del2848compilado.htm): "Computam-se, na pena privativa de liberdade e na medida de segurança, o tempo de prisão provisória, no Brasil ou no estrangeiro, o de prisão administrativa e o de internação".
1. Para cada período de prisão provisória/administrativa/internação: `dias = fim − início + 1`; unir sobreposições.
2. Detração entra como **pena cumprida**: reduz o saldo e antecipa todas as datas.
3. Na sentença (CPP art. 387 §2º), a detração é considerada para fixar o regime inicial: `pena_para_regime = pena − detração`.
4. Prisão provisória em outro processo: só fatos anteriores à prisão (detração "em processos distintos") [FS/jurisprudência STJ — DEC, default: só se fato anterior à prisão].

### 3.4 Remição (LEP arts. 126–130; Res. CNJ 391/2021)
LEP 126 a 130 — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/l7210.htm): 126 §1º I "1 (um) dia de pena a cada 12 (doze) horas de frequência escolar ... divididas, no mínimo, em 3 (três) dias"; II "1 (um) dia de pena a cada 3 (três) dias de trabalho"; §5º "acrescido de 1/3 (um terço) no caso de conclusão do ensino fundamental, médio ou superior"; §9º (Lei 15.402) "regime domiciliar não impede a remição"; 127 "o juiz poderá revogar até 1/3 (um terço) do tempo remido ... recomeçando a contagem a partir da data da infração disciplinar"; 128 "computado como pena cumprida, para todos os efeitos". Res. CNJ 391/2021 (leitura) não foi relida nesta conferência.
| Atividade | Razão | Fonte |
|---|---|---|
| Trabalho | 1 dia de pena / 3 dias de trabalho | LEP 126 §1º II |
| Estudo | 1 dia / 12 horas de frequência, divididas em no mínimo 3 dias | LEP 126 §1º I |
| Conclusão de ensino fundamental/médio/superior (certificada) | +1/3 sobre o tempo remido **por estudo** | LEP 126 §5º |
| Leitura | 4 dias por obra; máx. 12 obras/12 meses = 48 dias/ano; prazo 21–30 dias + relatório em 10 dias | Res. CNJ 391/2021 |
| Cumulação trabalho+estudo | permitida, horas compatibilizadas | LEP 126 §3º |
| Regime aberto/semiaberto/livramento | remição por estudo (curso regular/profissional) | LEP 126 §6º |
| Prisão cautelar | aplica-se | LEP 126 §7º |
| **Regime domiciliar** | não impede a remição (novo §9º) | LEP 126 §9º (Lei 15.402/2026) |
| Falta grave | juiz pode revogar **até 1/3** do tempo remido; recontagem da data da infração | LEP 127 |
| Efeito | tempo remido = pena cumprida para todos os efeitos | LEP 128 |
| Remição posterior à falta grave | não se perde ("a perda dos dias remidos não pode alcançar os dias trabalhados após o cometimento da falta grave") e conta inteira como pena cumprida, na data do trabalho ou estudo, não na da decisão | LEP 127 e 128, relidos em 28/12/2026 (https://www.planalto.gov.br/ccivil_03/leis/l7210compilado.htm); STJ, REsp 1.517.936/RS, Informativo 571, lido em 28/12/2026 (https://scon.stj.jus.br/jurisprudencia/externo/informativo/?livre=@CNOT=015623) |

Algoritmo: `rem_trab = floor(dias_trab/3)`; `rem_est = floor(horas/12)`; `rem_est += floor(rem_est_do_nivel/3)` se concluiu; `rem_leit = min(obras_12m,12)*4`; `rem_total = soma − perdas`. Frações sobram como crédito para o próximo cômputo [DEC: default carregar resto].

### 3.5 Pena cumprida em uma data D
`cumprida(D) = Σ dias de prisão (início da execução e provisórias, inclusive) até D − dias de fuga + dias remidos declarados (ou estimados, marcando "estimado")`.

### 3.6 Progressão — data prevista
```
para cada condenação c: pct_c = menor percentual dentre versões aplicáveis (§2)
requisito_dias = Σ_c floor(pct_c × pena_base_c)          (Tema 1.354: soma por condenação)
pena_base_c = pena total de c (1ª progressão) ou saldo remanescente de c (progressões seguintes)
data_prevista = data_base + (requisito_dias − remição − detração_não_computada − 1) + dias_de_fuga
remição até a data-base reduz a pena remanescente; a posterior a ela (falta grave ou progressão) abate o requisito, inteira, na data dela
```
- **Data-base 1ª progressão**: data do início do cumprimento (prisão) — se houve prisão provisória, ela entra como detração.
- **Progressões seguintes**: data-base = data em que o requisito anterior foi implementado (default) ou data da decisão [DEC]; percentual incide sobre a **pena remanescente** (total − cumprida). [FS — não conferido: é jurisprudência do STJ sem súmula nem tema localizado; a lei só fala em "pena remanescente" no caso de falta grave (LEP 112 §6º)]. Com várias condenações, não há regra legal de como repartir o remanescente (CP 76 só manda executar primeiro a mais grave) → [DEC].
- **Falta grave**: interrompe; nova data-base = data da falta; requisito recalculado sobre a **pena remanescente** (LEP art. 112 §6º — conferido em 20/12/2026: "interrompe o prazo para a obtenção da progressão ... o reinício da contagem do requisito objetivo terá como base a pena remanescente"; Súmula 534 STJ — conferido em 20/12/2026: "A prática de falta grave interrompe a contagem do prazo para a progressão de regime de cumprimento de pena, o qual se reinicia a partir do cometimento dessa infração"). Não interrompe livramento (Súmula 441 STJ — conferido em 20/12/2026: "A falta grave não interrompe o prazo para obtenção de livramento condicional") nem indulto/comutação (Súmula 535 STJ — conferido em 20/12/2026: "não interrompe o prazo para fim de comutação de pena ou indulto"). Falta grave por crime doloso dispensa trânsito em julgado (Súmula 526 STJ — conferido em 20/12/2026). Regressão: LEP 118 I "praticar fato definido como crime doloso ou falta grave" (conferido em 20/12/2026). Bom comportamento readquirido após 1 ano da falta ou ao cumprir o requisito temporal (LEP 112 §7º — conferido em 20/12/2026).
- **Nova condenação no curso**: soma-se ao restante (LEP 111 p. ú. — conferido em 20/12/2026: "Sobrevindo condenação no curso da execução, somar-se-á a pena ao restante da que está sendo cumprida, para determinação do regime"); unificação **não altera a data-base** (STJ, REsp 1.557.461, 3ª Seção, 2018) [FS — não conferido: acórdão não lido].
- **Progressão por saltos** vedada (Súmula 491 STJ — conferido em 20/12/2026: "É inadmissível a chamada progressão per saltum de regime prisional") — o motor calcula fechado→semiaberto→aberto em sequência.
- Pena unificada > 40 anos: cálculo sobre a pena total (Súmula 715 STF); término limitado a 40 (ou 30) anos de cumprimento efetivo.

### 3.7 Regime fixado na soma (LEP 111) — tabela CP art. 33 §2º
| Pena (após detração, CPP 387 §2º) | Não reincidente | Reincidente |
|---|---|---|
| > 8 anos | fechado | fechado |
| > 4 e ≤ 8 | semiaberto (pode) | fechado (Súmula 269 STJ: semiaberto se ≤4 e circunstâncias favoráveis) |
| ≤ 4 | aberto (pode) | semiaberto se art. 59 favorável (Súm. 269 STJ), senão fechado |
- Detenção: não inicia em fechado (CP 33 caput). Circunstâncias do art. 59 desfavoráveis podem agravar (CP 33 §3º); gravidade abstrata não basta (Súm. 440 STJ; Súm. 718/719 STF) — conferido em 20/12/2026: 440 STJ "... vedado o estabelecimento de regime prisional mais gravoso do que o cabível em razão da sanção imposta, com base apenas na gravidade abstrata do delito"; 718 STF "A opinião do julgador sobre a gravidade em abstrato do crime não constitui motivação idônea"; 719 STF "A imposição do regime de cumprimento mais severo do que a pena aplicada permitir exige motivação idônea" (jurisprudencia.stf.jus.br seq-sumula718/719). Súmula 269 STJ também conferida: "É admissível a adoção do regime prisional semi-aberto aos reincidentes condenados a pena igual ou inferior a quatro anos se favoráveis as circunstâncias judiciais".

### 3.8 Livramento condicional (CP art. 83; LEP 131)
CP 83 — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/decreto-lei/del2848compilado.htm): caput "pena privativa de liberdade igual ou superior a 2 (dois) anos"; I "cumprida mais de um terço da pena se o condenado não for reincidente em crime doloso e tiver bons antecedentes"; II "cumprida mais da metade se o condenado for reincidente em crime doloso"; III b "não cometimento de falta grave nos últimos 12 (doze) meses"; V "cumpridos mais de dois terços da pena, nos casos de condenação por crime hediondo, prática de tortura, tráfico ... tráfico de pessoas e terrorismo, se o apenado não for reincidente específico". Lei 15.358 art. 2º §4º — conferido em 20/12/2026: os crimes do art. 2º são "insuscetíveis de: ... III - livramento condicional".
| Situação | Fração da pena (total unificada) | Fonte |
|---|---|---|
| Pena ≥ 2 anos (requisito de admissibilidade; pode somar penas — CP 84) | — | CP 83 caput, 84 |
| Não reincidente em crime doloso **e** bons antecedentes | **mais de 1/3** | CP 83 I |
| Reincidente em crime doloso | **mais de 1/2** | CP 83 II |
| Não reincidente doloso com maus antecedentes | entre 1/3 e 1/2 → jurisprudência aplica 1/2 [DEC, default 1/2] [FS — não conferido: a lei não trata do caso (lacuna entre CP 83 I e II); a jurisprudência não foi lida] | |
| Hediondo, tortura, tráfico, tráfico de pessoas, terrorismo (não reincidente específico) | **mais de 2/3** | CP 83 V |
| Reincidente específico nesses crimes | vedado | CP 83 V |
| Vedado: hediondo c/ morte (P e R), comando de org. ultraviolenta, feminicídio (P), crimes do art. 2º Lei 15.358 | vedado | LEP 112 VI a/b/d, VIII; Lei 15.358 art. 2º §4º III |
| Requisitos subjetivos: bom comportamento; sem falta grave nos últimos 12 meses; trabalho; reparação do dano | não calculável — checklist | CP 83 III, IV |
Penas mistas (frações diferentes): somar `floor(fração_c × pena_c)` por condenação (mesma lógica do Tema 1.354) [DEC/FS]. "Mais de" → `+1 dia`. Falta grave não interrompe (Súm. 441 STJ), mas impede pelos 12 meses seguintes (CP 83 III b) → `data_LC = max(data_fração, data_ultima_falta + 12 meses)`.

### 3.9 Saída temporária (LEP 122–123) — só cálculo de data
- Apenas regime semiaberto. Vedada a quem "cumpre pena por praticar crime hediondo ou com violência ou grave ameaça contra pessoa" (§2º, red. Lei 14.843/2024, vigente desde 11/04/2024 — conferido em 20/12/2026, https://www.planalto.gov.br/ccivil_03/leis/l7210.htm e https://www.planalto.gov.br/ccivil_03/_Ato2023-2026/2024/Lei/L14843.htm). **corrigido** (datas): a revogação dos incisos I (visita à família) e III foi vetada e só entrou com a promulgação das partes vetadas, DOU 13/06/2024. Desde 11/04/2024 vale a vedação do §2º; só a partir de 13/06/2024 a saída é apenas para estudo (inciso II). Aplicar essas restrições só a fatos posteriores (lei mais grave) é interpretação, não está no texto → [DEC, default: só fatos posteriores].
- Requisito: 1/6 (primário) ou 1/4 (reincidente) da pena (LEP 123 II — conferido em 20/12/2026: "cumprimento mínimo de 1/6 (um sexto) da pena, se o condenado for primário, e 1/4 (um quarto), se reincidente"). Para quem começou no fechado, conta-se o tempo do fechado (Súmula 40 STJ — conferido em 20/12/2026: "Para obtenção dos benefícios de saída temporária e trabalho externo, considera-se o tempo de cumprimento da pena no regime fechado").

### 3.10 Término da pena
`data_termino = data_inicio + (pena_total_dias − detração − remição − 1) + dias_fuga`, limitado a 40 anos (30 p/ fatos < 23/01/2020) de cumprimento.

---

## 4. Dosimetria (CP arts. 59, 61–68)

> Conferência de 20/12/2026: a dosimetria é v2 (spec, item 3). Os "[FS]" desta seção (frações 1/8 e 1/6, cascata, tabela do continuado) **não foram conferidos** porque não entram nos motores da etapa 3. Só as súmulas citadas foram lidas (ver abaixo).

### 4.1 Fases (CP art. 68)
| Fase | Regra | Default do motor | Fonte |
|---|---|---|---|
| 1ª pena-base | 8 circunstâncias judiciais (culpabilidade, antecedentes, conduta social, personalidade, motivos, circunstâncias, consequências, comportamento da vítima), dentro de mín–máx | cada circunstância negativa: **1/8 do intervalo (máx − mín)** ou **1/6 da pena mínima** [DEC, default 1/8 do intervalo] — ambos aceitos pelo STJ como parâmetros não vinculantes [FS — conferir] | CP 59 II |
| 2ª intermediária | agravantes (CP 61–62), atenuantes (CP 65–66); fração usual **1/6** cada [FS]; preponderantes: motivos, personalidade, reincidência (CP 67); compensação confissão × reincidência [FS — STJ] | não ultrapassar mín/máx do tipo: **Súmula 231 STJ** (atenuante não reduz abaixo do mínimo) | CP 61–67 |
| 3ª definitiva | causas de aumento/diminuição em frações legais, em cascata (cada uma sobre o resultado anterior) [FS]; pode ir abaixo do mín/acima do máx; concurso de causas da Parte Especial: pode aplicar só a que mais aumente/diminua | aplicar sequencialmente: aumentos, depois diminuições [DEC] | CP 68 p. ú. |
| Concurso material | soma | CP 69 |
| Concurso formal próprio | mais grave + 1/6 a 1/2; impróprio (desígnios autônomos): soma | CP 70 |
| Crime continuado | mais grave + 1/6 a 2/3 (STJ: por nº de crimes 2=1/6, 3=1/5, 4=1/4, 5=1/3, 6=1/2, 7+=2/3) [FS — conferir] | CP 71 |
| Atenuante idade | <21 na data do fato ou >70 na sentença, **salvo violência sexual contra a mulher** (fatos ≥ 04/07/2025) | CP 65 I (Lei 15.160/2025) |
- Arredondamento: trabalhar em dias (Modo A) ou meses+dias; desprezar fração de dia (CP 11).
- Súmulas úteis — conferido em 20/12/2026 (VerbetesSTJ): 444 STJ ("É vedada a utilização de inquéritos policiais e ações penais em curso para agravar a pena-base"); 443 STJ (nº de majorantes não basta no roubo); 231 STJ ("A incidência da circunstância atenuante não pode conduzir à redução da pena abaixo do mínimo legal"). **corrigido**: a Súmula 545 STJ foi **alterada** (3ª Seção, 10/09/2025, REsp 2.001.973/RS, Tema 1.194; DJEN 02/12/2025): "A confissão do autor possibilita a atenuação da pena prevista no art. 65, III, d, do Código Penal, independentemente de ser utilizada na formação do convencimento do julgador". A redação antiga exigia que a confissão fosse usada. (Dosimetria é v2; vale para quando for implementada.)

### 4.2 Lei 15.402/2026 no CP (só crimes do Título XII, Cap. II — arts. 359-L/359-M)
- Art. 359-M-A: crimes do capítulo no mesmo contexto → **concurso formal próprio** (CP 70, 1ª parte), mesmo com desígnios autônomos; vedada soma (CP 69 e 70 2ª parte).
- Art. 359-M-B: em **contexto de multidão** → redução de **1/3 a 2/3**, se não financiou nem liderou (3ª fase).
- Não afeta o cálculo genérico de outros crimes; o motor só oferece se tipo ∈ {359-L, 359-M}.

### 4.3 Benefícios pós-dosimetria
| Benefício | Requisitos objetivos | Fonte |
|---|---|---|
| Substituição por PRD | PPL ≤ 4 anos e sem violência/grave ameaça (ou qualquer pena se culposo); não reincidente em doloso (exceção §3º); ≤1 ano: multa ou 1 PRD; >1 ano: PRD+multa ou 2 PRD; conversão deduz o cumprido, saldo mínimo 30 dias | CP 44 |
| Sursis simples | PPL ≤ 2 anos; não reincidente doloso; incabível art. 44; período de prova 2–4 anos | CP 77 |
| Sursis etário/humanitário | PPL ≤ 4 anos; >70 anos ou saúde; prova 4–6 anos | CP 77 §2º |

---

## 5. Prescrição (CP arts. 109–119)

### 5.1 Tabela de prazos (CP art. 109)
| Pena (máx. cominada — PPP abstrata; aplicada — retroativa/intercorrente/PPE) | Prazo | Reduzido à metade (CP 115) | Reincidente (PPE, +1/3, CP 110) |
|---|---|---|---|
| < 1 ano | 3 anos (Lei 12.234/2010; fatos < 06/05/2010: 2 anos) | 1a6m | 4 anos |
| = 1 até 2 anos | 4 anos | 2 anos | 5a4m |
| > 2 até 4 | 8 anos | 4 anos | 10a8m |
| > 4 até 8 | 12 anos | 6 anos | 16 anos |
| > 8 até 12 | 16 anos | 8 anos | 21a4m |
| > 12 | 20 anos | 10 anos | 26a8m |
- Tabela — conferido em 20/12/2026 (CP 109, https://www.planalto.gov.br/ccivil_03/decreto-lei/del2848compilado.htm): I 20 anos (> 12), II 16 (> 8 a 12), III 12 (> 4 a 8), IV 8 (> 2 a 4), V 4 ("igual a um ano ou, sendo superior, não excede a dois"), VI "3 (três) anos, se o máximo da pena é inferior a 1 (um) ano" (Lei 12.234/2010, DOU 06/05/2010, vigência na publicação → fatos < 06/05/2010: 2 anos). CP 110: "os quais se aumentam de um terço, se o condenado é reincidente".
- PRD: mesmos prazos (CP 109 p. ú.). Multa: 2 anos se única; senão o da PPL (CP 114) — conferido.
- Metade (CP 115): agente < 21 anos **na data do fato** ou > 70 **na data da sentença**; **exceto** crime com violência sexual contra a mulher (fatos ≥ 04/07/2025, Lei 15.160/2025 — irretroativa) — conferido em 20/12/2026 (https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2025/lei/L15160.htm): "São reduzidos de metade os prazos de prescrição quando o criminoso era, ao tempo do crime, menor de 21 (vinte e um) anos ou, na data da sentença, maior de 70 (setenta) anos, salvo se o crime envolver violência sexual contra a mulher." Lei de 03/07/2025, DOU 04/07/2025, art. 3º vigência na publicação.
- Concurso de crimes: prazo de cada crime isolado (CP 119 — conferido); continuado sem o acréscimo (Súmula 497 STF — conferido em 20/12/2026 (seq-sumula497): "a prescrição regula-se pela pena imposta na sentença, não se computando o acréscimo decorrente da continuação"). Reincidência não aumenta a PPP (Súmula 220 STJ — conferido em 20/12/2026: "A reincidência não influi no prazo da prescrição da pretensão punitiva"). Prescrição virtual/em perspectiva inadmissível (Súmula 438 STJ — conferido em 20/12/2026: "É inadmissível a extinção da punibilidade pela prescrição da pretensão punitiva com fundamento em pena hipotética").
- **Penas máximas datadas** (novo): o máximo cominado muda com a lei. Ex.: furto simples (CP 155) era 1 a 4 anos e passou a "reclusão, de 1 (um) a 6 (seis) anos, e multa" pela Lei 15.397/2026 (DOU 04/05/2026, vigência na publicação — conferido em 20/12/2026, https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2026/lei/l15397.htm). Fatos ≥ 04/05/2026: PPP abstrata 12 anos (109 III); fatos anteriores: 8 anos (lei mais grave não retroage). Roubo (157) caput passou a 6 a 10 anos. O motor não pode ter máximos de tipo sem data.

### 5.2 Termos iniciais (CP 111, 112) e marcos
| Espécie | Base de cálculo | Corre de… | Interrupções relevantes |
|---|---|---|---|
| PPP abstrata | máx. cominado **na data do fato** (+ causa de aumento no máximo, − diminuição no mínimo) [FS — não conferido: critério jurisprudencial] | consumação; tentativa: "do dia em que cessou a atividade criminosa"; permanente: cessação. CP 111 V — conferido em 20/12/2026 (red. Lei 14.344/2022, DOU 25/05/2022, art. 34: 45 dias → vigência 09/07/2022): "nos crimes contra a dignidade sexual ou que envolvam violência contra a criança e o adolescente ... da data em que a vítima completar 18 (dezoito) anos, salvo se a esse tempo já houver sido proposta a ação penal". **corrigido**: faltava a ressalva "salvo se ... já houver sido proposta a ação penal". Redação anterior, da Lei 12.650/2012 — lida em 28/12/2026 (https://www.planalto.gov.br/ccivil_03/_ato2011-2014/2012/lei/l12650.htm; DOU 18/05/2012, art. 2º: "entra em vigor na data de sua publicação"): "nos crimes contra a dignidade sexual de crianças e adolescentes, previstos neste Código ou em legislação especial, da data em que a vítima completar 18 (dezoito) anos, salvo se a esse tempo já houver sido proposta a ação penal". **Regra do motor (corrigida em 28/12/2026):** crime sexual conta dos 18 anos da vítima para fatos desde 18/05/2012; outro crime com violência, só para fatos desde 09/07/2022; fato anterior à lei do seu crime conta da consumação (a mais grave não retroage, CF 5º XL); ação proposta antes dos 18 anos devolve a contagem ao fato [DEC: há doutrina que conta do recebimento da denúncia (https://www.jusbrasil.com.br/artigos/comentarios-a-nova-lei-12650-que-altera-o-art-111-do-codigo-penal/121814899); o resultado sai com a ressalva] | CP 117 I–IV |
| PPP retroativa | pena aplicada, trânsito p/ acusação | entre marcos interruptivos **após a denúncia** (fatos ≥ 06/05/2010 não pode usar fato→denúncia; anteriores podem) | CP 110 §1º |
| PPP intercorrente/superveniente | pena aplicada | da publicação da sentença condenatória até trânsito definitivo | CP 110 §1º |
| PPE (executória) | pena aplicada (+1/3 se reincidente) | **corrigido** — Tema 788 STF, conferido em 20/12/2026 (https://portal.stf.jus.br/jurisprudenciaRepercussao/verAndamentoProcesso.asp?incidente=4661629&numeroProcesso=848107&classeProcesso=ARE&numeroTema=788; julgado em sessão virtual de 23 a 30/06/2023, transitado em 25/08/2023). Tese: "O prazo para a prescrição da execução da pena concretamente aplicada somente começa a correr do dia em que a sentença condenatória transita em julgado para ambas as partes". Modulação: aplica-se "aos casos em que i) a pena não foi declarada extinta pela prescrição e ii) cujo trânsito em julgado para a acusação tenha ocorrido após 12.11.2020". O critério é a **data do trânsito para a acusação** (> 12/11/2020 → corre do trânsito para ambas; senão, do trânsito para a acusação, CP 112 I), **não** a data do fato como estava antes. Também correm: revogação de sursis/LC; interrupção da execução; fuga/revogação de LC: pelo **restante** da pena (CP 113 — conferido: "regulada pelo tempo que resta da pena") | CP 117 V–VI |
- Interrupções (CP 117 — conferido em 20/12/2026, https://www.planalto.gov.br/ccivil_03/decreto-lei/del2848compilado.htm): I recebimento da denúncia/queixa; II pronúncia; III decisão confirmatória da pronúncia; IV "publicação da sentença ou acórdão condenatórios recorríveis" (acórdão confirmatório também interrompe — STF HC 176.473, Pleno, 27/04/2020, conferido em 20/12/2026, https://www.stf.jus.br/arquivo/cms/noticiaNoticiaStf/anexo/HC176473.pdf: "O Código Penal não faz distinção entre acórdão condenatório inicial ou confirmatório da decisão para fins de interrupção da prescrição"); V início/continuação do cumprimento; VI reincidência. **corrigido**: CP 117 §2º "Interrompida a prescrição, **salvo a hipótese do inciso V** deste artigo, todo o prazo começa a correr, novamente, do dia da interrupção" (antes a exceção do inciso V faltava). §1º: as interrupções dos incisos V e VI não se estendem aos demais autores.
- Suspensões (CP 116 — conferido em 20/12/2026): "Antes de passar em julgado a sentença final": I questão prejudicial; II cumprimento de pena no exterior; III ED/recursos aos tribunais superiores "quando inadmissíveis"; IV ANPP não cumprido ou não rescindido; p. ú.: depois do trânsito, "enquanto o condenado está preso por outro motivo". Citação por edital (CPP 366): suspensão limitada ao prazo da pena máxima em abstrato — Súmula 415 STJ (conferida: "O período de suspensão do prazo prescricional é regulado pelo máximo da pena cominada") e Tema 438 STF (conferido, RE 600851: "é constitucional limitar o período de suspensão do prazo prescricional ao tempo de prescrição da pena máxima em abstrato cominada ao crime, a despeito de o processo permanecer suspenso").

### 5.3 Algoritmo
```
prazo = tabela(pena_base); if menor21_fato or maior70_sentenca and not (viol_sexual_mulher and fato>=2025-07-04): prazo /= 2
if PPE and reincidente: prazo *= 4/3
marcos = ordenar([termo_inicial] + interrupções) ; descontar períodos de suspensão
para cada intervalo consecutivo (m_i, m_{i+1}): se m_{i+1} - m_i (descontadas suspensões) >= prazo → PRESCRITO, data = m_i + prazo − 1 dia
último marco até "hoje": data limite = último_marco + prazo − 1 dia (próxima data de prescrição)
```
Prazos em anos/meses: somar no calendário (CP 10); prazo penal (inclui dia do começo; não se prorroga em feriado).

---

## 6. Pontos que o advogado decide (defaults)
| # | Ponto | Default |
|---|---|---|
| 1 | Modo de contagem (A dias SEEU 365/30 floor × B calendário) | **corrigido**: B (calendário, CP 10; fração como na calculadora do CNJ), mostrando A como conferência, porque o método do SEEU não tem fonte oficial (conferência de 20/12/2026) |
| 2 | Data-base das progressões seguintes (data do requisito × data da decisão) | data do requisito |
| 3 | Reincidência não específica em hediondo/violento (Tema 1.084 STJ) | aplicar % do primário (mais benéfico). Vinculante só para o inciso V (sem morte); com morte e no inciso IV é [DEC] |
| 4 | V4: aplicar 1/6 para Título XII e caput; efeitos após acórdão do STF | aplicar, com nota |
| 5 | Primário sem violência com fato ≥ 08/05/2026: 1/6 (texto) | 1/6 |
| 6 | Frações da pena-base (1/8 do intervalo × 1/6 do mínimo) | 1/8 do intervalo |
| 7 | Agravante/atenuante | 1/6 cada, limitada por Súm. 231 |
| 8 | Ordem das causas de aumento/diminuição | em cascata, aumentos antes |
| 9 | LC para não reincidente com maus antecedentes | 1/2 |
| 10 | Remição estimada (não declarada) entra no cálculo? | sim, marcada "estimada" |
| 11 | Perda por falta grave (até 1/3) | perguntar; default 1/3 |
| 12 | Detração de prisão em processo diverso | só se fato anterior à prisão |
| 13 | Crime continuado/permanente atravessando leis | lei vigente na cessação (Súm. 711 STF) |

---

## 7. Saídas (PDF/Word/Excel)
1. Quadro de condenações: fato, tipo, pena, classificação, **versão de lei aplicada e percentual**, fundamento.
2. Pena total unificada; limite art. 75; regime pela soma (LEP 111).
3. Detração (períodos e total) e remição (por atividade, total, perdas).
4. Pena cumprida e remanescente na data de referência.
5. Datas previstas: cada progressão (fechado→semi→aberto), livramento condicional, saída temporária (se cabível), término da pena; vedações (LC vedado etc.).
6. Prescrição (se fase de conhecimento): prazos, marcos, próxima data, status.
7. Memória de cálculo passo a passo + lista de [DEC] escolhidos + ressalva "requisito subjetivo não avaliado".

---

## 8. Exemplo resolvido (Modo A)

Conferência de 20/12/2026: todas as contas abaixo foram refeitas à mão (script de conferência) e **batem**: 3.405 dias; 851; 12/09/2028; 2.554; 638; 12/06/2030; 1.106 → 24/06/2029; 10/09/2035; falta grave → 16/01/2030 (o resultado é o mesmo se o dia da falta conta ou não como cumprido: 2.749 ou 2.750 → 687). No Modo B (padrão) a 1ª progressão é 14/09/2028. A classificação do roubo (CP 157 §2º: violência/grave ameaça, não hediondo) segue o compilado. A pena de 9a4m é entrada já dosada (o caput do 157 passou a 6 a 10 anos pela Lei 15.397/2026, o que não afeta o exemplo).
Réu primário, bons antecedentes. Roubo majorado (CP 157 §2º — com grave ameaça, não hediondo). **Fato 10/06/2026** → V4 (≥ 08/05/2026). Pena 9a4m reclusão. Preso em flagrante 15/06/2026 (preso desde então; data-base 15/06/2026). Trabalhou 90 dias → remição 30 dias.

| Passo | Cálculo | Resultado |
|---|---|---|
| Pena em dias | 9×365 + 4×30 | 3.405 dias |
| Regime inicial (CP 33 §2º a) | > 8 anos | fechado |
| % progressão | V4 inciso I (P, violência) = 25%; versões posteriores — nenhuma | 25% |
| Requisito 1ª progressão | floor(3.405×0,25) = 851; − 30 remidos | 821 dias de prisão |
| Data 1ª progressão (semiaberto) | 15/06/2026 + 820 | **12/09/2028** |
| Conferência Modo B | 25% de 112 meses = 28 meses → 15/06/2026 + 2a4m − 1 dia = 14/10/2028 − 30 | 14/09/2028 |
| Remanescente | 3.405 − 851 (cumprida incl. remição) | 2.554 dias |
| Requisito 2ª progressão | floor(2.554×0,25) | 638 dias |
| Data 2ª progressão (aberto) | data-base 13/09/2028 + 637 | **12/06/2030** (sem novas remições) |
| Livramento (CP 83 I, mais de 1/3) | floor(3.405/3)=1.135 +1 = 1.136 − 30 | 1.106 dias → 15/06/2026 + 1.105 = **24/06/2029** |
| Término | 3.405 − 30 = 3.375 → 15/06/2026 + 3.374 | **10/09/2035** |
| Se falta grave em 01/03/2028 | nova base 01/03/2028; remanescente = 3.405 − (626 dias presos + 30 remidos) = 2.749 (antes de eventual perda de até 1/3 da remição); 25% = 687 | 01/03/2028 + 686 = 16/01/2030 |

Exemplo de prescrição: furto simples (CP 155, máx. 4 anos **para fatos anteriores a 04/05/2026**; depois, 6 anos pela Lei 15.397/2026) → 8 anos; agente com 20 anos no fato → 4 anos. Fato 01/02/2021, denúncia recebida 10/03/2022, sentença (pena 1a2m) publicada 05/05/2025. Retroativa pela pena aplicada (1a2m → 4 anos (109 V), metade = 2 anos): 10/03/2022→05/05/2025 = **3a1m25d** (1.152 dias; antes estava "3a1m") > 2 anos → **prescrição retroativa** consumada em 09/03/2024 (10/03/2022 + 2 anos − 1 dia, CP 10), após o trânsito para a acusação. Conferido em 20/12/2026: a data bate. A PPP abstrata não ocorre (4 anos reduzidos; fato→denúncia 1a1m9d; denúncia→sentença 3a1m25d). A retroativa não pode usar o intervalo fato→denúncia (CP 110 §1º, Lei 12.234/2010 — conferido).
