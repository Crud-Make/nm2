# Spec 096 — Pendências por pessoa no Meu Painel, a partir da controladoria

- **Status:** aprovada pelo Thiago (ordem de 22/12/2026)
- **Pedido (Thiago, 22/12/2026):** "você vai saber o que tem para cada um com base na controladoria, porque na
  controladoria o administrador vai delegar as tarefas, vai colocar o advogado responsável, o estagiário responsável [...]
  se alguma coisa estiver pendente de documento vai aparecer no dashboard da pessoa como pendente, e a descrição do que é:
  pasta de tal pessoa e falta isso e isso [...] uma lista para cada pessoa do que tem pendente para ela, não somente os
  números [...] ao clicar, a pessoa já vai ser direcionada diretamente para a tarefa, para a parte da plataforma que ela
  precisa [...] coloca coisas de exemplo e o nome da pessoa para quem foi direcionado."

## O que entra

No bloco "Pendências e prazos" do Meu Painel jurídico (spec 095), a lista por pessoa passa a ter **o que fazer**, item a
item, vindo da controladoria e das tarefas:

1. **Documento faltando** — pasta com itens do barema ainda `pendente`: um item por pasta, "Pasta de <cliente>: faltam RG,
   Comprovante de residência" (até 5 nomes e "+N"). Vai para o **advogado e o estagiário da pasta**. Clique abre
   `/controladoria/<id>?aba=barema` já na aba e rolado até a lista.
2. **Pendência da pasta** — `pendencias_cliente` abertas (sem processo, divergência, falta de documento, cliente novo,
   outro), com o texto. Vai para o advogado e o estagiário da pasta. Clique abre `/controladoria/<id>?aba=pendencias`.
3. **Tarefa** — tarefa não concluída, para cada responsável dela, com a pasta do cliente quando houver e o prazo (fatal
   em destaque). Clique abre `/tarefas?aberto=<id>`.

Pasta sem advogado nem estagiário cai em **"Sem responsável"** (só o admin vê), para o admin delegar.

Quem vê: o **admin vê todas as pessoas**; os demais veem **só a própria lista**. Ordem dos itens: fatal, depois prazo mais
próximo, depois tarefa > pendência > documento, depois o mais antigo. Até 50 itens por pessoa, com o total real.

**Exemplo:** quando o escritório ainda não tem nenhuma pendência, o bloco mostra uma prévia marcada "Exemplo" com nomes
fictícios (Ana Souza — advogada; Bruno Lima — estagiário) para a equipe ver como vai ficar; some assim que houver dado real.

## Contrato

`GET /v1/painel/pendencias-equipe` (atendente) → `PendenciasDaEquipe { pessoas: [{ usuarioId?, nome, papelNaPasta?,
total, fatais, itens: [ItemPendente] }] }`. `ItemPendente { tipo: documento|pendencia|tarefa, id, titulo, detalhe?,
clienteId?, clienteNome?, prazo?, fatal, papel: advogado|estagiario|responsavel, destino }`. `destino` é o caminho da tela.

A aba da pasta aceita `?aba=` (barema, pendencias, ...): a pasta abre direto nela.

## Agente integrado

Sem ferramenta nova: o Caco já lê pendências (`registrar_pendencia`, rodada da spec 078) e o painel (`ver_painel_juridico`).
Motivo no `x-agente-motivo`.

## Critérios de aceitação

1. Dada a pasta da Maria com advogado Ana e estagiário Bruno e barema sem RG, então Ana e Bruno veem "Pasta de Maria:
   faltam RG"; clicar abre a pasta da Maria na aba do barema.
2. Dado o atendente Bruno, então ele vê só a própria lista; o admin vê todos e "Sem responsável".
3. Dada tarefa fatal do Bruno, então ela vem primeiro, com o selo de prazo.
4. Pasta arquivada, pendência resolvida, item recebido e tarefa concluída não aparecem; nada de outro escritório.
5. Sem nenhuma pendência no escritório, aparece a prévia "Exemplo".
