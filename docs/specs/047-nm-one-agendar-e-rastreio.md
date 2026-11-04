# 047 — Migração do NM ONE: agendamento por link (`/agendar/:token`) e rastreio de origem (UTM e `/track`)

- **Status:** migração do NM ONE — aprovada pelo Thiago em 03/11/2026 ("aprovada as specs")
- **Base:** decisão 015 (NM ONE vira o front), 003 (dados), 007 (integração agêntica), 010 (provedor de IA),
  specs 002 (sessão e limite), 005 e 009 (envio e templates da Meta), 006 (agenda Google), 045 (tarefas e agentes).

Todo `arquivo:linha` sem pasta é do clone do NM ONE (`scratchpad/nm-one`). Regra, não código: nada é copiado.

## O que fica de fora (no topo)

- **UAZAPI:** a confirmação do NM ONE sai pela UAZAPI (`supabase/functions/agendar-atendimento/index.ts:66-77`). Aqui
  só a API oficial da Meta: dentro da janela de 24 h, texto; fora dela, template aprovado (specs 005 e 009).
- **Telefone de Angola:** o `/track` valida e grava em `+244` (`src/pages/TrackPage.tsx:10,66,77`). Aqui é Brasil, E.164 `+55`.
- **Endereço fixo no código** (`agendar-atendimento/index.ts:22`, Tucano/BA) e **expediente fixo no SQL**
  (`supabase/migrations/20260920000000_agenda_publica.sql:10-15,63-76`): viram configuração do tenant.
- **Lock global** `pg_advisory_xact_lock(hashtext('agenda_reservar'))` (`20260920000000_agenda_publica.sql:137`): trava
  todos os escritórios juntos. Aqui o lock é por tenant.
- **Escrita do `/track` direto do navegador** em `leads` e `link_clicks` (`TrackPage.tsx:30-50,75-84`), sem limite e sem
  validação no servidor: aqui o navegador só fala com a API.
- **B3 — leitura de origem** (relatório por campanha, origem no card do lead): fica para a spec de Marketing.
- **Galeria:** não existe no NM ONE (placeholder `src/pages/GaleriaPage.tsx:1-16`, "ainda não foi detalhado"). Nada a migrar.

## Definição do dono

- **Quem usa:** o cliente do escritório (A e B2, sem login) e a equipe (B1, logada).
- **Por quê:** decisão 015 — "o objetivo é migrar esse sistema todo"; "igualzinho, só mexer nos fundos" (Thiago, 29/10).
- **A ideia:** (A) o cliente recebe um link e marca sozinho o atendimento; (B1) a equipe gera links de campanha;
  (B2) quem clica deixa nome e WhatsApp e vira contato com a origem gravada.
- **O que a pessoa vê:** as telas do NM ONE `AgendarPage.tsx`, `UtmGenerator.tsx` e `TrackPage.tsx`, iguais.
- **A DEFINIR:** seguem a proposta padrão (migração do NM ONE, regra de 01/11/2026), listadas em "Decisões".

## Problema

Hoje marcar atendimento exige alguém trocar mensagens com o cliente até achar horário; o link resolve sem ninguém.
E sem origem gravada no contato não se sabe qual campanha traz cliente. O NM ONE já faz as duas coisas, mas com
UAZAPI, telefone de Angola, endereço fixo e escrita direta do navegador no banco.

## Divisão em partes

| Parte | O quê | Camadas |
|---|---|---|
| A | `/agendar/:token`: horários livres e reserva; link gerado pelo agente ou pela equipe | banco, back, front |
| B1 | Gerador de links UTM (`/utm-generator`, logado) | banco, back, front |
| B2 | `/track` público: conta o clique, captura nome e WhatsApp, cria/atualiza contato com a origem | banco, back, front |

## Regras levantadas do NM ONE

### A — agendamento

1. O link é um código aleatório, vale **3 dias**, serve **uma vez** e não revela nada do caso, só o primeiro nome
   (`agendar-atendimento/index.ts:1-12`; `20260920000000_agenda_publica.sql:18-26`).
2. Listar horários: link inexistente → `link_invalido` (404); já usado → `ja_usado` com o horário marcado por extenso;
   vencido → `expirado` (`agendar-atendimento/index.ts:106-144`).
3. Horários: próximos **10 dias**, blocos de **30 min**, seg–sex 8h–17h, nunca 12h–13h, terminar até 17h, **1 h de
   antecedência**; "preferido" 9h–11h30 e 13h30–16h30 (`agendar-atendimento/index.ts:146-160`; `agenda_publica.sql:10-15,52-76`).
4. Qualquer compromisso de qualquer pessoa ocupa o horário; audiência ocupa **2 horas** (`agenda_publica.sql:4-7,86-95`).
5. Reservar: modalidade `presencial` ou `telefone` (padrão presencial); revalida o horário dentro do lock; ocupado →
   `horario_ocupado` (`agendar-atendimento/index.ts:164-177`; `agenda_publica.sql:130-142`).
6. O compromisso vai para o responsável do cliente; sem ele, o administrador (`agenda_publica.sql:144-160`).
7. Depois de marcar: confirmação ao cliente no WhatsApp ("Prontinho, <nome>! ... <quando>, aqui no escritório (<endereço>)")
   e uma nota interna na conversa ("O cliente marcou atendimento ... Já está na agenda.") (`agendar-atendimento/index.ts:179-198`).
8. Data por extenso no fuso `America/Sao_Paulo` ("quinta-feira, 25/09, às 14h") (`agendar-atendimento/index.ts:31-40`).

### B — UTM e `/track`

9. Gerador: `utm_source`, `utm_medium`, `utm_campaign` e o número do WhatsApp obrigatórios; `term` e `content` opcionais
   (`src/components/utm/UtmGenerator.tsx:56-90`); medium de uma lista fixa (`src/lib/constants.ts:43`).
10. O link é `<origem>/track?utm_...&redirect=<wa.me>` (`src/hooks/useUtmLinks.ts:140`).
11. `/track` acha o link pelos três UTM e grava um clique (`TrackPage.tsx:20-50`); o formulário pede nome e WhatsApp e
    grava o lead com os 5 UTM e o `utm_link_id` (`TrackPage.tsx:61-84`).

## Comportamento esperado

### A

1. **Dado** link válido, **quando** abre `/agendar/:token`, **então** vê o primeiro nome, o endereço do escritório (da
   configuração do tenant) e os horários livres dos próximos 10 dias, com os preferidos marcados.
2. **Dado** link usado, **quando** abre, **então** vê "já marcado para <quando>" e nenhum horário.
3. **Dado** link vencido ou inexistente, **quando** abre, **então** vê a mensagem de link vencido/inválido; inexistente
   e de outro tenant respondem igual (404, sem dizer qual).
4. **Dado** dois clientes do mesmo escritório no mesmo horário, **quando** reservam ao mesmo tempo, **então** só um
   consegue; o outro recebe `horario_ocupado` e a lista atualizada.
5. **Dado** dois escritórios, **quando** reservam ao mesmo tempo, **então** um não espera o lock do outro.
6. **Dado** reserva feita, **então** nasce o atendimento marcado, uma tarefa para o responsável (prazo = início), a
   nota interna na conversa e a confirmação ao cliente: texto se a janela de 24 h estiver aberta, senão o template
   configurado; sem template configurado, a reserva vale e a falha de envio fica registrada para a equipe.
7. **Dado** o escritório com Google conectado (spec 006), **quando** lista horários, **então** os ocupados do Google
   também saem da lista; Google fora do ar não derruba a lista (usa só a agenda interna e registra o aviso).
8. **Dado** mais de 30 pedidos por minuto do mesmo IP, **então** `429`.
9. **Dado** o agente numa conversa, **quando** o cliente pede para marcar, **então** o agente gera o link e envia.

### B1

10. **Dado** atendente logado, **quando** gera link sem source, medium, campaign ou número, **então** `422` com o campo.
11. **Dado** número digitado com ou sem `+55`, **então** grava em E.164 `+55` e recusa número fora do Brasil.
12. **Dado** link gerado, **então** volta a URL de rastreio com um código curto do link (não os UTM crus como chave).

### B2

13. **Dado** `/track?l=<codigo>`, **quando** abre, **então** conta um clique (no máximo um por IP por link a cada 30 min).
14. **Dado** nome e WhatsApp válidos, **quando** envia, **então** o contato do tenant do link é criado ou, se o número já
    existe, só ganha a origem (primeira origem não é sobrescrita); depois redireciona para o `wa.me` do escritório.
15. **Dado** código inexistente, **então** a página mostra o formulário de erro sem criar nada (404 igual para outro tenant).
16. **Dado** telefone inválido ou nome vazio, **então** `422` e nada gravado.
17. **Dado** mais de 10 envios por hora do mesmo IP, **então** `429`.

## Cenários de falha (padrão proposto)

- **Primeira execução:** sem `config_agendamento`, o tenant usa o expediente padrão do NM ONE (regra 3) e o link de
  agendamento não é gerado até haver endereço preenchido (o agente avisa a equipe).
- **Meta fora do ar / timeout:** a reserva já está gravada; a confirmação vai para a fila do River com nova tentativa.
- **Credencial da Meta inválida:** reserva vale; aviso para a equipe (spec 005).
- **Repetição:** reservar com o mesmo token duas vezes → a segunda recebe `ja_usado`; `Idempotency-Key` no gerador.
- **Dado inválido:** horário fora da lista → `horario_ocupado`; modalidade desconhecida → `422`.
- **Falha parcial:** reserva, tarefa e uso do link na mesma transação; mensagens ao cliente e nota interna depois, pela fila.

## Dados

Módulo dono: **agenda** (A) e **captacao** (B). Tudo com `tenant_id`, `id uuidv7()`, índice começando por `tenant_id`.

| Migration | Tabela | Colunas e índices |
|---|---|---|
| 0100 | `config_agendamento` (agenda) | PK `tenant_id`; endereco, nome_escritorio, dias_semana `int[]` (padrão 1–5), abre `time` (08:00), fecha `time` (17:00), pausa_inicio/pausa_fim (12:00/13:00), preferido `jsonb` (faixas), duracao_min (30), antecedencia_min (60), horizonte_dias (10), template_confirmacao (nome do template da 009, nulo = sem), atualizado_por, atualizado_em |
| 0101 | `links_agendamento` (agenda) | tenant_id, id, token_hash `bytea` UNIQUE (o token sai uma vez; guarda-se só o hash), contato_id, conversa_id (nulo), criado_por (`ia`/usuario), expira_em (padrão +3 dias), usado_em, atendimento_id. `(tenant_id, contato_id)` |
| 0102 | `atendimentos_marcados` (agenda) | tenant_id, id, contato_id, responsavel_id, inicio, fim, modalidade (CHECK `presencial`/`telefone`), tarefa_id, link_id, status (`marcado`/`desmarcado`). `EXCLUDE USING gist (tenant_id WITH =, tstzrange(inicio, fim) WITH &&) WHERE status = 'marcado'` (precisa `btree_gist`) como segunda barreira |
| 0103 | `links_utm` (captacao) | tenant_id, id, codigo `text` UNIQUE (curto, aleatório), utm_source, utm_medium, utm_campaign, utm_term, utm_content, whatsapp_e164 (CHECK `^\+55\d{10,11}$`), criado_por, criado_em. `(tenant_id, criado_em DESC)` |
| 0104 | `cliques_utm` (captacao) + `origens_contato` (captacao) | cliques: tenant_id, link_id, ip_hash, clicado_em; `(tenant_id, link_id, clicado_em)`. origens: PK `(tenant_id, contato_id)`, link_id, os 5 UTM, capturado_em (primeira origem; `ON CONFLICT DO NOTHING`) |

- **Lock da reserva:** `pg_advisory_xact_lock(hashtextextended('agenda:' || tenant_id::text, 0))` na transação; dentro
  dele, revalida o horário contra `atendimentos_marcados`, `reunioes` marcadas (0035), `tarefas` com prazo e audiências
  (2 h). O `EXCLUDE` segura o que escapar.
- **Token:** 32 bytes aleatórios em base64url; o servidor compara pelo hash (`sha256`); nunca o `id` da linha como token
  (o NM ONE usa o `uuid` da linha, `agendar-atendimento/index.ts:106-110`).
- **Contato:** `contatos` (0003) com `canal = 'whatsapp'` e `id_externo` em E.164 sem `+`, como o webhook já grava.
- `leads` → `contatos`; `lead_tasks` → `tarefas` (0075); `profiles` → `usuarios`.

## Contrato

Rotas novas em `contrato/openapi.yaml`. Públicas: `x-auth: publica`, `x-tenant: token` (o tenant sai do token, nunca
do corpo), `x-limites` por IP. Logadas: `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente`. Toda rota declara `x-agente`.

| Caso de uso | Rota | `x-agente` | Substitui | Parte |
|---|---|---|---|---|
| Horários do link | `GET /v1/publico/agendar/{token}` | `nao`: rota do cliente, sem sessão | `acao: horarios` | A |
| Reservar | `POST /v1/publico/agendar/{token}` (`inicio`, `modalidade`) | `nao`: quem escolhe é o cliente | `acao: reservar` / `agenda_reservar` | A |
| Gerar link de agendamento | `POST /v1/contatos/{id}/link-agendamento` | `sim`: o agente gera e envia na conversa | — (o NM ONE cria por fora) | A |
| Configuração da agenda | `GET`/`PUT /v1/agenda/config` (`PUT` com `x-papel: admin`) | `nao`: configuração do escritório | `ENDERECO` fixo, SQL fixo | A |
| Gerar link UTM | `POST /v1/links-utm` | `sim`: o agente de marketing cria link de campanha | `UtmGenerator` | B1 |
| Listar links UTM | `GET /v1/links-utm` (com contagem de cliques) | `sim`: leitura | `useUtmLinks` | B1 |
| Abrir `/track` | `GET /v1/publico/track/{codigo}` (conta clique, devolve nome do escritório) | `nao`: rota pública | `TrackPage.tsx:30-50` | B2 |
| Enviar contato | `POST /v1/publico/track/{codigo}` (`nome`, `whatsapp`) → `{redirect}` | `nao`: rota pública | `TrackPage.tsx:61-84` | B2 |

- `x-limites`: agendar 30/min por IP; track GET 60/min por IP, POST 10/h por IP; corpo 4 KB (`plataforma/limite`).
- `x-externos`: confirmação → Meta (Graph API, specs 005 e 009), pela fila; Google freebusy (spec 006) quando conectado.
- Erros públicos sem detalhe interno: `link_invalido`, `expirado`, `ja_usado`, `horario_ocupado`.

## Front

- `web/src/features/agendar/` (página pública `/agendar/$token`, igual a `src/pages/AgendarPage.tsx`).
- `web/src/features/captacao/` (`/utm-generator` logado, igual a `UtmGenerator.tsx`; `/track` público, igual a `TrackPage.tsx`, com máscara `+55`).
- Fuso e "por extenso" vêm prontos do servidor (`America/Sao_Paulo`); o navegador não calcula agenda.
- Tela de configuração da agenda dentro de Configurações (campos da 0100).
- Nenhuma chave de terceiro no navegador; páginas públicas sem dado além do primeiro nome.

## Agente integrado

- **Tipo:** Agentic Workflow (A: o agente oferece, gera o link, envia e acompanha a confirmação) e AI-Powered Feature (B1).
- **Ferramentas `x-agente`:** `POST /v1/contatos/{id}/link-agendamento`, `POST /v1/links-utm`, `GET /v1/links-utm`.
- **Não pode:** reservar no lugar do cliente, desmarcar atendimento, mudar a configuração da agenda, criar contato pelo `/track`.
- **Teste que prova:** conversa simulada em que o cliente pede "quero marcar" → o agente chama a ferramenta, a mensagem
  sai com o link (texto na janela, template fora dela) e, após a reserva pelo link, a nota interna aparece na conversa.

## Riscos

- Lock por tenant mal escrito volta ao duplo agendamento → teste de corrida (cenário 4) e o `EXCLUDE`.
- Rota pública vira porta de spam de contatos → limite por IP, corpo pequeno, `422` em telefone fora do Brasil.
- Volta atrás: as rotas públicas saem do roteador; tabelas novas não mexem nas antigas.

## Valor e medição

- **Trabalho manual eliminado:** a troca de mensagens para achar horário; a digitação da origem do contato.
- **Métrica principal:** % de links de agendamento enviados que viram atendimento marcado em 3 dias.
- **Proteção:** zero atendimentos sobrepostos; `429` abaixo de 1% das chamadas legítimas.
- **Eventos:** `agendamento.link_gerado.v1`, `agendamento.marcado.v1`, `captacao.clique.v1`, `captacao.contato_capturado.v1` (sem dado pessoal).
- **Linha de base:** primeira medição. **Comparar em:** 14 dias.

## Critérios de aceitação

Os cenários 1–17 viram testes (Postgres de verdade; corrida do 4 e 5 com duas transações em paralelo).

## Decisões (antes A DEFINIR, proposta padrão)

- Reserva grava `atendimentos_marcados` + `tarefas`, não `reunioes` (que exige evento do Google, 0035).
- Expediente, endereço, nome e template de confirmação: configuração do tenant (0100), padrão = valores do NM ONE.
- Clique contado por código curto, não pelos três UTM (o NM ONE confunde links com os mesmos UTM e números diferentes).
- Primeira origem do contato vence (não sobrescreve).
