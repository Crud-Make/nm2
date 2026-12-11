# 064 — Ensinar o Dr. Carlos conversando

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026: "isso não existia, vai existir agora... pode criar").

## Definição do dono

- **Quem usa:** o Dr. (admin do escritório).
- **Por quê:** Thiago, 02/12/2026: "eu quero um lugar pro Dr. conversar e ela aprender".
- **A ideia:** o Dr. conversa com o Agente da equipe (texto ou voz, spec 063) e ensina como o Dr. Carlos deve
  atender ("não fala assim", "consulta custa X"); o que ele ensina vira ajuste no manual do Dr. Carlos (identidade do
  escritório, spec 062), que passa a valer para o atendimento.
- **O que a pessoa vê:** a conversa "Agente da equipe"; o agente mostra o cartão com o que muda no manual e o Dr. confirma.

## Comportamento esperado

1. **Dado** um admin pedindo para ensinar, corrigir ou acrescentar algo no jeito de atender, **quando** o agente
   entende, **então** ele lê o manual publicado e propõe trocas de trechos e/ou texto a acrescentar; o cartão mostra o
   resumo do que muda. Nada grava antes do "Confirmar" (botão ou "confirma" na voz).
2. **Dado** o "Confirmar", **então** publica uma versão nova do manual (histórico e restaurar da 062 continuam valendo).
3. **Dado** quem não é admin, **então** sem cartão: o agente diz que só quem administra o escritório ensina o atendimento.
4. **Dado** o manual mudou entre a proposta e o aceite, **então** não publica e pede para ensinar de novo.
5. Trecho a trocar que não aparece exatamente uma vez no manual: o agente não propõe e pede outra forma.

## Dados

- Sem tabela nova. `pedidos_agente_interno.dominio` ganha `ensino` (migration 0154). Proposta usa `tipo = ensino.ajustar_manual`.

## API

- Nenhuma rota nova: usa a conversa e o aceite da 057/063 e o publicar da identidade (062) por dentro.

## Agente integrado

- **Tipo:** Embedded AI Agent (no Agente da equipe).
- **Ferramentas:** `propor_ajuste_do_manual` (`com-aprovacao`).
- **Não pode:** publicar sem o aceite; ensinar sem ser admin; apagar o manual.
- **Teste que prova:** proposta não publica; aceite publica versão nova; não-admin não gera cartão; manual mudado não publica.

## Riscos

- Ensinar errado: cada ajuste é versão nova; restaurar a anterior na tela da identidade (062).

## Também na tela do Agente

- Thiago, 09/12/2026 ("coloca na tela do agente também"): aba **Ensinar** em `/agente` abre a mesma conversa do
  Agente da equipe; mesmo cartão, mesmo "Confirmar". Sem rota nova.
