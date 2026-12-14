# 065 — Senha do segundo cérebro

- **Status:** aprovada pelo Thiago (ordem de 11/12/2026)
- **Pedido:** "o segundo cérebro ganha uma senha que só o Dr. Carlos tem" (Thiago, 11/12/2026)

## Objetivo e escopo

O segundo cérebro é onde o escritório treina a IA: a identidade do escritório/manual (spec 062), ensinar conversando
(spec 064) e a base de conhecimento (spec 022). Ele ganha uma senha própria, por escritório, separada da senha de login.

## Regras (padrão proposto)

1. Senha guardada só com hash argon2id (o mesmo do login, `api/internal/usuario/senha.go`). Tabela `cerebro_senhas`, migration 0185.
2. Quem define a senha pela primeira vez vira o dono (`usuario_id`); só ele destrava e troca (trocar pede a atual). Nenhum outro usuário, nem admin, destrava.
3. Sem senha definida, tudo funciona como hoje.
4. Destravar: `POST /v1/cerebro/destravar` com a senha libera por 30 min aquela sessão (`cerebro_destravas`, ligada à sessão, no servidor).
   Limite: 5 erros de senha por 15 min por escritório (429). Log sem a senha.
5. Com senha e sem destravar, as rotas de leitura e escrita do manual (`/v1/identidade-escritorio*`) e da base
   (`/v1/conhecimento/*`, `/v1/agentes/{papel}/fontes-conhecimento`) respondem **423 "Segundo cérebro travado"**.
6. A ferramenta `propor_ajuste_do_manual` recusa com explicação e o aceite do cartão de ajuste é negado enquanto travado.
7. O atendimento (o agente usando o manual e a base para responder clientes) continua igual: a trava é só para ver e editar.

## Contrato

`GET /v1/cerebro` (estado: `definida`, `souDono`, `destravadoAte`), `POST /v1/cerebro/senha` (definir, 409 se já existe),
`PUT /v1/cerebro/senha` (trocar, 403 se não é o dono, 422 senha atual errada), `POST /v1/cerebro/destravar`.
Todas `x-agente: nao` (a senha é só do dono; o agente nunca define nem destrava).

## Front

Nas abas Identidade e Ensinar de `/agente` e na tela `/conhecimento`: travado, pede a senha (só o dono vê o campo);
livre, mostra o conteúdo e, para o dono ou quando não há senha, o bloco "Proteger/Trocar a senha do segundo cérebro".

## Agente integrado

Feature sem agente novo, de segurança: o agente de ensino (spec 064) passa a respeitar a trava. Teste:
`api/internal/usuario/cerebro_test.go` (definir, travar, senha errada, destravar, outro escritório livre).

## Cenários de falha

- Senha errada: 422; cinco erros em 15 min: 429 com `Retry-After`.
- Falha ao conferir a trava no ensino: conta como travado (erra para o lado seguro).
- Sessão encerrada: a destrava some junto (`ON DELETE CASCADE`).
