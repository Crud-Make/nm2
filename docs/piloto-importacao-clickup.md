# Piloto: importar um espaço do ClickUp com o token real

Num NM isolado, sem tocar na produção. A importação só faz leituras no ClickUp (pedidos GET).

## 1. Subir

Numa máquina com Docker, Go, Node e pnpm, com acesso a `api.clickup.com`:

```bash
scripts/piloto-clickup.sh
```

Cria banco, chaves e pasta de anexos próprios, não lê o `.env` e pede o e-mail (o mesmo do ClickUp) e uma senha para o administrador do piloto.
Abra o link que aparece no fim e use "Entrar com e-mail e senha".

## 2. Preparar a equipe

Em Equipe, crie com o **mesmo e-mail do ClickUp**: um gestor, um atendente membro do espaço e um atendente convidado no ClickUp que não
tem acesso ao espaço. Serve para conferir quem vê o quê.

## 3. Cadastrar o token

1. No ClickUp, com quem é membro do espaço-piloto: foto do perfil → Settings → Apps → API Token.
2. No piloto: Tarefas → Importar do ClickUp → cole o token → **Conferir e guardar**. Só o administrador vê esse campo.

Não mande o token por chat, e-mail ou commit. Ele é gravado cifrado e a tela só mostra os 4 últimos caracteres.

## 4. Contar

Escolha o workspace e **um** espaço, e peça a contagem. Nada é gravado em tarefas até a confirmação. Confira:

- importáveis, bloqueados e pendentes por tipo contra o que se vê no ClickUp;
- cada bloqueado abre no ClickUp e é mesmo privado;
- os gestores listados podem ver o espaço.

## 5. Importar e conferir

1. Confirme. Compare os totais do relatório com a contagem.
2. Entre com cada pessoa do passo 2: gestor vê; membro do espaço vê; convidado sem acesso não vê nem na busca.
3. Rode "Trazer o que mudou" sem mexer em nada: 0 novos e 0 a atualizar.
4. Mude o título de uma tarefa no ClickUp **e** no NM, rode de novo: aparece um conflito e o título do NM fica. (É a única mudança no ClickUp
   do roteiro; use uma tarefa de teste, criada por você.)

Reprovado se: tarefa privada no NM, alguém vê o que não via no ClickUp, item duplicado, edição do NM perdida, ou total diferente sem motivo na lista.

## 6. Apagar

```bash
scripts/piloto-clickup.sh --apagar
```

Apaga o banco, o token cifrado, as chaves e os anexos. Se não for usar o token de novo, gere outro no ClickUp: o antigo deixa de valer.
