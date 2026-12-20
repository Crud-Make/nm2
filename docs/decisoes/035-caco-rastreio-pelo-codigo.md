# 035 — CACO: rastreio, recusas e ferramentas decididos pelo código, não pelo modelo

- **Data:** 20/12/2026
- **Status:** aceita (Thiago, plano de correção da Fase 2 complementar da spec 094 autorizado em 20/12/2026)

## Contexto

Na primeira avaliação real (25/45), o modelo truncou e trocou hashes, inventou uma assinatura, chamou a assinatura de
"fotografia", trocou recusa de permissão por "tente de novo" e citou contagens que não foram pedidas. O Thiago exigiu
que "a fotografia e a assinatura sejam geradas pelo código, diretamente dos resultados da consulta", que cada
informação fique "vinculada à sua respectiva fonte" e que ausência de informação, ausência de permissão e falha
técnica sejam diferenciadas.

## Decisão

1. **Rodapé "Fontes:" do código.** Toda resposta com consulta que trouxe dado termina com uma linha por consulta
   (`[n]`, ferramenta, base, filtros aplicados pelo módulo, total, fotografia de 12 caracteres só para o admin,
   assinatura de 12 caracteres). Linha de fotografia, sha256 ou assinatura escrita pelo modelo é removida; hash
   inventado fora delas troca a resposta pela montada. Valor exibido no rodapé é escapado (sem quebra de linha).
2. **Três classes de resposta sem número:** "Sem permissão:", "Sem informação:", "Falha técnica:". Frase fixa do
   código; recusa sem rodapé e sem contagem anterior; "tente de novo" só na falha técnica, e só o código a escreve.
3. **`reconciliar_fotografia` oferecida a todo papel.** O código recusa quem não é admin antes de ler a entrada, grava
   `negada sem_acesso` e não chama o módulo (que confere de novo pela fotografia do admin). Motivo: sem a ferramenta, o
   pedido da equipe não chegava a nenhuma recusa e virava falha técnica; com ela, a recusa é determinística. A descrição
   da ferramenta revela só que a função existe e é da direção.
4. **Nova tentativa limitada:** no máximo uma, só quando o modelo não consultou; mesma identidade, mesmas ferramentas,
   mesmo prazo total; chamada idêntica no turno reaproveita o resultado (descartado se as permissões mudarem); teto de
   20 consultas distintas por pedido.
5. **Número só de contar/listar.** O que vem de `valores_dos_filtros` prova nome, nunca contagem.

## Consequências

- O modelo não tem como errar o rastreio; o custo é um rodapé fixo em toda resposta com dado.
- A equipe vê a reconciliação na lista de ferramentas; qualquer mudança nessa recusa precisa de teste de papel.
- O avaliador (`eval_*_test.go`) cobra o rodapé, as classes e a ligação `[n]`; mudar o formato exige mudar os dois.
