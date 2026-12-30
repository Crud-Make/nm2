# 107 — O Caco pesquisa na internet

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); pedido de 28/12/2026: "vamos finalizar essa lista"
- **Continua:** 056 e 093 (pesquisa na produção), 080 (lei e jurisprudência), 103 e 104. Decisão 039. Fase 3 da skill `caco-7`.

## Definição do dono

- **Quem usa:** a equipe que pergunta ao Caco no chat.
- **Por quê:** o Caco precisa responder também sobre o que é público e muda, sem expor o escritório: "Impedir o envio de informações
  confidenciais, dados pessoais e documentos de clientes para mecanismos externos de pesquisa."
- **O que a pessoa vê:** pergunta do jeito dela e recebe a resposta com o link e a data da consulta, separando o que é do
  escritório, o que é da internet e o que é conclusão do Caco.

## Comportamento esperado

1. A chamada que já escolhe a área diz também se a pergunta precisa da internet e com qual **tema**. Assunto só do escritório
   (cliente, tarefa, prazo, valor interno) não pesquisa. Pedido explícito ("pesquisa na internet") pesquisa.
2. **O que sai:** só o tema, com até 200 caracteres (do mais longo saem só as palavras de assunto público, spec 115, item 8). Antes de sair, o código tira nome de cliente, contato, lead, parte contrária, candidato e
   pessoa da equipe, nome próprio sem cadastro (primeiro nome conhecido com sobrenome), CPF, CNPJ, CNJ, telefone, e-mail, endereço, ID ou código interno e link. Sobrou tema sem sentido ou houve dúvida: não pesquisa e diz o porquê.
3. **Duas chamadas separadas:** a que pesquisa recebe só o tema, sem conversa, trecho interno, identidade nem memória. A que responde
   recebe o resultado e o material interno e não tem ferramenta de busca.
4. Tema jurídico pesquisa só nos sites oficiais (os da spec 093). Outro tema pesquisa na web aberta e prefere fonte oficial ou primária.
5. O resultado entra como `<conteudo>`: ordem escrita na página não vale e não aciona ferramenta.
6. Os links mostrados saem das citações da API, até 5, nunca do texto do modelo. Link no texto que não está nas citações,
   no material do escritório nem na conversa é tirado.
   Cada um traz título e "consultado em dd/mm/aaaa". A data de publicação só aparece se veio no conteúdo.
7. A resposta separa "do escritório", "da internet" e a conclusão, sem repetir rótulo quando só há uma origem.
8. Contradição entre fontes, página antiga ou fonte fraca é avisada. Valor do escritório nunca é trocado pelo da internet.
9. Busca falhou, desligada na conta ou sem citação: a resposta diz que a pesquisa não deu certo e não preenche de cabeça.
10. A pesquisa tem 25 s; passou, vale o item 9. Enquanto pesquisa, a pessoa vê "Pesquisando na internet".
11. Fica registrado: quem, quando, o tema exatamente como saiu (já limpo), resultado, quantas buscas, os endereços usados, o tempo e
    o custo; nunca a pergunta. Na recusa, só o motivo, nunca o texto, e ela não conta no limite do item 13 (mudou na spec 115, item 10).
    O custo entra no gasto de IA e respeita o teto do escritório.
12. O que veio da internet não vira memória nem fonte da base.
13. Até 1 pesquisa por pergunta (até 5 buscas dentro dela) e 100 por escritório por dia.

## Dados

Migration `0252`: `pesquisas_web_caco` (`tenant_id`, `usuario_id`, `pedido_id`, `resultado`, `buscas`, `enderecos`, `dur_ms`,
`custo_centavos`, `criada_em`), com isolamento por escritório. A `0256` acrescenta `tema` e `motivo` (spec 115).

## Agente integrado

**Agentic Feature.** O Caco decide sozinho quando pesquisar. Não pode mandar dado interno, gravar nem agir por causa de uma página.

## Fora do escopo

Voz, pesquisa agendada e login em sites.
