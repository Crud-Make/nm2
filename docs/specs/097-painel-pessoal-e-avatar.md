# Spec 097 — Meu Painel pessoal, ranking em pódio e avatar da pessoa

- **Status:** aprovada pelo Thiago (ordem de 22/12/2026)
- **Pedido (Thiago, 22/12/2026, com print):** "cada pessoa da equipe vai aparecer algo personalizado para ela, não vai
  aparecer o de todo mundo, somente as coisas que ela tem que fazer em específico [...] não gostei que ficou tudo do lado
  esquerdo e o ranking do lado direito [...] o ranking poderia ser só um ícone das carinhas [...] primeiro, segundo, terceiro,
  ouro, prata e bronze, num cantinho do dashboard [...] semana por semana ou mês a mês [...] cada um vai poder escolher um
  ícone ou colocar a própria foto [...] organize melhor a parte dos números e das pendências, mais simétrico, inteligente,
  bonito, profissional; pode colocar na tela toda; procure inspirações."

## Escopo

1. **Pendências só da pessoa logada** — inclusive o admin (sai a lista de todo mundo e o "Sem responsável").
2. **Números em faixa simétrica** (4 cartões iguais, largura toda): Prazos fatais · Audiências hoje · Documentos faltando ·
   Tarefas abertas. Clicar filtra a lista abaixo.
3. **Minhas pendências em largura total**: filtro (Todas, Prazos, Audiências, Tarefas, Documentos, Pendências) e grade de
   cartões iguais (2 colunas no computador, 1 no celular). Documento faltando vira um cartão por pasta com os documentos
   em **etiquetas** (até 4 e "+N"), não um texto corrido. Fatal primeiro. Cada cartão leva à tela certa.
4. **Ranking em pódio, pequeno**, no canto do topo do painel: 3 avatares (ouro, prata, bronze), alternância Semana/Mês;
   clicar abre a lista completa num balão. Sai o quadro inteiro do ranking.
5. **Avatar**: em Configurações gerais a pessoa escolhe a foto (já existe) **ou** um avatar ilustrado de um conjunto de
   12 (`avatar-01` a `avatar-12`). Ordem de exibição: foto, senão avatar, senão iniciais.

## Dados

`usuarios.avatar text NULL CHECK (avatar ~ '^avatar-(0[1-9]|1[0-2])$')` (migration 0233).

## Contrato

- `Eu.avatar`; `PUT /v1/eu/avatar {avatar|null}` (atendente).
- `GET /v1/painel/ranking-semana?periodo=semana|mes` (padrão semana); linha ganha `fotoUrl` e `avatar`.
- `GET /v1/painel/pendencias-equipe`: sempre só a pessoa logada; `ItemPendente.faltando[]` (documentos do barema).

## Agente integrado

Sem ferramenta nova: avatar é escolha pessoal; ranking e pendências são leitura de tela (o Caco já lê por
`ver_painel_juridico`). Motivo no `x-agente-motivo`.

## Critérios de aceitação

1. Admin e atendente veem só as próprias pendências.
2. Documento faltando mostra a pasta e cada documento numa etiqueta.
3. O pódio mostra os 3 primeiros da semana; trocar para Mês recalcula o mês corrente (São Paulo).
4. Quem escolheu avatar aparece com ele no pódio e no menu; quem tem foto, com a foto.
5. Avatar fora da lista: 422.
