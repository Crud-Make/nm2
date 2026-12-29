# 078 — Consciência do Caco: memória contínua e agir sozinho

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); pedido em 16/12/2026: "memória contínua e agir sozinho com base no contexto"

## Objetivo

1. **Memória contínua:** o Caco lembra, entre todas as conversas, o que cada pessoa contou, decidiu ou pediu (fatos, preferências, combinados, pendências), sem ninguém mandar "guardar".
2. **Agir sozinho:** de tempos em tempos o Caco olha o escritório (prazos, pastas e pendências da controladoria, tarefas, agenda, o que ele lembra) e age sem ninguém pedir: avisa, cria tarefa, registra pendência, cobra quem está atrasado.

## Valor e medição

Elimina repetir contexto ao Caco e lembrar de prazos/cobranças. Medida: ações proativas por dia aceitas vs desfeitas; memórias usadas em respostas.

## Agente integrado

Agentic Workflow. Ferramentas novas do Caco: `lembrar` (grava memória), `esquecer` (apaga memória a pedido da pessoa), e na rodada proativa as já existentes (criar tarefa, registrar pendência, processos, controladoria).
**Não pode, sozinho:** mandar mensagem a cliente, enviar e-mail, apagar nada, mudar responsável, mover dinheiro. Isso continua com aceite.

## Escopo

### Memória contínua
- Tabela `caco_memorias` (tenant, usuario_id null = do escritório, tipo: `fato` | `preferencia` | `combinado` | `pendencia`, texto ≤ 500, cliente_id null, origem_mensagem_id, criada_em, atualizada_em, esquecida_em).
- Depois de cada resposta do Caco, um job (modelo rápido) extrai até 5 memórias novas da troca; duplicada/contraditória atualiza a antiga em vez de criar outra.
- Em toda resposta, o Caco recebe no contexto: as memórias da pessoa + as do escritório mais relevantes à pergunta (até ~40, por recência e por cliente citado).
- "Esquece isso" / "não é mais assim" → `esquecer`/atualizar.
- Tela "O que o Caco lembra" (dentro da tela do Caco): lista por pessoa/escritório, editar e apagar.

### Agir sozinho
- Job River `caco.rodada` a cada 30 min, das 7h às 20h (horário do escritório), por tenant.
- Junta o contexto: prazos dos próximos 3 dias, pendências abertas das pastas (077), tarefas atrasadas, reuniões do dia, memórias do tipo `pendencia`/`combinado` com data. Só as do escritório: o resumo da ação aparece para a equipe, então memória pessoal não entra (28/12/2026). Pelo mesmo motivo, os e-mails do escritório saíram da rodada (28/12/2026); a situação do escritório pela voz continua mostrando os não lidos ao admin, e o e-mail que cita um processo segue virando movimentação dele fora da rodada.
- O Caco decide (modelo com ferramentas) e executa o que estiver na lista permitida. Cada ação vira uma mensagem dele na conversa "Caco — avisos" do usuário responsável (ou do admin), com o que fez e um botão **Desfazer** quando a ação permitir.
- Não repete: a mesma ação para a mesma coisa não volta antes de 24 h (chave de idempotência `tipo:alvo:dia`).
- Liga/desliga e horário em Configurações → Caco (padrão: ligado).
- Teto de IA (023) respeitado; estourou, a rodada pula e registra.

## Dados

- `caco_memorias` (acima) e `caco_acoes` (tenant, rodada_id, tipo, alvo, chave UNIQUE, resumo, desfeita_em, criada_em).
- Config em `agentes_interno_config` ou tabela própria `caco_config` (ligado, hora_inicio, hora_fim).

## Contrato (dono: agente-back)

- `GET /v1/caco/memorias`, `PATCH /v1/caco/memorias/{id}`, `DELETE /v1/caco/memorias/{id}`.
- `GET /v1/caco/acoes`, `POST /v1/caco/acoes/{id}/desfazer`.
- `GET/PUT /v1/caco/config`.

## Critérios de aceitação

- Dado que contei ao Caco "o Pedro cuida dos previdenciários" numa conversa, quando pergunto em outra conversa "quem cuida dos previdenciários?", ele responde Pedro.
- Dado "esquece isso", a memória some e não volta nas respostas.
- Dado um prazo amanhã sem tarefa, na rodada o Caco cria a tarefa para o responsável e avisa na conversa de avisos; na rodada seguinte não repete.
- Dado e-mail não lido na caixa do escritório, ele não aparece no contexto da rodada; na situação pela voz, só para o admin (teste `TestContextoDoCaco_AtrasadasDeEspacoPrivado`).
- Nunca envia mensagem a cliente nem e-mail na rodada.
- Desligado na config, nenhuma rodada roda.

## Falhas

- Modelo fora do ar: rodada registra falha e tenta na próxima; nada parcial fica sem registro.
- Gmail desconectado: a situação pela voz segue sem e-mail.
- Memória contraditória: a mais nova vale, a antiga fica marcada como substituída.
