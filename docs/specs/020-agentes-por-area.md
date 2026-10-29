# 020 — Agentes por área do escritório

- **Status:** aprovada pelo Thiago em 25/10/2026 ("sim aprovado", às specs 020 e 021)
- **Substituída pela 029** (criar agentes) quando ela for aprovada: o Thiago pediu agentes livres como no nm-connect (29/10/2026).

## Definição do dono

- **Quem usa:** o admin do escritório cria e ajusta; o cliente conversa com o agente da área certa sem saber disso.
- **Por quê:** "ja podemos criar agentes especificos? nao vi essa opcao la" (Thiago, 25/10/2026).
- **A ideia:** "um por área do escritório" (Thiago, 25/10, na escolha entre por área, por tarefa, livre ou só editar):
  Trabalhista, Família, Previdenciário... cada área com o próprio agente e as próprias instruções; a mensagem do
  cliente vai para o agente da área certa.
- **O que a pessoa vê:** na página "Agente", a lista de áreas com "Nova área"; cada área com nome, do que ela trata,
  exemplos de mensagens, instruções, ligar/desligar e testar antes de publicar. Na caixa, a conversa mostra a área.
- **Quem da equipe recebe a passagem ou a consulta de uma área:** qualquer um da equipe; a área aparece como etiqueta
  (Thiago, 25/10: "Qualquer um da equipe").
- **Assunto que não é de nenhuma área:** o Atendimento geral responde e tenta achar a área na próxima mensagem
  (Thiago, 25/10).
- **Consultar a equipe sem passar a conversa:** spec 021, vale também para o agente de cada área.

## Problema

Depende da spec 018 (motor, papéis Atendimento e Operador). Com um agente só, as instruções de todas as áreas
dividem o mesmo texto: o prompt cresce, uma área contamina a outra ("prazo de 5 anos" do previdenciário respondido
numa dúvida trabalhista) e o escritório não ajusta uma área sem mexer nas outras. No nm-connect o roteador vazio
sequestrava o número e matava o atendimento (`resolve-turn-agent.ts:19-31`).

## Comportamento esperado

Padrão proposto: as regras do roteador do nm-connect (`docs/produto/estudos/agentes.md`, parte 2; caminhos
relativos ao `Crud-Make/nm-connect`). Cada cenário vira teste.

**A. Criar e ajustar áreas** (admin; atendente só vê)

1. **Nova área.** **Quando** o admin cria uma área com nome (1-60, único no escritório), "do que trata" (1-300) e
   de 3 a 10 exemplos de mensagens de cliente, **então** nasce desligada, com a versão 1 publicada das instruções do
   nicho para áreas (`nicho/advocacia/`), e aparece na lista.
2. **Instruções com versões.** As instruções da área seguem a spec 018, cenários 27 a 31 (rascunho, publicar,
   histórico, reverter, testar antes), com a mesma régua de 10 a 20.000 caracteres (`validation.ts:114`).
3. **Testar com a escolha da área.** O teste mostra para qual área a mensagem iria e com que confiança, além da resposta.
4. **Arquivar.** Arquivar tira a área da escolha no próximo turno; conversa que estava com ela volta ao Atendimento
   geral. Nada é apagado (`app/app/ai/agents/_actions.ts:129-183`).
5. **Limite:** até 20 áreas por escritório.

**B. Escolher a área** (roteador, `resolve-turn-agent.ts:464`, `intent-classifier.ts:1-12`)

6. **Sem área ligada, nada muda.** O turno segue com o Atendimento geral da 018, sem chamar o classificador
   (roteador vazio é inócuo, `resolve-turn-agent.ts:19-31`).
7. **Classificar.** **Dado** áreas ligadas, **quando** a conversa ainda não tem área, **então** um classificador
   (`ia.ModeloRapido`) lê a rajada com o nome, "do que trata" e os exemplos de cada área ligada e devolve
   `{area, confianca}`. Área inventada vale "nenhuma".
8. **Confiança mínima 0,6** (`0085_intent_router.sql:14`): abaixo, o Atendimento geral responde e tenta de novo na
   próxima mensagem.
9. **Grudar.** **Dado** conversa com área, **então** a próxima mensagem vai para a mesma área sem classificar de novo
   (sticky). A área só muda quando o classificador, chamado porque o Atendimento geral ou a área passou a palavra
   (ferramenta `trocar_de_area`), escolhe outra com confiança ≥ 0,6.
10. **O agente da área responde** com: instruções da plataforma + as da área (no lugar das do Atendimento geral) e
    as mesmas ferramentas, vetos, passagem e fechamento da 018.
11. **Registro.** Cada escolha grava área, confiança e resultado (escolheu, abaixo da confiança, nenhuma) sem o texto
    do cliente (`ai_router_decisions`, `0085`).
12. **Falha do classificador:** não derruba o turno; o Atendimento geral responde e o registro marca a falha.

**C. Na caixa**

13. A linha e o cabeçalho da conversa mostram a área ("Trabalhista") quando há; o filtro da caixa ganha "Área".

## Fora do escopo

- Funil e etapa por área (o funil não existe), equipe própria por área (Thiago, 25/10: qualquer um recebe), roteador por
  número de WhatsApp (um roteador por escritório basta), agente por tarefa (follow-up, agenda): spec própria.
- Escolher modelo ou ferramentas por área: papéis prontos (spec 018).

## Dados

Módulo `agente`, migration nova (padrão proposto):

- `agentes`: `papel` ganha `area`; colunas `nome`, `assunto`, `exemplos text[]`, `arquivado_em`; o único
  `(tenant_id, papel)` passa a valer só para `atendimento` e `operador`; único `(tenant_id, lower(nome))` nas áreas não arquivadas.
- `conversas.area_id` (FK de `agentes`, mesmo tenant; dono: módulo conversa).
- `escolhas_de_area`: `tenant_id`, `conversa_id`, `turno_id`, `area_id` (nulo = nenhuma), `confianca`, `resultado`, `criada_em`.

## API

- `GET/POST /v1/agentes/areas`, `PUT /v1/agentes/areas/{id}` (nome, assunto, exemplos), `POST /v1/agentes/areas/{id}/arquivar`:
  admin (GET atendente); `x-agente: nao` (o agente não se reconfigura).
- Rascunho, publicar, versões, testar e ligar das áreas: as rotas da 018 parte 2 por `{id}` do agente.
- `trocar_de_area`: ferramenta interna do turno, sem rota (decisão 007: não é ação que a tela tem) — A CONFIRMAR na revisão.

## Riscos

- Área errada responde com a regra de outra: confiança mínima, grudar, e o Atendimento geral como rede.
- Custo: 1 chamada do Haiku por conversa nova (grudar evita repetir).
- Volta atrás: desligar todas as áreas volta ao comportamento da 018.

## Valor e medição

- **Loop de valor:** cliente escreve → área certa responde com a regra dela → escritório ajusta uma área sem mexer nas outras.
- **Hipótese:** se cada área tiver o próprio agente, caem as passagens ao humano por "não soube responder", porque as
  instruções ficam curtas e específicas.
- **Métrica principal:** % de turnos que passam ao humano por área, antes e depois.
- **Métricas de proteção:** % de escolhas abaixo da confiança; trocas de área por conversa; custo por conversa.
- **Eventos:** `conversa.area_escolhida.v1` (área, confiança; sem texto).
- **Linha de base:** a 018 com um agente só.
- **Comparar em:** 14 dias com as áreas ligadas.

## Como medir

`escolhas_de_area` e `turnos_agente` agregados por área e por dia.
