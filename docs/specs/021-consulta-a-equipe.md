# 021 — Consulta à equipe sem passar a conversa

- **Status:** aprovada pelo Thiago em 25/10/2026 ("sim aprovado", às specs 020 e 021)

## Definição do dono

- **Quem usa:** o agente de atendimento (spec 018) pergunta; o advogado responde; o cliente segue atendido.
- **Por quê:** "no nm connect tem uma opcao que ele nao manda pro advogado somente ele vem em chat e manda o que ta
  acontecendo sem interromper o fluxo" (Thiago, 25/10/2026).
- **A ideia:** quando o agente precisa de uma decisão ou informação de pessoa, ele não passa a conversa: abre uma
  consulta para a equipe explicando o que está acontecendo, diz ao cliente que vai confirmar, e continua dono da conversa.
  A equipe responde; o agente leva a resposta ao cliente.
- **O que a pessoa vê:** a consulta na caixa (com o que o agente precisa e três respostas possíveis) e um aviso na Central.
- **Conversar com o agente sobre a consulta** ("o que o cliente disse sobre o prazo?"): depois (Thiago, 25/10).
- **Quem responde:** qualquer um da equipe, também nas consultas de uma área (Thiago, 25/10; spec 020).

## Problema

Hoje (spec 018) o agente só tem duas saídas: responder ou passar a conversa. Para uma dúvida pequena ("o escritório
aceita esse tipo de caso?", "podemos remarcar para sexta?") passar a conversa tira o cliente do atendimento automático
e põe trabalho manual na equipe, o contrário de `rules/produto.md`. No nm-connect, sem a consulta, a IA prometia "vou
verificar com o advogado" sem ninguém saber (`before-send.ts:454-488`, medição de 16/09/2026: 5 de 7 promessas vazavam).

## Comportamento esperado

Padrão proposto: as regras do "caso humano" do nm-connect (caminhos relativos ao `Crud-Make/nm-connect`).

**A. O agente abre a consulta**

1. **Ferramenta `consultar_equipe`** (título ≤ 200, o que está acontecendo ≤ 4000, o que falta ≤ 1000, tipo:
   agendamento, dúvida, documento, financeiro, outro). **Quando** o agente chama, **então** nasce a consulta
   `aguardando_equipe` com as últimas falas congeladas, o aviso na Central e o agente **continua** o turno
   (`human-cases.ts:72-85`, `inbound-turn.ts:510-519`).
2. **Ao cliente**, o agente diz só que vai confirmar e volta com a resposta; nunca causa técnica nem o texto da consulta
   (`inbound-turn.ts:884-893`). Sem ninguém da equipe disponível, não promete prazo (`disponibilidade.ts:120-170`).
3. **Uma consulta aberta por conversa;** a segunda tentativa volta "já existe consulta aberta" ao modelo (`human-cases.ts:182-205`).
4. **Promessa só com consulta.** Veto novo na cadeia da 018: mensagem que promete que alguém da equipe vai verificar,
   sem consulta aberta na conversa, é vetada. 2º veto no turno: o sistema abre a consulta sozinho com a mensagem barrada
   como resumo e confere a cadeia inteira de novo (`before-send.ts:454-488`, `inbound-turn.ts:3828-3865`).
   Falha do classificador nunca libera (igual à 018).

**B. A equipe responde** (atendente ou admin)

5. **Três respostas**, com texto de 1 a 4000, nenhuma pré-selecionada (bug lá: "Concluí" vinha marcado):
   - **Resolvi** → o agente leva a resposta ao cliente com as palavras dele e encerra o assunto;
   - **Preciso de informação do cliente** → a consulta vai para `aguardando_cliente` e o agente pergunta ao cliente;
   - **Assumir a conversa** → a conversa passa ao humano (spec 018, cenário 13) e a consulta fecha.
   (`reply/route.ts:56-60`, `case-copy.ts:101-120`)
6. **Atômico:** a resposta muda o estado e enfileira o turno de retorno na mesma transação; consulta que não está
   esperando a equipe dá `409` (`human-cases.ts:193-203`, bug 1 lá).
7. **O agente retoma** pelo turno normal da 018, com a instrução da equipe na abertura; nunca reinterpreta a decisão
   (`case-reply-turn.ts:136-176`).
8. **Cliente responde ao que faltava.** Com a consulta em `aguardando_cliente`, o contexto do turno leva o id e o que a
   equipe pediu; quando o cliente responde, o agente chama `atualizar_consulta` e ela volta a `aguardando_equipe`
   (`human-cases.ts:215-240`; sem o id no contexto a ferramenta era inalcançável, bug 5 lá).
9. **Cliente escreve com consulta aberta:** o turno segue normal; a consulta aberta libera o veto de promessa.

**C. Ninguém respondeu**

10. Consulta `aguardando_equipe` parada há 24 h abre aviso na Central, no máximo 3 vezes; contar não mexe na data da
    consulta (`case-stale-watcher/route.ts:84-160`). Sem cobrança por WhatsApp.
11. O agente pode fechar uma consulta aberta quando o cliente resolveu sozinho, registrando que foi o agente
    (`human-cases.ts:395-420`).

**D. Na tela**

12. Na conversa, faixa "Consulta à equipe" com o título, o que está acontecendo, o que falta e as três respostas;
    histórico das consultas fechadas. Na caixa, filtro "Com consulta aberta". Vocabulário sem "IA" (`telas.md`):
    "O atendimento automático pediu ajuda".

## Fora do escopo

- Conversar com o agente sobre a consulta (chat só de leitura do nm-connect, `conversa-do-caso.ts`): depois (Thiago, 25/10).

- Aviso da consulta no WhatsApp da equipe: fora da janela de 24 h exige template (Meta); fica para depois.
- Mover etapa do funil ao abrir (o funil não existe). Cliente sumido em `aguardando_cliente`: follow-up é spec própria.

## Dados

Módulo `agente`, migration nova (padrão proposto): `consultas` (`tenant_id`, `conversa_id`, `status`
`aguardando_equipe | aguardando_cliente | resolvida | assumida | cancelada`, `tipo`, `titulo`, `situacao`, `falta`,
`origem` `agente | veto`, `falas jsonb`, `cobrancas smallint`, `aberta_em`, `fechada_em`; índice único parcial de uma
aberta por conversa) e `eventos_consulta` (`tipo`, `quem` `agente | equipe | cliente | sistema`, `usuario_id`, `texto`, `criado_em`).
Transição = um UPDATE condicional com o estado de origem no WHERE + o INSERT do evento.

## API

- `GET /v1/conversas/{id}/consultas` — `x-agente: nao` (o agente recebe no contexto).
- `POST /v1/consultas/{id}/responder` (`acao`, `texto`) — atendente; `x-agente: nao` (é a decisão humana).
- `consultar_equipe` e `atualizar_consulta`: ferramentas do turno sem rota — A CONFIRMAR na revisão da decisão 007.
  **Resolvido na integração (29/10):** pela decisão 007 (toda ferramenta é rota) e pelo teste do contrato, cada uma ganha
  rota com `x-agente: executar`: `POST /v1/conversas/{id}/consultas` (`consultar_equipe`), `POST /v1/consultas/{id}/atualizar`
  (`atualizar_consulta`) e `POST /v1/consultas/{id}/fechar` (`fechar_consulta`, cenário 11). Filtro da caixa:
  `comConsulta=true` em `GET /v1/conversas`. Aviso novo `consulta_equipe` na Central.

## Riscos

- O agente promete e não consulta: veto 4 e o fail-safe. A equipe ignora: cobrança limitada a 3.
- Volta atrás: sem a ferramenta no turno, o agente volta às duas saídas da 018.

## Valor e medição

- **Loop de valor:** agente consulta → equipe responde em um clique → cliente recebe a resposta sem trocar de interlocutor.
- **Hipótese:** com a consulta, caem as conversas passadas ao humano por dúvida pequena, porque a equipe responde sem assumir.
- **Métrica principal:** % de turnos que passam ao humano (antes × depois).
- **Métricas de proteção:** tempo até a equipe responder; consultas cobradas 3 vezes; promessas vetadas.
- **Eventos:** `consulta.aberta.v1`, `consulta.respondida.v1` (ação), sem texto.
- **Linha de base:** a 018 sem consulta. **Comparar em:** 14 dias.
