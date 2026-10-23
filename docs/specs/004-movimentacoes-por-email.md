# 004 — Movimentações dos processos pelo e-mail

- **Status:** aprovada pelo Thiago em 22/10/2026

## Definição do dono

Respostas do Thiago, com as palavras dele (22/10/2026). O que ele não definiu fica `A DEFINIR`.

- **Quem usa:** o escritório; a ficha atualizada serve a quem atende o cliente no WhatsApp. Papel exato (advogado, atendente, os dois): A DEFINIR.
- **Por quê:** "pra quando ele manda no zap nós já saber o que temos, o que foi feito".
  Foco (22/10): **follow-up** — "não deixar o lead lá esquecido, e sim nosso agente manda mensagem". A cada movimentação, o agente escreve ao cliente pelo WhatsApp.
- **A ideia:** "a cada novo e-mail a IA vai pegar, vai atualizar na base cadastral, na ficha". Um e-mail só, o do escritório (Outlook). O e-mail é ligado ao cliente **pelo número do processo**. Um **agente específico** cuida disso.
- **O que a pessoa vê:** "aparece na caixa de entrada toda movimentação do escritório que sai lá". Como aparece (23/10): **"Aba própria 'Movimentações'"** na caixa de entrada.
- **Escopo (23/10):** "Ligar o Outlook de verdade", "Parte B: ver na tela" e "Parte C: follow-up no WhatsApp".

## A lógica (Thiago, 22/10)

1. Chega e-mail novo na caixa do escritório.
2. A IA lê, acha o número do processo e liga ao cliente.
3. Atualiza a ficha do cliente com a movimentação (o que tem e o que foi feito).
4. O agente de follow-up manda mensagem ao cliente pelo WhatsApp, para o lead não ficar esquecido.
5. Quando o cliente chama no WhatsApp, quem atende (gente ou IA) já sabe o andamento.

Padrão proposto para o que ele não detalhou (ele muda se quiser): a IA lê todos os e-mails e só age nos de
movimentação; e-mail sem processo conhecido fica numa lista "sem cliente" na caixa de entrada; o agente manda
sozinho; fora da janela de 24 h usa template aprovado pela Meta.

## Entregas (em partes)

| Parte | O que entrega | Depende de |
|---|---|---|
| **A — agora** | Conectar o Outlook do escritório (`nm conectar-outlook <tenant>`, login da Microsoft por código), ler os e-mails novos a cada minuto, achar o número do processo (padrão CNJ), ligar ao processo e ao cliente e gravar a movimentação; sem processo conhecido, fica "sem cliente" | App registrado no Microsoft Entra (Thiago) |
| B | Movimentações na ficha do cliente e a lista "sem cliente" na caixa de entrada; ligar processo a cliente pela tela | Login (002) e caixa de entrada (003) |
| C | Agente de follow-up: resumo em português simples e mensagem ao cliente no WhatsApp (template fora das 24 h) | Enviar mensagens (feature 3) e o LLM |

## Comportamento esperado (parte A)

- **Dado** um e-mail novo com um número de processo já ligado a um cliente, **quando** a leitura roda, **então** grava a movimentação nesse processo, uma vez só.
- **Dado** um e-mail com número de processo novo, **quando** a leitura roda, **então** cria o processo sem cliente e a movimentação fica "sem cliente".
- **Dado** um e-mail sem número de processo, **quando** a leitura roda, **então** é ignorado (não é movimentação).
- **Dado** o mesmo e-mail lido duas vezes, ou duas leituras ao mesmo tempo, **então** existe uma movimentação só.
- **Dado** o escritório A, **então** nunca lê processo, movimentação ou conta de e-mail do B.
- O token da Microsoft é gravado cifrado e renovado sozinho; falha da Microsoft não perde e-mail (a próxima leitura continua de onde parou).

## Comportamento esperado (parte B)

Padrão proposto (o Thiago definiu a aba própria; o resto ele muda se quiser).

- **Aba.** A caixa de entrada ganha a aba **"Movimentações"**, ao lado de "Precisa de você" e "Todas": a mais recente
  primeiro (`recebido_em`, desempate por `id`), 30 por página com cursor; cada linha mostra número do processo
  formatado (NNNNNNN-DD.AAAA.J.TR.OOOO), cliente (ou o selo "sem cliente"), assunto e horário.
- **Sem cliente.** Filtro "Só sem cliente" (`?semCliente=1`), que sobrevive a recarregar e copiar o link.
- **Abrir.** Clicar abre à direita o texto da movimentação, remetente, assunto e data; e o cliente ligado.
- **Ligar ao cliente.** Movimentação "sem cliente" mostra **"Ligar a um cliente"**: busca o contato pelo nome e liga o
  processo inteiro a ele; as movimentações daquele processo deixam de ser "sem cliente". Ligar de novo troca o cliente.
- **Outro tenant.** Ler movimentação ou ligar processo de outro escritório responde `404`.

## Problema

A DEFINIR (exemplo real de e-mail de movimentação e quantos chegam por dia).

## Comportamento esperado

A DEFINIR após a aprovação.

## Fora do escopo

A DEFINIR.

## Dados

Módulo dono: `processo` (novo). Toda tabela com `tenant_id` e índice começando por ele.

| Tabela | Colunas principais | Índices e unicidade |
|---|---|---|
| `contas_email` | `tenant_id`, `provedor` (`outlook`), `endereco`, `token_cifrado` (bytea), `cursor_delta`, `lido_em` | `UNIQUE(tenant_id, provedor)` |
| `processos` | `tenant_id`, `numero_cnj` (20 dígitos, sem máscara), `contato_id` (nulo = sem cliente), `criado_em` | `UNIQUE(tenant_id, numero_cnj)`; `idx_processos_tenant_id_contato_id` |
| `movimentacoes` | `tenant_id`, `processo_id`, `email_id_externo`, `remetente`, `assunto`, `recebido_em`, `texto`, `criado_em` | `UNIQUE(tenant_id, email_id_externo)`; `idx_movimentacoes_tenant_id_processo_id_recebido_em` |

Idempotência: `ON CONFLICT DO NOTHING` em processo e movimentação; o cursor só avança depois de gravar o lote.

## API

Parte A não abre rota HTTP: conexão pelo subcomando `nm conectar-outlook` e leitura por job periódico da fila
(Microsoft Graph, consulta delta da caixa de entrada, `Mail.Read` + `offline_access`, timeout em toda chamada).
Rotas da parte B entram no contrato com `x-agente` quando a tela vier.

## Riscos

E-mail de cliente é dado pessoal e sigiloso (LGPD, sigilo profissional); conta do escritório conectada por OAuth,
token cifrado; a IA pode ligar o e-mail ao processo errado.

## Como medir

A DEFINIR.
