# O que falta para melhorar os agentes de IA (29/10/2026)

Pergunta do Thiago (29/10): "o que já temos pronto, o que podemos melhorar nos agentes de IA?".
Cruzamento das specs 018, 020, 021, 022, 023, 024 e 026 (partes D a F) com a `main` em `e976be0` (depois do PR #138).
Fonte: dois `Explore` só leitura e conferência direta; o nm-connect já foi estudado em `agentes.md` (25/10), não repetido.
Caminhos: `A` = `api/internal/agente/`, `P` = `api/internal/processo/`, `C` = `api/internal/conhecimento/`.

## O que já está pronto

| Spec | O que faz | Cenários com código e teste |
|---|---|---|
| 018 Atendimento + Operador | Responde pelo WhatsApp/Instagram, agrupa rajada, vetos, passa à equipe, tela Agente com versões e Testar | 24 de 33 (os 9 restantes são parciais, nenhum ausente) |
| 022 Base de conhecimento | Material do escritório indexado (pgvector) e consultado pelo agente | 13 de 19 |
| 023 Teto de gasto | Gasto do mês, aviso em 80% e no teto, passa à equipe no teto | 10 de 12 |
| 024 Atendimentos | Lista e detalhe dos turnos, resumo de 30 dias, comparar versões | 12 de 13 |
| 026 D, E, F | Consulta do processo pelo WhatsApp com CPF, Leitor das movimentações, Aviso ao cliente | 22 de 30 |
| 020 Agentes por área | — | **nada implementado** (spec aprovada em 25/10) |
| 021 Consulta à equipe | — | **nada implementado** (spec aprovada em 25/10) |

Do estudo de 25/10 (parte 3), já feitas: base de conhecimento, ver por que o agente disse aquilo (024), teto (023).
Faltam: modo assistido e tirar o travessão longo antes de enviar.

## Recomendadas (maior impacto por menor custo primeiro)

1. **O agente não sabe que tem a base de conhecimento.** As regras da plataforma mandam usar "só o que está nas
   instruções, na conversa, no resumo e nas notas" (`A/instrucoes/plataforma.md:8-9`) e nem elas nem o nicho citam o
   material; a ferramenta existe (`A/conhecimento.go:36`), mas o texto empurra o modelo a não usá-la. O veto de
   honorários "fora da tabela" não recebe a tabela (`A/vetos_classificador.go:52-54`). Pequena.
2. **Nenhum trabalho perdido calado.** Leitor, Aviso e Fechador abandonam o job sem aviso na Central: IA recusou o
   conteúdo (`A/leitor.go:71`, `A/operador.go:97`), tentativas esgotadas (`A/leitor.go:74`, `A/aviso_cliente.go:107`,
   `A/operador.go:92`; não há `ErrorHandler` do River em `api/cmd/nm/fila.go:45`), papel desligado ou no teto descarta a
   movimentação para sempre (`A/leitor.go:56`, `A/aviso_cliente.go:51`). Resultado: movimentação nunca lida, cliente
   nunca avisado, ninguém sabe. Pequena a média (um aviso por tipo + "a conferir" quando o Leitor não lê).
3. **Avisos e tela com ponta solta.** `ocr_indisponivel` e `conhecimento_sem_chave` sem destino: o admin vê "Sem
   permissão" (`api/internal/aviso/destino.go:23-58`); a aba Atendimentos mostra `confirmar_cpf` e
   `consultar_processos` com o código cru (`web/src/features/agente/textos-dos-atendimentos.ts:25-31`); o Testar grava
   consulta de conhecimento como se fosse atendimento real e suja a métrica (`A/conhecimento.go:58-75` sem `e.ensaio`).
   Pequena (`feature-pequena`).
4. **Consulta à equipe (spec 021, aprovada):** o agente tira a dúvida com a equipe sem largar o cliente, em vez de
   passar a conversa ou prometer "vou verificar". Entrega grande (tabelas, ferramenta, tela).
5. **Agentes por área (spec 020, aprovada):** Trabalhista, Família, Previdenciário com instruções próprias e roteador.
   Entrega grande; o ganho depende de quantas áreas o escritório atende de fato (A DEFINIR).

## Todas as lacunas

| # | Lacuna | Tipo | Evidência | Impacto | Custo |
|---|---|---|---|---|---|
| 1 | Prompt não cita a base de conhecimento | Não cumpre a spec (022, 13) | `A/instrucoes/plataforma.md:8-9`; nicho sem menção | Alto: o material do escritório pode não ser usado | pequena |
| 2 | Veto de honorários sem a tabela | Não cumpre a spec (018, 19) | `A/vetos_classificador.go:52-54`, prompt linha 17 | Médio: promessa de valor depende do palpite do modelo | pequena |
| 3 | Leitor: IA recusou → sem leitura e sem "a conferir" | Falha sem tratamento | `A/leitor.go:71-72` | Alto: movimentação some | pequena |
| 4 | Jobs esgotados sem aviso (Leitor, Aviso, Fechador) | Falha sem tratamento | `api/cmd/nm/fila.go:45`, `A/leitor.go:74`, `A/aviso_cliente.go:107`, `A/operador.go:92-98` | Alto | pequena a média |
| 5 | Papel desligado/no teto descarta para sempre | Falha sem tratamento | `A/leitor.go:56-58`, `A/aviso_cliente.go:51-54` | Alto: ligar depois não recupera | média (reler pendentes ao ligar) |
| 6 | Aviso bloqueado/opt-out silencioso | Falha sem tratamento | `A/aviso_cliente.go:89-91` | Baixo (cenário 35 diz não enviar; falta só a equipe saber) | pequena |
| 7 | 29a "nada bate" sem aviso na Central | Não cumpre a spec (026, 29a) | `A/leitor_cliente.go:35-36` | Médio | pequena (perguntado ao Thiago em 29/10) |
| 8 | Avisos sem destino | Tela | `api/internal/aviso/destino.go:23-58` | Médio | pequena |
| 9 | Nomes das ferramentas novas crus na aba Atendimentos | Tela | `web/src/features/agente/textos-dos-atendimentos.ts:25-31` | Baixo | pequena |
| 10 | Testar suja a métrica do conhecimento | Não cumpre a spec (022, 17) | `A/conhecimento.go:58-75` | Baixo | pequena |
| 11 | Mapa de vetos duplicado no front | Manutenção | `painel-de-teste.tsx:11-18`, `textos-dos-atendimentos.ts:19-26` | Baixo | pequena |
| 12 | Link "Atendimentos" some no celular e recarrega a página | Tela | `cabecalho-da-conversa.tsx:62-68` | Baixo | pequena |
| 13 | Métricas prometidas só como log, sem consulta nem tela | Valor e medição | eventos em `A/turno_fechar.go:97`, `C/buscar.go:66`, `A/consumo.go:177`; 0 testes | Médio: não dá para provar o valor (1ª resposta, acerto, veto por versão) | spec nova |
| 14 | "Decisão de mérito" (tipo `decisao`) vai ao cliente | Desvio registrado (026, 32) | `P/leitura.go:122` só `sentenca`, `acordao` | Médio: tutela ou julgamento parcial chega pelo robô | A DEFINIR com o Thiago |
| 15 | Testes faltando: rajada de 8 s, cortes do contexto, digitando, opt-out sem turno, 10 passos, 17/20/22/36 da 026 | Sem teste | relatório dos Explore | Baixo a médio (regressão) | pequena |
| 16 | Consulta à equipe | Spec aprovada não feita (021) | grep sem resultado | Alto | entrega grande |
| 17 | Agentes por área | Spec aprovada não feita (020) | `api/migrations/0050:9` sem papel `area` | A DEFINIR | entrega grande |
| 18 | Modo assistido (autonomia `sugerir`, decisão 007) | Ideia (estudo 25/10, item 27) | fora do escopo da 018 | Médio: escritório que ainda não confia | spec nova |
| 19 | Tirar o travessão longo antes de enviar | Ideia (estudo 25/10, item 70) | nada em `A/` | Baixo a médio (cara de IA) | pequena |
| 20 | Follow-up pelo agente | Ideia (estudo 25/10, item 26; `rules/produto.md`) | fora do escopo da 018 | Alto (zero trabalho manual de follow-up) | spec nova |
