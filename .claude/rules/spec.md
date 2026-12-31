# Spec e critérios de aceitação

Antes de implementar, a spec (`docs/specs/NNN-*.md`, modelo `_modelo.md`) responde:
objetivo e escopo; entradas, saídas e contratos; critérios de aceitação verificáveis (Dado/quando/então, cada um vira teste);
cenários de sucesso e de falha; dependências e integrações externas.

Cenários de falha, quando se aplicam (padrão proposto numa linha cada, o Thiago muda se quiser):
primeira execução; serviço fora do ar ou timeout; credencial expirada ou inválida; repetição e idempotência;
dado inválido ou incompleto; falha parcial e recuperação.

- **Antes de escrever, o `consultor-nm-connect`:** se o nm-connect já tinha a feature, as regras, os casos de borda e as
  pegadinhas dele entram na spec como padrão proposto, com `arquivo:linha` (Thiago, 23/10: "não criar do zero").
- Não inventar cenário só para cumprir a lista; registrar a ambiguidade que muda o comportamento.
- O Thiago define a lógica (quem usa, por quê, a ideia, o que vê); detalhe técnico vira padrão proposto.
- Antes de lançar os agentes, a orquestradora deixa prontos contrato, tabelas, decisão nova e worktrees.
- **Nada pedido pelo Thiago espera o "aprovado"** (`AGENTS.md`, princípio 2). O status sai `migração do NM ONE` ou
  `aprovada pelo Thiago (ordem de 02/12/2026)`; a decisão que muda o comportamento vai dita no relatório, não como pergunta.
- Spec escrita: enviar o branch com o PR dela aberto e lançar os agentes na hora; o PR da spec mescla em paralelo (é a única
  parte da mudança que vai em PR separado).
