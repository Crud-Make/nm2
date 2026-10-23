# Spec e critérios de aceitação

Antes de implementar, a spec (`docs/specs/NNN-*.md`, modelo `_modelo.md`) responde:
objetivo e escopo; entradas, saídas e contratos; critérios de aceitação verificáveis (Dado/quando/então, cada um vira teste);
cenários de sucesso e de falha; dependências e integrações externas.

Cenários de falha, quando se aplicam (padrão proposto numa linha cada, o Thiago muda se quiser):
primeira execução; serviço fora do ar ou timeout; credencial expirada ou inválida; repetição e idempotência;
dado inválido ou incompleto; falha parcial e recuperação.

- Não inventar cenário só para cumprir a lista; registrar a ambiguidade que muda o comportamento.
- O Thiago define a lógica (quem usa, por quê, a ideia, o que vê); detalhe técnico vira padrão proposto.
- Marcar `aprovada pelo Thiago` e conferir que esse commit está na `main` **antes** de lançar os agentes.
