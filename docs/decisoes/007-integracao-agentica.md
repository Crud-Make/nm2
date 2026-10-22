# 007 — Integração agêntica

- **Status:** aprovada em 21/10/2026
- **Requisito (Thiago):** toda nova feature implementa hooks padronizados de integração com a arquitetura
  de agentes de IA (Agentic AI Architecture, AI Agent Orchestration, Multi-Agent System), quando aplicáveis,
  garantindo interoperabilidade, reutilização de funções, comunicação entre módulos e integração com o
  ecossistema de agentes. Nenhuma feature está concluída sem cumprir os contratos de integração.
- **Princípio:** o requisito só vale se a máquina conseguir conferir. Por isso ele mora no contrato
  (`contrato/openapi.yaml`), ao lado do Endpoint Inventory, e não num texto livre.

## O contrato: `x-agente` em toda rota

```yaml
/v1/conversas/{id}/atribuir:
  post:
    x-agente:
      ferramenta: atribuir_conversa      # nome que o agente chama
      autonomia: com-aprovacao           # sugerir · com-aprovacao · executar
      descricao: Passa a conversa para um atendente humano
      evento: conversa.atribuida.v1      # o que os outros agentes escutam
```

Rota que o agente não deve usar declara `x-agente: nao` e o motivo em `x-agente-motivo`. Silêncio não passa.

## O que cada princípio vira

| Princípio | No NM 2.0 | Quem cobra |
|---|---|---|
| Hooks padronizados | `x-agente` em toda rota | Teste do inventário: rota sem `x-agente` reprova o build |
| Reutilização de funções | A ferramenta do agente **é** o comando que a tela usa; nunca uma versão "só para a IA" | Registro de ferramentas gerado do contrato |
| Comunicação entre módulos | Comando que muda estado publica evento versionado ([001](001-comunicacao.md)) | Teste: `evento` declarado é publicado |
| Orquestração / multiagente | Agentes escutam eventos e chamam ferramentas dentro do nível de autonomia | Teste: `sugerir` só cria sugestão, não executa |
| Interoperabilidade | O mesmo registro exposto como servidor MCP para agentes de fora | Suplente |
| Feature concluída | Seção `## Integração agêntica` no PR que mexe em `api/` ou `contrato/` | `scripts/trava-pr.sh` (hook + CI) |

## Segurança que vem junto

- O agente passa pelas mesmas travas do atendente: sessão, tenant, papel, rate limit e idempotência. Sem porta dos fundos.
- A autonomia fica no contrato, versionada e revisada no PR: a autonomia progressiva vira um campo, não um `if` escondido.
- Toda chamada de ferramenta gera log de decisão (AGENTS.md, regra 11).

## Quando cada parte nasce

| Parte | Quando |
|---|---|
| Esta decisão, a seção no PR e a revisão do `revisor-brigador` | Agora |
| Teste do inventário exigindo `x-agente` | Etapa 1, com o primeiro endpoint (junto de `TestInventarioBateComRouter`) |
| Registro de ferramentas, testes de autonomia e de evento | Com o módulo `agente` |
| Servidor MCP | Quando um cliente pedir integração com agente de fora |

## Fora, de propósito

| Descartado | Por quê |
|---|---|
| Framework de orquestração multiagente agora | Não há módulo `agente` nem caso real; seria código para o futuro (AGENTS.md, regra 1) |
| Catálogo à parte, `event_log` próprio e mapa JSON (o pacote do nm-connect) | O contrato e os eventos da 001 já fazem esse papel; uma segunda lista fica desatualizada |
| Ferramenta exclusiva para a IA | Duplica regra e abre caminho sem as travas da tela |
