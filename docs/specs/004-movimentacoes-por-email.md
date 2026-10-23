# 004 — Movimentações dos processos pelo e-mail

- **Status:** rascunho

## Definição do dono

Respostas do Thiago, com as palavras dele (22/10/2026). O que ele não definiu fica `A DEFINIR`.

- **Quem usa:** o escritório; a ficha atualizada serve a quem atende o cliente no WhatsApp. Papel exato (advogado, atendente, os dois): A DEFINIR.
- **Por quê:** "pra quando ele manda no zap nós já saber o que temos, o que foi feito".
  Foco (22/10): **follow-up** — "não deixar o lead lá esquecido, e sim nosso agente manda mensagem". A cada movimentação, o agente escreve ao cliente pelo WhatsApp.
- **A ideia:** "a cada novo e-mail a IA vai pegar, vai atualizar na base cadastral, na ficha". Um e-mail só, o do escritório (Outlook). O e-mail é ligado ao cliente **pelo número do processo**. Um **agente específico** cuida disso.
- **O que a pessoa vê:** "aparece na caixa de entrada toda movimentação do escritório que sai lá". Como aparece (conversa própria, item na ficha do contato, outro): A DEFINIR.

## A lógica (Thiago, 22/10)

1. Chega e-mail novo na caixa do escritório.
2. A IA lê, acha o número do processo e liga ao cliente.
3. Atualiza a ficha do cliente com a movimentação (o que tem e o que foi feito).
4. O agente de follow-up manda mensagem ao cliente pelo WhatsApp, para o lead não ficar esquecido.
5. Quando o cliente chama no WhatsApp, quem atende (gente ou IA) já sabe o andamento.

Padrão proposto para o que ele não detalhou (ele muda se quiser): a IA lê todos os e-mails e só age nos de
movimentação; e-mail sem processo conhecido fica numa lista "sem cliente" na caixa de entrada; o agente manda
sozinho; fora da janela de 24 h usa template aprovado pela Meta.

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
