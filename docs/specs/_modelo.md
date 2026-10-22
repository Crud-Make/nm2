# NNN — <nome da feature>

Copie este arquivo para `docs/specs/NNN-<nome>.md` antes de escrever código. A spec vai no mesmo PR do teste.

## Problema

Quem sofre, com o quê, e como se sabe que dói (número, relato, conversa).

## Comportamento esperado

Um cenário por regra. Cada cenário vira um teste.

- **Dado** <estado>, **quando** <ação>, **então** <resultado>.

## Fora do escopo

O que esta feature não faz, mesmo que pareça óbvio.

## Dados

Tabelas novas ou alteradas, com o módulo dono e os índices (começando por `tenant_id`).
Pontos de idempotência e de corrida, e como cada um é garantido (decisão 003).

## API

Endpoints com `x-auth`, `x-papel`, `x-tenant`, `x-limites` e `x-externos`.

## Riscos

O que pode quebrar, quem é afetado e como volta atrás.

## Como medir

A métrica ou o eval que mostra que funcionou em produção.
