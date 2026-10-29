# 028 — Follow-up pelo agente

- **Status:** aprovada pelo Thiago em 29/10/2026 ("aprovado a 027 e a 028"; padrões propostos mantidos)

## Definição do dono

- **Quem usa:** o agente de Atendimento; a equipe só supervisiona.
- **Por quê:** Thiago (29/10/2026), escolhendo "Follow-up pelo agente" do estudo `docs/produto/estudos/melhorar-agentes.md`
  (item 20); regra do produto (23/10): "o sistema cobra sozinho, no prazo, sem ninguém lembrar" (`.claude/rules/produto.md`).
- **A ideia:** quando o agente combina um retorno com o cliente ("te chamo segunda", "me avisa quando receber dia 30"), ele
  mesmo agenda e, no dia, volta à conversa com o contexto do que foi combinado.
- **O que a pessoa vê:** na conversa, "Retorno agendado para <data> — <motivo>"; no dia, a mensagem do agente; se não
  der para mandar, aviso na Central.

## Problema

A automação "sem resposta" (spec 018-automacoes) cobra por prazo fixo com texto fixo; ela não sabe o que foi combinado na
conversa. Hoje o agente que promete "te retorno segunda" não tem como cumprir, e a promessa fica com a equipe lembrar.

## Comportamento esperado

Padrão proposto a partir do nm-connect (`consultor-nm-connect`, 29/10; caminhos do `Crud-Make/nm-connect`). O Thiago muda o que quiser.

**Agendar**
1. **Dado** um turno em que o agente combina um retorno, **quando** ele chama a ferramenta `agendar_retorno` (motivo, data e
   hora **absolutas**, o que foi prometido), **então** o retorno fica agendado e a conversa mostra "Retorno agendado para
   <data> — <motivo>" (`lib/agent-engine/agent/schedule-followup.ts:77`, `:172-186`).
2. **Data inválida:** no passado, a menos de 5 min ou a mais de 180 dias, a ferramenta recusa e ensina ao modelo "agora é
   <data e hora>, faixa válida <de> a <até>" (o modelo não sabe a data de hoje: `schedule-followup.ts:93-143`).
3. **Um retorno vivo por conversa:** com um já agendado, a ferramenta recusa e diz "já há retorno em <data>; encerre o
   turno" (bug de spam em produção lá: `lib/followup/retorno.ts:188-191`). Para mudar a data, `remarcar_retorno`.
4. **Promessa sem agendar é vetada:** "te retorno", "te chamo" sem `agendar_retorno` no mesmo turno cai no veto de promessa
   (018, 19) com a correção "agende o retorno ou não prometa" (`inbound-turn.ts:3142`).

**Disparar**
5. **Dado** a hora do retorno, **quando** chega, **então** o agente roda um turno com o bloco "há N dias você combinou <X>; a
   última mensagem do cliente foi <Y> há <Z>" e escreve a mensagem (`followup-turn.ts:166-203`).
6. **Horário:** fora de 8h–20h (fuso de São Paulo, o mesmo da 018-automacoes) o retorno espera a próxima abertura; adiado
   não é perdido.
7. **Janela de 24 h:** dentro, mensagem livre; fora, o template de retorno aprovado do escritório (spec 009); sem template,
   não envia e sai aviso na Central "Retorno combinado com <conversa> não saiu: falta template".
8. **Falha:** tentativas esgotadas abrem aviso na Central; nada se perde calado (027).

**Cancelar**
9. **Cliente escreveu antes do prazo:** o retorno não é cancelado sozinho; o turno normal do agente vê o retorno agendado no
   contexto e decide manter, remarcar ou cancelar (`cancelar_retorno`). (Lá nada cancelava e o retorno saía mesmo assim.)
10. **Equipe assumiu, opt-out ou contato bloqueado:** o retorno é cancelado com o motivo gravado; devolver a conversa à IA
    não o revive (`human-handoff.ts:243-246`; lá o motivo não era gravado: `scheduler.ts:131`).
11. **Com a automação "sem resposta":** com retorno agendado, a automação não cobra essa conversa até 24 h depois do retorno
    (bug medido lá em 25/09: `retorno-segura-o-fluxo.ts:1-46`).
12. **Equipe vê e cancela:** na conversa, o retorno agendado aparece com "Cancelar"; cancelar grava quem e por quê.

## Fora do escopo

Sequência de vários follow-ups (cadência), follow-up por fluxo visual, prospecção, campanha em massa, o agente escolher
o template (usa o de retorno do escritório), Instagram fora dos 7 dias (a IA não pode usar a etiqueta Human Agent).

## Dados

Tabela `retornos` (módulo `agente`): `tenant_id`, `conversa_id`, `motivo`, `prometido`, `para_quando`, `agendado_por`
(`agente` | usuário), `disparado_em`, `cancelado_em`, `motivo_cancelamento`, `cancelado_por`. Índice único parcial
`(tenant_id, conversa_id) WHERE disparado_em IS NULL AND cancelado_em IS NULL` (um vivo por conversa); índice
`(para_quando) WHERE vivo` para o disparo. Disparo: job do River por retorno (`ScheduledAt`), cancelamento por UPDATE
condicional que perde a corrida para o disparo sem erro.

## API

`GET /v1/conversas/{id}/retorno` e `POST /v1/conversas/{id}/retorno/cancelar` (`x-auth`, atendente e admin, `x-tenant`);
ferramentas do agente `agendar_retorno`, `remarcar_retorno`, `cancelar_retorno` (`x-agente: executar`, decisão 007).
Cancelar pela equipe é a mesma rota que a ferramenta. Pela decisão 007 (toda ferramenta é uma rota), agendar e remarcar
também são rotas: `POST` e `PATCH /v1/conversas/{id}/retorno` (acrescentado na integração, 29/10; a tela não as usa).

## Riscos

- Modelo agenda retorno sem combinar: o veto (cenário 4) e o "um por conversa" limitam; a equipe cancela.
- Template de retorno ainda não existe na Meta: sem ele, fora da janela não sai (aviso na Central). Criar só com o ok do Thiago.
- Custo: cada retorno é um turno com modelo (cabe no teto da 023).

## Valor e medição

- **Loop de valor:** promessa na conversa → agenda sozinho → no dia, o agente volta → cliente responde → conversa segue.
- **Hipótese:** se o agente cumprir o que combinou, cai o número de conversas esquecidas e sobe a resposta do cliente.
- **Métrica principal:** retornos que saíram no dia ÷ retornos agendados e não cancelados (meta: > 95%).
- **Métricas de proteção:** opt-out depois de retorno; retornos cancelados pela equipe (se alto, o agente agenda demais).
- **Eventos:** `retorno.agendado.v1`, `retorno.disparado.v1`, `retorno.cancelado.v1` (motivo), sem texto nem dado pessoal.
- **Linha de base:** primeira medição. **Comparar em:** 14 dias de uso.

## Como medir

SQL em `retornos` (disparados no dia ÷ agendados vivos) e resposta do cliente em até 48 h após o disparo.
