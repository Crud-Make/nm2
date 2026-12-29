# 106 — Oficial e vigente na base do Caco

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); pedido de 28/12/2026: "vamos finalizar essa lista"
- **Continua:** 022 (base), 103 (base em toda área). Fase 2.4 da skill `caco-7`.

## Definição do dono

- **Quem usa:** a equipe que pergunta ao Caco; a direção, que diz o que vale.
- **Por quê:** o Caco precisa separar o que é oficial e vigente do que é histórico ou ninguém validou.
- **O que a pessoa vê:** a resposta sai do documento que vale hoje; se só há material antigo ou não validado, o Caco avisa.

## Comportamento esperado

1. Toda fonte tem uma situação: **oficial**, **histórica** ou **não validada**.
2. Sem marca da direção, a situação é automática: o material institucional da spec 103 (pasta TREINAMENTO CACO, bases `CACO-…`,
   canal de conhecimento e FAQs) é oficial; o resto é não validada. Ninguém precisa marcar nada para o Caco continuar funcionando.
3. A direção (admin) pode marcar outra situação e uma data "vale até"; a marca vence a regra automática. Oficial com a data
   passada (fuso America/Sao_Paulo) conta como histórica.
4. O material que vai junto em toda área (spec 103, item 1) é o oficial e vigente. Fonte de cliente, de processo ou de tarefa do
   ClickUp continua fora dele, mesmo marcada como oficial.
5. Na área `acervo` tudo continua sendo achado, e cada trecho chega ao Caco com a situação da fonte e, na histórica, até quando valeu.
6. Dado oficial e outro material que se contradizem, então a resposta usa o oficial e diz que há versão diferente.
7. Dado que só há material histórico ou não validado, então a resposta diz isso na mesma frase do dado.
8. Quem não é admin vê a situação e não muda. A mudança fica registrada: quem, quando, de que para quê.
9. Mudar a situação não refaz o embedding e vale na pergunta seguinte, no chat e na voz.

## Dados

Migration `0251`: em `fontes_conhecimento`, `situacao` (nulo = automática; `oficial`, `historica`, `nao_validada`), `vale_ate date`,
`situacao_por` e `situacao_em`. A regra automática fica num lugar só, usado pela tela e pela busca.

## Front

Na tela Conhecimento, a lista mostra a situação em texto. Quem é admin muda a situação e a data na própria fonte. Sem tela nova.

## Agente integrado

**AI-Powered Feature.** Nenhuma ferramenta nova: o Caco usa a situação para responder e não pode mudá-la.

## Fora do escopo

Caco propor que um documento venceu (parte 8).
