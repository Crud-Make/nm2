# 108 — Memória do Caco: pessoal, do escritório e de cada cliente

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); pedido de 28/12/2026: "vamos finalizar essa lista"
- **Continua:** 078 (memória contínua), 055 (espaço privado), 092 (segurança). Fase 5 da skill `caco-7`.

## Definição do dono

- **Quem usa:** a equipe que conversa com o Caco, no chat e na voz.
- **Por quê:** "O CACO precisa manter a continuidade das conversas autorizadas, recordar decisões anteriores, compreender preferências
  dos usuários e recuperar o histórico relevante, respeitando permissões e privacidade. As memórias pessoais, institucionais e
  específicas de cada cliente devem ser devidamente separadas."
- **O que a pessoa vê:** numa conversa nova, o Caco lembra o que foi decidido, diz quando, e não mistura cliente com cliente.

## Problema

Tudo que o Caco aprende na conversa é gravado como da pessoa ou do escritório: a memória de cliente existe na tabela, mas nada a
preenche. E só as 40 mais recentes entram na resposta: decisão antiga some mesmo quando a pergunta é sobre ela.

## Comportamento esperado

1. Cada memória tem um dono só: **a pessoa**, **o escritório** ou **um cliente**.
2. A pessoal só aparece para a própria pessoa, em qualquer caminho: chat, voz, tela, rodada e registro. Nem o admin a vê.
3. A de cliente só aparece para quem pode ver o cliente, e só quando a conversa é sobre ele: pasta aberta na tela ou nome citado
   que identifica um cliente só. Nome que serve a dois clientes não traz memória de nenhum. Nunca aparece em conversa sobre outro.
4. Quem liga a memória ao cliente é o código, pela pasta aberta ou pelo nome citado, nunca um id escrito pelo modelo. Fato de
   cliente sem cliente identificado fica como pessoal.
5. Além das recentes, entram as memórias que têm a ver com a pergunta, por palavra, sem limite de idade. O total não aumenta.
6. Cada memória chega ao Caco com a data e o dono. Perguntado "o que decidimos sobre…", ele responde com a data.
7. Decisão nova sobre o mesmo assunto substitui a antiga: a antiga sai das respostas e fica no histórico, ligada à nova.
8. "Esquece isso" tira a memória das respostas e ela não volta, nem pela busca por palavra.
9. Memória não vale mais que documento oficial: na contradição, o Caco usa o documento e avisa.
10. O que veio da internet não vira memória.
11. A tela "O que o Caco lembra" mostra de quem é cada uma, com o nome do cliente, e deixa editar e apagar como hoje.

## Dados

Migration `0253`: em `caco_memorias`, a ligação com a memória que a substituiu, a regra de dono único e o índice da busca por palavra.

## Agente integrado

**Agentic Feature.** O Caco lembra, atualiza e esquece sozinho, como na 078. Não pode ver nem mudar memória alheia.

## Fora do escopo

Procedimento novo do escritório que precisa de aprovação (parte 8).
