# O que falta para melhorar os agentes de IA (atualizado 05/11/2026)

Pergunta do Thiago (05/11): "sinto que a feature de agentes está incompleta". Reconferência do diagnóstico de
29/10/2026 contra a `main` em `6738d73a` (depois do PR #278): das 20 lacunas antigas, 11 já foram corrigidas, 1 ficou
obsoleta (020 foi substituída pela 029) e 8 continuam abertas, parciais, mais 3 lacunas novas notadas na reconferência.
Fonte: um `Explore` só leitura com `arquivo:linha` para cada veredito.

## O que já foi corrigido desde 29/10 (não é mais lacuna)

1 (prompt cita o material), 2 (veto de honorário usa a tabela), 3 (leitor recusado vira "a conferir"),
5 (papel desligado/teto não descarta mais, `JobSnooze` até religar), 7 ("nada bate" avisa a Central),
8 (avisos `ocr_indisponivel`/`conhecimento_sem_chave` têm destino), 10 (Testar não suja mais a métrica, `ensaio`),
11 (mapa de veto não duplica mais, fonte única em `textos-dos-atendimentos.ts`), 14 ("decisão" não vai mais ao
cliente, só sentença/acórdão), 16 (consulta à equipe, spec 021, implementada), 20 (follow-up pelo agente, spec 028,
implementada). 17 (agentes por área, spec 020) ficou **obsoleta**: substituída pela spec 029 (criar agentes), já
implementada.

## Recomendadas (maior impacto por menor custo primeiro)

1. **Fechador cancela calado.** `back/internal/agente/operador.go:96-98`: chave recusada, recusa da IA ou JSON
   inválido cancelam o job sem nenhum aviso na Central, e as 5 tentativas esgotadas por outro erro também não avisam
   (sem `ultimaTentativa`, diferente do padrão já usado em `leitor.go` e `aviso_cliente.go`). Minuta ou parecer que
   devia ser fechado nunca fecha e ninguém sabe. Alto impacto, pequena (generalizar o padrão que já existe).
2. **Bloqueio/opt-out nunca avisa a equipe.** `back/internal/agente/aviso_cliente.go:105-107`: contato bloqueado só
   loga e sai; a leitura nunca é marcada como avisada, fica pendente para sempre sem sinal na Central nem na ficha.
   Médio impacto, pequena.
3. **Ferramentas novas sem rótulo na aba Atendimentos.** `web/src/features/agente/textos-dos-atendimentos.ts:48-61`
   cobre só 4 arquivos de ferramenta; faltam `consultar_equipe`/`atualizar_consulta`/`fechar_consulta`,
   `trocar_de_agente`, `consultar_proxima_audiencia`/`marcar_item_preparo_audiencia`, `gerar_link_agendamento`,
   `cadastrar_candidato`/`agendar_entrevista`/`convidar_para_entrevista` — caem no nome técnico cru. O teste é
   hardcoded e não bate contra o registro real (`ferramentasConhecidas`, `ferramentas.go:145`), então uma ferramenta
   nova pode entrar sem rótulo e sem o teste pegar. Médio impacto (cara de robô na tela), pequena.
4. **Métricas prometidas sem tela.** Tempo até a 1ª resposta, acerto da base de conhecimento e veto por versão
   continuam só como dado gravado (`conhecimento/buscar.go:60-69`, `resumo_atendimentos.go:46-50`), sem agregação
   nem tela — não dá para provar o valor dos agentes para o escritório. Médio impacto, spec pequena a média.
5. **Modo assistido não existe.** A decisão 007 prevê `autonomia: sugerir`, mas nenhuma rota do contrato usa; é
   tudo `executar` ou `com-aprovacao`. Sem opção para o escritório que ainda não confia no agente sozinho. Médio
   impacto, spec nova (maior: fluxo de aprovação na tela).

## Todas as lacunas (abertas e parciais)

| # | Lacuna | Tipo | Evidência | Impacto | Custo |
|---|---|---|---|---|---|
| 1 | Fechador (Operador) cancela calado em erro | Falha sem tratamento | `agente/operador.go:96-98` | Alto | pequena |
| 2 | Bloqueio/opt-out não avisa a equipe nem marca lida | Falha sem tratamento | `agente/aviso_cliente.go:105-107` | Médio | pequena |
| 3 | Ferramentas novas sem rótulo + teste não bate com o registro real | Tela + processo | `agente/textos-dos-atendimentos.ts:48-61`, teste hardcoded vs. `ferramentas.go:145` | Médio | pequena |
| 4 | Link "Atendimentos" some no celular e recarrega (sem `Link` do router) | Tela | `caixa-de-entrada/.../cabecalho-da-conversa.tsx:71-81` | Baixo | pequena |
| 5 | Métricas (1ª resposta, acerto do conhecimento, veto por versão) sem tela | Valor e medição | `conhecimento/buscar.go:60-69`, `resumo_atendimentos.go:46-50`, `comparacao-de-versoes.tsx:1-18` | Médio | spec pequena/média |
| 6 | Testes faltando: rajada de 8s exata, limite de 10 passos, cenário 17 (vários processos) | Sem teste | `agente/turno.go:25-26`, `turno_laco.go:62`, `turno_processos_test.go` | Baixo a médio (regressão) | pequena |
| 7 | Modo assistido (autonomia `sugerir`, decisão 007) nunca usado | Ideia / fora do escopo da 018 | `decisoes/007-integracao-agentica.md:18,32`, nenhum uso em `contrato/openapi.yaml` nem `agente/` | Médio | spec nova (grande) |
| 8 | Travessão longo não é limpo antes de enviar ao cliente | Cara de IA | nada em `agente/turno_responder.go` nem `instrucoes/*.md` | Baixo | pequena |

## Obsoleta (não é mais lacuna)

Agentes por área (spec 020) — substituída pela spec 029 (criar agentes), já implementada e mesclada.
