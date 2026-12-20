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
- Lei 15.160/2025 (03/07/2025, DOU 04/07/2025) — alterou CP arts. 65, I e 115

Convenção: "[FS]" = fonte secundária — conferir. "[DEC]" = ponto que o advogado decide (com default).

---

## 0. Princípios que o motor deve aplicar

| Regra | Fonte |
|---|---|
| Lei penal mais grave não retroage; mais benéfica retroage | CF art. 5º XL; CP art. 2º e parágrafo único |
| Normas de progressão/livramento são de direito material → regem-se pela **data do fato** (cada crime) | CP art. 2º; STJ Tema 1.354 |
| Em execução unificada, aplica-se percentual **distinto por condenação**, cada fato sob a lei integral mais favorável (sem *lex tertia*) | STJ Tema 1.354 (tese literal, notícia STJ 14/07/2026) |
| Dia do começo inclui-se; dias/meses/anos pelo calendário comum | CP art. 10 |
| Desprezam-se frações de dia na PPL e PRD | CP art. 11 |
| Limite de cumprimento: 40 anos (fatos ≥ 23/01/2020); 30 anos (fatos anteriores) | CP art. 75 (red. Lei 13.964/2019) |
| Limite do art. 75 **não** é base para benefícios (calcula-se sobre a pena total) | Súmula 715 STF [FS — texto clássico, conferir em stf.jus.br] |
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
| V0 – LEP orig./Lei 10.792/2003 (comum 1/6) + Lei 8.072 orig. (hediondo: regime integralmente fechado) | até 28/03/2007 | LEP art. 112 (texto revogado, Planalto). Fechado integral declarado inconstitucional (STF HC 82.959, 23/02/2006; Súmula Vinculante 26) → hediondo com fato < 29/03/2007 progride com **1/6** (Súmula 471 STJ) [FS — conferir súmulas] |
| V1 – Lei 11.464/2007 (art. 2º §2º Lei 8.072: 2/5 primário, 3/5 reincidente) | 29/03/2007 a 22/01/2020 | Lei 8.072 art. 2º §2º (revogado pela Lei 13.964) — https://www.planalto.gov.br/ccivil_03/leis/l8072.htm |
| V2 – Lei 13.964/2019 (Pacote Anticrime) | 23/01/2020 a 09/10/2024 | LEP art. 112 I–VIII (texto riscado/vigente no Planalto); vigência 23/01/2020 (art. 20 Lei 13.964) |
| V2b – Lei 14.994/2024 (cria VI-A: feminicídio primário 55%, vedado LC) | 10/10/2024 a 24/03/2026 | LEP art. 112 VI-A (riscado) [data de vigência FS — conferir DOU 10/10/2024] |
| V3 – Lei 15.358/2026 (hediondos 70/75/80/85; feminicídio → VI "d") | 25/03/2026 a 07/05/2026 | LEP art. 112 V–VIII; Lei 15.358 art. 35 |
| V4 – Lei 15.402/2026 (caput volta a 1/6 + exceções I–III; IV–X vetados) | a partir de 08/05/2026 | LEP art. 112 caput, I–III; Lei 15.402 art. 1º |

Obs. V4: o relator (Min. Alexandre de Moraes) havia suspendido a aplicação da Lei 15.402 nas execuções até o julgamento; ADIs julgadas improcedentes em 15/12/2026 (notícia STF 16/12/2026). [DEC] verificar publicação da ata/acórdão para eficácia.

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
- STJ Tema 1.084: na V2, reincidente **não específico** em hediondo aplica o percentual do primário (40% / 50% c/ morte), com retroatividade [FS — conferir tese em processo.stj.jus.br]. Por analogia muitos juízos aplicam o mesmo para o inciso IV (30%) quando a reincidência não é em crime violento [DEC; default: exigir reincidência específica para VII/VIII; para IV seguir literal "reincidente em crime cometido com violência"].
- Fato continuado/permanente que atravessa duas versões: Súmula 711 STF (aplica-se a lei mais grave se vigente antes da cessação) [FS — conferir].
- Requisito subjetivo (não calculável): boa conduta + exame criminológico (LEP art. 112 §1º, red. Lei 14.843/2024); crimes contra a dignidade sexual: art. 119-A (Lei 15.280/2025). Registrar como pendência, não bloquear o cálculo.

---

## 3. Algoritmos de data (implementáveis)

### 3.1 Representação da pena
- Guardar pena como (anos, meses, dias). Somatórias: somar componentes; normalizar dias→meses (30) e meses→anos (12).
- **Dois modos** [DEC] (default = Modo A, por ser o usado pelo SEEU e por calculadoras de execução):
  - **Modo A (dias corridos – SEEU)**: `total_dias = anos*365 + meses*30 + dias`; frações: `floor(total_dias * pct)`; datas: somar dias ao calendário. [FS — conferir: convenção 1 ano=365, 1 mês=30, arredondamento para baixo (Math.floor) usada pelo SEEU segundo calculadoras públicas, ex. buscacdp.com.br; manuais oficiais em https://docs.seeu.pje.jus.br não detalham]
  - **Modo B (calendário – CP art. 10)**: converter para meses (`anos*12+meses`) e dias; fração aplicada aos meses, resto em dias (resto de mês ×30) e dias×pct; descartar frações de dia (CP art. 11); somar ao calendário: data-base + X anos + Y meses + Z dias − 1 dia.
- Os dois modos divergem em 1–3 dias; o PDF deve informar o modo usado.

### 3.2 Contagem de período (art. 10 CP)
`data_fim(base, n_dias) = base + (n_dias − 1)` (o dia do começo conta). Pena cumprida entre d1 e d2 inclusive = `d2 − d1 + 1`.

### 3.3 Detração (CP art. 42; CPP art. 387 §2º)
1. Para cada período de prisão provisória/administrativa/internação: `dias = fim − início + 1`; unir sobreposições.
2. Detração entra como **pena cumprida**: reduz o saldo e antecipa todas as datas.
3. Na sentença (CPP art. 387 §2º), a detração é considerada para fixar o regime inicial: `pena_para_regime = pena − detração`.
4. Prisão provisória em outro processo: só fatos anteriores à prisão (detração "em processos distintos") [FS/jurisprudência STJ — DEC, default: só se fato anterior à prisão].

### 3.4 Remição (LEP arts. 126–130; Res. CNJ 391/2021)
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

Algoritmo: `rem_trab = floor(dias_trab/3)`; `rem_est = floor(horas/12)`; `rem_est += floor(rem_est_do_nivel/3)` se concluiu; `rem_leit = min(obras_12m,12)*4`; `rem_total = soma − perdas`. Frações sobram como crédito para o próximo cômputo [DEC: default carregar resto].

### 3.5 Pena cumprida em uma data D
`cumprida(D) = Σ dias de prisão (início da execução e provisórias, inclusive) até D − dias de fuga + dias remidos declarados (ou estimados, marcando "estimado")`.

### 3.6 Progressão — data prevista
```
para cada condenação c: pct_c = menor percentual dentre versões aplicáveis (§2)
requisito_dias = Σ_c floor(pct_c × pena_base_c)          (Tema 1.354: soma por condenação)
pena_base_c = pena total de c (1ª progressão) ou saldo remanescente de c (progressões seguintes)
data_prevista = data_base + (requisito_dias − remição − detração_não_computada − 1) + dias_de_fuga
```
- **Data-base 1ª progressão**: data do início do cumprimento (prisão) — se houve prisão provisória, ela entra como detração.
- **Progressões seguintes**: data-base = data em que o requisito anterior foi implementado (default) ou data da decisão [DEC]; percentual incide sobre a **pena remanescente** (total − cumprida). [FS — jurisprudência STJ; conferir]
- **Falta grave**: interrompe; nova data-base = data da falta; requisito recalculado sobre a **pena remanescente** (LEP art. 112 §6º; Súmula 534 STJ). Não interrompe livramento (Súmula 441 STJ) nem indulto/comutação (Súmula 535 STJ). Bom comportamento readquirido após 1 ano da falta ou ao cumprir o requisito temporal (LEP 112 §7º).
- **Nova condenação no curso**: soma-se ao restante (LEP 111 p. ú.); unificação **não altera a data-base** (STJ, REsp 1.557.461, 3ª Seção, 2018) [FS — conferir].
- **Progressão por saltos** vedada (Súmula 491 STJ) — o motor calcula fechado→semiaberto→aberto em sequência.
- Pena unificada > 40 anos: cálculo sobre a pena total (Súmula 715 STF); término limitado a 40 (ou 30) anos de cumprimento efetivo.

### 3.7 Regime fixado na soma (LEP 111) — tabela CP art. 33 §2º
| Pena (após detração, CPP 387 §2º) | Não reincidente | Reincidente |
|---|---|---|
| > 8 anos | fechado | fechado |
| > 4 e ≤ 8 | semiaberto (pode) | fechado (Súmula 269 STJ: semiaberto se ≤4 e circunstâncias favoráveis) |
| ≤ 4 | aberto (pode) | semiaberto se art. 59 favorável (Súm. 269 STJ), senão fechado |
- Detenção: não inicia em fechado (CP 33 caput). Circunstâncias do art. 59 desfavoráveis podem agravar (CP 33 §3º); gravidade abstrata não basta (Súm. 440 STJ; Súm. 718/719 STF) [FS — conferir súmulas].

### 3.8 Livramento condicional (CP art. 83; LEP 131)
| Situação | Fração da pena (total unificada) | Fonte |
|---|---|---|
| Pena ≥ 2 anos (requisito de admissibilidade; pode somar penas — CP 84) | — | CP 83 caput, 84 |
| Não reincidente em crime doloso **e** bons antecedentes | **mais de 1/3** | CP 83 I |
| Reincidente em crime doloso | **mais de 1/2** | CP 83 II |
| Não reincidente doloso com maus antecedentes | entre 1/3 e 1/2 → jurisprudência aplica 1/2 [DEC, default 1/2] [FS] | |
| Hediondo, tortura, tráfico, tráfico de pessoas, terrorismo (não reincidente específico) | **mais de 2/3** | CP 83 V |
| Reincidente específico nesses crimes | vedado | CP 83 V |
| Vedado: hediondo c/ morte (P e R), comando de org. ultraviolenta, feminicídio (P), crimes do art. 2º Lei 15.358 | vedado | LEP 112 VI a/b/d, VIII; Lei 15.358 art. 2º §4º III |
| Requisitos subjetivos: bom comportamento; sem falta grave nos últimos 12 meses; trabalho; reparação do dano | não calculável — checklist | CP 83 III, IV |
Penas mistas (frações diferentes): somar `floor(fração_c × pena_c)` por condenação (mesma lógica do Tema 1.354) [DEC/FS]. "Mais de" → `+1 dia`. Falta grave não interrompe (Súm. 441 STJ), mas impede pelos 12 meses seguintes (CP 83 III b) → `data_LC = max(data_fração, data_ultima_falta + 12 meses)`.

### 3.9 Saída temporária (LEP 122–123) — só cálculo de data
- Apenas regime semiaberto; hoje apenas para estudo (I e III revogados, Lei 14.843/2024); vedada a condenados por hediondo ou crime com violência/grave ameaça (§2º).
- Requisito: 1/6 (primário) ou 1/4 (reincidente) da pena (LEP 123 II); para quem começou no fechado, conta-se o tempo do fechado (Súmula 40 STJ) [FS].

### 3.10 Término da pena
`data_termino = data_inicio + (pena_total_dias − detração − remição − 1) + dias_fuga`, limitado a 40 anos (30 p/ fatos < 23/01/2020) de cumprimento.

---

## 4. Dosimetria (CP arts. 59, 61–68)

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
- Súmulas úteis: 444 STJ (inquérito/ação em curso não é mau antecedente); 545 STJ (confissão usada → atenuante); 443 STJ (nº de majorantes não basta no roubo) [FS — conferir].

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
- PRD: mesmos prazos (CP 109 p. ú.). Multa: 2 anos se única; senão o da PPL (CP 114).
- Metade (CP 115): agente < 21 anos **na data do fato** ou > 70 **na data da sentença**; **exceto** crime com violência sexual contra a mulher (fatos ≥ 04/07/2025, Lei 15.160/2025 — irretroativa).
- Concurso de crimes: prazo de cada crime isolado (CP 119); continuado sem o acréscimo (Súmula 497 STF) [FS]. Reincidência não aumenta a PPP (Súmula 220 STJ) [FS]. Prescrição virtual/em perspectiva inadmissível (Súmula 438 STJ) [FS].

### 5.2 Termos iniciais (CP 111, 112) e marcos
| Espécie | Base de cálculo | Corre de… | Interrupções relevantes |
|---|---|---|---|
| PPP abstrata | máx. cominado (+ causa de aumento no máximo, − diminuição no mínimo) [FS] | consumação; tentativa: último ato; permanente: cessação; crimes sexuais/violência contra criança: 18 anos da vítima | CP 117 I–IV |
| PPP retroativa | pena aplicada, trânsito p/ acusação | entre marcos interruptivos **após a denúncia** (fatos ≥ 06/05/2010 não pode usar fato→denúncia; anteriores podem) | CP 110 §1º |
| PPP intercorrente/superveniente | pena aplicada | da publicação da sentença condenatória até trânsito definitivo | CP 110 §1º |
| PPE (executória) | pena aplicada (+1/3 se reincidente) | trânsito p/ acusação (STF fixou trânsito para ambas as partes para fatos posteriores — Tema 788 STF) [FS — conferir]; revogação de sursis/LC; interrupção da execução; fuga/revogação de LC: pelo **restante** da pena (CP 113) | CP 117 V–VI |
- Interrupções (CP 117): I recebimento da denúncia/queixa; II pronúncia; III decisão confirmatória da pronúncia; IV publicação de sentença/acórdão condenatório recorrível; V início/continuação do cumprimento; VI reincidência. Após interrupção, recomeça do dia da interrupção (CP 117 §2º).
- Suspensões (CP 116): questão prejudicial; cumprimento de pena no exterior; ED/recursos inadmissíveis aos tribunais superiores; ANPP não cumprido; após trânsito, preso por outro motivo.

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
| 1 | Modo de contagem (A dias SEEU 365/30 floor × B calendário) | A, mostrando B como conferência |
| 2 | Data-base das progressões seguintes (data do requisito × data da decisão) | data do requisito |
| 3 | Reincidência não específica em hediondo/violento (Tema 1.084 STJ) | aplicar % do primário (mais benéfico) |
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

Exemplo de prescrição: furto simples (CP 155, máx. 4 anos) → 8 anos; agente com 20 anos no fato → 4 anos. Fato 01/02/2021, denúncia recebida 10/03/2022, sentença (pena 1a2m) publicada 05/05/2025. Retroativa pela pena aplicada (1a2m → 4 anos, metade = 2 anos): 10/03/2022→05/05/2025 = 3a1m > 2 anos → **prescrição retroativa** consumada em 09/03/2024 (após trânsito para a acusação).
