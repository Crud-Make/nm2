# 004 — Movimentações dos processos pelo e-mail

- **Status:** rascunho

## Definição do dono

Respostas do Thiago, com as palavras dele (22/10/2026). O que ele não definiu fica `A DEFINIR`.

- **Quem usa:** o escritório; a ficha atualizada serve a quem atende o cliente no WhatsApp. Papel exato (advogado, atendente, os dois): A DEFINIR.
- **Por quê:** "pra quando ele manda no zap nós já saber o que temos, o que foi feito".
  Foco (22/10): **follow-up** — "não deixar o lead lá esquecido, e sim nosso agente manda mensagem". A cada movimentação, o agente escreve ao cliente pelo WhatsApp.
- **A ideia:** "a cada novo e-mail a IA vai pegar, vai atualizar na base cadastral, na ficha". Um e-mail só, o do escritório (Outlook). O e-mail é ligado ao cliente **pelo número do processo**. Um **agente específico** cuida disso.
- **O que a pessoa vê:** "aparece na caixa de entrada toda movimentação do escritório que sai lá". Como aparece (conversa própria, item na ficha do contato, outro): A DEFINIR.

## A definir com o Thiago

- Que e-mails entram: todos da caixa, ou só tribunais e intimações?
- O agente manda sozinho ou a mensagem fica como rascunho para o advogado aprovar?
- Fora da janela de 24 h só vale template aprovado pela Meta (pago): texto do template.
- E-mail sem número de processo, ou com processo que não está em nenhuma ficha: o que acontece?
- O processo já existe cadastrado no sistema, ou nasce do primeiro e-mail?

## Problema

A DEFINIR (exemplo real de e-mail de movimentação e quantos chegam por dia).

## Comportamento esperado

A DEFINIR após a aprovação.

## Fora do escopo

A DEFINIR.

## Dados

A DEFINIR (provável: processos por tenant, movimentações com `UNIQUE(tenant_id, id do e-mail)`).

## API

A DEFINIR. Integração externa: Microsoft Graph (`Mail.Read`, assinatura de webhook), um app registrado no Entra.

## Riscos

E-mail de cliente é dado pessoal e sigiloso (LGPD, sigilo profissional); conta do escritório conectada por OAuth,
token cifrado; a IA pode ligar o e-mail ao processo errado.

## Como medir

A DEFINIR.
