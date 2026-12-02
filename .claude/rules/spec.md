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
- Enquanto o Thiago lê a spec, a orquestradora já deixa prontos contrato, tabelas, decisão nova e worktrees (sem código).
- **Migração do NM ONE** (Thiago, 01/11/2026): status `migração do NM ONE`, sem esperar o "aprovado"; os A DEFINIR seguem a
  proposta padrão e o que o NM ONE já faz; lançar os agentes assim que a spec estiver escrita (`gate-spec.sh` aceita).
- **Feature nova pedida pelo Thiago** (02/12/2026: "corte esse negócio aí de aprova"): não espera o "aprovado"; os A DEFINIR
  seguem a proposta padrão e a decisão que muda o comportamento vai dita no relatório, não como pergunta.
- Spec escrita: marcar `aprovada pelo Thiago (ordem de 02/12/2026)`, enviar o branch com o PR da spec aberto e lançar os agentes na hora
  (`gate-spec.sh <spec> <branch>`); o PR da spec mescla em paralelo.
