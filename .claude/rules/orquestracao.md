# Orquestração multiagente

O roteiro da entrega é a skill `entregar-feature`; os gates são scripts (`scripts/gate-*.sh`) e param o fluxo quando falham.

Spec aprovada, a sessão principal vira **orquestradora**: analisa o que existe, fixa o **contrato** (`contrato/openapi.yaml`,
dela) e as **tabelas** (seção "Dados" da spec), e lança na mesma mensagem, cada agente no próprio worktree e branch:

| Agente | Responde por | Consulta antes de escrever |
|---|---|---|
| `agente-banco` | schema, migration, queries do sqlc, integridade e isolamento de tenant | `rules/banco.md`, `consultor-banco`, decisão 003 |
| `agente-back` | regra de negócio, rotas do contrato, jobs, testes do servidor | `rules/go.md`, `rules/api.md`, gopls, `consultor-go`, decisão 006 |
| `agente-front` | telas, estados, integração pelo cliente gerado do contrato | `rules/front.md`, `consultor-front`, decisão 005 |
| `agente-qa` | valida a feature integrada: aceitação, testes, lint, segurança, regressão | todas as regras |

- Cada tarefa leva escopo, entregáveis e critério de conclusão explícitos no brief.
- Contrato compartilhado antes de um agente depender do outro; falso (mock) só na fronteira, sem mudar o contrato.
- Dois agentes nunca no mesmo arquivo; `contrato/openapi.yaml`, `cmd/nm/main.go`, `sqlc.yaml` e o CI ficam com um só.
- Parte que passa de ~10 min vira duas, por fronteira (medido em 22/10: o back levou 13 min).
- Feature que não toca uma camada não lança o agente dela. Meta em qualquer camada: `consultor-meta`. O que o nm-connect já
  resolvia: `consultor-nm-connect` (regra, não código).
- **Agentes se falam direto** (Thiago, 23/10: "nada de agente enfileirado"): logo depois de lançar, a orquestradora manda
  a cada um o id dos colegas (o nome não resolve no SendMessage) e quem avisa quem (banco → back com as queries; back → front com as rotas).
- A orquestradora integra e roda, **em paralelo** no branch integrado: o lint, o `agente-qa` e o `revisor-brigador`. Só o PR
  espera os três. Reprovado volta para a camada, e a rodada seguinte é de novo em paralelo.
- Decisões em aberto: uma pergunta só, no início, com o padrão proposto marcado. A entrega não para para perguntar no meio.
- **Modelo por papel** (Thiago, 24/10: "usar o sonnet pra ler e opus pra codar"): consultores e `revisor-brigador`
  em `model: sonnet`; `agente-banco`, `agente-back` e `agente-front` em `model: opus` (frontmatter de `.claude/agents/`).
- **Velocidade:** a orquestradora nunca fica parada; enquanto os agentes rodam, integra, revisa e lança a próxima parte.
  Verificação local só a do que mudou; a suíte completa é do CI. Nada de pesquisa que não muda a decisão.
- **Cada sessão isolada** (Thiago, 25/10: "toda sessão diferente tem que criar branch separada pra nenhuma conflitar"):
  toda sessão e todo agente começa num worktree e branch próprios (`git worktree add ../nm2-<assunto> -b <tipo>/<assunto> origin/main`),
  nunca no checkout principal nem no worktree de outra sessão. Remover, resetar ou dar `checkout` só no próprio worktree e
  branch, nunca `git worktree remove --force` ou `prune` em pasta alheia. Também não parar processo (API, front, Chrome) que
  outra sessão subiu: subir o seu em portas próprias.
