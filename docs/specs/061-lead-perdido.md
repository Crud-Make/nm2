# 061 — Lead perdido com motivo obrigatório

- **Status:** aprovada pelo Thiago em 20/11/2026 ("aprovado a 061"), com as propostas dos A DEFINIR

## Definição do dono

- **Quem usa:** a equipe (atendente, gestor, admin) no funil.
- **Por quê:** o funil não tem como encerrar um lead que não fechou; hoje ele fica parado na etapa ou sai como "Não é
  lead", que é outra coisa (`docs/produto/features.md:20`, item 6: "falta Perdido com motivo obrigatório").
- **A ideia:** Thiago, 20/11/2026: "Fazer o Perdido" e "Equipe marca; pode reabrir" — só a equipe marca Perdido, com
  motivo de uma lista; o agente para de cobrar esse lead; qualquer pessoa reabre o lead para a etapa em que estava.
  Revê a decisão de 31/10 na spec 036 (item 2 das decisões: "Coluna Perdido → não").
- **O que a pessoa vê:** A DEFINIR. Proposta: coluna "Perdido" no fim do quadro; "Marcar como perdido" no menu do cartão
  e ao arrastar para a coluna, abrindo o pedido de motivo; "Reabrir" no menu do cartão perdido.

## Problema

Lead que desistiu fica parado em "Diagnóstico / proposta" para sempre, o quadro não mostra o que está vivo e ninguém sabe
por que se perde. No NM ONE, 220 de 232 cartões estavam parados em "Lead novo" (`useTriagemContatos.ts:8-10`, spec 036).
O NM ONE marcava perdido só pela ficha, sem validar no servidor e sem reabrir (`LeadDetailModal.tsx:179-182,581-604`);
o nm-connect resolveu com etapa de perda, motivo obrigatório no banco e reabertura (`lib/leads/motivo-da-perda.ts`,
`lib/leads/reabertura.ts`).

## Comportamento esperado

Padrão proposto (nm-connect e NM ONE acima). O Thiago muda se quiser.

**Marcar**
1. **Dado** um lead no funil, **quando** a pessoa escolhe "Marcar como perdido" no menu do cartão, **então** abre o pedido
   de motivo; ao confirmar, o cartão vai para a coluna "Perdido" e a tela diz "<nome> marcado como perdido".
2. **Arrastar** o cartão para "Perdido" abre o mesmo pedido de motivo; cancelar devolve o cartão à coluna de origem (o
   nm-connect recusava o arrasto e mandava usar o menu, `motivo-da-perda.ts:80-90`; aqui o pedido abre direto).
3. **Motivo obrigatório**, de uma lista fixa (proposta, do catálogo do NM ONE `20261027_catalogo_de_opcoes.sql:114-123`):
   Preço, Escolheu outro escritório, Sem dinheiro agora, Momento errado, Parou de responder, Não atendemos esse caso,
   Desistiu, Não tinha direito, Prazo já perdido, Outro. "Outro" exige o texto (até 500 caracteres). Sem motivo, o servidor
   recusa com 422 "Informe o motivo da perda"; motivo fora da lista, 422.
4. Grava quem marcou, quando, o motivo (a chave, não o texto) e a etapa de onde saiu, na mesma escrita.
5. **Já perdido:** marcar de novo responde 409 "já está perdido"; nada muda.

**Efeitos**
6. **O agente para de cobrar:** os retornos vivos (spec 028) das conversas do contato são cancelados com o motivo "lead
   perdido"; o agente não agenda retorno novo nem move etapa de lead perdido (`mover_etapa_funil` responde 409).
7. **A conversa continua:** se o cliente escrever, a conversa chega na caixa normalmente; o agente atende, mas não cobra.
8. Evento `contato.perdido.v1` (tenant, contato, motivo, etapa de origem; sem nome nem telefone).

**Reabrir**
9. **Dado** um lead perdido, **quando** qualquer pessoa da equipe escolhe "Reabrir", **então** ele volta para a etapa de
   onde saiu, com "desde" de agora, e o motivo é limpo; a tela diz "<nome> voltou para <etapa>". Evento `contato.reaberto.v1`.
10. Etapa de origem desligada depois: reabre em "Lead novo".
11. Arrastar da coluna "Perdido" para outra etapa reabre nessa etapa.

**Coluna Perdido**
12. Mostra os perdidos dos últimos 30 dias, do mais recente ao mais antigo, com o motivo no cartão; mais velhos não
    aparecem no quadro (seguem na ficha e na lista de contatos, 060, com a etapa "Perdido").
13. "Não é lead" num perdido tira do funil e limpa a perda (como hoje na 036).

**Falhas**
14. Contato de outro escritório → 404. Duas pessoas marcando ao mesmo tempo: a segunda recebe 409 (escrita condicional).
15. Falha ao cancelar retorno não desfaz a perda: a perda e o cancelamento estão na mesma transação; se a transação falhar,
    nada muda e a tela diz "Não foi possível marcar: <motivo>".

## Fora do escopo

O agente marcar perdido (Thiago escolheu "Equipe marca"); lista de motivos configurável pelo escritório; relatório de
motivos (vai no item 12, Relatório básico); motivo de ganho; reabrir como negócio novo (opção do nm-connect); perda em lote.

## Dados

`contatos_funil` (módulo `funil`), colunas novas, sem reescrever a tabela:
- `perdido_em timestamptz`, `perdido_por uuid` (→ `usuarios`, `ON DELETE SET NULL`), `motivo_perda text` (CHECK na lista
  de chaves), `motivo_perda_texto text` (≤ 500, obrigatório quando `motivo_perda = 'outro'`).
- CHECK: `perdido_em` nulo ⇔ `motivo_perda` nulo; perdido só com `triagem = 'lead'`. A etapa (`etapa_id`) continua sendo a
  de onde saiu: reabrir só limpa as colunas de perda.
- Índice `(tenant_id, perdido_em DESC) WHERE perdido_em IS NOT NULL` para a coluna "Perdido".
- O quadro e o mover passam a filtrar `perdido_em IS NULL`.
- Corrida: marcar e reabrir são `UPDATE ... WHERE perdido_em IS NULL` / `IS NOT NULL`; zero linhas → 409.

## API

- `POST /v1/contatos/{id}/perda` `{ motivo, texto? }` → 204; 404, 409, 422. `x-papel: atendente`, `x-tenant: sessao`,
  `x-limites: { rate-limit: "60/min por sessao", corpo-max: 2048 }`, `x-externos: []`,
  `x-agente: nao`, `x-agente-motivo: "perder o lead é decisão da equipe (Thiago, 20/11/2026)"`.
- `DELETE /v1/contatos/{id}/perda` (reabrir) → 204 com a etapa de volta; 404, 409. `x-agente: nao`, mesmo motivo.
- `GET /v1/funil` passa a trazer a coluna "Perdido" (cartões com `motivo`, `perdidoEm`).
- `POST /v1/contatos/{id}/etapa-funil` (mover) responde 409 para lead perdido, exceto vindo da coluna "Perdido" pela tela,
  que usa o reabrir (item 11).

## Agente integrado

**Agentic Workflow.** O follow-up do agente (028) obedece à perda sozinho: cancela os retornos vivos do contato, não
agenda retorno novo e não move etapa de lead perdido; o turno do agente vê "lead perdido em <data>: <motivo>" no contexto
para não oferecer de novo o que o cliente recusou.

- **Ferramentas:** nenhuma nova. `agendar_retorno` e `mover_etapa_funil` recusam lead perdido com o motivo.
- **Não pode:** marcar perdido nem reabrir (decisão da equipe).
- **Teste:** marcar perdido cancela o retorno vivo; `agendar_retorno` num contato perdido recusa; `mover_etapa_funil`
  recusa com 409.

## Riscos

- Revê a decisão de 31/10 (spec 036): o quadro ganha uma coluna. Volta atrás revertendo o PR (colunas novas nulas).
- Cancelar retornos ao perder é irreversível: reabrir não revive o retorno (como na 028, item 10).

## Valor e medição

- **Loop de valor:** lead esfriou → marcar perdido com motivo → o quadro mostra só o que está vivo e o agente para de
  cobrar → o motivo fica registrado para o relatório.
- **Hipótese:** com a perda marcada, o quadro fica com menos cartões parados e o escritório passa a saber por que perde.
- **Métrica principal:** cartões parados há mais de 30 dias na mesma etapa (deve cair).
- **Métricas de proteção:** reaberturas em até 7 dias / perdas (perda marcada por engano); retornos disparados para lead perdido (deve ser zero).
- **Eventos:** `contato.perdido.v1`, `contato.reaberto.v1` (sem dado pessoal).
- **Linha de base:** primeira medição. **Comparar em:** 30 dias de uso.

## Como medir

Contagem de cartões parados há mais de 30 dias antes e depois, e a distribuição de `contato.perdido.v1` por motivo.
