# Estudo: radar de risco no nm-connect (24/10/2026)

Processo (Thiago, 23/10): estudar a feature, o `consultor-nm-connect` mapeia o que dá para reciclar, o Thiago escolhe.
Caminhos relativos ao `Crud-Make/nm-connect` (HEAD 7279c7a).

**O que é:** a tela e o job que acham o negócio aberto que esfriou sem resposta e o separam em crítico, em risco e
"em voo" (a IA já agendou retorno). A regra é "nenhuma demanda sem próximo passo" (`docs/doctrine/sistema-vivo.md`).
Não chama a Meta: a retomada sai pelo motor de follow-up (`lib/followup/engine.ts:99-111`, janela de 24 h e template).

**No NM 2.0 hoje:** não há funil (feature 6 em `docs/produto/features.md:20`), follow-up nem demanda; a spec 013
deixa follow-up para a fase 2 (`docs/specs/013-central-de-avisos.md:69`). Quase tudo depende do funil.

**Conflito com `rules/produto.md`:** no nm-connect o humano aceita ou recusa a retomada e clica "Assumir". Aqui a
retomada deveria ser do agente e a tela só supervisiona. Quem decide: A DEFINIR (Thiago).

## Recomendadas

1. Classificação do risco com janela por etapa (#4, #5)
2. Observador de travessia em job, com relógio do silêncio (#12, #13, #14, #15)
3. Proteção da agenda: compromisso marcado não esfria (#6)
4. Retomada automática pelo agente, com prazo (#17, #18, #19, refeitos sem o aceite humano)
5. Tela do radar só de supervisão, compartilhada com a ferramenta da IA (#1, #7, #21)

## Funções

| # | Função | Onde | O que faz | Para o escritório | Melhor no NM 2.0 | Reciclar |
|---|---|---|---|---|---|---|
| 1 | Tela Radar | `app/app/radar/page.tsx:1-34`, `RiskRadarList.tsx:57-216` | Contagens por faixa e lista dos parados | Cliente esquecido sem resposta fica visível | Só supervisão; vazio só com as 3 listas vazias (`:71-78`) | depois do funil |
| 2 | Linha do lead e "Assumir" | `RiskRadarList.tsx:218-312` | Dono, tempo parado, próximo retorno; humano assume | Evita dois resgatarem o mesmo cliente | Assumir já existe na caixa (spec 003/010); não duplicar | não: já está na caixa |
| 3 | Link da demanda sem próximo passo | `RiskRadarList.tsx:49-55` | Abre a conversa vigente ou a ficha | Um clique até o caso | Barato junto com a tela | sim, barato |
| 4 | Classificação do risco | `lib/leads/risk-radar.ts:70-108` | Regra pura: em voo, crítico, em dia, em risco; mais frio primeiro | Prioriza quem está mais perto de desistir | Regra no servidor, testada por tabela | depois do funil |
| 5 | Janela por etapa | `risk-radar.ts:15-60`, `stages/route.ts:41` | 24 h padrão, crítico = 3×; editável por etapa | "2 dias" é normal em contrato, abandono em consulta | Janela obrigatória no tipo; valor por etapa A DEFINIR | depois do funil |
| 6 | Proteção da agenda | `lib/agenda/protecao-followup.ts:26-114` | Compromisso vivo não esfria; passou sem desfecho vira crítico | Não cobra cliente que já tem reunião marcada | Usa a agenda da spec 006; falha de leitura adia, não cobra | depois do funil |
| 7 | Montagem do radar | `lib/leads/radar-de-risco.ts:143-553` | Junta as listas, teto de 500, ignora funil arquivado | — | Uma query SQL com tenant; os lotes de 100 eram limite do PostgREST | depois do funil |
| 8 | GET `/leads/at-risk` | `app/api/v1/leads/at-risk/route.ts:26-62` | Lista paginada, `limit` e `min_hours` | — | Rota no contrato com `x-agente` | depois do funil |
| 9 | Demanda aberta sem próximo passo | `radar-de-risco.ts:185-310` | Lista de demandas sem próximo passo, meta zero | Caso aberto que ninguém está tocando | A IA preenche o próximo passo pela conversa | depois de demanda (não existe) |
| 10 | Proposta vencida sem retomada | `radar-de-risco.ts:313-350` | Proposta comercial vencida e sem nova | A DEFINIR (escritório usa proposta?) | — | depois de propostas |
| 11 | Proposta esperando revisão | `radar-de-risco.ts:353-395` | Rascunho da IA que ninguém conferiu | A DEFINIR | Vira aviso da central (spec 013) | depois de propostas |
| 12 | Observador `risk-watcher` | `cron/risk-watcher/route.ts:49-142`, `risk-worker.ts:82-208` | A cada 15 min grava a troca de faixa e a linha "esfriou"/"reativou" | Risco aparece sem alguém abrir a tela | Job do River; uma linha ruim custa uma linha, não o tenant | depois do funil |
| 13 | Relógio do silêncio | migration 0079 | Só interação real conta como atividade (lista positiva) | Evita "esfriou" zerar o próprio relógio para sempre | Mesma regra na query | junto do #12 |
| 14 | `since` nunca no futuro | `lib/leads/risk-since.ts:23-60` | Grava quando o limiar foi cruzado | Evita o observador cair | Constraint + teste | junto do #12 |
| 15 | Um relógio só | `risk-seed.ts:29-60`, migration 0081 | `detected_at` vem do `now()` do banco | Evita abortar o worker por deriva | Mesmo padrão | junto do #12 |
| 16 | Semente do acervo | `lib/leads/risk-seed.ts` | Estado inicial dos já frios sem atividade falsa | — | Só existia pelo legado | não: legado |
| 17 | Proposta de reativação | `lib/leads/reactivation.ts:42-98` | Ao esfriar, propõe retomada com prazo; uma pendente por lead | Ninguém precisa lembrar de cobrar | O agente retoma sozinho; humano só vê | depois de follow-up |
| 18 | Vencimento da proposta | `reactivation.ts:127-215` | Vence, registra e abre um aviso agregado | Inação do time vira aviso, não some | Aviso na central (spec 013) | depois de follow-up |
| 19 | Decisão aceitar/recusar | `leads/[id]/reactivation/route.ts:42-209` | Humano aceita (agenda envio) ou recusa; 409 se venceu | — | Contraria o zero trabalho manual se for obrigatória | A DEFINIR (Thiago) |
| 20 | GET `/leads/reactivations` | `leads/reactivations/route.ts:31-50` | Lista as pendentes por prazo | — | Some se a decisão for do agente | depende do #19 |
| 21 | Ferramentas da IA | `lib/mcp/tools/retencao.ts:113-629` | Ler o radar, propor retomada, agendar e cancelar follow-up | O agente cuida do parado sozinho | `x-agente` (decisão 007) nas mesmas rotas | depois de follow-up |
