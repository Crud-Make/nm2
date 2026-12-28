# 035 — NM ONE: Cálculos (`/calculos`)

- **Status:** aprovada pelo Thiago em 30/10/2026 (aceitas as propostas padrão de todos os A DEFINIR). Juros (itens 8 e 9) seguidos por ordem do Thiago em 05/11/2026.
- **Atrasados aposentados em 28/12/2026:** as regras A1–A18, a tela, a rota `POST /v1/calculos/atrasados-previdenciarios` e a memória gerada no navegador (item 13) saíram do código. Quem calcula os atrasados é o tipo `previdenciario_atrasados` da spec 094 (`094-calculos/previdenciario.md`, §3 diz o que esta conta errava). Continuam valendo aqui o prazo (B), a leitura do documento (C, agora na tela da 094) e a importação dos índices.

Raspagem: `docs/produto/raspagem/calculos.md` (NM ONE `5fc32e5`, 29/10/2026). Todo `arquivo:linha` sem pasta é do
clone do NM ONE. Regra, não código: nada do NM ONE é copiado.

## Definição do dono

Só o que já está registrado na spec 030 e na decisão 015.

- **Quem usa:** o escritório (Pedro e a equipe, que usam o NM ONE hoje) (spec 030).
- **Por quê:** "o sistema de pedro vai ser a release final, só tá faltando o zap e o agente lá pra rodar de verdade"
  (Thiago, 29/10); "o objetivo é migrar esse sistema todo" (decisão 015). A calculadora de INSS está na lista de
  módulos próprios da spec 030 (Fora do escopo).
- **A ideia:** a tela do NM ONE, igual, falando com o NM 2.0 em vez do Supabase (spec 030).
- **O que a pessoa vê:** a mesma tela de hoje. Nada de layout, texto ou fluxo muda (spec 030).
- **Onde o cálculo roda:** A DEFINIR. Proposta: no Go, com teste de tabela, para a tela e o agente usarem a mesma
  conta.

## Problema

No NM ONE as três contas (prazo, atrasados do INSS, leitura de documento) rodam **no navegador**
(`src/lib/calculos/*.ts`, chamadas direto pelos componentes). O agente do NM 2.0 não consegue calcular, e a mesma conta
pode dar resultado diferente conforme o fuso do computador (datas com `new Date` local). **Não há nenhum teste:** o
único arquivo em `src/test/` é `example.test.ts` (`expect(true)`). A tabela de índices `indices_economicos` existe, mas
**nada a preenche** no repositório (nenhuma edge function nem script grava nela): lá ela só tem dado mock. Planilha de
atrasados vai anexada à petição (`src/lib/calculos/previdenciario.ts:4-5`): erro aqui vira valor errado no processo.

## Regras de cálculo encontradas

Todas no navegador hoje; todas **sem teste** no NM ONE. Cada uma vira caso de teste de tabela no Go.

### A. Atrasados previdenciários (`src/lib/calculos/previdenciario.ts`)

| # | Regra | Fonte |
|---|---|---|
| A1 | Competências mês a mês da DIB até a data final, inclusive as duas pontas | `:124-133`, `:275` |
| A2 | Reajuste em janeiro pelo INPC acumulado jan–dez do ano anterior (Lei 8.213/91, art. 41-A); antes do primeiro janeiro vale a RMI | `:139-146`, `:154-180` |
| A3 | Benefício no piso reajusta pela razão entre mínimos dos anos; **a tela nunca manda o histórico do mínimo** (`src/components/calculos/AtrasadosPrevidenciarios.tsx:97-101`), então cai no INPC sem avisar | `:167-170` |
| A4 | Valor mensal reajustado arredondado ao centavo (`Math.round(x*100)/100`); é o **único** arredondamento da conta | `:176` |
| A5 | Vencimento da parcela: dia 1 do mês seguinte à competência | `:281` |
| A6 | Prescrição: parcela com vencimento antes de (ajuizamento − 5 anos) sai zerada e marcada (art. 103 e Súmula 85 STJ) | `:270-286` |
| A7 | 13º em dezembro, vence 20/12; no ano da DIB vale `12 − mês da DIB` doze avos (ignora o dia) | `:298-317` |
| A8 | Corte EC 113/2021: `INICIO_SELIC_UNICA` = 09/12/2021; juros pela poupança desde 30/06/2009; poupança variável desde 04/05/2012 | `:117-122` |
| A9 | Fator acumulado: produto de `(1 + v/100)` do mês seguinte ao vencimento até o mês da data final; **mês sem índice conta 0%** | `:183-193` |
| A10 | Parcela vencida em ou após 09/12/2021: só SELIC, juros zero | `:210-214` |
| A11 | Parcela anterior: INPC até 30/11/2021, SELIC de dez/2021 até a data final | `:216-227` |
| A12 | Juros só com citação (Súmula 204 STJ); sem citação, zero e aviso | `:229-234`, `:341-345` |
| A13 | Juros simples, meses inteiros de max(citação, vencimento) até min(data final, 09/12/2021): 1% a.m. antes de 30/06/2009, 0,5% até 03/05/2012, depois a série da poupança (falta → 0,5%); base = valor + correção (que já inclui a SELIC) | `:236-254` |
| A14 | Total bruto = soma das não prescritas; devido = max(bruto − já recebido, 0); já recebido entra nominal, sem correção | `:320-327` |
| A15 | Teto RPV = 60 × salário mínimo informado (Lei 10.259/2001, art. 17 §1º); devido ≤ teto → RPV, senão precatório | `:329`, `:361` |
| A16 | Avisos e fundamentos fixos que vão no documento | `:331-374` |
| A17 | Salário mínimo padrão na tela: R$ 1.621,00 fixo no código | `AtrasadosPrevidenciarios.tsx:71` |
| A18 | Validações: DIB, RMI, data final, ajuizamento obrigatórios; citação obrigatória "em curso"; data final ≥ DIB | `AtrasadosPrevidenciarios.tsx:87-94` |

### B. Prazos processuais (`src/lib/calculos/prazos.ts` e `feriados.ts`)

| # | Regra | Fonte |
|---|---|---|
| B1 | DJEN pela disponibilização: publicação = próximo dia útil após ela (CPC 224 §2º). As outras 9 formas usam a data digitada como termo inicial, sem regra própria | `prazos.ts:145-154`, `:26-49` |
| B2 | Exclui o dia do começo e protrai se cair sem expediente (CPC 224 e §1º) | `:157-164` |
| B3 | Dobro para Fazenda, Defensoria, MP e litisconsortes; litisconsortes em processo eletrônico ficam simples, com aviso (CPC 229 §2º) | `:166-182` |
| B4 | Dias úteis (CPC 219) ou corridos; corridos conta tudo desde o dia seguinte ao termo, útil ou não (CC 132), sem a suspensão do B10, e só protrai o vencimento (corrigido em 26/12/2026; lá o início também protraía) | `:188-220` |
| B5 | Vencimento sem expediente vai ao próximo útil | `:222-231` |
| B6 | Calendário de ano−1 a ano+2 da data digitada | `:128-134` |
| B7 | Páscoa por Meeus/Jones/Butcher; Carnaval (−48, −47), Cinzas (−46), Sexta Santa (−2), Corpus Christi (+60) | `feriados.ts:22-38`, `:74-79` |
| B8 | Nacionais fixos, inclusive Consciência Negra (Lei 14.759/2023) | `feriados.ts:62-72` |
| B9 | Forenses da Lei 5.010/66, art. 62 (6/1, 11/8, 28/10, 1/11, 8/12, 24/12, 31/12), desligáveis | `feriados.ts:81-88`, `:138` |
| B10 | Suspensão de 20/12 a 20/01 (CPC 220) tratada como dia sem expediente na contagem em dias úteis, desligável; não adia a data da publicação no DJEN (B1) nem vale para dias corridos (corrigido em 26/12/2026) | `feriados.ts:102-117`, `:141` |
| B11 | Feriado local informado sobrepõe o nacional | `feriados.ts:144` |
| B12 | Prazos frequentes (8 atalhos com dias e artigo) | `prazos.ts:252-261` |

O NM 2.0 já calcula prazo em `api/internal/processo/prazo_calculo.go` (spec 026, cenário 8), **só com feriado nacional**,
sem forenses nem art. 220. As duas regras precisam virar um calendário só.

### C. Leitura de documento do INSS (`src/lib/calculos/lerDocumentoInss.ts`, edge `ia-ler-documento-inss`)

| # | Regra | Fonte |
|---|---|---|
| C1 | PDF: extrai texto das 4 primeiras páginas; menos de 120 caracteres → páginas viram JPEG (escala 2, qualidade 0,8); foto entra como imagem; outro tipo é recusado | `lerDocumentoInss.ts:33-35`, `:64-90`, `:109-129` |
| C2 | Modelo `gpt-4o-mini`, temperatura 0, resposta JSON; texto cortado em 60.000 caracteres, até 4 imagens | `supabase/functions/ia-ler-documento-inss/index.ts:28`, `:101-122` |
| C3 | Intenção da instrução (paráfrase, não o texto): nunca inventar (ausente = nulo), não calcular nem deduzir, valor como número puro, data AAAA-MM-DD, copiar o trecho exato de DER, RMI e espécie, `reconhecido: false` quando não é do INSS; DER não é data de emissão nem de decisão | `index.ts:30-52` |
| C4 | Campos devolvidos: tipo, nome, CPF, NB, espécie, DER, DIB, RMI, data da decisão, resultado, motivo do indeferimento, protocolo, trechos, observação | `index.ts:54-75` |
| C5 | Higiene: RMI ≤ 0 → nulo; RMI em texto ("R$ 1.320,45") é convertida; CPF só dígitos | `index.ts:147-159` |
| C6 | Erros traduzidos: sem crédito, chave recusada (401), limite (429) | `index.ts:169-176` |
| C7 | A IA propõe, a pessoa confirma campo a campo vendo o trecho; nada entra sem aceite | `src/components/calculos/LerDocumentoDoInss.tsx:16-17`, `:87-94`, `:191-201` |
| C8 | Campo DIB recebe a DIB lida ou, sem ela, a DER | `LerDocumentoDoInss.tsx:81` |
| C9 | Só sobrescreve o que veio; NB vira "NB …" no processo se o campo estiver vazio | `AtrasadosPrevidenciarios.tsx:114-121` |

## Comportamento esperado

1. **Dado** a pessoa logada, **quando** abre `/calculos`, **então** vê as abas Prazos (padrão), Previdenciário, Cível e
   Família, iguais às de hoje (`src/pages/CalculosPage.tsx:44-95`); Cível e Família seguem como "ainda não feito".
2. **Prazo:** **quando** calcula, **então** o Go devolve termo inicial, primeiro dia, vencimento, dias aplicados, passo a
   passo com fundamento, dias pulados e avisos (B1–B12), e a tela mostra como hoje.
3. **Atrasados:** **quando** calcula, **então** o Go devolve parcelas, somas, prescritas, teto, enquadramento, avisos e
   fundamentos (A1–A16). A tela não faz conta.
4. **Mesma conta para o agente:** os dois cálculos são ferramenta do agente (`x-agente: sim`), com a mesma rota.
5. **Índice faltando:** **dado** um mês sem índice no intervalo, **então** 422 com os meses e índices que faltam.
   **A DEFINIR:** lá conta 0% sem avisar (A9). Proposta: recusar, porque 0% calado reduz o valor da petição.
6. **Piso do salário mínimo:** **A DEFINIR:** lá a opção cai no INPC (A3). Proposta: o Go guarda o histórico do mínimo
   (tabela de índices, série `salario_minimo`) e aplica de verdade.
7. **Arredondamento:** **A DEFINIR:** lá só o mensal arredonda (A4). Proposta: centavo, meio para cima, em cada valor
   de cada linha; os totais somam as linhas arredondadas, para a planilha bater na conferência.
8. **Juros sobre a SELIC:** **A DEFINIR:** a base dos juros (A13) inclui a SELIC de depois de 12/2021, que já embute
   juros. Proposta: base = valor corrigido até 30/11/2021; o advogado confirma antes do código.
9. **Mês da citação:** **A DEFINIR:** juros contam o mês da citação inteiro (A13). Proposta: manter, como lá.
10. **Calendário único:** **A DEFINIR:** forenses e art. 220 (B9, B10) entram também no prazo da spec 026? Proposta:
    um pacote de calendário só; a 026 segue só nacional até o Thiago decidir.
11. **Formas de comunicação sem regra (B1):** proposta: manter como lá (data digitada = termo inicial) e o passo a
    passo dizer isso.
12. **Salário mínimo padrão (A17):** proposta: vem do último valor da série `salario_minimo`, não do código.
13. **Memória de cálculo** (PDF, Excel, Word; `src/lib/calculos/memoriaDeCalculo.ts:55`, `:196`, `:248`): continua
    gerada no navegador a partir do resultado do Go; o nome do escritório vem do tenant, não fixo
    (`AtrasadosPrevidenciarios.tsx:127`).
14. **Ler documento:** **quando** envia PDF ou foto, **então** o Go lê, aplica C3–C5 e devolve a proposta com trechos;
    a tela mostra para confirmar (C7–C9). Arquivo acima de 10 MB ou de outro tipo → 422.
15. **Provedor da leitura:** **A DEFINIR.** Proposta: Anthropic (decisão 010), com o PDF mandado inteiro ao modelo;
    a chave sai da Central de Chaves (spec 025) e o gasto conta no teto (spec 023).
16. **Leitura pelo agente:** o agente pode ler documento que o cliente mandou, mas o resultado volta como proposta;
    nenhum campo de cálculo é gravado sem uma pessoa.
17. **Tenant:** cálculo e leitura exigem sessão; nada do documento é guardado (lá também não).
18. **Ligar cálculo a cliente:** **A DEFINIR.** Lá `calculos_salvos` existe com `cliente_id` e `processo_id`
    (`supabase/migrations/20260907000001_indices_economicos.sql:25-41`), mas a tela **nunca grava**. Proposta: não
    criar agora (tela igual); quando entrar, liga a `clientes` da spec 031 e a `processos` da 026.

### Cenários de falha

- **Primeira execução:** tabela de índices vazia → 503 "índices ainda não importados"; o job roda na subida.
- **Bacen fora do ar:** o job tenta de novo com espera (River); o cálculo usa o que está guardado.
- **Chave de IA inválida ou sem crédito:** 422 com a mensagem traduzida (C6); o resto da tela funciona.
- **Repetição:** cálculo é função pura (mesma entrada e mesmos índices → mesmo resultado); importação é upsert por
  `(indice, mes)`.
- **Dado inválido:** as validações de A18 voltam como 422 com o campo; dias ≤ 0 no prazo → 422.
- **Falha parcial:** a importação grava série por série; uma série que falhou não apaga as outras.

## Fora do escopo

- Abas Cível e Família: seguem como placeholder, igual hoje (`CalculosPage.tsx:73-95`).
- Salvar cálculo (item 18) e histórico por processo.
- Séries `ipca` e `ipca_e`, citadas na tabela (`20260907000001_indices_economicos.sql:20`) e nunca usadas.
- O `registrarUso` do Supabase: o uso da IA passa a ser o da spec 023.

## Dados

| Tabela NM 2.0 | De onde vem | Colunas e índices |
|---|---|---|
| `indices_economicos` | `indices_economicos` (`20260907000001_indices_economicos.sql:9-23`) | `indice` text CHECK (`inpc`, `selic`, `poupanca`, `salario_minimo`), `mes` date (dia 1), `valor` numeric(12,6), `fonte` text (série SGS), `importado_em` timestamptz. PK `(indice, mes)` |

- **Sem `tenant_id`, de propósito:** é dado público do Banco Central, igual para todos os escritórios, sem dado de
  cliente; a exceção fica no comentário da migration (`rules/banco.md`). Só o job escreve.
- **Dono:** módulo `calculo` (`api/internal/calculo/`).
- **Importação (job River `importa-indices-bacen`, mensal e na subida):** API SGS do Bacen, séries 188 (INPC),
  4390 (SELIC), 196 (poupança) (`20260907000001_indices_economicos.sql:20`); salário mínimo pela série 1619.
  **A DEFINIR:** confirmar a 1619. Proposta: sim, conferida no teste contra os valores publicados.
- `calculos_salvos` não entra (item 18).

## Contrato

Rotas novas em `contrato/openapi.yaml`, todas com `x-auth: sessao`, `x-tenant: sessao`, `x-papel: equipe`. Valores em
reais vão em **centavos inteiros**, datas em `AAAA-MM-DD`.

| Caso de uso | Rota | Substitui | `x-agente` | Outros |
|---|---|---|---|---|
| Calcular prazo | `POST /v1/calculos/prazo` | `calcularPrazo` no navegador | sim | `x-limites`: 60/min |
| Calcular atrasados | `POST /v1/calculos/atrasados-previdenciarios` | `calcularAtrasados` + `.from('indices_economicos')` (`src/hooks/useIndices.ts:17-21`) | sim | 422 com índices faltando |
| Situação dos índices | `GET /v1/calculos/indices` | — | sim | último mês de cada série |
| Ler documento do INSS | `POST /v1/calculos/documentos-inss/leitura` (multipart, 10 MB) | edge `ia-ler-documento-inss` | sim, só propõe | `x-externos`: provedor de IA; `x-limites`: 10/min e teto 023 |
| Importar índices | job River `importa-indices-bacen` | nada (lá ninguém importava) | não | `x-externos`: `api.bcb.gov.br` |

- **Entrada do prazo:** `data`, `forma` (10 valores de `prazos.ts:26-36`), `dias`, `emDiasUteis`, `beneficio` (5 de
  `:51`), `processoEletronico`, `incluirForenses`, `incluirSuspensaoDeFimDeAno`, `feriadosLocais[]`.
- **Entrada dos atrasados:** `dib`, `rmiCentavos`, `dataFinal`, `dataAjuizamento`, `dataCitacao` (nulo na inicial),
  `incluirDecimoTerceiro`, `noSalarioMinimo`, `jaRecebidoCentavos`, `salarioMinimoCentavos` (opcional, item 12).
- **Saídas:** os campos de `ResultadoDePrazo` (`prazos.ts:81-90`) e `ResultadoAtrasados` (`previdenciario.ts:92-107`),
  em `camelCase`, mais `indicesAte` (último mês usado) para a memória.

## Front

Vai para `web/src/features/calculos/` (decisão 005), depois do backend no Go.

| NM ONE | Linhas | No NM 2.0 |
|---|---|---|
| `src/pages/CalculosPage.tsx` | 99 | rota `/calculos` no TanStack Router |
| `src/components/calculos/AtrasadosPrevidenciarios.tsx` | 401 | quebra em formulário, resumo e tabela de parcelas |
| `src/components/calculos/CalculadoraDePrazos.tsx` | 272 | quebra em formulário e passo a passo |
| `src/components/calculos/LerDocumentoDoInss.tsx` | 245 | entra; troca o envio pela rota de leitura |
| `src/lib/calculos/memoriaDeCalculo.ts` | 345 | quebra em PDF, Excel e Word |
| `src/lib/calculos/previdenciario.ts` | 381 | **não entra**: vai para o Go; fica só `dinheiro()` |
| `src/lib/calculos/prazos.ts` | 262 | **não entra**: vai para o Go; ficam os rótulos e os atalhos (B12) |
| `src/lib/calculos/feriados.ts` | 157 | **não entra**: vai para o Go |
| `src/lib/calculos/lerDocumentoInss.ts` | 160 | sai a extração com `pdfjs`; ficam os formatadores |
| `src/hooks/useIndices.ts` | 40 | sai; vira `useMutation` das rotas de cálculo |
| `src/components/layout/PageHeader.tsx` | 74 | casca comum, de outro módulo |

Não há `supabase.auth` nem import de outro módulo além do cabeçalho.

## Riscos

- **Conta muda ao sair do navegador:** a migração passa por casos de tabela calculados à mão pelo advogado; o Go só
  entra com eles verdes. Os itens 5–9 mudam o resultado de propósito e cada mudança fica no PR.
- **Fuso:** datas sem hora, em `America/Sao_Paulo`, como a `HojeSP` da 026.
- **Índice do Bacen revisado:** o upsert sobrescreve; a memória mostra `indicesAte`.
- **Dado pessoal na IA:** o documento tem CPF; não é guardado nem vai a log.
- Volta atrás: as rotas são novas e só leem; desligar é tirar a rota do menu.

## Valor e medição

- **Loop de valor:** documento do INSS → leitura proposta → confirmar → calcular → memória anexada.
- **Hipótese:** com a conta no Go e testada, a planilha sai sem retrabalho, porque cada regra tem teste e fonte.
- **Métrica principal:** cálculos de atrasados que terminam em memória baixada, por semana.
- **Métricas de proteção:** leituras de documento com campo corrigido pela pessoa; 422 por índice faltando.
- **Eventos (sem dado pessoal):** `calculo_feito` (tipo), `memoria_baixada` (formato), `leitura_confirmada` (quantos
  campos aceitos de quantos lidos).
- **Linha de base:** primeira medição.
- **Comparar em:** 30 dias de uso → manter, ajustar ou remover.

## Como medir

Casos de tabela no Go por regra (A1–A16, B1–B11, C5) e um eval de leitura com 10 documentos reais anonimizados.

## Partes da entrega

1. **Índices e cálculos no Go:** migration, job do Bacen, calendário único, prazo e atrasados com testes de tabela.
2. **Leitura de documento:** rota de leitura, provedor, teto e chave.
3. **Tela:** `web/src/features/calculos/` igual ao NM ONE, captura lado a lado.

- **Juros (itens 8 e 9), 05/11/2026:** seguida a proposta por ordem do Thiago, sem a confirmação do advogado; o teste TestJuros_Itens8e9 prova a regra.
