# 092 — Pastas de clientes na Controladoria

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Pedido (Thiago, 19/12/2026):** "esses quadrados dos numeros não precisam ser tão grandes, podem ser menor, mas mantenha as cores tudo [...] deixe o mais simétrico possivel, sem deixar espaço vago. além disso coloque opções de pasta, nomea-las etc, vai ter a opções de fazer pasta e opção de adicionar novo cliente, que ao criar ele eu posso colocar dentro de alguma pasta já existente, por exemplo pasta de clientes previdenciários"

## Objetivo
A equipe organiza os clientes da Controladoria em pastas com nome livre (ex.: "Clientes previdenciários") e vê a lista de uma pasta com um clique. O cliente novo já nasce dentro da pasta escolhida.

## Escopo
1. **Cartões do topo menores**, com as mesmas cores e o mesmo vidro da spec 087: três colunas iguais, ocupando a largura toda, altura baixa, número e detalhe na mesma linha do rótulo.
2. **Vocabulário:** a linha da lista é o **cliente** (a pasta do cliente da spec 031 continua por dentro). O botão "Nova Pasta" vira **"Novo cliente"**; **"Nova pasta"** cria a pasta de agrupamento.
3. **Barra de pastas** acima da busca: "Todos os clientes", uma etiqueta por pasta com a contagem de clientes e "Nova pasta". Clicar numa pasta filtra a lista (volta à página 1); clicar de novo, ou em "Todos os clientes", volta a todos.
4. **Pasta:** criar, renomear e apagar (menu da etiqueta). Apagar a pasta não apaga cliente: os clientes dela ficam sem pasta.
5. **Novo cliente:** o formulário ganha o campo **Pasta** (opcional) com as pastas existentes.
6. **Mover cliente:** o menu "⋯" da linha ganha "Mover para pasta" (lista das pastas e "Tirar da pasta").

## Dados
- Tabela nova `grupos_clientes` (`id`, `tenant_id`, `nome`, `criado_em`, `atualizado_em`); nome único por escritório sem diferença de maiúscula.
- `clientes.grupo_id` (nulo = sem pasta), FK composta com o tenant, `ON DELETE SET NULL (grupo_id)`.

## Contrato
- `GET /v1/grupos-clientes` → as pastas em ordem de nome, cada uma com `clientes` (não arquivados).
- `POST /v1/grupos-clientes` `{nome}` → 201; nome repetido 409; vazio ou maior que 80, 422.
- `PATCH /v1/grupos-clientes/{id}` `{nome}` → 200; de outro escritório 404; repetido 409.
- `DELETE /v1/grupos-clientes/{id}` → 204 (só admin); os clientes ficam sem pasta.
- `GET /v1/clientes` ganha `grupo` (uuid); `POST /v1/clientes` ganha `grupoId`; `PATCH /v1/clientes/{id}` ganha `grupoId` (null tira da pasta); `ClienteDaCarteira` ganha `grupoId`.

## Critérios de aceitação
1. Dado o nome "Previdenciários", quando crio a pasta, então ela aparece na lista com 0 clientes; criar "previdenciários" de novo dá 409.
2. Dado a pasta P, quando crio um cliente com `grupoId=P`, então `GET /v1/clientes?grupo=P` devolve só ele e a contagem de P é 1.
3. Dado `grupoId` de outro escritório no POST ou PATCH do cliente, então 422 "Pasta não encontrada".
4. Dado um cliente em P, quando apago P, então o cliente continua na carteira sem pasta.
5. Renomear P muda o nome sem tirar os clientes; tenant A não vê, renomeia nem apaga pasta do B.
6. Na tela: os três cartões ficam baixos e simétricos; a barra de pastas filtra a lista; o formulário "Novo cliente" oferece as pastas; "Mover para pasta" troca a pasta do cliente.

## Falhas
- Lista de pastas fora do ar: a barra mostra o erro com "Tentar de novo" e a carteira continua funcionando.
- Primeira execução (sem pastas): a barra mostra só "Todos os clientes" e "Nova pasta".
- Repetição: renomear e mover gravam o último valor; criar pasta com o mesmo nome dá 409 em vez de duplicar.

## Agente integrado
Sem ferramenta nova: organizar pastas é trabalho da equipe (`x-agente: nao`). O `criar_pasta_cliente` do Caco segue sem pasta (campo opcional).
