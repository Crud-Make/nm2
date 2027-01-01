# Orquestração multiagente

O roteiro da entrega é a skill `entregar-feature`. O único gate é o supervisor (Thiago, 30/12/2026).

**Um agente por mudança, dois no máximo, e um supervisor** (Thiago, 30/12/2026: "vamos focar em 2 agents então e um supervisor porque tá
tendo muita falha"; substitui o "sempre vários agentes" de 16/12).

Os seis passos e a prova de cada um estão no `AGENTS.md`, seção 1. Aqui, quem faz o quê:

1. **Procurar causa e pesquisar:** aqui sim, até quatro agentes ao mesmo tempo, porque só leem.
2. **Construir:** um agente por mudança, do começo ao fim. **Dois só quando é o servidor (banco e back) e a tela da mesma mudança,** sem
   arquivo em comum. Assunto diferente é outra mudança: espera a vez, em outra branch.
3. **Conferir:** o **`supervisor`**, que não escreveu nada. Só com o "aprovado" dele há merge e publicação. Reprovou, volta a quem
   construiu. **Reprovou duas vezes, para** e mostra ao Thiago.
4. **Publicar:** uma mudança por PR. Branch que junta assuntos diferentes não existe mais: em 30/12, o #801 levou 46 commits e 210 arquivos,
   e não dava para saber o que quebrou nem voltar só uma parte.

Exceção: ajuste de poucas linhas que não toca Caco, permissão nem dado de cliente, que a sessão principal faz direto. Por que não mais agentes: em código as partes dependem
umas das outras (https://www.anthropic.com/engineering/multi-agent-research-system).
O hook `varios-agentes.sh` lembra disso a cada pedido.

Spec aprovada, a sessão principal vira **orquestradora**: analisa o que existe, fixa o **contrato** (`contrato/openapi.yaml`,
dela) e as **tabelas** (seção "Dados" da spec), e lança um destes, ou o `agente-back` e o `agente-front` juntos,
cada um no próprio worktree e branch:

| Agente | Responde por | Consulta antes de escrever |
|---|---|---|
| `agente-banco` | mudança só de banco: schema, migration, queries do sqlc, integridade e isolamento de tenant | `rules/banco.md`, `consultor-banco`, decisão 003 |
| `agente-back` | o servidor inteiro: banco, regra de negócio, rotas do contrato, jobs e testes | `rules/go.md`, `rules/api.md`, `rules/banco.md`, gopls, `consultor-go`, decisão 006 |
| `agente-front` | telas, estados, integração pelo cliente gerado do contrato | `rules/front.md`, `consultor-front`, decisão 005 |
| `supervisor` | confere o conjunto antes do merge; no Caco, mede e tenta derrubar com o modelo real | todas as regras, `caco-7` |

- Cada tarefa leva escopo, entregáveis e critério de conclusão explícitos no brief.
- Contrato compartilhado antes de um agente depender do outro; falso (mock) só na fronteira, sem mudar o contrato.
- Dois agentes nunca no mesmo arquivo; `contrato/openapi.yaml` e o CI ficam com um só. Rota nova vai num
  `api/cmd/nm/rotas_<modulo>.go` próprio; `main.go`, `sqlc.yaml` e o `contrato_test.go` do servidor só em `chore/nucleo-*` (decisão 020).
- Mudança que passa de ~10 min de agente vira duas menores, uma depois da outra.
- Feature que não toca uma camada não lança o agente dela. Meta em qualquer camada: `consultor-meta`. O que o nm-connect já
  resolvia: `consultor-nm-connect` (regra, não código). Onde mexer num domínio, de quem é a tabela e o que pode quebrar:
  `consultor-<domínio>` (atendimento, comercial, agentes, juridico, operacao, escritorio, plataforma; mapa em `docs/esqueleto/`).
- **Agentes se falam direto** (Thiago, 23/10: "nada de agente enfileirado"): logo depois de lançar, a orquestradora manda
  a cada um o id dos colegas (o nome não resolve no SendMessage) e o back avisa o front quando as rotas estiverem prontas.
- A orquestradora integra e o `supervisor` confere; `agente-qa` e `revisor-brigador` só se o Thiago pedir.
- **Modelo por papel** (Thiago, 24/10: "usar o sonnet pra ler e opus pra codar"): consultores e `revisor-brigador`
  em `model: sonnet`; `agente-banco`, `agente-back`, `agente-front` e `supervisor` em `model: opus` (frontmatter de `.claude/agents/`).
- **Esforço do supervisor** (Thiago, 31/12/2026): máximo quando a mudança toca Caco, permissão ou dado de cliente; alto no resto. O arquivo dele
  já vem no máximo; no resto, a orquestradora lança com `effort: high`. Quem esquece gasta mais, não confere menos.
- **Uma lista por vez:** a próxima só começa com a atual conferida e publicada. Verificação local só a do que mudou; a suíte do Go roda
  local (`scripts/testa-go.sh`, decisão 029).
- **Limite de 20 min** (Thiago, 01/11: "passou de 20 minutos pode cancelar"): agente, QA ou comando em segundo plano
  acima de 20 min é cancelado sem pedir ok; a orquestradora vê o porquê e relança menor.
- **Cada sessão isolada** (Thiago, 25/10: "toda sessão diferente tem que criar branch separada pra nenhuma conflitar"):
  toda sessão e todo agente começa num worktree e branch próprios (`git worktree add ../nm2-<assunto> -b <tipo>/<assunto> origin/main`),
  nunca no checkout principal nem no worktree de outra sessão. Remover, resetar ou dar `checkout` só no próprio worktree e
  branch, nunca `git worktree remove --force` ou `prune` em pasta alheia. Também não parar processo (API, front, Chrome) que
  outra sessão subiu: subir o seu em portas próprias.
