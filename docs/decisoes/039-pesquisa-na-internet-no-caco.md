# 039 — Pesquisa na internet no chat do Caco

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026; pedido de 28/12/2026)
- **Contexto:** a spec 107 deixa o Caco pesquisar na internet. A decisão 022 cobre só a geração de documento.

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Provedor | A `web_search` do provedor de IA que já usamos (decisão 038), pelo `plataforma/ia` | Serviço de busca à parte: chave e contrato novos |
| Sigilo | Duas chamadas: a que pesquisa recebe só o tema, limpo pelo código; a que responde não tem busca | Uma chamada com tudo: a consulta sairia com dado interno, e só o prompt impediria |
| Limpeza | A tarja de `minutas` mais os nomes cadastrados no escritório; na dúvida, não pesquisa | Confiar no modelo para não citar nomes |
| Fontes | Só as citações da API viram link | Link escrito pelo modelo |
| Jurídico | Só sites oficiais (`ia.DominiosOficiais`) | Web aberta para lei e julgado |
| Pesquisas da Produção Jurídica e do MinutoNM (spec 115, item 12b) | Registradas à parte, com os termos que a API diz ter buscado (`web_search_call`), limpos pelo `LimparTema` com os nomes do cadastro; na dúvida, o texto não é guardado | Só as do chat: a direção não via o que os documentos mandavam para fora. A tarja só via nome com maiúscula: "maria aparecida souza" ficava no registro e saía na pergunta |
| Registro (muda em 29/12/2026, spec 115) | O tema exatamente como saiu, visto só pela direção; na recusa, só o motivo | Nunca gravar o tema: ninguém auditava o que saiu nem sabia por que não saiu |
| Palavra comum (spec 115) | Lista fechada (`comuns`, em `minutas/tema_palavras.go`) do que não é nome de gente: a conversa não a tira do tema | Tirar tudo que a conversa escreve com maiúscula: a mesma pergunta pública era barrada |
| Assunto ao lado do nome citado (spec 115) | Na sequência citada com um primeiro nome, é assunto, e não nome, a palavra que a norma federal escreve em minúscula e que menos de 100 pessoas têm como nome ou sobrenome no Censo 2022; a que também é sobrenome só é assunto dentro de expressão da lei. A lista é gerada por `scripts/gera-palavras-da-lei.py`, dos textos das leis, dos temas repetitivos do STJ e das súmulas do TST, e não vale para nome cadastrado nem para o tema longo. A palavra comum que 104 pessoas ou mais têm como nome ("Tereza Cota") não conta sozinha depois de um primeiro nome; dentro de expressão da lei, conta | Tirar a sequência inteira: a pesquisa saía sem o assunto |
| Tema acima de 200 caracteres (spec 115) | Saem só as palavras da lista fechada, a sigla pública e a norma com o número | Cortar no teto: saía o começo do caso, com o nome em minúscula |

## Consequências

- Mais uma ida ao modelo nas perguntas que pesquisam, com custo por busca, somado ao gasto de IA.
- Um nome que não está cadastrado e sem sinal nenhum (nome raro como "Adeilton Quixaba", apelido como "Zé da Padaria", nome raro em minúscula)
  pode sair no tema de até 200 caracteres. O classificador é instruído a não o escrever; é o risco que resta.
- Voltar atrás: não ligar a pesquisa no orquestrador; o resto segue igual.
