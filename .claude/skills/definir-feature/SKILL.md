---
name: definir-feature
description: Use ANTES de qualquer feature, tela ou fluxo novo do NM 2.0, e sempre que for preciso decidir o que o produto faz, para quem ou por quê. Pergunta ao Thiago (dono) quem usa, o porquê, a ideia e o que a pessoa vê, e grava a definição na spec. Nada de deduzir. Acione com "nova feature", "nova tela", "definir feature", "/definir-feature".
---

# Definir feature (nada de dedução)

O produto é do Thiago. A IA não decide sozinha o que uma feature é, para quem serve nem como a tela parece.
Código de feature só começa com a spec marcada **aprovada pelo Thiago** (a trava do PR cobra).

## Passos

1. **Ler o que já existe:** `docs/produto/features.md`, a spec da feature em `docs/specs/` (se houver) e o
   `AGENTS.md`. Não repetir pergunta que já tem resposta escrita pelo Thiago.
2. **Perguntar numa rodada só** (AskUserQuestion, até 4 perguntas, com opções concretas e uma recomendada):
   - **Quem usa:** dono do escritório, atendente, os dois, o cliente final?
   - **Por quê:** que problema resolve hoje, e como a pessoa faz isso sem o sistema?
   - **A ideia:** o que a feature faz, em uma frase dele.
   - **O que a pessoa vê:** a primeira tela ou o resultado; se ele tiver referência (print, sistema, concorrente), pedir.
3. **Registrar as respostas com as palavras dele** na seção "Definição do dono" da spec (modelo em
   `docs/specs/_modelo.md`). O que ele não respondeu fica `A DEFINIR`, nunca preenchido por suposição.
4. **Mostrar o resumo** (5 linhas no máximo) e perguntar se está certo.
5. **Status:** só com o "aprovado" explícito dele a linha vira
   `- **Status:** aprovada pelo Thiago em DD/MM/AAAA`. Antes disso fica `- **Status:** rascunho`.
6. **Valor e medição:** feature com tela ou fluxo de uso passa pela skill `engenharia-de-engajamento`; a orquestradora
   preenche a seção "Valor e medição" da spec como padrão proposto (problema, hipótese, métrica principal e de
   proteção, eventos), sem pergunta técnica para o Thiago.
7. **Antes de lançar os agentes**, a orquestradora completa na spec os casos de falha óbvios da integração
   (primeira execução, serviço externo fora do ar, credencial ou cursor vencido, repetição), como padrão proposto
   numa linha cada: caso que só aparece no QA custa uma volta inteira de agente.
8. **Aprovada, já começa:** a sessão principal fixa contrato e tabelas e lança `agente-banco`, `agente-back` e
   `agente-front` em paralelo, como manda `.claude/rules/orquestracao.md`.

## Proibido

- Escolher sozinho a primeira tela, o público, o layout ou o fluxo e apresentar como fato.
- Começar código de feature com spec em rascunho.
- Usar "o mercado faz assim" ou "o nm-connect tinha" como motivo final: isso entra como sugestão para ele decidir.
