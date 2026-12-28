# 018 — Automações (quando acontecer X, fazer Y)

- **Status:** aprovada pelo Thiago em 25/10/2026 ("aprovado a spec 018")

## Definição do dono

Respostas do Thiago, com as palavras dele (25/10/2026).

- **A ideia:** trazer a aba "Automações" da tela Webhooks do nm-connect ("LA EU TENHO LEAD RECEBEBIDOS AUTOMACOES E LANDIPAGES").
- **Quem usa:** admin do escritório (padrão proposto; no nm-connect era `manager`, `app/api/v1/automation-rules/route.ts:23`).
- **Por quê:** follow-up e organização sem ninguém lembrar (`rules/produto.md`: "o sistema cobra sozinho, no prazo").
- **O que a pessoa vê:** o padrão proposto abaixo.
- **O agente de IA mexe nas regras?** "Liga e desliga só": criar, editar e apagar ficam com o admin, porque a regra
  escolhe para onde vão os dados e quem recebe mensagem (nm-connect `lib/operacao/regras-automaticas.ts:1-23`).

## Problema

Sem automação, cobrar o cliente que sumiu, etiquetar o lead do anúncio ou avisar a equipe depende de alguém lembrar.
O nm-connect resolvia com regras (gatilho, condições, ações; `lib/automation/engine.ts:239-465`), mas com bugs medidos:
regra rodando duas vezes por mudança, "Sucesso" com mensagem que não saiu, janela de envio em UTC (7h–22h virava 4h–19h,
`throttle.ts:5-21`), texto livre fora das 24 h recusado pela Meta (`messages/_handler.ts:561-581`), gatilho na tela sem motor.

## Comportamento esperado

Padrão proposto a partir do nm-connect, corrigindo o que lá falhava.

**Regra (Conexões → Automações, admin)**

1. **Criar:** nome, um gatilho, até 10 condições (todas em "E"), até 10 ações em ordem. Nasce **pausada**; liga quando
   estiver pronta (nm-connect `route.ts:4-5`). Editar, ligar/pausar, apagar com confirmação, **duplicar**.
2. **Validação igual na tela e no servidor:** condição sem campo ou sem valor é recusada com aviso, nunca descartada em
   silêncio (bug `RuleEditor.tsx:356-357`). Salvar sem mudar o gatilho preserva a configuração dele (bug #2483).
3. **Só gatilho com motor:** a lista da tela vem da mesma fonte que o motor assina; teste reprova gatilho sem motor
   e campo de condição que o emissor não preenche (`gatilhos-oferecidos-tem-motor.test.ts`).

**Gatilhos (os que o NM 2.0 já tem)**

4. Lead novo (filtro opcional pela fonte, spec 011), mensagem recebida, reunião marcada, reunião desmarcada.
5. **Sem resposta há N horas/dias** (do cliente, da equipe ou de qualquer lado): rearma a cada mensagem nova; dispara uma
   vez por âncora (`regra:conversa:última mensagem`, nm-connect `gatilhos-de-tempo.ts:15-31`). Varredura por cursor,
   sem teto de 200 nem de 100 escritórios (bugs do nm-connect).
   Só conta a conversa cuja última mensagem veio depois de a regra ser ligada: ligar não cobra as antigas, editar a regra
   ligada não muda isso, pausar e ligar recomeça. Se a conversa teve mensagem nova enquanto a execução esperava a fila ou
   o horário, ela fica "pulada" com o motivo (Thiago, 28/12/2026).

**Condições**

6. Operadores `é`, `não é`, `contém` (sem diferenciar maiúscula); em etiquetas, "tem a etiqueta" é igualdade exata
   (nm-connect `conditions.ts:31-39`). Campos: canal, origem/fonte, etiquetas, texto da mensagem.

**Ações**

7. **Mandar mensagem:** dentro da janela de 24 h, texto com `{{nome}}`/`{{primeiro_nome}}`; fora dela, **só template
   aprovado** (spec 009). A regra pede os dois: o texto e o template de reserva. (No nm-connect saía texto fora da janela.)
8. **Pôr etiqueta**, **deixar nota interna**, **passar para humano** (vai para "Precisa de você" com o motivo da regra),
   **avisar outro sistema** (escolhe um destino da spec 017).
9. **Guardas antes de mandar mensagem**, nesta ordem, cada uma vira "pulada" com o motivo: contato bloqueado ou com
   opt-out (spec 008), sem número, conversa com humano atendendo, reunião marcada nas próximas 24 h
   (nm-connect `guarda-do-contato.ts:86-101`, `protecao-followup.ts:36-62`).
10. **Horário de envio:** mensagem de automação só sai entre 8h e 20h no fuso do escritório; fora disso, a execução
    fica "aguardando horário" e sai no próximo horário permitido. O evento inteiro espera, não só a ação
    (nm-connect `engine.ts:323-342`).
11. **No máximo 1 mensagem de automação por contato a cada 24 h** (não existia no nm-connect); a segunda vira "pulada".

**Motor**

12. **Uma vez por (regra, evento):** a execução é gravada com chave única e `ON CONFLICT`; o job do River pode rodar de
    novo sem repetir ação já feita (nm-connect não tinha a chave; mandou em dobro com dreno concorrente).
13. **Anti-laço:** evento causado por uma regra não dispara regra nenhuma.
14. **Resultado verdadeiro:** "Sucesso" só se cada ação teve sucesso de verdade (mensagem aceita pela Meta); misto é
    "Parcial"; espera é "Aguardando horário". Uma ação que falha não impede as seguintes.
15. **Falha de infraestrutura** (banco, Meta fora): tenta de novo com espera crescente, 5 vezes; depois aviso crítico na
    Central (spec 013), um por escritório a cada 15 min.

**Atividade**

16. Lista das execuções (filtro por regra e resultado, paginada), com uma frase em pt-BR por ação e o motivo de pulada
    ou falha; teste reprova motivo sem frase (nm-connect `motivo-de-parada-tem-frase.test.ts`).

**Isolamento**

17. **Dado** os escritórios A e B, regras do A só veem eventos do A; a Atividade do B não mostra nada do A.

**Cenários de falha (padrão proposto)**

- Meta fora sem conectar, ou recusa passageira (limite, serviço fora): retry (15). Pedido enviado e sem confirmação
  (prazo estourado, conexão caída, resposta sem id): a mensagem pode ter saído, então a ação falha com o motivo que manda
  conferir a conversa, não tenta de novo e a vez das 24 h fica gasta (revisão de 28/12/2026). Credencial do número caída:
  ação falha com o motivo e aviso de conexão (007).
- Template apagado ou reprovado depois de salvo: ação falha com "template não aprovado"; a regra mostra o alerta.
- Destino da 017 apagado: ação pulada com motivo.

## Fora do escopo

- Gatilhos e ações de **funil** (lead mudou de etapa, ganho, perdido, mover etapa, parado na etapa): entram com a spec do funil.
- **Mensagem escrita pela IA** e "a IA decide" (`send_ai_message`, `ai_decide`): dependem da spec 016 (agente de atendimento).
- Tarefas e plano de tarefas, atribuir responsável, sequência de follow-up (`start_message_flow`), aniversário e campo de data:
  peças que o NM 2.0 ainda não tem.
- Condições com "OU", grupos, números e datas. Modelos prontos de regra.

## Dados

Dono: módulo novo `automacao` (decisão 006 ganha o módulo).

| Tabela | Chaves e índices |
|---|---|
| `regras_automacao` | `tenant_id`, nome, gatilho, config do gatilho (`jsonb`), condições (`jsonb`), ações (`jsonb`), `ativa`, `ligada_em` (0246), criada/alterada por e em; índice `(tenant_id, gatilho) WHERE ativa` |
| `execucoes_automacao` | `tenant_id`, `regra_id`, `chave_evento`, resultado, ações (`jsonb` com status e motivo por ação), aguardar_ate, criada_em; `UNIQUE(regra_id, chave_evento)`; índice `(tenant_id, criada_em DESC)`; limpeza com 90 dias |
| `disparos_tempo` | `tenant_id`, `regra_id`, `conversa_id`, âncora; `UNIQUE(regra_id, conversa_id, ancora)` (não repetir o "sem resposta") |

## API

| Rota | `x-auth` | `x-papel` | `x-tenant` | `x-agente` |
|---|---|---|---|---|
| `GET /v1/automacoes` | sessão | admin | sessão | `executar` (ler as regras) |
| `POST /v1/automacoes` | sessão | admin | sessão | `nao`: regra é decisão do admin |
| `POST /v1/automacoes/{id}/ligar` e `/pausar` | sessão | admin | sessão | `com-aprovacao` (`ligar_automacao`, `pausar_automacao`) |
| `PATCH/DELETE /v1/automacoes/{id}` | sessão | admin | sessão | `nao`: regra é decisão do admin |
| `POST /v1/automacoes/{id}/duplicar` | sessão | admin | sessão | `nao` |
| `GET /v1/automacoes/execucoes` | sessão | admin | sessão | `executar` (ler o que rodou) |

## Riscos

| Risco | Defesa |
|---|---|
| Regra mal feita mandar mensagem para muita gente | Nasce pausada; 1 por contato a cada 24 h; horário 8h–20h; opt-out e bloqueio sempre respeitados |
| Mensagem recusada pela Meta fora da janela | Fora da janela só template aprovado |
| Rodar em dobro | `UNIQUE(regra_id, chave_evento)` + anti-laço |
| Vazar entre escritórios | Tenant em toda consulta; teste de isolamento |

Volta atrás: pausar a regra para tudo na hora.

## Valor e medição

- **Loop de valor:** cliente some → o sistema cobra sozinho no prazo → cliente responde → ninguém precisou lembrar.
- **Hipótese:** com "sem resposta há N → mandar mensagem", mais conversas paradas voltam sem trabalho da equipe.
- **Métrica principal:** % de conversas paradas que recebem resposta do cliente em até 48 h após a automação.
- **Métricas de proteção:** opt-outs depois de mensagem de automação; execuções com falha; mensagens recusadas pela Meta.
- **Eventos:** `automacao.regra_ligada`, `automacao.execucao_concluida` (só ids e resultado, sem dado pessoal).
- **Linha de base:** primeira medição. **Comparar em:** 14 dias de uso.

## Como medir

Painel com execuções por resultado e respostas após automação; aviso na Central para falha repetida.
