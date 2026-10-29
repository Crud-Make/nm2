# 029 — Criar agentes

- **Status:** aprovada pelo Thiago em 29/10/2026 ("sim", ao resumo com o que fica de fora)
- **Substitui a 020** (agentes por área), aprovada em 25/10 com a escolha "um por área"; esta troca por agentes livres.

**Fica de fora o que o nm-connect tinha:** escolher provedor, modelo e chave por agente (aqui é o Claude da plataforma,
spec 025); escolher à mão as ferramentas (lá até 27; aqui todo agente criado tem as do Atendimento); freios configuráveis
(passos, tokens, custo: valores fixos da 018); horário por agente (24 h, Thiago 25/10); comandos `#on/#off` (WAHA);
propostas automáticas (flywheel). Todo o resto da tela de criação do nm-connect entra.

## Definição do dono

- **Quem usa:** o admin do escritório cria e ajusta; a equipe vê; o cliente conversa com o agente certo sem saber disso.
- **Por quê:** "mas la nao tem a opcao criar agentes? porquue nao foi feito" (Thiago, 29/10/2026).
- **A ideia:** criar pela tela quantos agentes o escritório quiser, cada um com nome, função e instruções próprias
  (uma área, triagem, pós-venda, cobrança...), como no nm-connect; a mensagem do cliente vai para o agente certo.
- **O que a pessoa vê:** na página "Agente", a lista de agentes com "Novo agente", "Duplicar" e "Arquivar"; cada agente
  com as abas que já existem (instruções com versões, Testar, material, atendimentos). Na caixa, a conversa mostra o agente.

## Comportamento esperado

Cada item diz se é **igual ao nm-connect** ou **diferente, e por quê**. Caminhos relativos ao `Crud-Make/nm-connect`.

**A. Criar e ajustar** (admin; atendente só vê, como lá: `_actions.ts:48-57`)

1. **Novo agente** — igual (`AgentForm.tsx`, `createDefaultAgent.ts:40-220`): nome (1-60, único no escritório), do que
   ele trata (1-300), de 3 a 10 exemplos de mensagens de cliente que são dele, e instruções (10 a 20.000 caracteres,
   `validation.ts:114`). Nasce **desligado**, com a versão 1 das instruções do nicho advocacia.
2. **Versões, Testar e publicar** — igual (`_actions.ts:110-711`): o que a tela "Agente" já faz (spec 018), agora por agente.
   O Testar mostra também para qual agente a mensagem iria e com que confiança.
3. **Material** — igual (`BasesDoAgente.tsx`): cada agente escolhe as fontes da base de conhecimento (spec 022).
4. **Palavras de passar a pessoa** — igual (`AgentForm.tsx:1302-1352`): cada agente tem as suas, além das do nicho.
5. **Duplicar** — igual (`duplicate.ts:72-116`): copia instruções publicadas, palavras e material; nasce desligado,
   "Cópia de <nome>".
6. **Arquivar** — igual (`_actions.ts:129-183`): sai da escolha no próximo turno; conversa que estava com ele volta ao
   Atendimento geral; nada é apagado.
7. **Ligar a números** — igual (`AgentForm.tsx:972-1045`): opcional; sem escolha, atende todos os números e o Instagram.
8. **Limite** — diferente: até 20 agentes por escritório (lá sem limite; aqui o teto de gasto da 023 é por escritório).

**B. Escolher o agente** (roteador — igual, `resolve-turn-agent.ts:464`, `intent-classifier.ts:1-12`)

9. **Sem agente criado ligado, nada muda**: o Atendimento geral responde, sem chamar o classificador (lá o roteador
   vazio derrubava o atendimento, `resolve-turn-agent.ts:19-31`; aqui é inócuo).
10. **Classificar**: conversa ainda sem agente → um modelo rápido lê a mensagem com o nome, a função e os exemplos dos
    agentes ligados ao número da conversa e devolve `{agente, confianca}`; agente inventado vale "nenhum".
11. **Confiança mínima 0,6** (`0085_intent_router.sql:14`): abaixo, o Atendimento geral responde e tenta de novo na
    próxima mensagem.
12. **Grudar**: com agente escolhido, as próximas mensagens vão para ele sem classificar de novo; só troca quando o
    agente passa a palavra (`trocar_de_agente`) e o classificador escolhe outro com confiança ≥ 0,6.
13. **O agente escolhido responde** com as regras da plataforma + as instruções dele e as mesmas ferramentas, vetos,
    retorno (028), consulta à equipe (021), processos (026) e passagem da 018.
14. **Registro e falha**: cada escolha grava agente, confiança e resultado, sem o texto do cliente; falha do
    classificador não derruba o turno (o Atendimento geral responde).

**C. Na caixa**

15. A linha e o cabeçalho da conversa mostram o agente; o filtro da caixa ganha "Agente".

**D. O que continua fixo** — diferente: Operador (ficha e resumo), Leitor e Aviso ao cliente (processos) seguem como
papéis do sistema, um por escritório; lá também eram fixos (`lib/ai/pontos/registro.ts:1-70`).

## Fora do escopo

Os itens do topo ("Fica de fora"); funil e equipe por agente (o funil não existe; qualquer um da equipe recebe, como
na 020); agente que só faz tarefa interna sem falar com o cliente.

## Dados

Módulo `agente` (padrão proposto): `agentes.papel` ganha `criado`, com `nome`, `assunto`, `exemplos text[]`,
`arquivado_em`; o único `(tenant_id, papel)` passa a valer só para os papéis do sistema; único `(tenant_id, lower(nome))`
entre os criados não arquivados. `agentes_numeros` (agente × número do WhatsApp / Instagram). `conversas.agente_id`
(dono: conversa). `escolhas_de_agente` (tenant, conversa, turno, agente nulo = nenhum, confiança, resultado).

## API

Criar, editar, duplicar, arquivar e ligar números: admin, `x-agente: nao` (o agente não se reconfigura). Versões,
publicar, Testar e material: as rotas que já existem, por agente. `trocar_de_agente`: ferramenta do turno com rota
(decisão 007, como 021 e 028). Caminhos exatos: a orquestradora fixa no contrato.

## Riscos

- Agente errado responde: confiança mínima, grudar e o Atendimento geral como rede.
- Custo: 1 chamada do modelo rápido por conversa nova; cabe no teto da 023.
- Volta atrás: desligar os agentes criados volta ao Atendimento geral.

## Valor e medição

- **Hipótese:** com agentes curtos e específicos, caem as passagens ao humano por "não soube responder".
- **Métrica principal:** % de turnos que passam ao humano, por agente, antes e depois.
- **Proteção:** escolhas abaixo da confiança; trocas de agente por conversa; custo por conversa.
- **Eventos:** `conversa.agente_escolhido.v1` (agente, confiança; sem texto). **Comparar em:** 14 dias.
