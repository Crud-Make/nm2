# NNN — <nome da feature>

Copie este arquivo para `docs/specs/NNN-<nome>.md` antes de escrever código.

- **Status:** rascunho

## Definição do dono

Respostas do Thiago, com as palavras dele. O que ele não definiu fica `A DEFINIR`.

- **Quem usa:**
- **Por quê:**
- **A ideia:**
- **O que a pessoa vê:**

## Problema

Quem sofre, com o quê, e como se sabe que dói (número, relato, conversa).

## Comportamento esperado

Um cenário por regra. Cada cenário vira um teste.

- **Dado** <estado>, **quando** <ação>, **então** <resultado>.

## Fora do escopo

O que esta feature não faz, mesmo que pareça óbvio.

## Onde mora

Preenchido antes de lançar os agentes (skill `entregar-feature`, passos 1 e 2).

- **Já existe e será reusado:** (função, tabela, peça de tela, com `arquivo:linha` ou a ferramenta do MCP que mostrou)
- **Módulo do Go e feature do front:** (skills `arquitetura` e `arquitetura-front`; se passar do limite, o subpacote ou a pasta nova)

## Dados

Tabelas novas ou alteradas, com o módulo dono e os índices (começando por `tenant_id`).
Pontos de idempotência e de corrida, e como cada um é garantido (decisão 003).

## API

Endpoints com `x-auth`, `x-papel`, `x-tenant`, `x-limites` e `x-externos`.

## Agente integrado

Tipo (`rules/produto.md`: Agentic Feature, AI-Powered Feature, Agent-Based Feature, Agentic Workflow, Multi-Agent
Feature ou Embedded AI Agent); o que o agente faz, as ferramentas `x-agente` que ganha, o que **não** pode fazer e o
teste que prova. Sem agente: o motivo, para o Thiago aprovar.

## Riscos

O que pode quebrar, quem é afetado e como volta atrás.

## Valor e medição

Skill `engenharia-de-engajamento`. Padrão proposto pela orquestradora; o Thiago muda se quiser.
Feature sem tela: só o resultado que o usuário percebe e a métrica dele; o resto "não se aplica".

- **Loop de valor:** necessidade → próxima ação → executar → resultado visível → contexto preservado.
- **Hipótese:** se fizermos X, Y melhora porque Z.
- **Métrica principal:**
- **Métricas de proteção:**
- **Eventos (com propósito, sem dado pessoal):**
- **Linha de base:** (ou "primeira medição")
- **Comparar em:** (ex.: 7 dias de uso) → manter, ajustar ou remover.

## Como medir

A métrica ou o eval que mostra que funcionou em produção.
