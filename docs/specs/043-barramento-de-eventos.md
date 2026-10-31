# 043 — Barramento de eventos (decisão 017, item 1)

- **Status:** aprovada pelo Thiago em 31/10/2026 ("aprovado a 043, segue"), com as propostas dos A DEFINIR
- **Base:** decisão 017 (sistema agentic integrado), 001 (outbox no River), 003 (dados), 006 (backend), 007 (`evento`
  no `x-agente`); specs 017 (webhook de saída) e 018 (automações), que já recebem eventos cada uma do seu jeito.

## Definição do dono

- **Quem usa:** os módulos e os agentes do NM 2.0 (não há tela nova).
- **Por quê:** "Everything is Connected. Everything Has Context. Everything Can Collaborate." (Thiago, 31/10).
  "Os eventos de um módulo podem desencadear ações em outros."
- **A ideia:** "aprovado a 017, segue a ordem" — o barramento é o item 1.
- **O que a pessoa vê:** nada novo agora; o efeito aparece quando o Orquestrador (item 2) passa a reagir.

## Problema

Hoje cada módulo que quer avisar outro chama dois emissores à mão (`automacao/gatilho.Emitir` e
`captacao/webhook.Emitir`, em `conversa/webhook.go`, `captacao/webhook.go`, `agenda/webhook.go`). Os outros ~45 eventos
(`audiencia.cadastrada.v1`, `documento_producao.gerado.v1`, `processo.parado.v1`…) só vão ao log: nenhum módulo nem
agente consegue reagir a eles. O contrato declara 57 `evento:` e nada confere se são publicados (exigência da 007).

## Comportamento esperado

### 043-A. O barramento

1. **Dado** um caso de uso que muda estado, **quando** chama `eventos.Publicar(ctx, tx, tenant, evento)`, **então** a
   linha do evento e o job de distribuição nascem **na mesma transação**; rollback = nenhum evento.
2. Evento = `nome` (`entidade.fato.vN`), `chave` (id estável do fato), `dados` **só com ids e enums** (nunca nome,
   telefone, CPF, texto de mensagem). Publicar duas vezes o mesmo `(tenant, nome, chave)` não duplica nem redistribui.
3. **Assinantes** são declarados em código (`eventos.Assinar(nome, assinante)`) no `main`; cada assinante recebe o
   evento num job próprio, com retry do River. Falha de um assinante não bloqueia os outros.
4. Assinante que é ação de regra (`gatilho.PorRegra`) não redispara regra: o anti-laço da 018 continua.
5. **Automações e webhook de saída viram assinantes:** `conversa`, `captacao` e `agenda` passam a chamar só
   `eventos.Publicar`; o comportamento das specs 017 e 018 fica igual (os testes delas continuam verdes, sem mudança).
6. **Retenção:** evento distribuído é apagado depois de 30 dias por job diário (sem dado pessoal, só para auditoria
   e reprocessar).
7. **Teste contrato ↔ código:** todo `evento:` do contrato tem `Publicar` com esse nome no código, e todo `Assinar`
   aponta para evento existente; faltou um, o build reprova. Na 043-A os eventos ainda não migrados ficam numa lista
   de pendentes no teste, que só pode diminuir.

### 043-B. Migrar os eventos que só vão ao log

8. Cada módulo troca o `slog.InfoContext(ctx, EventoX, ...)` por `eventos.Publicar` (o log continua, com ids),
   esvaziando a lista de pendentes do teste do cenário 7. Um PR por grupo de módulos, sem mudar regra de negócio.

### Cenários de falha (padrão proposto)

9. **Primeira execução:** sem assinante para o evento, ele é gravado e marcado distribuído; nada falha.
10. **Assinante fora ou timeout:** retry do River com espera crescente (padrão do River, até 25 tentativas); depois,
    falha registrada com o nome do assinante e o id do evento, sem dados.
11. **Repetição:** mesma chave → nada novo (UNIQUE); assinante recebe o mesmo evento duas vezes no retry → precisa ser
    idempotente (cada assinante usa `(evento_id, assinante)` como chave).
12. **Dado inválido:** nome fora do padrão `entidade.fato.vN` ou `dados` com campo não permitido → erro na hora, no
    teste e em produção (o caso de uso falha e volta atrás).

## Fora do escopo

- O Orquestrador e os agentes novos (decisão 017, itens 2 a 5).
- Tela de eventos (a auditoria visível na Central vem com o Orquestrador).
- Broker externo (NATS, Kafka): a 001 só prevê quando um módulo escalar separado.
- SSE da tela (`plataforma/temporeal`, decisão 001/016) continua como está.

## Agente integrado

- **Tipo:** Agentic Workflow (infraestrutura). É o canal por onde os agentes vão escutar o que acontece nos módulos.
- **O que o agente faz nesta spec:** ainda nada novo; o agente de atendimento já é disparado pelo seu job atual.
  O primeiro agente assinante é o Orquestrador (item 2 da 017, próxima spec).
- **Ferramentas `x-agente`:** nenhuma nova. O teste do cenário 7 passa a garantir que o `evento` de cada ferramenta
  existente é publicado de verdade.
- **O que não pode:** evento nunca leva dado pessoal; assinante nunca escreve em tabela de outro módulo (só pela função
  exportada do dono).
- **Teste que prova:** cenário 7 (contrato ↔ publicação) e um teste de ponta a ponta: mensagem recebida → um evento →
  automação e webhook disparados como hoje.

## Dados

Módulo dono: `plataforma/eventos` (novo).

- `eventos`: `tenant_id`, `id` (uuid v7), `nome`, `chave`, `dados jsonb`, `criado_em`, `distribuido_em`.
  `PRIMARY KEY (tenant_id, id)`, `UNIQUE (tenant_id, nome, chave)`, índice `(criado_em)` para a limpeza.
- Os jobs (`eventos.distribuir`, `eventos.entregar` por assinante, `eventos.limpar`) ficam na tabela do River.
- **Idempotência:** UNIQUE na publicação; `(evento_id, assinante)` como chave única do job por assinante (River
  `UniqueOpts`), para o retry não duplicar.

## API

Nenhuma rota nova. O contrato não muda; o teste lê os `evento:` dele.

## Riscos

- Mudar o caminho das automações e do webhook: mitigado por manter os testes das specs 017 e 018 sem alteração.
- Mais uma linha por mudança de estado: medir o tamanho da tabela em 7 dias; a retenção de 30 dias segura.
- Volta atrás: reverter o PR; os emissores antigos voltam (a 043-A não apaga dado deles).

## Valor e medição

Feature sem tela.
- **Resultado percebido:** nenhum agora; habilita o Orquestrador.
- **Métrica principal:** eventos do contrato publicados de verdade (hoje ~12 de 57 chegam a algum módulo; meta 57/57
  ao fim da 043-B).
- **Proteção:** tempo entre publicar e o assinante rodar (p95 < 5 s); falhas de assinante por dia.
- **Comparar em:** 7 dias depois da 043-A.

## Como medir

Consulta em `eventos` (contagem por nome, `distribuido_em - criado_em`) e o teste do cenário 7.

## A DEFINIR

1. Retenção de 30 dias está boa? Proposta: sim.
2. A 043-B migra todos os módulos de uma vez ou por ordem do Jurídico primeiro (audiência, produção, processo)?
   Proposta: Jurídico primeiro, porque o Orquestrador começa por ele.
