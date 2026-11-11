# 048 — Migração do NM ONE: Entrevistas (recrutamento)

- **Status:** migração do NM ONE — aprovada pelo Thiago em 03/11/2026 ("aprovada as specs")
- **Base:** decisão 015 (NM ONE vira o front), 003 (dados), 007 (integração agêntica), 008 (mídia), 010 (provedor de
  IA), 013 (central de chaves), specs 002 (sessão e limite), 005 e 009 (envio e templates da Meta), 023 (teto de gasto da IA).

Todo `arquivo:linha` sem pasta é do clone do NM ONE (`scratchpad/nm-one`). Regra, não código: nada é copiado.

## O que fica de fora (no topo)

- **UAZAPI:** o convite sai pela UAZAPI (`supabase/functions/send-candidate-whatsapp/index.ts:26,79-90`). Aqui só a API
  oficial da Meta; candidato nunca falou com o escritório, então o convite é **sempre template** (fora da janela de 24 h).
- **Link do Meet inventado:** `create-meet-interview/index.ts:57-65` gera um código aleatório em formato de Meet, que
  não é uma sala de verdade. Aqui o link da reunião é **informado à mão** pela equipe (sem integração de vídeo).
- **Português de Angola** nos prompts e na tela (`analyze-interview/index.ts:57-59`; `CandidateCard.tsx:8` "Registado").
  Aqui pt-BR; telefone Brasil E.164 `+55`.
- **OpenAI chamada da edge function** (`analyze-candidate-photo/index.ts:37`, `analyze-interview/index.ts:53`): aqui o
  provedor da decisão 010, no servidor, com custo na 023. Nenhuma chave no navegador.
- **Aprovação automática da assinatura** (`analyze-candidate-photo/index.ts:109`: `confianca >= 50` → `approved`) e
  **troca do nome pelo lido na foto** (`:115`): aqui a IA só sugere; aprovar ou recusar é de pessoa.
- **Transcrição ao vivo no navegador** (`src/contexts/CallContext.tsx:177`): fora. Aqui a transcrição é colada ou enviada
  como arquivo de texto (`.txt`/`.vtt`, o que o Meet e o Teams exportam). Transcrever áudio no servidor exige provedor
  de fala, decisão nova.

## Definição do dono

- **Quem usa:** a equipe que contrata (Pedro e quem ele indicar) e o candidato (link público, sem login).
- **Por quê:** decisão 015 — "migrar esse sistema todo"; tela "igualzinha, só mexer nos fundos" (Thiago, 29/10).
- **A ideia:** cadastrar o candidato, mandar um link para ele enviar foto do nome e da assinatura, a IA analisar,
  marcar a entrevista, convidar pelo WhatsApp e, depois, avaliar a transcrição.
- **O que a pessoa vê:** `src/pages/InterviewsPage.tsx`, `src/pages/InterviewFormPage.tsx`, `CandidateCard.tsx`,
  `CandidateDetailModal.tsx`, iguais.
- **A DEFINIR:** seguem a proposta padrão (regra de 01/11/2026), listadas em "Decisões".

## Divisão em partes

| Parte | O quê | Camadas |
|---|---|---|
| a | Candidatos (lista, cadastro, status) e link público `/interview/:token` com foto de nome e assinatura analisada pela IA | banco, back, front |
| b | Transcrição (colada ou arquivo) e avaliação pela IA | banco, back, front |
| c | Agendamento da entrevista (data, hora, link da reunião à mão) e convite por template Meta | banco, back, front |

## Regras levantadas do NM ONE

1. Candidato: nome, e-mail, telefone, vaga, notas, token único, foto, análise da assinatura, status da assinatura
   (`pending`), status (`registered`), nota e análise da entrevista, link da reunião
   (`supabase/migrations/20260211025341_f9754ed5-c1aa-4c8c-98ca-42a4770299cb.sql:7-26`).
2. Status: Registado → Agendado → Entrevistado → Aprovado / Rejeitado (`src/components/interviews/CandidateCard.tsx:6-12`).
3. Link público: o candidato tira foto ou envia imagem do nome escrito à mão e da assinatura
   (`src/pages/InterviewFormPage.tsx:49-73,164-170`).
4. Análise da foto devolve `nome_legivel`, `nome_extraido`, `assinatura_presente`, `assinatura_autentica`,
   `qualidade_imagem`, `confianca`, `observacoes` (`analyze-candidate-photo/index.ts:44-75`).
5. Sessão de entrevista: transcrição, análise, nota, sentimento, duração (`20260211025341_...sql:29-42`).
6. Avaliação: nota geral e quatro notas 0–10 (comunicação, conhecimento técnico, postura, adequação à vaga), pontos
   fortes e fracos, recomendação (`Contratar`/`Considerar`/`Nao recomendado`), resumo, perguntas não respondidas;
   grava na sessão e copia a nota para o candidato (`analyze-interview/index.ts:74-84,127-135`).
7. Convite: mensagem com data, hora e link da reunião (`send-candidate-whatsapp/index.ts:115-121`); marcar muda o
   status para `interview_scheduled` (`create-meet-interview/index.ts:69-72`).
8. Erros do provedor: 429 e 402 voltam distintos (`analyze-interview/index.ts:97-107`).

## Comportamento esperado

### a — candidatos e link público

1. **Dado** atendente logado, **quando** cadastra candidato com nome, vaga e WhatsApp, **então** nasce com status
   `registrado`, assinatura `pendente` e um link público com token de 32 bytes (guarda-se só o hash), válido 7 dias.
2. **Dado** WhatsApp fora do Brasil ou sem DDD, **então** `422`; com ou sem `+55` grava em E.164 `+55`.
3. **Dado** link válido, **quando** o candidato envia a foto (JPEG/PNG/HEIC até 8 MB), **então** a imagem é guardada
   (decisão 008), a análise vai para a fila e a página mostra "recebido".
4. **Dado** link usado, vencido, inexistente ou de outro tenant, **então** a mesma resposta 404, sem dizer qual.
5. **Dado** análise pronta, **então** o candidato mostra a sugestão da IA (nome lido, assinatura presente/autêntica,
   confiança, observações); o status da assinatura continua `pendente` até uma pessoa marcar `aceita` ou `recusada`.
6. **Dado** o nome lido diferente do cadastrado, **então** a tela mostra os dois; o cadastro não muda sozinho.
7. **Dado** mais de 10 envios por hora do mesmo IP, **então** `429`.
8. **Dado** teto de gasto da IA atingido (023), **então** a análise fica `nao_analisada` e a equipe vê o aviso.

### b — transcrição e avaliação

9. **Dado** candidato `agendado` ou `entrevistado`, **quando** a equipe cola a transcrição ou envia `.txt`/`.vtt`
   (até 200 KB), **então** a sessão é gravada e o candidato passa a `entrevistado`.
10. **Dado** transcrição gravada, **quando** pede a avaliação, **então** a IA devolve as notas e a recomendação da regra 6,
    em pt-BR, e a nota geral aparece no card.
11. **Dado** recomendação `Contratar`, **então** o status **não** muda: aprovar ou rejeitar é botão da pessoa (registra quem e quando).
12. **Dado** transcrição vazia ou só com espaços, **então** `422`.
13. **Dado** provedor fora do ar ou 429, **então** a avaliação fica `falhou` com nova tentativa na fila; a transcrição não se perde.

### c — agendamento e convite

14. **Dado** candidato `registrado`, **quando** a equipe informa data, hora e link da reunião (`https://` obrigatório),
    **então** o status vai a `agendado` e nasce uma tarefa para o responsável (prazo = início, spec 045).
15. **Dado** entrevista agendada, **quando** a equipe envia o convite, **então** sai o template configurado (nome, data
    por extenso em `America/Sao_Paulo`, link) pela API oficial; sem template configurado, `409` com a orientação.
16. **Dado** convite já enviado para o mesmo horário, **quando** clica de novo, **então** não reenvia (idempotência).
17. **Dado** credencial da Meta inválida ou Meta fora do ar, **então** o envio fica `falhou` com o motivo e nova tentativa.

## Cenários de falha (padrão proposto)

- **Primeira execução:** sem template de convite, a parte c mostra o passo para criar o template (spec 009).
- **Timeout do provedor de IA:** 30 s; vai para a fila (River) com até 3 tentativas.
- **Repetição:** foto reenviada pelo mesmo link substitui a anterior até alguém decidir; depois da decisão o link fecha.
- **Dado inválido:** imagem que não é imagem (checagem pelo conteúdo, decisão 008) → `422`.
- **Falha parcial:** agendamento e tarefa na mesma transação; convite depois, pela fila.

## Dados

Módulo dono: **recrutamento** (novo, `back/internal/recrutamento/`). Tudo com `tenant_id`, `id uuidv7()`, índice
começando por `tenant_id`, chave estrangeira composta `(tenant_id, id)`.

| Migration | Tabela | Colunas e índices |
|---|---|---|
| 0105 | `candidatos` | nome, email, whatsapp_e164 (CHECK `^\+55\d{10,11}$`), vaga, notas, status (CHECK `registrado`/`agendado`/`entrevistado`/`aprovado`/`rejeitado`), decidido_por, decidido_em, responsavel_id → `usuarios`, criado_por, criado_em, atualizado_em. `(tenant_id, status, criado_em DESC)` |
| 0106 | `links_candidato` | candidato_id (CASCADE), token_hash `bytea` UNIQUE, expira_em (+7 dias), usado_em. `(tenant_id, candidato_id)` |
| 0107 | `assinaturas_candidato` | candidato_id UNIQUE por tenant, midia_id (arquivo da decisão 008), analise `jsonb` (regra 4), situacao_analise (`pendente`/`pronta`/`nao_analisada`/`falhou`), decisao (`pendente`/`aceita`/`recusada`), decidido_por, decidido_em |
| 0108 | `entrevistas` | candidato_id, inicio, fim, link_reuniao (CHECK `^https://`), tarefa_id, transcricao `text` (até 200 KB), avaliacao `jsonb` (regra 6), nota_geral `numeric(3,1)` (0–10), situacao_avaliacao (`pendente`/`pronta`/`falhou`), criado_por, criado_em. `(tenant_id, candidato_id, inicio DESC)` |
| 0109 | `convites_entrevista` | entrevista_id, template, mensagem_id_meta, situacao (`na_fila`/`enviado`/`falhou`), motivo, enviado_em. UNIQUE `(tenant_id, entrevista_id)` (idempotência do cenário 16) |

- Mudança de status por `UPDATE ... WHERE status = <esperado> RETURNING` (sem linha → `409`).
- Custo da IA no registro da 023, por tenant.

## Contrato

Rotas logadas: `x-auth: sessao`, `x-tenant: sessao`, `x-papel: atendente` (decidir candidato: `admin`). Pública:
`x-auth: publica`, `x-tenant: token`, limite por IP. Toda rota declara `x-agente`.

| Caso de uso | Rota | `x-agente` | Substitui | Parte |
|---|---|---|---|---|
| Listar candidatos | `GET /v1/candidatos?status&busca` | `sim`: leitura | `useCandidates` | a |
| Cadastrar | `POST /v1/candidatos` (devolve o link uma vez) | `sim`: o agente cadastra quem pediu vaga pelo WhatsApp | `useCandidates` insert | a |
| Ver candidato | `GET /v1/candidatos/{id}` (com análise e entrevistas) | `sim`: leitura | `CandidateDetailModal` | a |
| Decidir assinatura | `POST /v1/candidatos/{id}/assinatura` (`aceita`/`recusada`) | `nao`: a IA nunca aprova sozinha | `analyze-candidate-photo:109` | a |
| Aprovar / rejeitar | `POST /v1/candidatos/{id}/decisao` (`x-papel: admin`) | `nao`: contratar é decisão de pessoa | status manual | a |
| Página do candidato | `GET /v1/publico/candidato/{token}` | `nao`: rota pública | `InterviewFormPage` | a |
| Enviar foto | `POST /v1/publico/candidato/{token}/foto` (multipart) | `nao`: rota pública | upload + `analyze-candidate-photo` | a |
| Gravar transcrição | `POST /v1/entrevistas/{id}/transcricao` | `nao`: o texto vem da pessoa que entrevistou | `CallContext` | b |
| Avaliar | `POST /v1/entrevistas/{id}/avaliacao` | `sim`: o agente pede a avaliação e resume para a equipe | `analyze-interview` | b |
| Agendar | `POST /v1/candidatos/{id}/entrevistas` (`inicio`, `fim`, `linkReuniao`) | `sim`: o agente marca a partir do horário combinado | `create-meet-interview` | c |
| Convidar | `POST /v1/entrevistas/{id}/convite` | `sim`: o agente envia o convite por template | `send-candidate-whatsapp` | c |

- `x-limites`: lista até 50 por página; foto 8 MB, 10/h por IP; transcrição 200 KB; avaliar 20/h por tenant.
- `x-externos`: provedor de IA (decisão 010); Meta Graph API (specs 005 e 009) no convite.

## Front

`web/src/features/entrevistas/` (`/interviews`, logado) e a página pública `/interview/$token`, iguais ao NM ONE, com
texto em pt-BR ("Registrado", "contato", "celular"). A análise aparece como sugestão com o botão de decisão ao lado.
Fuso e datas por extenso vêm do servidor. Nenhuma chave de terceiro no navegador.

## Agente integrado

- **Tipo:** AI-Powered Feature (a IA lê a assinatura e avalia a entrevista; a pessoa decide) + Agentic Workflow na parte c
  (o agente agenda e convida).
- **Ferramentas `x-agente`:** listar/ver/cadastrar candidato, agendar entrevista, enviar convite, pedir avaliação.
- **Não pode:** aceitar ou recusar assinatura, aprovar ou rejeitar candidato, alterar o nome do candidato, enviar texto
  livre ao candidato fora da janela.
- **Teste que prova:** com recomendação `Contratar` e confiança 99, o candidato continua `entrevistado` e a assinatura
  `pendente`; a rota de decisão chamada com credencial do agente responde `403`; o convite pela ferramenta do agente
  sai como template.

## Riscos

- Foto de assinatura é dado pessoal: guardada cifrada no disco da decisão 008, servida só a quem está logado no tenant,
  fora de log. Apagar o candidato apaga a foto.
- Viés da IA na avaliação → a nota é sugestão, a decisão registra quem decidiu.
- Volta atrás: módulo novo, tabelas novas, nada antigo alterado.

## Valor e medição

- **Trabalho manual eliminado:** conferir assinatura a olho, escrever o convite, resumir a entrevista.
- **Métrica principal:** tempo do cadastro ao convite enviado.
- **Proteção:** 0 candidatos aprovados sem pessoa registrada; custo de IA por candidato dentro do teto da 023.
- **Eventos:** `candidato.cadastrado.v1`, `candidato.assinatura_analisada.v1`, `entrevista.agendada.v1`,
  `entrevista.avaliada.v1`, `candidato.decidido.v1` (sem dado pessoal).
- **Linha de base:** primeira medição. **Comparar em:** 30 dias.

## Critérios de aceitação

Os cenários 1–17 viram testes (Postgres de verdade; IA e Meta com falso só na fronteira).

## Decisões (antes A DEFINIR, proposta padrão)

- Link da reunião informado à mão; sem integração de vídeo nesta spec.
- Transcrição colada ou `.txt`/`.vtt`; áudio transcrito no servidor depende de decisão nova de provedor de fala.
- Link do candidato vale 7 dias e fecha quando a assinatura é decidida.
- Convite sempre por template (o candidato nunca abriu a janela de 24 h).
