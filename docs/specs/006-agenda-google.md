# 006 — Agenda no Google Calendar

- **Status:** aprovada pelo Thiago em 23/10/2026 ("aprovo a spec da agenda")

## Definição do dono

Respostas do Thiago, com as palavras dele (23/10/2026). O que ele não definiu segue o padrão proposto.

- **A ideia:** "vamos adicionar o calendario aqui ja ja ponha as rotas pro agente ler marca e desmarcar no google calendar".
- **De quem é a agenda:** "Uma agenda do escritório" — um único calendário do Google, de onde saem todos os horários.
- **Como marca:** "Oferece horários, cliente escolhe" — a IA lê os horários livres, manda 2 ou 3 opções na conversa
  e marca o que o cliente escolher.
- **Desmarcar:** "A IA, quando o cliente pede" — a IA desmarca e oferece outro horário; o escritório mexe direto no Google.
- **O que a equipe vê:** "Card na conversa" — "Reunião marcada: dia, hora"; a agenda mesmo fica no Google.
- **Quem usa:** padrão proposto: a IA de atendimento (parte C da 003); o admin do escritório só liga a agenda uma vez.
- **Por quê:** padrão proposto: combinar horário pelo WhatsApp é trabalho manual que o escritório faz hoje na mão
  (`.claude/rules/produto.md`).

## Comportamento esperado

**Ligar a agenda (uma vez, pelo admin)**

1. **Conectar.** **Quando** o admin clica em "Conectar Google Agenda" e autoriza no Google, **então** o escritório fica
   com a agenda ligada; o token é gravado cifrado (`plataforma/cifra`, tenant como dado associado).
2. **Escolher o calendário.** Depois de autorizar, o admin escolhe qual calendário da conta é o do escritório
   (padrão: o principal).
3. **Sem agenda ligada.** As ferramentas da IA respondem `409 agenda não conectada`; a IA passa ao humano com o motivo
   "agenda do escritório não conectada" (003, cenário 25).
4. **Token revogado ou vencido.** O Google responde `invalid_grant`: a agenda vira "desconectada", o admin vê o aviso
   para conectar de novo e a IA passa ao humano. Nada de tentar de novo em loop.

**Ler horários livres (`ler_horarios_livres`)**

5. **Só o livre de verdade.** **Dado** o calendário do escritório, **quando** a IA pede horários de um intervalo,
   **então** vêm só os blocos livres dentro do horário de atendimento, sem sobrepor evento nenhum (`freeBusy`).
6. **Horário de atendimento.** Padrão proposto: segunda a sexta, 9h às 18h, reunião de 60 min, a partir de 2 h de
   antecedência, até 14 dias à frente, tudo no fuso **America/Sao_Paulo** (o NM ONE errou contando em UTC depois das 21h).
7. **Até 3 opções.** A IA oferece no máximo 3 horários, em dias diferentes quando der.

**Marcar (`marcar_reuniao`)**

8. **Marca o escolhido.** **Quando** o cliente escolhe um dos horários, **então** cria o evento no calendário com
   título "Reunião — <nome do contato>", a conversa no NM na descrição, e o card aparece na conversa.
9. **Ocupou no meio.** **Quando** o horário foi ocupado entre a oferta e a escolha, **então** a API relê o `freeBusy`
   antes de criar, responde `409 horário ocupado` e a IA oferece outros.
10. **Repetição.** Mesma `chaveIdempotencia` duas vezes cria um evento só (o id do evento no Google sai da chave).
11. **Uma por vez.** Padrão proposto: cada conversa tem no máximo 1 reunião futura marcada; marcar outra pede
    desmarcar a anterior (vira remarcar).

**Desmarcar (`desmarcar_reuniao`)**

12. **Desmarca.** **Quando** o cliente pede para desmarcar, **então** a IA apaga o evento no Google, o card fica
    "Reunião desmarcada" e a IA oferece novos horários.
13. **Já apagado no Google.** **Quando** o escritório já apagou o evento direto no Google (`404`/`410`), **então** o NM
    marca como desmarcada e segue, sem erro.
14. **Mexeram no Google.** O card relê o evento ao abrir a conversa: mudou de hora no Google, o card mostra a hora nova.

**Card na conversa**

15. Mostra "Reunião marcada: qui, 30/10 às 14h" (ou desmarcada, riscada), com o link para abrir no Google Agenda.
16. **Outro tenant.** Ler, marcar ou desmarcar reunião de conversa de outro escritório responde `404`.

## Fora do escopo

- Agenda por advogado, escolher com quem é a reunião, salas.
- Tela "Agenda" no NM com a lista de compromissos (fica no Google).
- Lembrete ao cliente antes da reunião (follow-up, parte C da 003) e link de Meet automático.
- Equipe desmarcando pela tela do NM (mexe direto no Google).
- Outlook e outros calendários.

## Dados

Módulo novo `agenda` (dono das tabelas abaixo). Padrão proposto:

- `agendas_google`: `tenant_id` (PK, um calendário por escritório), `calendario_id`, `token_cifrado`, `status`
  (`conectada | desconectada`), `conectada_por` (FK `usuarios`), `conectada_em`.
- `reunioes`: `id`, `tenant_id`, `conversa_id`, `evento_google_id`, `inicio`, `fim`, `status` (`marcada | desmarcada`),
  `marcada_por` (`ia | usuario`), `chave_idempotencia`, `criada_em`, `desmarcada_em`.
  Único `(tenant_id, chave_idempotencia)`; único parcial `(tenant_id, conversa_id) WHERE status = 'marcada'`
  (cenário 11, sem corrida); índice `(tenant_id, conversa_id, inicio DESC)` para o card.

## API

Todas com `x-auth: sessao` (a IA com a credencial própria da decisão 007), `x-tenant` e `x-externos: google-calendar`.

| Rota | `x-agente` | Evento |
|---|---|---|
| `GET /v1/agenda/horarios-livres?de=&ate=` | `ler_horarios_livres`, `executar` | — |
| `GET /v1/conversas/{id}/reunioes` | `listar_reunioes`, `executar` | — |
| `POST /v1/conversas/{id}/reunioes` (`inicio`, `chaveIdempotencia`) | `marcar_reuniao`, `executar` | `reuniao.marcada.v1` |
| `DELETE /v1/reunioes/{id}` | `desmarcar_reuniao`, `executar` | `reuniao.desmarcada.v1` |
| `GET /v1/agenda` (estado da conexão) | `nao` (tela do admin) | — |
| `GET /v1/agenda/google/conectar` e `/retorno` | `nao`: autorização é humana | `agenda.conectada.v1` |
| `PUT /v1/agenda/calendario` (escolher calendário) | `nao` | — |

Autonomia `executar` porque o cliente escolheu o horário na conversa (definição do dono); o Thiago muda para
`com-aprovacao` se quiser que a equipe confirme antes.

## Riscos

- **Login com o Google (OAuth web server):** `access_type=offline` + `prompt=consent` para o refresh token; escopos
  mínimos `calendar.events.owned` + `calendar.freebusy` (`calendar.events` se a agenda não for da conta que conecta)
  (developers.google.com/workspace/calendar/api/auth, .../identity/protocols/oauth2/web-server).
- **App do Google em produção, não em "Testing":** em teste o refresh token vence em 7 dias. Sem verificação aparece
  "app não verificado" e o limite é de 100 usuários, que dá para os 5 clientes (support.google.com/cloud/answer/7454865).
  Ação do Thiago no Google Cloud.
- **Token para de valer** (revogado, 6 meses sem uso, `invalid_grant`): cenário 4 (developers.google.com/identity/protocols/oauth2#expiration).
- **Conta de serviço não serve** numa conta Gmail comum: sem delegação de domínio do Workspace não convida o cliente.
- **Idempotência no Google:** id do evento = a `chaveIdempotencia` em hex minúsculo sem hífen (base32hex, 5 a 1024);
  `409 duplicate` na criação = já marcou, segue com `events.get`; `410` no delete = já apagado (cenário 13).
- **Sem espelhar a agenda:** `freeBusy` na hora de oferecer e de novo antes de criar; push e sync token não entram.
- **Cotas:** 600 req/min por usuário; `403/429 rateLimitExceeded` com backoff exponencial (guides/quota, guides/errors).
- **Dependência nova:** só `golang.org/x/oauth2` (refresh automático); a API do Calendar por REST com `net/http`, porque
  a biblioteca `google.golang.org/api/calendar/v3` está em modo manutenção e é grande para 4 endpoints.
- Marcação dupla: coberta pelo `freeBusy` antes de criar e pelo índice único.
- Volta atrás: tabelas e rotas novas; desligar é desconectar a agenda.

## Valor e medição

Padrão proposto (skill `engenharia-de-engajamento`).

- **Que trabalho manual elimina:** combinar dia e hora com o cliente e lançar na agenda.
- **Loop de valor:** cliente quer reunião → IA oferece horários → cliente escolhe → evento na agenda e card na
  conversa → equipe vê no Google e no card.
- **Hipótese:** com a IA marcando sozinha, mais conversas viram reunião e mais rápido, porque o cliente escolhe na hora.
- **Métrica principal:** % das reuniões marcadas sem humano entrar na conversa.
- **Métricas de proteção:** reunião marcada em horário ocupado (deve ser zero); % desmarcadas.
- **Eventos (sem dado pessoal):** `reuniao.marcada.v1`, `reuniao.desmarcada.v1` (com `marcada_por` e antecedência em dias).
- **Linha de base:** primeira medição. **Comparar em:** 14 dias de uso.

## Cenários de falha

- **Primeira execução:** cenário 3. **Google fora do ar ou timeout:** a ferramenta responde `503`, a IA avisa o cliente
  que confirma o horário em seguida e passa ao humano. **Credencial:** cenário 4. **Repetição:** cenário 10.
- **Dado inválido:** horário fora do atendimento ou no passado: `422`.
