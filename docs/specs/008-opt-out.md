# 008 — Opt-out ("pare de me mandar")

- **Status:** aprovada pelo Thiago em 23/10/2026 ("aprovo as specs 008 e 009")

## Definição do dono

- **A ideia** (mapa do produto, `docs/produto/features.md`, linha 10): "'Pare de me mandar' respeitado, pela intenção
  e não pela palavra".
- **Base** (Thiago, 23/10/2026): "pega o nm-connect como base nas funções pra não criar do zero". As regras abaixo vêm de
  `Crud-Make/nm-connect` (`lib/opt-out/deteccao.ts`, `lib/channels/pos-entrada.ts`), como padrão proposto.
- **Por quê:** padrão proposto. Mandar mensagem a quem pediu para parar arrisca o número na Meta e fere a OAB;
  bloquear quem não pediu ("tem como parar a dor?") perde o cliente.

## Comportamento esperado

**Detectar (na entrada, antes da IA)**

1. **Pedido claro bloqueia.** A mensagem inteira é uma palavra de saída (stop, parar, pare, sair, cancelar, descadastrar,
   remover, unsubscribe, baja, salir) ou um verbo de parar com um objeto de comunicação ("parar de me mandar", "sair da
   lista", "me tira da lista", "não me liga mais"): o contato fica **bloqueado** com o motivo `pediu_para_parar`.
   a. **Toque em botão conta como texto** (revisão de 28/12/2026): o rótulo do botão do template, do botão de resposta e
      do item de lista passa pela mesma regra e aparece na prévia da caixa. A mensagem inteira "Parar promoções" e
      variações (ofertas, publicidade, propaganda, marketing, mensagens promocionais, "stop promotions", "detener
      promociones") bloqueia; frase sobre promoção de alguém, não.
2. **Frase parecida não bloqueia.** "tem como parar a dor?", "posso sair antes das 15h?", "lista de espera", "parar de
   mandar o pedido", "o convênio não me recebe mais": não bloqueia (nm-connect: 0 falsos positivos em 79 frases).
3. **Pedido provável só pausa.** "me deixa em paz", "chega": a IA para de responder e passa ao humano com o motivo
   "cliente pode ter pedido para parar", sem bloquear.
4. **Corpus de teste.** As frases do `tests/unit/opt-out-deteccao.test.ts` do nm-connect (33 pedidos reais e as 79 que
   não são) viram o teste do NM 2.0, com o mesmo resultado: 33 de 33 e 0 falsos positivos.

**Efeito**

5. **Nada automático sai para bloqueado:** IA, follow-up e lembrete conferem o bloqueio na hora de enviar, não antes.
6. **Humano pode enviar com confirmação:** a caixa de mensagem mostra "Este cliente pediu para não receber mensagens" e
   o envio pede confirmar; fica registrado quem enviou mesmo assim.
7. **Desbloquear só por pessoa:** o admin desbloqueia na ficha, com registro; o cliente que volta a escrever não
   desbloqueia sozinho.
8. **Repetido:** cada pedido gera um registro (auditoria), mesmo já bloqueado.
9. **Outro tenant:** desbloquear ou ver bloqueio de contato de outro escritório responde `404`.

## Fora do escopo

- Campanha em massa (fora do produto). Fechar negócio no funil como perdido (o funil ainda não existe; entra com ele).

## Dados

Padrão proposto (dono: `contato`): `contatos.bloqueado_em timestamptz`, `bloqueio_motivo text`; tabela
`bloqueios_contato` (auditoria append-only: contato, motivo, mensagem de origem, quem desbloqueou, quando).

## API

- `POST /v1/contatos/{id}/desbloquear` (admin; `x-agente: nao`, decisão humana).
- O bloqueio aparece em `ConversaResumo` (`clienteBloqueado`) e no envio (`409` sem `confirmarBloqueado: true`).

## Riscos

- Bloqueio errado cala um cliente: a regra é conservadora (cenário 2) e o desbloqueio é um clique do admin.

## Valor e medição

- **Que trabalho manual elimina:** ninguém precisa lembrar quem pediu para parar.
- **Métrica principal:** mensagens automáticas enviadas a contato bloqueado (deve ser zero).
- **Proteção:** desbloqueios feitos pelo admin (bloqueio errado).
- **Eventos:** `contato.bloqueado.v1`, `contato.desbloqueado.v1` (sem o texto da mensagem).
