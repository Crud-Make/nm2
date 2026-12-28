# 002 — Login e sessão

- **Status:** aprovada pelo Thiago em 23/10/2026 (padrão proposto; entra como parte A da caixa de entrada, "vamos iniciar a tela")

Feature 11 do MVP. Cada pessoa do escritório entra com e-mail e senha, vê só o escritório dela
e só faz o que o papel permite. É a porta de todas as outras rotas `x-auth: sessao`.

## Problema

Sem login não existe tenant na requisição, e sem tenant nenhuma tela pode abrir (AGENTS.md, regra 8).
Hoje o API Security Gate só testa `401` e `413`, porque não há sessão nem papel: o `403` e o `404` entre
tenants ficam sem prova. Um escritório de advocacia guarda conversa com cliente; um vazamento entre
escritórios ou uma conta invadida é o pior incidente possível para o produto.

## Comportamento esperado

**Login**

1. **Dado** um usuário ativo, **quando** faz `POST /v1/sessao` com e-mail e senha certos, **então** recebe `200`
   com o cookie `__Host-nm_sessao` (`HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/`, sem `Domain`) e os dados
   do usuário, sem nenhum token no corpo.
2. **E-mail sem diferença de caixa.** **Quando** o e-mail vem com maiúsculas ou espaços nas pontas, **então** entra igual.
3. **Senha errada, usuário inexistente ou desativado.** **Então** os três respondem `401` com o mesmo corpo
   (`credenciais invalidas`), sem dizer qual foi o caso.
4. **Mesmo tempo (timing attack).** **Quando** o usuário não existe, **então** o servidor roda o argon2id contra um
   hash fixo, com os mesmos parâmetros. O teste confere, com um verificador falso, que a verificação roda uma vez
   nos três casos do cenário 3; a pista noturna mede a diferença das medianas (tolerância de 10%).
5. **Sessão nova a cada login.** **Quando** o login dá certo, **então** nasce um token novo; um cookie antigo
   mandado junto é ignorado (sem fixação de sessão).

**Limite de tentativas**

6. **Por e-mail.** **Quando** um e-mail soma 5 falhas em 15 minutos, **então** a 6ª tentativa responde `429` com
   `Retry-After`, **mesmo com a senha certa**.
7. **Por IP.** **Quando** um IP soma 30 tentativas em 15 minutos, com e-mails quaisquer, **então** responde `429`.
8. **Sucesso zera.** **Quando** o login dá certo antes do limite, **então** o contador daquele e-mail volta a zero.

**Sessão**

9. **Expiração deslizante.** **Dado** uma sessão usada há menos de 12 horas, **quando** chega uma requisição,
   **então** passa e o prazo volta a 12 horas. O prazo é regravado no máximo uma vez por minuto.
10. **Expirada.** **Quando** a sessão está parada há mais de 12 horas, ou passou de 30 dias desde o login
    (teto absoluto), **então** `401` e o cookie é apagado. Quem entrar depois no mesmo navegador começa sem nada do que a
    pessoa anterior tinha aberto.
11. **Revogada.** **Quando** a sessão foi encerrada (logout, troca de senha, usuário desativado), **então** `401`.
12. **Cookie adulterado ou desconhecido.** **Então** `401`, sem consulta além da busca pelo hash.

**Logout e senha**

13. **Logout.** **Quando** faz `DELETE /v1/sessao`, **então** a sessão é revogada, o cookie é apagado e a resposta é
    `204`. Repetir dá `401` (a sessão já não existe), sem erro interno.
14. **Troca de senha.** **Dado** a senha atual certa, **quando** troca, **então** grava o hash novo e revoga todas as
    outras sessões do usuário **na mesma transação**; a atual continua. Senha atual errada: `422` (não `401`, que a tela trata como sessão perdida) e conta para o limite do cenário 6.
    O login ou a outra troca que ainda conferia a senha antiga nesse instante não vale (`401` e `422`). Redefinição pelo
    administrador ou por link não existe hoje; quando entrar, encerra **todas** as sessões, sem exceção.
    Testes `TestTrocarSenha_EncerraAsOutrasSessoes` e `TestSenhaTrocadaNoMeio_NaoAbreSessaoNemGrava`.
15. **Regra da senha.** **Quando** a senha nova tem menos de 8 ou mais de 128 caracteres, ou é igual ao e-mail,
    **então** `422`. Sem regra de "maiúscula, número e símbolo" (NIST SP 800-63B).

**Convite (admin)**

16. **Convidar.** **Dado** um admin, **quando** convida um e-mail com papel `atendente` ou `admin`, **então** recebe
    `201` com o link de convite uma única vez; o banco guarda só o hash do token. Vale 72 horas.
17. **Aceitar.** **Quando** a pessoa abre o link e define nome e senha, **então** o usuário nasce no tenant e com o
    papel do convite, e já sai logado (cenário 1).
18. **Convite usado, vencido ou de outro e-mail já cadastrado.** **Então** `410` para usado ou vencido e `409` para
    e-mail já cadastrado. Dois aceites ao mesmo tempo: um vence, o outro recebe `410`.
19. **Desativar.** **Quando** o admin desativa um usuário, **então** todas as sessões dele são revogadas na mesma
    transação. O último admin ativo do tenant não pode ser desativado (`409`), nem por dois admins ao mesmo tempo.

**Autorização e isolamento (o que o Security Gate passa a provar)**

20. **Papel.** **Quando** um atendente chama rota `x-papel: admin`, **então** `403`.
21. **Outro tenant.** **Quando** o admin do escritório A pede ou desativa um usuário do B pelo `id`, **então** `404`,
    igual a um `id` que não existe.
22. **Tenant só da sessão.** **Quando** o corpo, a query string ou um cabeçalho trazem um `tenantId`, **então** é ignorado.

**CSRF**

23. **Origem.** **Quando** chega `POST`, `PUT`, `PATCH` ou `DELETE` com `Origin` diferente de `APP_ORIGEM`, ou sem
    `Origin` e com `Sec-Fetch-Site` diferente de `same-origin`, **então** `403` antes de tocar no banco.
    Vale para todas as rotas de sessão e para o login e o aceite de convite.
24. **GET não muda estado.** O teste do inventário reprova rota `GET` que grava.

Por que basta: `SameSite=Lax` faz o navegador não mandar o cookie em `POST` vindo de outro site; a conferência de
origem fecha o que sobra (navegador antigo, subdomínio). Sem token CSRF: não há formulário servido pelo backend.

## Fora do escopo

- **SSO (Google, Microsoft): suplente.** A direção técnica pede SSO na integração; entra quando um escritório pedir,
  como outro jeito de criar a mesma sessão (as tabelas e o middleware não mudam).
- "Esqueci a senha" por e-mail: não há envio de e-mail no sistema. Até lá, o admin desativa e convida de novo.
- Segundo fator (TOTP), papéis além de `admin` e `atendente`, permissão por conversa.
- Identidade própria do agente de IA (vem com o módulo `agente`, decisão 007).
- Criar o tenant e o primeiro admin: subcomando `nm criar-tenant` no binário, fora da API.

## Dados

Dono: módulo `tenant` (decisão 006). O SQL desta feature só cita estas tabelas.

| Tabela | Colunas principais | Chaves e índices |
|---|---|---|
| `usuarios` | `tenant_id`, `email` (minúsculo, sem espaços), `nome`, `senha_hash` (argon2id, formato PHC), `papel` (`CHECK IN ('admin','atendente')`), `ativo`, `criado_em` | `UNIQUE(email)`; `idx_usuarios_tenant_id_nome` |
| `sessoes` | `tenant_id`, `usuario_id`, `token_hash` (SHA-256), `criada_em`, `ultimo_uso_em`, `expira_em`, `expira_absoluta_em`, `revogada_em`, `ip` | `UNIQUE(token_hash)`; `idx_sessoes_tenant_id_usuario_id` parcial `WHERE revogada_em IS NULL` |
| `convites` | `tenant_id`, `email`, `papel`, `token_hash`, `criado_por`, `expira_em`, `aceito_em` | `UNIQUE(token_hash)`; `idx_convites_tenant_id_email` |

- **Exceção ao índice começando por `tenant_id`:** `usuarios.email` e os `token_hash` são buscados **antes** de se
  saber o tenant; é por eles que se descobre o tenant. Toda outra query filtra por `tenant_id`.
- **E-mail único no sistema todo:** uma pessoa pertence a um escritório só, e o login não precisa pedir o escritório.
- **Token de sessão e de convite:** 32 bytes de `crypto/rand`, base64url. Guarda só o SHA-256 (o token já tem
  entropia alta; argon2 aqui só gastaria CPU por requisição).
- **argon2id:** parâmetros mínimos da OWASP (19 MiB, 2 iterações, paralelismo 1), gravados no próprio hash para
  permitir subir depois sem invalidar senhas.
- **Corridas, por update condicional (decisão 003):**
  - aceitar convite: `UPDATE convites SET aceito_em = now() WHERE token_hash = $1 AND aceito_em IS NULL AND expira_em > now() RETURNING ...`, e o `INSERT` do usuário na mesma transação, com `ON CONFLICT (email)` → `409`;
  - deslizar o prazo: `UPDATE sessoes SET ultimo_uso_em = now(), expira_em = least(now() + '12 hours', expira_absoluta_em) WHERE id = $1 AND ultimo_uso_em < now() - '1 minute'`;
  - último admin: o `UPDATE` de desativar só acontece se restar outro admin ativo, conferido na mesma instrução, com trava da linha do tenant (`SELECT ... FOR UPDATE` em `tenants`).
- **Limite de tentativas:** contador na memória do processo enquanto houver uma instância; Redis quando houver duas
  ou mais (decisão 000). Perder o contador num deploy é aceitável.
- **Limpeza:** job diário apaga sessões vencidas ou revogadas há mais de 30 dias e convites vencidos.

## Middleware de sessão

Em `plataforma`, guiado pelo inventário: rota `x-auth: sessao` passa por ele; as outras, não.

```
cookie ──▶ SHA-256 ──▶ tenant.Sessao(ctx, hash)  (1 query: sessão JOIN usuário ativo)
             │ sem linha, vencida ou revogada → 401 + apaga cookie
             ▼
   Identidade{TenantID, UsuarioID, Papel} no contexto ──▶ confere x-papel (403) ──▶ handler
```

- O handler tira `TenantID` da identidade e passa **explícito** para a query (decisão 006). Nada lê tenant de outro lugar.
- O `slog` e o span do OpenTelemetry ganham `tenant_id` e `usuario_id` aqui; nunca o e-mail.
- Conferência de origem (cenário 23) roda antes deste middleware.

**API Security Gate, o que entra:** o gate cria dois tenants, cada um com um admin e um atendente logados, e para
toda rota do inventário roda: sem cookie → `401`; sessão vencida e revogada → `401`; atendente em rota `admin` →
`403`; rota com `{id}` usando um recurso do tenant B com a sessão do A → `404`; método que grava com `Origin` de
fora → `403`. Rota com `{id}` precisa registrar no gate uma fábrica do recurso; sem fábrica, o build reprova.

## API

| Rota | `x-auth` | `x-papel` | `x-tenant` | `x-limites` | `x-externos` | `x-agente` |
|---|---|---|---|---|---|---|
| `POST /v1/sessao` (login) | `publico` | `nenhum` | `nenhum` (sai do usuário achado) | 5 falhas/15 min por e-mail; 30/15 min por IP; corpo 4 KB | — | `nao`: credencial humana; o agente não faz login |
| `GET /v1/sessao` (quem sou eu) | `sessao` | `atendente` | `sessao` | 120/min por sessão | — | `nao`: o agente já recebe a identidade do orquestrador |
| `DELETE /v1/sessao` (logout) | `sessao` | `atendente` | `sessao` | 30/min por sessão | — | `nao`: encerrar sessão humana não é tarefa de agente |
| `PUT /v1/sessao/senha` | `sessao` | `atendente` | `sessao` | conta no limite por e-mail; corpo 4 KB | — | `nao`: o agente nunca toca em senha |
| `GET /v1/usuarios` | `sessao` | `admin` | `sessao` | 60/min por sessão | — | `nao`: gestão de acesso é humana. A lista de atendentes para transferir vem na feature 4 |
| `POST /v1/convites` | `sessao` | `admin` | `sessao` | 20/hora por tenant; corpo 4 KB | — | `nao`: dar acesso ao escritório exige pessoa |
| `POST /v1/convites/aceitar` | `publico` | `nenhum` | `nenhum` (sai do convite) | 30/15 min por IP; corpo 4 KB | — | `nao`: quem aceita é a pessoa convidada |
| `POST /v1/usuarios/{id}/desativar` | `sessao` | `admin` | `sessao` | 30/min por sessão | — | `nao`: tirar acesso exige pessoa |

Erros em Problem Details (RFC 9457), sem dizer se o e-mail existe. Nenhuma rota devolve `senha_hash` nem token.

## Riscos

| Risco | Defesa |
|---|---|
| Força bruta e enumeração de e-mail | Cenários 3, 4, 6 e 7; resposta e tempo iguais |
| Alguém trava o login de outra pessoa errando de propósito (cenário 6) | Janela de 15 minutos, não bloqueio permanente; alerta quando um e-mail bate o limite várias vezes |
| argon2 consumir CPU e memória em rajada | Limite por IP antes do hash; no máximo 4 verificações em paralelo por instância (semáforo) |
| Vazar sessão pelo banco | Só o hash do token fica gravado |
| Instância nova com contador vazio | Aceitável com uma instância; Redis quando houver mais (decisão 000) |
| Esquecer o tenant numa query nova | Gate do `404` entre tenants roda para toda rota, inclusive as futuras |

Volta atrás: feature nova, nada em produção depende dela. Migration só cria tabelas.

## Como medir

- Taxa de `401` e de `429` no login por hora, no painel; alerta em salto acima de 5x a média da semana.
- p95 do login abaixo de 300 ms (o argon2 domina); p95 do middleware abaixo de 5 ms.
- Security Gate verde com o `403` e o `404` ativos para 100% das rotas `x-auth: sessao`.
