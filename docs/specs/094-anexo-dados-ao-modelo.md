# Spec 094, anexo: como usar o CACO sem expor dado confidencial ao modelo externo sem necessidade

- **Status:** documento de alternativas pedido pelo Thiago (21/12/2026). **Nenhuma está implementada.**
- **Decisão em vigor (Thiago, 21/12/2026):** "Não autorizo, neste momento, o envio de dados reais de clientes ao
  modelo externo."

## O que vai hoje ao modelo (conferido no código)

Na consulta estruturada, o modelo escolhe a ferramenta e os filtros. Depois, **lê o resultado** antes de chamar o
`responder`. No caminho P2, quem escreve os fatos é o código, mas o modelo leu o resultado antes.

| Origem | O que leva | Onde está |
|---|---|---|
| Pergunta e histórico da conversa | O texto que a pessoa digitou, que pode trazer nome de cliente | entrada do turno |
| `contar_registros` | O total e os grupos, com `rotulo`. O rótulo de lista é o nome do cliente; o de responsável é o nome da equipe. | `historico/consulta.go` (`Grupo.Rotulo`) |
| `listar_registros` | Os itens com título, lista, pasta, responsáveis, datas e link | `historico/consulta.go` (`ItemRegistro`) |
| `valores_dos_filtros` | Os valores distintos de cada dimensão | `historico/consulta_valores.go` |
| `rastrear_fotografia`, `reconciliar_fotografia` | Os hashes, as contagens e as categorias | `agente/registros/rastrear.go` |

O que **nunca** vai ao modelo:
- registro que a pessoa não pode ver, porque a permissão vem antes da agregação;
- o original cifrado;
- o trecho trocado na sanitização.

## Alternativas

| # | Alternativa | O que expõe | Esforço | Perde |
|---|---|---|---|---|
| A | **Como está**, com autorização e contrato com o fornecedor (termos de uso de dados e retenção conferidos por escrito) | Tudo o que a pessoa pode ver | Nenhum no código | Nada; é a escolha de maior exposição |
| B | **Pseudônimo na fronteira:** o código troca cada rótulo e título por uma marca (`L7`, `P2`, `T15`) antes de mandar ao modelo e destroca no texto final. A pergunta passa pela mesma troca, comparada com os valores que a pessoa pode ver. | Só a estrutura: contagens, datas, status, marcas. Um nome digitado que o código não reconheça ainda vai. | Médio: uma spec curta e mudanças em `agente/registros` e `fatos` | Pouco. O P2 já escreve os fatos pelo código, então o modelo não precisa ler o nome. |
| C | **O modelo só vê números:** as ferramentas devolvem ao modelo o total, a quantidade de grupos e itens e as referências [n]. Rótulos e títulos vão direto do código para a resposta, sem passar pelo modelo. | Contagens e a pergunta | Médio, parecido com o B | O modelo não consegue comparar nomes nem interpretar o conteúdo dos títulos |
| D | **Modelo local ou hospedado pelo escritório** | Nada sai do ambiente | Alto: infraestrutura, custo e qualidade a medir. É uma peça nova, que pede decisão escrita (AGENTS.md, princípio 7). | A qualidade cai, se o modelo for menor |
| E | **Piloto restrito:** liberar ao CACO só os espaços internos (relatórios, demandas internas, finanças do escritório) e deixar os espaços com nome de cliente restritos | Dado interno da equipe | Baixo: é só configurar as permissões, sem código | Não responde sobre clientes |
| F | **Consulta estruturada sem modelo:** filtros e agrupamentos escolhidos na tela, com o resultado escrito pelo código | Nada | Médio: tela nova | Perde a linguagem natural |

## Recomendação

1. **Agora, sem código:** fazer a **E** no piloto da Fase 4. Liberar ao CACO só o que não é dado de cliente.
2. **Para responder sobre clientes:** fazer a **B**. É a que mais reduz a exposição e mantém o CACO útil, porque o P2
   já separa "o modelo escolhe" de "o código escreve".
   - A **C** é a alternativa, se o Thiago quiser zero rótulo no modelo, mesmo perdendo comparação por nome.
   - A B e a C precisam de spec e autorização próprias.
3. **A** só com autorização expressa do Thiago e com os termos do fornecedor conferidos.
4. **D** só se o volume e a sensibilidade justificarem a infraestrutura.

## Riscos que nenhuma alternativa elimina sozinha

- **A pergunta digitada:** se a pessoa escrever o nome do cliente, esse texto vai ao modelo, a não ser na D e na F. Na B,
  só o nome que o código reconhece é trocado.
- **O resto do CACO:** fora da consulta estruturada (conversas e base de conhecimento), ele tem fluxos próprios que
  este anexo não cobre.
