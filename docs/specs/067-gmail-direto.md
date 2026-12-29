# 067 — Conectar o Gmail direto

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Pedido:** "faça conectar o gmail direto lá" (Thiago, 13/12/2026), para "a IA ler os processos que vêm de lá".

## Definição do dono

- **Quem usa:** o admin do escritório, em Conexões; o resto é automático.
- **Caco:** lista e abre os e-mails da caixa só para quem administra, o mesmo acesso da tela; aos outros responde que não
  têm acesso, sem abrir a caixa nem chamar o modelo.
- **Por quê:** hoje o Gmail só entra encaminhando para o Outlook; o escritório quer ligar a conta Google direto.
- **A ideia:** o mesmo fluxo da spec 004 (Outlook): e-mail novo de tribunal → a IA acha o número do processo → grava a movimentação → follow-up.

## Problema

O caminho atual exige Outlook conectado e uma regra de encaminhamento no Gmail, configurada à mão.

## Comportamento esperado (padrão proposto)

1. Em Conexões, o card **Gmail** tem "Conectar com o Google" (OAuth, escopo `https://www.googleapis.com/auth/gmail.readonly`, só leitura, `access_type=offline`, `prompt=consent`). Volta para Conexões com o endereço conectado.
2. Token gravado cifrado (`plataforma/cifra`, tenant como dado associado), como o do Outlook.
3. A leitura roda no mesmo job e ritmo do Outlook (a cada minuto), pela History API do Gmail (`users.history.list` desde o último `historyId`; na primeira vez guarda o `historyId` atual e não lê o passado; reconectar a mesma conta segue do `historyId` guardado, para entrar o que chegou na queda).
   Cada mensagem nova (`users.messages.get`, format `full`) vira o mesmo e-mail que o Outlook entrega ao processamento de movimentação (004): remetente, assunto, corpo em texto, id externo para idempotência.
4. Os filtros de caixa/remetente que já existem para o Outlook valem para o Gmail.
5. Outlook e Gmail podem estar conectados ao mesmo tempo; uma movimentação repetida (mesmo e-mail encaminhado) não grava duas vezes.
6. "Desconectar" apaga o token e para a leitura.

## Cenários de falha (padrão proposto)

- `historyId` vencido (404 do Gmail): guarda o atual e segue, com log; não relê o passado.
- Token revogado ou expirado sem refresh: card mostra "Reconectar"; a leitura para sem erro em laço.
- Gmail fora do ar/timeout: tenta na próxima rodada.
- Sem `GOOGLE_CLIENT_ID`/segredo no ambiente: o card mostra que a conexão não está configurada.

## Fora do escopo

Enviar e-mail, ler anexos, ler o passado da caixa.

## Dados

Tabela própria `gmail_contas` (tenant_id, endereco, token_cifrado, history_id, conectada_em, erro) — uma por escritório. Migration nova.

## API

- `GET /v1/conexoes/gmail` (estado: conectada, endereco, erro, configurada)
- `POST /v1/conexoes/gmail/autorizar` → URL do Google
- `GET /v1/conexoes/gmail/retorno` (callback OAuth, `state` assinado com o tenant, como o da agenda Google)
- `DELETE /v1/conexoes/gmail`

## Agente integrado

**Agentic Workflow**, o mesmo da 004: o agente de movimentações lê o e-mail do Gmail e age como faz com o do Outlook.
Nenhuma ferramenta nova; o agente não conecta nem desconecta conta (`x-agente: nao`, ação de admin com consentimento do Google).
Teste: e-mail do Gmail (falso na fronteira HTTP) com número CNJ conhecido grava a movimentação uma vez.

## Riscos

- `gmail.readonly` é escopo **restrito** do Google: em produção para contas de fora exige verificação do app (avaliação de segurança). Em modo de teste, só os usuários de teste cadastrados no Google Cloud conectam.

## Valor e medição

Elimina a regra de encaminhamento manual e a dependência do Outlook. Mede: escritórios com Gmail conectado e movimentações vindas dele.
