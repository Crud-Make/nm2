---
name: trazer-do-nm-one
description: Use quando o Thiago pedir para trazer uma tela ou função do NM ONE para o NM 2.0 ("no NM ONE a tela X faz A e B, quero aqui"). Os consultores varrem o NM ONE e a Meta, a orquestradora monta a spec sozinha com as regras de lá como padrão proposto e pede só o "aprovado". Acione com "/trazer-do-nm-one", "trazer do NM ONE", "quero aqui o que o NM ONE fazia".
---

# Trazer do NM ONE

Thiago (24/10/2026, valendo também para o NM ONE): "eu nao posso demora 16 minutos pra toma uma desisao pra uma feature". A spec sai rápida;
o "aprovado" dele continua obrigatório (trava do PR).

Esta é para uma função solta do NM ONE dentro de tela que o NM 2.0 já tem. Módulo inteiro, tela incluída
(decisão 015): `raspar-nm-one`.

## Passos

0. **Estudo pronto?** Se `docs/produto/estudos/<area>.md` existe, partir dele: as colunas
   "Para o escritório" e "Melhor no NM 2.0" viram o padrão proposto e o passo 1 só completa o que falta. Área nunca
   estudada: o passo 1 cobre tudo.
1. **Lançar na mesma mensagem**, em segundo plano:
   - `consultor-nm-one` com o pedido do Thiago nas palavras dele: como a tela ou função funcionava (regras, ordem,
     casos de borda, pegadinhas, modelo de dados), com `arquivo:linha`, e o que **não** existia lá;
   - `consultor-meta`, só se tocar na Meta (envio, webhook, template, grupo, Instagram, preço).
2. **Enquanto rodam**, ler o que o NM 2.0 já tem: specs em `docs/specs/` que cobrem parte do pedido, migrations e
   `contrato/openapi.yaml`. O que já está aprovado em outra spec não se repete; vira referência.
3. **Escrever a spec** `docs/specs/NNN-<nome>.md` (modelo `_modelo.md`), status `rascunho`:
   - "Definição do dono": o pedido com as palavras dele; o que ele não disse fica `A DEFINIR`;
   - "Comportamento esperado": as regras do NM ONE como padrão proposto, com `arquivo:linha`;
   - cenários de falha óbvios numa linha cada (`rules/spec.md`) e "Valor e medição" (`engenharia-de-engajamento`);
   - o que depende de peça que não existe (IA da fase 2, UAZAPI, Supabase) vai para "Fora do escopo" com o motivo.
4. **Uma pergunta só, e só se mudar o banco ou o produto** (AskUserQuestion, até 4 itens, recomendada primeiro):
   ex.: "uma conversa por número?", "setor agora ou com a IA?". Detalhe técnico é padrão proposto, não pergunta.
5. **Mostrar o resumo** (5 linhas) e o caminho da spec.
6. **Status `migração do NM ONE`** (Thiago, 01/11/2026: migração não espera "aprovado"): abrir o PR da spec e rodar o
   `/feature-pequena` (ou a `entregar-feature`, se for grande) na hora. Só o que **não existe no NM ONE** pede o "aprovado".

## Proibido

- Copiar código do NM ONE: só a regra.
- Trazer o que o NM 2.0 descartou de propósito (UAZAPI/WAHA/QR code, Supabase, campanha em massa).
- Mais de uma rodada de perguntas antes do resumo.
