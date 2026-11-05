# 030 — Migração do NM ONE: primeiro módulo (login, /whatsapp e agente de /settings)

- **Status:** aprovada pelo Thiago em 29/10/2026 (aceitas as propostas padrão das perguntas abaixo).
- **Base:** decisão 015 (aprovada em 29/10/2026), decisão 005 (front), decisão 001 (comunicação), decisão 003 (dados).
- **Raspagem:** `docs/produto/raspagem/INDICE.md` (PR #145) e o inventário de `/whatsapp` e `/settings` gerado por `scripts/raspa-nm-one.py` sobre o NM ONE `5fc32e5`.

## Definição do dono

Respostas do Thiago, com as palavras dele. O que ele não definiu fica `A DEFINIR`.

- **Quem usa:** o escritório (Pedro e a equipe, que usam o NM ONE hoje).
- **Por quê:** "o sistema de pedro vai ser a release final, só tá faltando o zap e o agente lá pra rodar de verdade" (Thiago, 29/10).
- **A ideia:** a tela do NM ONE, igual, falando com o NM 2.0 em vez do Supabase. Primeiro entra o que faz o sistema rodar de verdade: entrar, ver as conversas do WhatsApp e configurar a conexão e o agente.
- **O que a pessoa vê:** a mesma tela de hoje. Nada de layout, texto ou fluxo muda.

## Problema

O NM ONE funciona só com dado mock e depende do Supabase, do plano Pro e de uma integração de WhatsApp não oficial (uazapi). O escritório não quer depender disso. Sem o login e a caixa do WhatsApp na API do NM 2.0, não há como rodar o sistema de verdade.

## Escopo deste módulo

Três partes, nesta ordem:

**A. Login e sessão.** A tela de entrar e sair. Usa a spec 002 (`POST /v1/sessao`, `DELETE /v1/sessao`, cookie `__Host-nm_sessao`).

**B. /whatsapp (WhatsAppCRM).** Lista de conversas, chat, envio de mensagem, mídia e etiquetas, usando a API oficial da Meta.

**C. Conexão e agente de /settings.** A parte de WhatsApp (conexão do número) e a configuração do agente de atendimento.

## Comportamento esperado

### A. Login

1. **Dado** um usuário ativo, **quando** entra com e-mail e senha na tela, **então** a tela abre o escritório, igual à de hoje.
2. **Dado** senha errada ou usuário inexistente, **quando** tenta entrar, **então** aparece a mesma mensagem de erro de hoje, sem dizer qual dos dois casos foi (spec 002, cenário 3).
3. **Dado** uma sessão expirada no meio do uso, **quando** qualquer tela pede dado, **então** volta para a tela de entrar, sem tela branca (decisão 005, regra 5).
4. **Quando** clica em sair, **então** a sessão é encerrada no servidor e a tela volta para entrar.
5. **A DEFINIR (Thiago):** o NM ONE tem cadastro público (`signUp`). A spec 002 diz que entrar em conta nova é só por convite. Proposta: **sem cadastro público**; quem não tem conta usa o convite do admin. Confirmar.
6. **A DEFINIR (Thiago):** "esqueci a senha" (`resetPasswordForEmail`) não aparece na spec 002. Se a tela tiver, precisa de endpoint novo; se não tiver, fica fora.

### B. /whatsapp

7. **Dado** a pessoa logada, **quando** abre `/whatsapp`, **então** vê as conversas do escritório, da mais recente para a mais antiga (`GET /v1/conversas`).
8. **Quando** abre uma conversa, **então** vê as mensagens dela (`GET /v1/conversas/{id}/mensagens`) e a conversa é marcada como lida (`POST /v1/conversas/{id}/lida`).
9. **Quando** envia uma mensagem de texto, **então** a mensagem aparece na conversa com o estado "na fila" e depois "enviada" ou "falhou" (decisão 003, máquina de estados do envio).
10. **Dado** uma mensagem nova chegando em outra aba ou de outro atendente, **quando** a conversa está aberta, **então** a tela atualiza pelo SSE único (decisão 001). Ao reconectar, relê pela API.
11. **Dado** mensagem com mídia (imagem, áudio, PDF), **quando** a tela mostra a mensagem, **então** a mídia abre pelo `GET /v1/mensagens/{id}/midia`.
12. **Dado** que a janela de 24 horas da Meta está fechada, **quando** a pessoa tenta enviar texto livre, **então** a tela bloqueia e explica que é preciso um template (`A DEFINIR`: a tela de template não está neste módulo).
13. **Dado** um escritório sem nenhum número conectado, **quando** abre `/whatsapp`, **então** vê o estado vazio com o caminho para a conexão (parte C).
14. **Erro de carregamento:** a tela trata os quatro estados (carregando, vazio, erro, com dados).

### C. Conexão e agente de /settings

15. **Dado** a pessoa com permissão de admin, **quando** abre a conexão do WhatsApp em `/settings`, **então** vê os números conectados (`GET /v1/whatsapp/numeros`).
16. **A DEFINIR (Thiago e time técnico):** conectar um número novo. O NM ONE conecta pela uazapi (QR code, `uazapi-get-qrcode`, `uazapi-instance-create`). A API oficial da Meta conecta por outro caminho, e o contrato atual **não tem endpoint para isso**. Esta parte fica fora até o caminho ser definido e a rota entrar no contrato.
17. **Dado** o agente de atendimento em `/settings`, **quando** a pessoa liga ou desliga o agente, **então** usa `POST /v1/agentes/{papel}/ligado` (spec 027).
18. **Quando** salva o rascunho do agente, **então** usa `PUT /v1/agentes/{papel}/rascunho`; **quando** publica, usa `POST /v1/agentes/{papel}/publicar` (spec 029).
19. **A DEFINIR (Thiago):** o NM ONE configura o agente pela edge function `ai-sales-agent`, marcada como "sai" na raspagem. O mapeamento dos campos da tela (nome, instruções, ferramentas) para o `cadastro` e o `rascunho` de `/v1/agentes` precisa ser confirmado campo a campo antes do código.

## Fora do escopo

- Tudo que a raspagem marca como **"sai"**: as 13 edge functions da uazapi e o `ai-sales-agent`.
- Campanha em massa, prospecção ativa e WhatsApp não oficial (decisão 015).
- Financeiro, recebimentos, controladoria, audiências, calculadora de INSS, IA jurídica e demais telas. Cada uma vira módulo próprio, na ordem que o Thiago escolher pelo `INDICE.md`.
- Trocar o roteador (a 005 manda TanStack Router, e a tela continua igual).
- Qualquer mudança visual, de texto ou de fluxo.
- `CustosPlataforma`, `ConsumoDaIA`, `WavoipSettings` e `IntegrationSettings`: não fazem parte da parte C. **A DEFINIR:** se entram nesta fase ou ficam para depois.

## Dados

Este módulo não cria tabelas. Ele consome as que a spec da API já define (usuários, sessões, conversas, mensagens, números, agentes), que pertencem aos módulos donos delas (decisão 003).

O NM ONE tem dado só de mock: nada a migrar (decisão 015).

## API

Rotas usadas, todas já no `contrato/openapi.yaml` da `main`:

| Parte | Rota | Módulo dono (no NM 2.0) |
|---|---|---|
| A | `POST /v1/sessao`, `DELETE /v1/sessao`, `GET /v1/eu` | login e sessão (spec 002) |
| B | `GET /v1/conversas`, `GET /v1/conversas/{id}`, `GET /v1/conversas/{id}/mensagens`, `POST /v1/conversas/{id}/lida`, `POST /v1/conversas/{id}/mensagens`, `GET /v1/mensagens/{id}/midia` | conversa |
| B | `GET /v1/etiquetas`, `POST /v1/conversas/{id}/etiquetas` | conversa |
| C | `GET /v1/whatsapp/numeros` | número de WhatsApp |
| C | `GET /v1/agentes`, `POST /v1/agentes/{papel}/ligado`, `PUT /v1/agentes/{papel}/rascunho`, `POST /v1/agentes/{papel}/publicar` | agente (spec 027 e 029) |
| B e C | `GET /v1/eventos` (SSE) | tempo real (decisão 001) |

**Nota:** antes do código, conferir no contrato o `operationId` e as rotas de envio de mensagem e de etiqueta, que não foram conferidas linha a linha nesta spec.

Todas as rotas usam `x-auth: sessao` e `x-tenant: sessao`. A tela não manda tenant em parâmetro.

## Riscos

- **Tela igual não garante comportamento igual.** O NM ONE recebe mudanças do Supabase em tempo real pelo `postgres_changes`. O NM 2.0 usa o SSE e o cache do Query. Os estados de carregamento e de erro podem aparecer em ordem diferente. Mitigação: comparação lado a lado no navegador antes do PR.
- **WhatsApp oficial sem conexão definida.** Sem o item 16, a tela de conexão fica vazia para o escritório. Mitigação: o módulo só vai para produção com o número já conectado por fora, até a conexão ser definida.
- **Erro de envio.** Mensagem marcada como enviada sem ter saído pela Meta. Mitigação: estado "na fila" até o webhook de status confirmar (decisão 003).
- **Reverter:** cada parte (A, B, C) sai num PR separado. Para voltar, reverte o PR da parte.

## Valor e medição

Feature de tela existente, sem mudança de comportamento visível. Medição de aceite:

- **Métrica principal:** tela igual ao NM ONE nos estados vazio, carregando, erro e com dados, nas capturas anexas ao PR.
- **Métrica de proteção:** nenhum endpoint fora do contrato; nenhuma chamada a Supabase ou uazapi no código do módulo.

## Critérios de aceitação

- Cada cenário de A, B e C vira um teste (Vitest + MSW).
- A checagem `pnpm fronteira` passa, sem violação nova.
- A checagem `scripts/trava-front.py` passa, sem chamada fora do cliente tipado.
- As travas do CI (tamanho, lint, cara de IA, tipos, testes) passam.
- Captura lado a lado com o NM ONE em cada estado da tela, anexada ao PR.

## Decisões do Thiago (29/10/2026)

Aceitas as propostas padrão:

1. **Cadastro público:** fica fora. Entrar em conta nova é só por convite (spec 002).
2. **"Esqueci a senha":** fica fora deste módulo.
3. **Conexão de número oficial da Meta:** fica fora deste módulo até a rota existir no contrato (item 16).
4. **Agente de `/settings`:** mapeamento proposto para `/v1/agentes` aprovado (item 19), a ser confirmado campo a campo antes do código.
5. **Template da janela de 24 horas:** fica fora deste módulo (item 12).
6. **`CustosPlataforma`, `ConsumoDaIA`, `WavoipSettings` e `IntegrationSettings`:** fora desta fase.


## Decisões de 05/11/2026 (Thiago: "segue com as propostas padrão nas decisões")

- **Conectar número novo (item 16):** cadastro manual primeiro: o admin informa o id da conta WhatsApp Business (WABA), o id do número e o token de sistema; o servidor confere na Graph API antes de gravar e grava o token cifrado (`plataforma/cifra`). O Embedded Signup fica para depois, porque exige configurar o app da Meta como Tech Provider. Registrar o número na Meta continua só com o ok do Thiago.
