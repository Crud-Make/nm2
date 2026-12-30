# Piloto do importador do ClickUp: roteiro do Thiago

**Objetivo:** provar com o token real que a importação conta certo, não vaza item privado, não duplica e não sobrescreve.
**Ambiente:** só na sua máquina. Banco, chaves e portas próprios; não lê o `.env` nem alcança a produção.
**Regra:** não mescle o PR 749 durante o piloto. O merge na `main` publica sozinho e aplica a migration 0245.

## Antes de começar

- Docker aberto, Go 1.27, Node 22, pnpm 11 e internet para `api.clickup.com`.
- No ClickUp, uma pessoa que possa criar espaços e um convidado (*guest*).
- O importador só lê o ClickUp (pedidos GET). As mudanças no ClickUp deste roteiro são feitas por você, à mão, e só no espaço de teste.

## 1. Montar o espaço de teste no ClickUp

Crie um espaço público `Teste NM` com texto inventado. Apague a lista que o ClickUp cria sozinho, para a contagem bater:

| Item | Para quê |
|---|---|
| Lista `Aberta` com 3 tarefas: uma com subtarefa, uma com comentário, uma com anexo | tem que entrar |
| Lista `Fechada`, privada, com 1 tarefa | tem que ficar fora |
| Tarefa `Sigilosa`, privada, dentro de `Aberta` | tem que ficar fora |
| Doc `Modelo`, com uma página de texto inventado, dentro da lista `Aberta` | entra só depois do passo 10 |
| Doc `Reservado`, dentro da lista `Fechada` | tem que ficar fora |
| Doc `Só meu`, privado, dentro da lista `Aberta` | o ClickUp não informa que ele é privado: vai entrar junto com o `Modelo` |
| Lista `Outra`, sem tarefa própria, com a tarefa do comentário adicionada a ela também | a tarefa tem que entrar uma vez só, na `Aberta` |
| Doc `Avulso`, com uma página de texto inventado, dentro da lista `Outra` | sem cliente: tem que aparecer no relatório com o link |

Para pôr a tarefa também na `Outra`: ClickApp **Tasks in Multiple Lists** ligado, abra a tarefa e use **Add to another List**.

Dê à tarefa com anexo o nome `Cliente Teste NM`: ela serve para conferir a ligação com a pasta do cliente. Mude o status dela uma vez.
Anexe também nela um arquivo acima de 100 MB, que não pode sumir do relatório (`truncate -s 101M ~/grande.bin` cria um vazio).

No comentário da outra tarefa, escreva `Acesso do portal, senha: Teste@123`. A senha é inventada: serve para provar que ela não entra no NM.

Nessa mesma tarefa, crie a checklist `Documentos` com o item `Identidade` e, arrastado para dentro dele, o item `Cópia do verso`. Se o seu ClickUp
tem **Teams**, ponha também uma equipe em que você está como responsável da tarefa.

O histórico de status só vem com o recurso ligado no ClickUp: Settings → ClickApps → **Total time in Status** (plano Business ou acima).

## 2. Subir

```bash
git fetch origin claude/amazing-lovelace-ufmhjd
```

```bash
git switch claude/amazing-lovelace-ufmhjd
```

```bash
scripts/piloto-clickup.sh
```

Já rodou o piloto antes de 28/12, 15h? Rode primeiro `scripts/piloto-clickup.sh --apagar`: a migration mudou de número e o banco antigo não
serve. Ele apaga só os dados do piloto.

O script pede o seu e-mail (o mesmo do ClickUp) e uma senha só para o piloto. Abra o link do fim e use "Entrar com e-mail e senha".

## 3. Criar as pessoas

Em **Equipe**, convide com o **mesmo e-mail do ClickUp** de cada uma. Abra cada link de convite você mesmo, numa janela anônima.

| Pessoa | Papel no NM | No ClickUp |
|---|---|---|
| Gestor | gestor | membro |
| Membro | atendente | membro |
| Convidado | atendente | convidado, sem acesso ao espaço |

## 4. Cadastrar o token

1. No ClickUp: foto do perfil → Settings → Apps → API Token.
2. No piloto: **Importar do ClickUp** → cole o token → **Conferir e guardar**.

O token só vai nesse campo. Nunca em chat, e-mail, print, arquivo ou commit.

Em **Controladoria** → **Novo cliente**, cadastre um cliente inventado chamado `Cliente Teste NM`.

**Não marque "Levar também para a memória do Caco"** em nenhum passo: ela manda dado de cliente a um serviço externo, e isso não está autorizado.

## 5. Testar com `Teste NM`

| # | Faça | Tem que dar | Ok? |
|---|---|---|---|
| 1 | Escolha só `Teste NM` → **Contar antes de importar** | novos: 1 espaço, 2 listas, 3 tarefas, 1 subtarefa, 1 comentário e 1 anexo; bloqueados: a lista e a tarefa privadas e o anexo grande; nada em Tarefas ainda | |
| 2 | **Importar agora** e confirme. Antes de seguir, veja o relatório: as rodadas seguintes só contam o que elas trazem | total igual ao da contagem; em **Pastas dos clientes**, "Ligadas pelo nome da tarefa" = 1, a `Cliente Teste NM`; em **Não importados**, "Em mais de uma lista" traz o link da tarefa do comentário, sem o nome | |
| 3 | Entre como gestor e como membro | os dois veem o espaço e as tarefas | |
| 4 | Entre como convidado; procure o título de uma tarefa importada na busca do topo e abra o link direto dela | não vê o espaço, a busca não acha, o link não abre | |
| 5 | Como convidado, pergunte ao Caco por essa tarefa | o Caco não mostra | |
| 6 | **Trazer o que mudou** sem mexer em nada → **Importar agora** | na contagem, 0 novos e 0 a atualizar; depois de importar, nada mudou no NM | |
| 7 | Mude o título de uma tarefa no ClickUp **e** no NM → **Trazer o que mudou** → **Importar agora** | aparece o conflito com os dois títulos; o do NM fica | |
| 8 | Mude outra tarefa só no ClickUp e repita | ela atualiza no NM | |
| 9 | No relatório, veja **Pastas dos clientes** | o anexo e os Docs `Modelo`, `Só meu` e `Avulso` contados como retidos, porque o espaço nasce fechado; nada na pasta do cliente. Em **O que fica de fora**, o link do `Reservado` abre o Doc no ClickUp | |
| 10 | Edite o espaço no ClickNM e desmarque **Privado** → **Trazer o que mudou** → **Importar agora** | o anexo e o Doc `Modelo` aparecem na pasta do cliente, uma vez só; `Reservado` continua fora. `Só meu` também aparece: é o limite conhecido, e serve para você decidir se aceita. Em **Docs sem pasta**, o link do `Avulso` abre o Doc no ClickUp | |
| 11 | Mude o texto do Doc `Modelo` no ClickUp → **Trazer o que mudou** → **Importar agora** | o `Modelo` continua na pasta uma vez só, com o texto novo | |
| 12 | Abra a tarefa do comentário com a senha e, no relatório, veja **Senhas retiradas** | no lugar de `Teste@123` aparece `[CREDENCIAL_REMOVIDA]`; o relatório diz em que tarefa havia, sem mostrar a senha | |
| 13 | Abra a atividade da `Cliente Teste NM` | a troca de status está lá, com a data em que você a fez no ClickUp; com o recurso desligado, o relatório avisa que o histórico não veio | |
| 14 | Procure a tarefa do comentário nas listas `Aberta` e `Outra` do NM | está só na `Aberta` | |
| 15 | **Trazer o que mudou** → **Importar agora**, sem mexer em nada | o anexo grande continua em **O que fica de fora** e em **Não importados** | |
| 16 | Em **Cobertura**, compare "Já vieram" com o que há no `Teste NM` | os números batem; "De fora" tem o anexo grande e os privados; a frase diz que nada foi à memória do Caco | |
| 17 | Abra uma tarefa importada e clique em **Abrir no ClickUp** | abre a mesma tarefa no ClickUp | |
| 18 | Abra a checklist `Documentos` na tarefa do comentário | `Cópia do verso` está embaixo de `Identidade`, uma vez só | |
| 19 | Veja os responsáveis dessa tarefa (sem Teams no ClickUp, anote "não testado") | você está entre eles; se o ClickUp não disser quem é da equipe, **Não importados** traz a equipe com o link da tarefa | |
| 20 | No ClickUp, arquive a tarefa que você mudou no passo 8 → **Reler tudo** → **Importar agora** | ela sai da lista no NM, a busca do topo ainda a acha, uma vez só, e nenhuma outra tarefa sumiu das listas | |

A contagem não inclui os Docs, as checklists nem as ligações às pastas dos clientes: eles só aparecem no relatório, depois de importar.

A data em que a tarefa foi concluída no ClickUp só aparece no histórico do cliente que o Caco lê; no piloto ela não é conferida, só pelos testes automáticos.

O passo 5 precisa de chave de IA, que o piloto não traz. Sem ela, anote "não testado".

## 6. Contar o espaço real

1. **Nova importação** → escolha **um** espaço real → **Contar antes de importar**.
2. Compare com o ClickUp. Abra pelo link cada bloqueado e pendente: o bloqueado tem que ser mesmo privado.
3. Anote quanto tempo a contagem levou. A estimativa é de 33 minutos por mil tarefas.
4. Pare aqui se algo não bater. Se bater, importe, veja no relatório "Em mais de uma lista" e repita os passos 3, 4, 6, 9, 14, 16 e 17 da tabela. **Não mude nada nesse espaço no ClickUp.**

## 7. Reprovar na hora

Qualquer um destes reprova: item privado no NM; alguém vê o que não via no ClickUp; anexo ou Doc de espaço fechado na pasta do cliente; item duplicado; edição do NM perdida;
total diferente da contagem sem explicação na tela; token visível depois de guardado; senha do ClickUp visível no NM.

## 8. Devolver o resultado

Sem nome de cliente, título de tarefa, print com dado real nem token:

```
Commit testado (git rev-parse --short HEAD):
Teste NM, passos 1 a 20 (ok / falhou / não testado):
Espaço real: novos ___  bloqueados ___  pendentes ___  importados ___
Tempo da contagem: ___ min para ___ tarefas
Convidado sem acesso viu algo? (sim / não)
Resultado: aprovado / reprovado, no passo ___
```

Se falhou, os logs estão em `.local/piloto-clickup/`. Confira se não há dado de cliente antes de mandar um trecho.

## 9. Apagar

```bash
scripts/piloto-clickup.sh --apagar
```

Apaga banco, token cifrado, chaves e anexos desta máquina. No ClickUp, gere outro token (o antigo deixa de valer) e apague o `Teste NM`.
