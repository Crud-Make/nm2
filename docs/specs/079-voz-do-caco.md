# 079 — Voz do Caco

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Pedido (Thiago, 16/12/2026):** "bota um áudio no Caco, tipo o mandacaru conversando com o povo do escritório".

## Objetivo e escopo
O Caco (agente da equipe, conversa do tipo agente no chat) fala as respostas em voz, com jeito de sertanejo nordestino
acolhedor (expressões do sertão de leve, sem caricatura). O texto também ganha esse jeito, sem atrapalhar resposta técnica.

- `GET /v1/chat/mensagens/{id}/voz`: mp3 da resposta do agente; gera na primeira vez e guarda como mídia (cache).
- Fala só os primeiros 4000 caracteres, com o markdown limpo.
- Fora do escopo: voz nas conversas com cliente (WhatsApp/Instagram), escolha de voz pela tela.

## Dados
`chat_mensagens.voz_midia_id uuid` (nula): a mídia avulsa com a fala (migration 0203).

## Integração externa
OpenAI `POST /v1/audio/speech`, modelo `gpt-4o-mini-tts`, voz `ash`, `instructions` com o sotaque
(https://platform.openai.com/docs/api-reference/audio/createSpeech). Chave `openai` da Central. Timeout 90 s.
Custo estimado somado ao teto mensal de IA do agente interno; teto estourado não chama a OpenAI.
O modelo está marcado para desligar em 06/01/2027: a troca para o sucessor vira correção desta spec.

## Agente integrado
- **Tipo:** Embedded AI Agent (o Caco embutido no chat, agora com voz).
- **Ferramentas:** nenhuma nova (`x-agente: nao` na rota: é a voz da própria resposta do agente).
- **Não pode:** falar mensagem de pessoa, nem de conversa em que quem pede não participa.
- **Teste:** `api/internal/chat/voz_caco_test.go` e `api/internal/plataforma/fala/openai_test.go`.

## Critérios de aceitação
1. Dado uma resposta do Caco na conversa da Ana, quando a Ana pede a voz, então recebe 200 `audio/mpeg`.
2. Dado que a voz já foi gerada, quando pedem de novo, então a OpenAI não é chamada outra vez.
3. Dado markdown na resposta, quando gera a voz, então o texto falado vai sem `**`, crases e com o texto do link.
4. Dado outra pessoa ou outro tenant, quando pede a voz, então 404; sem sessão, 401.
5. Dado teto estourado, chave ausente ou OpenAI fora, quando pede a voz, então 503 e nada é guardado.

## Cenários de falha
- Serviço fora ou timeout: 503, a tela mostra que a voz não está disponível; tentar de novo gera.
- Credencial inválida: 503, sem a chave em log.
- Repetição: cache por mensagem; na corrida, a primeira gravação vence.
