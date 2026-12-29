# 104 — O Caco entende a intenção da pergunta

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); pedido de 28/12/2026: "continua com a parte 2.2"
- **Continua:** 022 (base), 057 (agente da equipe), 103 (base em toda área). Fase 2.2 da skill `caco-7`.

## Definição do dono

- **Quem usa:** a equipe que pergunta ao Caco no chat.
- **Por quê:** "O CACO precisa compreender a intenção da pergunta, independentemente da correspondência literal com os termos
  utilizados nos documentos." "Precisamos avaliar busca semântica, busca textual, sinônimos, reformulação automática das consultas".
- **O que a pessoa vê:** a mesma resposta, perguntando do jeito dela, com outras palavras ou continuando a conversa ("e o consensual?").

## Problema

A busca usa a última mensagem ao pé da letra: "e o consensual?" não tem assunto, e "separação amigável" não encontra
"divórcio consensual" quando a nota fica baixa. Além disso, a busca na base inteira lê todos os trechos e leva segundos.

## Comportamento esperado

1. **Pergunta completa.** Dada pergunta que depende da conversa, então a busca usa a pergunta escrita por inteiro, com o assunto
   que veio antes.
2. **Outras palavras.** Dada pergunta sobre algo do escritório, então a busca roda também com até 2 reformulações: sinônimo, termo
   técnico no lugar do popular e o contrário, sigla por extenso.
3. As reformulações saem da mesma chamada que já escolhe a área, sem outra ida ao modelo.
4. **Nada inventado.** A reformulação não acrescenta nome, número, valor nem fato que não esteja na conversa. Nome próprio, número
   de processo e ID seguem como a pessoa escreveu.
5. O resultado junta a pergunta original e as reformulações por posição (RRF); trecho repetido entra uma vez; a original nunca
   perde lugar para uma reformulação sozinha.
6. Vale na área `acervo` e no material institucional das outras áreas (spec 103), com os mesmos filtros de quem pergunta.
7. Dada saudação, conversa solta ou ordem que não depende de material, então não há reformulação nem busca a mais.
8. Classificador sem o campo novo, com lixo nele, ou busca das reformulações com erro ou lenta: vale a busca da pergunta original.
9. A busca na base inteira usa os índices, em geral abaixo de 500 ms no banco com 20 mil trechos. A por palavra acha o mesmo; a por
   sentido é aproximada: 99 de 100 acertos iguais aos da busca exata (medido em 28/12/2026).
10. O log diz quantas reformulações houve e quanto a busca levou, nunca o texto.

## Agente integrado

**Agentic Feature.** Nenhuma ferramenta nova. Não grava nada nem vê fonte que a pessoa não vê.

## Fora do escopo

Corte de tabela e ordem (2.3), marca de oficial e vigente (2.4), voz (o modelo da voz já escreve a própria consulta).
