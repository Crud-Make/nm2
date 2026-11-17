# 058 — Login rápido

- **Status:** aprovada pelo Thiago em 17/11/2026 ("ponha o login fácil e na vps também"); parte B aprovada no mesmo dia ("eu só quero só um usuário pra entrar sem precisar email e senha", escolheu "só usuário" no local e na VPS sabendo que quem tem o link entra como admin)

## Definição do dono

- **Quem usa:** o Thiago e quem testa o sistema, no local e na VPS.
- **Por quê:** "vamos remover esse login e senha, retira o e-mail, bota uma coisa mais fácil de entrar".
- **A ideia:** a tela de login pede só a senha. O e-mail sai da tela.
- **O que a pessoa vê:** um campo "Senha" e o botão Entrar. Abaixo, o link "Entrar com outro e-mail" mostra o campo de e-mail, para quem não é o usuário padrão.

## Comportamento esperado

- **Dado** `LOGIN_RAPIDO_EMAIL` configurado no servidor, **quando** o login chega sem e-mail (vazio ou ausente), **então** o servidor autentica a senha contra o usuário desse e-mail, pelo mesmo caminho do login normal (argon2, limite por IP e por e-mail, cookie de sessão).
- **Dado** `LOGIN_RAPIDO_EMAIL` vazio, **quando** o login chega sem e-mail, **então** responde 401 igual a credencial errada, sem dizer que o login rápido está desligado.
- **Dado** um e-mail informado, **quando** a pessoa entra, **então** o login funciona como hoje e ignora o `LOGIN_RAPIDO_EMAIL`.
- **Dado** a senha errada no login rápido, **quando** passa de 5 falhas em 15 min, **então** responde 429, como no login normal: a falha conta no e-mail padrão.

## Fora do escopo

- Login sem senha nenhuma.
- PIN guardado separado da senha.
- Troca da política de tamanho de senha.

## Dados

Sem tabela nova. Só uma variável de ambiente nova, `LOGIN_RAPIDO_EMAIL` (opcional).

## Agente integrado

Nenhum. Login é credencial humana; o agente não faz login (decisão 007).

## Riscos

- **Na VPS, a única barreira passa a ser a senha:** quem sabe o link não precisa mais saber o e-mail. A senha precisa ser forte o bastante. O limite de 5 falhas por 15 min continua valendo.

## Parte B — entrar só com o usuário (17/11/2026)

- **A ideia:** a tela pede só "Usuário" (ex.: `thiago`), sem e-mail e sem senha.
- **Config:** `LOGIN_SO_USUARIO` no servidor, lista `nome:email` separada por vírgula (ex.: `thiago:thiago@teste.local`). Vazia: o modo fica desligado.
- **Dado** `LOGIN_SO_USUARIO` com `thiago:thiago@teste.local`, **quando** o login chega com `{ "usuario": "thiago" }` (sem diferença de caixa, espaços nas pontas ignorados), **então** abre a sessão desse usuário (ativo), com cookie, sem conferir senha.
- **Dado** um nome fora da lista, a variável vazia ou o usuário inativo, **quando** entra, **então** responde 401 "credenciais invalidas"; a tentativa conta no limite por IP.
- **Dado** e-mail e senha, **quando** entra, **então** funciona como antes; o login rápido da parte A continua.
- **Tela:** só o campo "Usuário" e Entrar; o link "Entrar com e-mail e senha" mostra o login antigo.
- **Risco aceito pelo Thiago:** na VPS, quem souber o link e o nome entra como admin e dono da plataforma.
