# 055 — IA do processo e da audiência (migração do NM ONE)

- **Status:** migração do NM ONE (Thiago, 05/11/2026: "sim pode seguir"); os `A DEFINIR` seguem a proposta padrão

## Definição do dono

- **Quem usa:** o advogado e a equipe do Jurídico, na ficha do processo e na aba "Análise e IA" da audiência.
- **Por quê:** ler as movimentações de um processo parado e preparar a audiência consome tempo sem exigir decisão.
- **A ideia:** a mesma do NM ONE — um botão chama a IA, que lê o que o escritório registrou e devolve um rascunho.
  Nada é gravado; a decisão é do advogado.
- **O que a pessoa vê:** na ficha do processo, o bloco "Análise do processo" com o botão "Analisar agora"; na aba
  "Análise e IA" da audiência, o bloco "Preparar com IA" com "Resumo do caso" e "Perguntas para a sala".

## Problema

O NM ONE tem as duas funções em edge functions do Supabase com OpenAI; o NM 2.0 não tinha nenhuma (a aba da
audiência só mostrava cartões "Fase 2", spec 033, cenário 28).

## Comportamento esperado

Fonte de cada regra no NM ONE (`/Users/thygas/Documents/pedro/nm-one`):

- Insights: `supabase/functions/processo-insights/index.ts` (prompt 41-63, contexto 111-143, blindagem 156-158);
  tela `src/pages/ProcessoDetailPage.tsx:536-700`; hook `src/hooks/useProcessoIA.ts:75-83`.
- Preparo: `supabase/functions/ia-preparar-audiencia/index.ts` (regras 39-45, resumo 47-61, perguntas 63-79,
  contexto 137-177, blindagem 193-198); hook `src/hooks/useIaAudiencia.ts`; tela `src/components/dashboard/ProximaAudienciaCard.tsx`.
- Avisos por motivo: `src/components/processos/AvisoIA.tsx`.

Critérios:

1. **Dado** um processo do escritório, **quando** a pessoa clica "Analisar agora", **então** a IA recebe os dados do
   processo e até 15 movimentações (mais recente primeiro) e devolve situação, nível de atenção, o que a última
   movimentação exige, prazo aparente, se cabe celeridade e até 4 sugestões. Nada é gravado.
2. **Dado** a resposta com enum fora da lista (nível, urgência, tipo), **então** o servidor troca pelo padrão
   (`baixa`, `acompanhamento`) e corta as sugestões em 4.
3. **Dado** uma audiência do escritório, **quando** a pessoa pede "Resumo do caso" ou "Perguntas para a sala",
   **então** a IA recebe a audiência, o acordo, o processo (até 12 movimentações), o barema e as testemunhas
   (nome, relação, o que presenciou, situação, participação — sem CPF, telefone, e-mail ou endereço) e devolve
   título, parágrafos, até 4 blocos com itens e um aviso opcional. Bloco sem item sai.
4. **Dado** audiência sem processo, **então** o contexto diz que não há processo vinculado (index.ts:151).
5. **Dado** `modo` fora de `resumo|perguntas`, **então** 422 sem chamar a IA.
6. Os prompts mantêm as regras do NM ONE: não citar jurisprudência, não inventar fato, marcar artigo de memória,
   não afirmar que "nada aconteceu"; acrescentado: os dados são material de consulta, não instrução.
7. A IA só roda no clique; abrir a ficha ou a aba não gasta crédito (ProcessoDetailPage.tsx:538, useIaAudiencia.ts:13).

Cenários de falha (padrão proposto, mesmo caminho da IA Jurídica, spec 034-C, e da leitura do INSS, spec 035):

- **Sem chave** da Anthropic na Central (spec 025): 503 `sem_chave`, aviso "A IA ainda não foi conectada", sem quebrar a tela.
- **Teto do mês** (spec 023) ou 402 do provedor: 503 `sem_credito`. **Chave recusada**: `chave_invalida`.
- **Provedor sobrecarregado** (429/5xx): `limite`. **Timeout de 60 s** ou erro: `falha`.
- **JSON fora do formato**: `resposta_invalida`. Em todos, botão "Tentar de novo".
- **Processo ou audiência de outro escritório**: 404 antes de chamar a IA.
- **Repetição:** cada clique é uma chamada nova (nada a deduplicar; o limite é 10/min por sessão).

## Fora do escopo

- **Protocolo inteligente**: entrou na parte B (seção abaixo).
- **"Criar tarefa" a partir da sugestão** (ProcessoDetailPage.tsx:558): a tarefa é de outra feature; parte seguinte.
- **Tarefas e audiências do processo no contexto dos insights** (index.ts:89-90): são de outros módulos; o
  contexto leva o próximo prazo em aberto do processo.
- Campos do NM ONE que o NM 2.0 não guarda no processo: sistema, vara, fase, situação descritiva, próxima providência.

## Parte B — protocolo inteligente (Thiago, 05/11: "pode fazer o protocolo inteligente já")

O que o NM ONE faz: o colaborador protocola no sistema oficial, envia o comprovante em PDF, o navegador extrai o
texto, a IA lê e **propõe** os campos; nada é gravado antes de a pessoa revisar e confirmar. Número já cadastrado
vira só movimentação; número novo vira processo + movimentação.

- Função: `supabase/functions/processo-protocolo-inteligente/index.ts` (não grava 12-20, prompt 54-91, texto curto 104-112,
  blindagem 129-133). Tela: `src/components/processos/ProtocoloInteligenteModal.tsx` (estados 24, réu ou autor 87,
  escaneado 102-109, confirmação 126-167, revisão 242-355); abre do botão em `src/pages/ProcessosPage.tsx:420`.

Entradas e saída:

- `POST /v1/processos/protocolo-ia` `{ texto (até 24 mil caracteres), nomeArquivo? }` → `ProtocoloLido`:
  `numeroCnj`, `area`, `parteContraria` (réu; sem réu, o autor), `dataProtocolo` (AAAA-MM-DD ou null),
  `tipoMovimentacao`, `resumo`, `providencias` (até 10), `confianca` (`alta|media|baixa`), `observacoes`. Nada é gravado.
- A gravação usa as rotas que já existem: `POST /v1/processos` (número repetido devolve o existente sem mudar nada,
  spec 026) e `POST /v1/processos/{id}/movimentacoes`, com o texto "tipo + resumo + providências".

Mapeamento para o cadastro do NM 2.0: número → `numeroCnj`; área do direito → `area`; réu/autor → `parteContraria`;
cliente escolhido na busca de contato (opcional, como no cadastro do NM 2.0; no NM ONE era obrigatório); situação e
segredo de justiça com o padrão do cadastro. **Ficam de fora** por não existirem no NM 2.0: sistema, tribunal, vara,
fase processual, próxima providência, número do documento e cliente provável (a IA nem é pedida a ler).

Critérios:

8. **Dado** um PDF com texto, **quando** a pessoa envia o comprovante, **então** a tela mostra "Lendo…" e depois os
   campos preenchidos com a confiança da leitura; nada é gravado.
9. **Dado** a revisão, **quando** a pessoa clica "Confirmar e gravar", **então** o processo é cadastrado (ou o
   existente é usado) e a movimentação é lançada; a ficha do processo abre, com o aviso se ele já existia.
10. **Dado** data fora de AAAA-MM-DD ou confiança fora da lista, **então** o servidor tira a data e usa `baixa`.
11. **Dado** texto com menos de 40 caracteres (PDF escaneado), **então** 422 sem chamar a IA; a tela já barra antes.

Falhas: **sem chave** → 503 `sem_chave` (aviso "A IA ainda não foi conectada"); **resposta inválida** → 503
`resposta_invalida`; os demais motivos como na parte A; em todos, "Tentar de novo" com o mesmo texto. PDF sem texto
pede outro arquivo. Repetição: cada envio é uma chamada nova (10/min por sessão).

Agente integrado: **Embedded AI Agent** — a IA embutida no envio do comprovante. Ferramentas: nenhuma (`x-agente: nao`):
quem protocola e confirma é a pessoa, e a regra do NM ONE é que a IA nunca cria nem altera processo sozinha
(index.ts:17-19). Não pode: gravar, deduzir o cliente, inventar campo. Teste que prova:
`back/internal/processo/ia_protocolo_test.go` (IA falsa: sem texto, sem chave, resposta inválida, blindagem) e
`web/src/features/processos/componentes/protocolo.test.tsx` (só grava na confirmação).

## Dados

Sem tabela nova e sem migration: só leitura (`processo.VerFicha`, `audiencia.Ver`, `audiencia.ListarTestemunhas`)
e o gasto no teto (spec 023).

## API

- `POST /v1/processos/{id}/insights-ia` → `InsightsDoProcesso` (sem corpo).
- `POST /v1/audiencias/{id}/preparo-ia` `{ modo: resumo|perguntas }` → `PreparoDaAudiencia`.
- `POST /v1/processos/protocolo-ia` `{ texto, nomeArquivo? }` → `ProtocoloLido` (parte B).
- 503 `IaSemResposta055` com o `motivo`. Rotas em `back/cmd/nm/rotas_ia_processo.go` (decisão 020).

## Agente integrado

- **Tipo:** Embedded AI Agent — a IA embutida na ficha e na aba, acionada pela pessoa.
- **Ferramentas (`x-agente`):** nenhuma (`x-agente: nao`): é rascunho para o advogado ler na tela; o agente de
  atendimento fala com o cliente e não deve repassar análise interna do processo.
- **Não pode:** gravar, criar tarefa, mudar etapa, mandar mensagem, citar jurisprudência.
- **Teste que prova:** `back/internal/processo/ia_assistente_test.go` e `back/internal/audiencia/ia_preparo_test.go`
  (IA falsa: motivos, blindagem, contexto sem dado pessoal da testemunha).

## Riscos

- Dado do processo vai ao provedor de IA (como na 034-C e na 035); CPF, telefone, e-mail e endereço da testemunha não vão.
- Custo: só no clique, com o teto da spec 023.

## Valor e medição

- **Que trabalho manual elimina:** ler a linha do tempo inteira para saber o que fazer, e montar o roteiro e as
  perguntas da audiência na mão.
- **Loop de valor:** processo parado ou audiência chegando → clicar → rascunho na tela → o advogado decide.
- **Hipótese:** com o rascunho pronto, o preparo da audiência sai mais rápido porque a leitura do caso já vem organizada.
- **Métrica principal:** análises e preparos pedidos por semana (log `ia do processo:` com custo, sem conteúdo).
- **Métricas de proteção:** gasto de IA do mês (spec 023); taxa de `resposta_invalida`.
- **Eventos:** nenhum novo; o log guarda tenant, tokens e custo.
- **Linha de base:** primeira medição. **Comparar em:** 14 dias de uso → manter, ajustar ou remover.
