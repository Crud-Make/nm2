# 007 — Conexões

- **Status:** aprovada pelo Thiago em 23/10/2026 ("sim aprove")

## Definição do dono

Respostas do Thiago, com as palavras dele (23/10/2026). O que ele não definiu segue o padrão proposto.

- **A ideia:** "era pra nós criar uma feature chamada webhooks que seria aonde iria ficar as conexões, e dentro dela
  ter essas coisas que vem de fora".
- **Nome no menu:** "Conexões".
- **O que entra:** "WhatsApp, Instagram, E-mail Outlook, Google Agenda".
- **Movimentações do e-mail:** "Dentro de Conexões, no Outlook": a caixa de entrada fica só com as conversas.
- **Quem usa:** padrão proposto: o admin do escritório liga e acompanha; o atendente só vê.
- **Por quê:** padrão proposto: hoje cada conexão se liga por comando no terminal ou por tela separada; o escritório
  precisa ver num lugar só o que está ligado, o que caiu e o que vence.

## Comportamento esperado

**Tela Conexões**

1. **Um cartão por conexão:** WhatsApp, Instagram, E-mail Outlook e Google Agenda. Cada um mostra a situação
   (**conectado**, **não conectado**, **caiu**, **vence em N dias**), a conta ligada (número, @, e-mail, calendário) e
   quando chegou a última coisa por ela.
2. **Só o admin muda.** O atendente vê os cartões; os botões de ligar, trocar e desligar aparecem só para o admin.
   A API responde `403` ao atendente.

**WhatsApp e Instagram**

3. **Trocar o token.** O admin cola o token de acesso da Meta num campo de senha e salva; o servidor confere na Meta
   de quem é o token antes de gravar (cifrado, `plataforma/cifra`). Token de outra conta ou inválido: `422`, nada gravado.
4. **Vence.** O Instagram mostra "vence em N dias" (token de 60 dias, contado da gravação); faltando 7 dias, o cartão
   fica em alerta.
5. **Caiu.** Erro de credencial da Meta no envio (`190`) marca o cartão como "caiu: troque o token". No WhatsApp com mais
   de um número, cai só o número cujo token foi recusado (envio, "digitando" ou templates); os outros seguem. O cartão
   mostra o que caiu, e o token novo vai para ele (revisão de 28/12/2026).

**E-mail Outlook**

6. **Conectar na tela.** O admin clica em "Conectar Outlook"; a tela mostra o código e o link da Microsoft
   (login por código, o mesmo da parte A da spec 004) e fica esperando; ao terminar, o cartão vira "conectado: <e-mail>".
7. **Movimentações dentro.** Abrir o cartão do Outlook mostra as movimentações que vieram do e-mail (a lista, o filtro
   "só sem cliente", o detalhe e o "Ligar a um cliente" do PR #63), que saem da caixa de entrada.

**Google Agenda**

8. **Mora aqui.** A tela `/agenda` da spec 006 vira o cartão do Google Agenda: conectar, escolher o calendário, situação.

9. **Outro tenant.** Ver ou mudar conexão de outro escritório responde `404`.

## Fora do escopo

- Renovar o token do Instagram sozinho (fica o alerta de vencimento).
- Mais de um número de WhatsApp ou conta de Instagram por escritório.
- Outros provedores (Gmail, Outlook pessoal, Calendly).

## Dados

Padrão proposto: `token_gravado_em timestamptz` e `caiu_em timestamptz` em `canais_whatsapp` e `canais_instagram`
(donos: módulos `whatsapp` e `instagram`). Outlook e Google já guardam a situação (`contas_email`, `agendas_google`).

## API

Todas com `x-auth: sessao`, `x-tenant: sessao`.

| Rota | Papel | `x-agente` |
|---|---|---|
| `GET /v1/conexoes` (os 4 cartões) | atendente | `ver_conexoes`, executar (o agente sabe o que está fora) |
| `PUT /v1/conexoes/whatsapp/token` e `/instagram/token` | admin | `nao`: credencial humana |
| `POST /v1/conexoes/outlook` (começa o login, devolve código e link) | admin | `nao` |
| `GET /v1/conexoes/outlook` (situação do login em andamento) | admin | `nao` |
| As rotas `/v1/movimentacoes*` (spec 004) e `/v1/agenda*` (spec 006) | como estão | como estão |

## Riscos

- Token colado na tela trafega pela API: só HTTPS, nunca em log, campo de senha, gravado cifrado.
- Mudar a aba Movimentações de lugar e a tela /agenda: as rotas não mudam, só onde a tela monta.

## Valor e medição

- **Que trabalho manual elimina:** ligar e conferir conexão por terminal; descobrir que o token venceu quando a mensagem não sai.
- **Métrica principal:** tempo com alguma conexão caída sem o admin saber (do `caiu_em` até a troca).
- **Proteção:** mensagens `falhou` por credencial (devem cair).
- **Eventos:** `conexao.trocada.v1`, `conexao.caiu.v1` (canal, sem token).

## Cenários de falha

- **Meta ou Microsoft fora do ar** ao conferir o token ou começar o login: `503`, nada gravado.
- **Login do Outlook expirou** (código da Microsoft vale ~15 min): a tela mostra "código vencido, gerar outro".
