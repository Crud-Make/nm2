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

## Consequências

- Mais uma ida ao modelo nas perguntas que pesquisam, com custo por busca, somado ao gasto de IA.
- Um nome que não está cadastrado e que a tarja não reconhece pode sair no tema. O classificador é instruído a não o escrever; é o risco que resta.
- Voltar atrás: não ligar a pesquisa no orquestrador; o resto segue igual.
