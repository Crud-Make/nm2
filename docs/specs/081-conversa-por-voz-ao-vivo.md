# 081 — Conversa por voz ao vivo com o Caco

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Pedido (Thiago, 16/12/2026):** "faz a conversa por voz igual jarvis ... o mandacaru conversando com o dr carlos".

## Objetivo e escopo
Conversa por voz em tempo real com o Caco: full-duplex, interrompível, com a persona do mandacaru (`equipe.ContextoInterno`)
e a voz `ash` da spec 079. O navegador fala direto com a OpenAI Realtime API por WebRTC usando uma chave efêmera que o
back emite; o back nunca entrega a chave da plataforma.

Fora do escopo: ferramentas de escrita (criar tarefa, enviar mensagem, mover etapa); vêm numa parte seguinte.

## Contrato
- `POST /v1/caco/voz/sessao` → 201 `{clientSecret, expiraEm, modelo, conversaId}`. O back chama
  `POST https://api.openai.com/v1/realtime/client_secrets` (doc: developers.openai.com/api/reference/resources/realtime/subresources/client_secrets/methods/create,
  conferida em 16/12/2026) com `model: gpt-realtime-2.1`, voz `ash`, validade 600 s, instruções = persona + nome de quem
  fala + até 40 memórias do Caco + ferramentas declaradas. `conversaId` é a conversa do agente da pessoa (a mesma do chat).
- `POST /v1/caco/voz/ferramenta {nome, argumentos}` → 200 `{resultado}`. Leitura apenas: `buscar_acervo` (acervo +
  legislação quando `LEIS_MCP_URL` existe), `situacao_do_escritorio` (prazos, tarefas atrasadas, reuniões, pendências;
  o mesmo texto da rodada da spec 078), `memorias`. Nome desconhecido 422.
- `POST /v1/caco/voz/falas {falas:[{papel, texto}]}` → 204. Grava a transcrição em `chat_mensagens` na conversa do
  agente, sem acionar o agente.

## Critérios de aceitação
1. Dado uma pessoa logada, quando abre a sessão, então recebe a chave efêmera e as instruções levam a persona, o nome
   dela e as memórias do próprio tenant.
2. Dado sem sessão, quando chama qualquer das três rotas, então 401.
3. Dado uma ferramenta que não é de leitura, quando pedida, então 422 e nada muda.
4. Dado as falas da conversa, quando enviadas, então aparecem na conversa do agente da pessoa, no tenant dela.

## Cenários de falha
- OpenAI fora do ar, chave ausente ou teto de IA do mês: 503 "Voz ao vivo indisponível agora".
- Fonte de uma ferramenta falha: resultado "Não consegui consultar agora." e a conversa segue.
- Falas vazias, mais de 50 ou papel inválido: 422.

## Agente integrado
- **Tipo:** Embedded AI Agent: o Caco embutido na tela, que a pessoa aciona falando.
- **Ferramentas:** `buscar_acervo`, `situacao_do_escritorio`, `memorias` (só leitura).
- **Não pode:** escrever, enviar ou alterar nada nesta versão.
- **Teste:** `api/internal/caco/voz_ao_vivo_test.go` (persona, nome e memórias na sessão; ferramenta fora da lista recusada; 401).

## Valor e medição
Elimina digitar a pergunta: o Dr. Carlos pergunta prazo, pendência ou lei falando e ouve a resposta na hora.
