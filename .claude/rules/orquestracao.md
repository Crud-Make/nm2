# Orquestração multiagente

O roteiro da entrega é a skill `entregar-feature`. O único gate é o supervisor (Thiago, 30/12/2026).

**Dois agentes e um supervisor** (Thiago, 30/12/2026: "vamos focar em 2 agents então e um supervisor porque tá tendo muita falha";
substitui o "sempre vários agentes" de 16/12): todo pedido de código segue esta ordem.

1. A sessão principal acha a causa, fecha a lista do que entra e divide em **no máximo duas partes**, sem arquivo em comum. O que
   aparecer no caminho vai para a próxima lista.
2. **Dois agentes** no máximo constroem ao mesmo tempo: em geral um no servidor (banco e back) e um na tela. Se as duas partes mexem no
   mesmo mecanismo, vai um agente só.
3. A sessão principal junta os branches, e o **`supervisor`**, que não escreveu nada, confere o conjunto.
4. Só com o "aprovado" dele há merge e publicação. Reprovou, volta ao agente da parte. **Reprovou duas vezes, para** e mostra ao Thiago.

Consultor só de leitura não conta como um dos dois. Exceção: ajuste de poucas linhas fora do Caco, que a sessão principal faz direto.
O hook `varios-agentes.sh` lembra disso a cada pedido.

Spec aprovada, a sessão principal vira **orquestradora**: analisa o que existe, fixa o **contrato** (`contrato/openapi.yaml`,
dela) e as **tabelas** (seção "Dados" da spec), e lança até dois destes na mesma mensagem, cada um no próprio worktree e branch:

| Agente | Responde por | Consulta antes de escrever |
|---|---|---|
| `agente-banco` | schema, migration, queries do sqlc, integridade e isolamento de tenant | `rules/banco.md`, `consultor-banco`, decisão 003 |
| `agente-back` | regra de negócio, rotas do contrato, jobs, testes do servidor | `rules/go.md`, `rules/api.md`, gopls, `consultor-go`, decisão 006 |
| `agente-front` | telas, estados, integração pelo cliente gerado do contrato | `rules/front.md`, `consultor-front`, decisão 005 |
| `supervisor` | confere o conjunto antes do merge; no Caco, mede e tenta derrubar com o modelo real | todas as regras, `caco-7` |

- Cada tarefa leva escopo, entregáveis e critério de conclusão explícitos no brief.
- Contrato compartilhado antes de um agente depender do outro; falso (mock) só na fronteira, sem mudar o contrato.
- Dois agentes nunca no mesmo arquivo; `contrato/openapi.yaml` e o CI ficam com um só. Rota nova vai num
  `api/cmd/nm/rotas_<modulo>.go` próprio; `main.go`, `sqlc.yaml` e o `contrato_test.go` do servidor só em `chore/nucleo-*` (decisão 020).
- Parte que passa de ~10 min vira duas, uma depois da outra se já houver dois agentes rodando.
- **Feature pequena** (Thiago, 27/11/2026: "a demora pra ver pronto"): até ~300 linhas e uma tabela, um só `agente-back` faz banco e back, e o front vai junto só se a tela for pequena.
- Feature que não toca uma camada não lança o agente dela. Meta em qualquer camada: `consultor-meta`. O que o nm-connect já
  resolvia: `consultor-nm-connect` (regra, não código). Onde mexer num domínio, de quem é a tabela e o que pode quebrar:
  `consultor-<domínio>` (atendimento, comercial, agentes, juridico, operacao, escritorio, plataforma; mapa em `docs/esqueleto/`).
- **Agentes se falam direto** (Thiago, 23/10: "nada de agente enfileirado"): logo depois de lançar, a orquestradora manda
  a cada um o id dos colegas (o nome não resolve no SendMessage) e quem avisa quem (banco → back com as queries; back → front com as rotas).
- A orquestradora integra e o `supervisor` confere; `agente-qa` e `revisor-brigador` só se o Thiago pedir.
- **Modelo por papel** (Thiago, 24/10: "usar o sonnet pra ler e opus pra codar"): consultores e `revisor-brigador`
  em `model: sonnet`; `agente-banco`, `agente-back`, `agente-front` e `supervisor` em `model: opus` (frontmatter de `.claude/agents/`).
- **Velocidade:** a orquestradora nunca fica parada; enquanto os agentes rodam, integra, revisa e lança a próxima parte.
  Verificação local só a do que mudou; a suíte do Go roda local (`scripts/testa-go.sh`, decisão 029). Nada de pesquisa que não muda a decisão.
- **Limite de 20 min** (Thiago, 01/11: "passou de 20 minutos pode cancelar"): agente, QA ou comando em segundo plano
  acima de 20 min é cancelado sem pedir ok; a orquestradora vê o porquê e relança menor.
- **Cada sessão isolada** (Thiago, 25/10: "toda sessão diferente tem que criar branch separada pra nenhuma conflitar"):
  toda sessão e todo agente começa num worktree e branch próprios (`git worktree add ../nm2-<assunto> -b <tipo>/<assunto> origin/main`),
  nunca no checkout principal nem no worktree de outra sessão. Remover, resetar ou dar `checkout` só no próprio worktree e
  branch, nunca `git worktree remove --force` ou `prune` em pasta alheia. Também não parar processo (API, front, Chrome) que
  outra sessão subiu: subir o seu em portas próprias.
