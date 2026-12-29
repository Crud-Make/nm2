# 005 — Enviar mensagens

- **Status:** aprovada pelo Thiago em 23/10/2026 ("siimm aprovo o template padrao")

## Definição do dono

Respostas do Thiago, com as palavras dele (23/10/2026). O que ele não definiu segue o padrão proposto.

- **Quem usa:** padrão proposto: quem assumiu a conversa na caixa de entrada (spec 003, cenário 26). A IA usa a
  mesma ação como ferramenta (`x-agente`, decisão 007), na parte C da 003.
- **Por quê:** padrão proposto: quem assume a conversa que a IA passou precisa responder dali, sem pegar o celular
  (`.claude/rules/produto.md`: a tela é para decidir o que o agente não resolveu).
- **A ideia:** "vamos implementar no template igual que tem no zap enviar documentos emogis audio";
  "eu quero igual o template padrao do zap ter a opção ali de documento tudo igual o zap".
- **Canais:** "ja fazemos pra ambos pro insta e pro zap" — WhatsApp e Instagram.
- **O que a pessoa vê:** a caixa de mensagem do WhatsApp no rodapé da conversa aberta: emoji, campo de texto, clipe
  com as opções e o microfone para gravar áudio; a mensagem enviada aparece no fim com os tiquinhos.

## Entregas (em partes)

- **Parte A (esta):** texto com emoji, clipe com **Documento** e **Fotos e vídeos**, gravar **áudio de voz**,
  tiquinhos, bloqueio com a janela fechada, e ver/ouvir/baixar a mídia (enviada e recebida) no chat.
- **Parte B:** o resto do clipe que a API aceita: figurinha, contato e localização (só WhatsApp), responder citando
  e reagir. **Enquete e evento não existem na API da Meta** (`send-messages`, "Message types"): ficam fora.

## Comportamento esperado

**Caixa de mensagem**

1. **Só quem assumiu.** **Dado** a conversa com `atendimento = humano` e `assumida_por` = eu, **então** a caixa
   aparece; nos outros casos aparece "A IA está cuidando" com o botão Assumir. A API responde `409` a quem não assumiu.
2. **Emoji.** O botão de emoji abre o seletor; o emoji entra onde está o cursor. Enter envia, Shift+Enter quebra linha.
3. **Limite de texto.** WhatsApp até 4096 caracteres; Instagram até 1000 bytes (`instagram/messaging-api-enviar.md:165`).
   Passou, o botão desativa e mostra quanto sobra.
4. **Clipe.** Abre o menu com Documento e Fotos e vídeos; aceita arrastar o arquivo para a conversa. Foto ou vídeo
   abre a prévia com legenda antes de enviar.
5. **Tipo e tamanho por canal.** Arquivo fora da lista do canal é recusado na tela e na API (`422`, com o motivo):
   WhatsApp documento 100 MB (pdf, doc/x, xls/x, ppt/x, txt), imagem 5 MB (jpeg, png), vídeo 16 MB (mp4);
   Instagram só PDF como documento, imagem 8 MB, vídeo e arquivo 25 MB (`instagram/messaging-api-enviar.md:152`).
   No Instagram a opção Documento diz "só PDF".
   O arquivo vai aos pedaços para o disco e só é carregado na hora do envio à Meta, já dentro do limite do canal; recusado,
   cancelado ou com a transação desfeita, não deixa sobra (28/12/2026).

**Áudio de voz**

6. **Gravar.** Clica no microfone, grava com o tempo correndo, pode cancelar ou enviar. Sem permissão do microfone,
   aviso de como liberar.
7. **Chega como áudio de voz.** **No WhatsApp**, o servidor converte a gravação do navegador para ogg/opus mono e envia
   com `voice: true` (até 512 KB aparece o play; `audio-messages`). **No Instagram**, converte para m4a (aac).
8. **Limite.** Até 15 minutos de gravação (padrão proposto); passou, para sozinho e mostra a prévia.

**Envio e tiquinhos**

9. **Aparece na hora.** A mensagem entra no fim com o relógio (enviando) e o selo com o nome de quem mandou (003, cenário 28).
10. **Tiquinhos (WhatsApp).** `sent` = um tique, `delivered` = dois, `read` = dois azuis, `failed` = vermelho com o
    motivo; o status nunca volta atrás (o 001 já grava, `whatsapp/processar.go:108`). Áudio tocado (`played`) = microfone azul.
11. **Tiquinhos (Instagram).** Só "enviada" e "vista": a Meta não manda "entregue" no Instagram
    (`instagram/messenger-webhooks-entrega.md:373`).
12. **Repetição.** A tela manda uma `chaveIdempotencia` por envio; o mesmo pedido duas vezes grava e envia uma vez só.
13. **Falhou.** Erro da Meta ou timeout: a mensagem fica "não enviada, tentar de novo"; não reenvia sozinho, para não
    mandar duas vezes ao cliente (padrão proposto).
    a. **Sem confirmação** (revisão de 28/12/2026): se o pedido chegou a sair e a Meta não confirmou (prazo estourado,
       conexão caída, resposta sem id), o motivo diz que a mensagem pode ter saído e pede para conferir a conversa antes
       de mandar de novo. "Tente de novo" fica só para o que com certeza não saiu, como o arquivo que não subiu.
14. **Número.** Envia para o `wa_id` como a Meta mandou (sem o 9º dígito); nunca reformata o número.

**Janela**

15. **Fechada.** **Dado** `janela_aberta_ate` no passado, **então** a caixa vira o aviso "Janela de 24 h fechada: o
    cliente precisa escrever, ou use um template" e a API responde `409`. Erro `131047` da Meta fecha a janela no banco.
    Template é a feature 7; a tag `HUMAN_AGENT` de 7 dias do Instagram fica para quando a doc dela estiver salva.

**Mídia no chat**

16. **Ver e ouvir.** Imagem com miniatura que abre grande; vídeo e áudio com player; documento com nome, tamanho e baixar.
17. **Recebida também.** A mídia que o cliente manda deixa de ser só rótulo (fora do escopo da 003): o servidor baixa da
    Meta ao chegar e guarda; WhatsApp pelo `GET /{media-id}` (URL vale 5 min, com Bearer; `media`), Instagram pela
    `payload.url` (`instagram/messaging-webhooks.md:70`).
18. **Outro tenant.** Pedir a mídia de uma mensagem de outro escritório responde `404`.

## Fora do escopo

- Templates e envio fora da janela (feature 7). Respostas rápidas (feature 8). Notas internas (feature 9).
- Encaminhar, apagar e editar mensagem enviada. Câmera do computador. Enquete e evento (não há na API).
- Transcrição de áudio (fase 2).

## Dados

Dono: módulo `conversa` (`mensagens`). Padrão proposto:

- `mensagens`: `enviada_por uuid` (FK `usuarios`, mesmo tenant; nulo para cliente e IA), `chave_idempotencia uuid`,
  índice único `(tenant_id, chave_idempotencia) WHERE chave_idempotencia IS NOT NULL`.
- `canais_whatsapp` e `canais_instagram`: `token_cifrado bytea` (token de acesso da Meta, `plataforma/cifra` com o tenant
  como dado associado), gravado por subcomando admin; sem token, o envio fica "falhou: canal sem credencial da Meta".
- `midias` (nova): `id`, `tenant_id`, `mensagem_id`, `mime`, `tamanho`, `nome_arquivo`, `sha256`, `caminho`, `criada_em`;
  índice `(tenant_id, mensagem_id)`.
- Onde o arquivo fica: **decisão 008 a escrever** (padrão proposto: volume de disco do servidor, pasta por tenant,
  nome = id; S3 só quando houver mais de um servidor).

## API

- `POST /v1/conversas/{id}/mensagens` (texto) e `POST /v1/conversas/{id}/mensagens/midia` (multipart: arquivo, legenda,
  `chaveIdempotencia`, `voz`). `x-auth: sessao`, `x-tenant`, `x-agente` (ferramenta "responder"), `x-limites` com o
  tamanho máximo por canal, `x-externos: meta`.
- `GET /v1/mensagens/{id}/midia`: o arquivo, só do tenant da sessão.
- WhatsApp: upload em `POST /{phone-number-id}/media` e envio pelo id (`media`, `send-messages`). Instagram: a forma de
  subir o arquivo com o Login do Instagram não está documentada (`instagram/messaging-api-enviar.md:244`): conferir na
  doc antes do back, ou enviar por URL pública assinada e de curta validade.

## Riscos

- **ffmpeg na imagem da API** para converter o áudio: peça nova, entra na decisão 008 (o que resolve: o navegador grava
  webm e a Meta quer ogg/opus ou m4a).
- Disco enche com mídia: limite por arquivo e alerta no `/readyz` com o disco acima de 90%.
- Instagram sem status de falha por webhook: a falha só aparece na resposta da chamada.
- Volta atrás: as rotas são novas e as colunas novas aceitam nulo; desligar é tirar a caixa de mensagem da tela.

## Valor e medição

Padrão proposto (skill `engenharia-de-engajamento`).

- **Que trabalho manual elimina:** pegar o celular para responder a conversa que a IA passou.
- **Hipótese:** com a resposta saindo da própria tela, quem assume responde mais rápido e devolve à IA mais cedo.
- **Métrica principal:** tempo de "assumiu" até a primeira mensagem enviada.
- **Métricas de proteção:** taxa de mensagens `failed`; envio duplicado (deve ser zero).
- **Eventos (sem dado pessoal):** `mensagem.enviada.v1` (canal, tipo, tamanho em faixas), `mensagem.falhou.v1` (código).
- **Linha de base:** primeira medição. **Comparar em:** 7 dias de uso.

## Cenários de falha

- **Meta fora do ar ou timeout:** cenário 13. **Token vencido** (`190`): "não enviada", aviso ao admin, log sem o token.
- **Dado inválido:** cenários 3 e 5. **Repetição:** cenário 12. **Mídia recebida que não baixou:** tenta de novo pelo
  job (River) enquanto o media id vale (7 dias); depois, rótulo "mídia indisponível".
