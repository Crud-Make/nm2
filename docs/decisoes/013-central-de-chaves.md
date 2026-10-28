# 013 — Chaves da plataforma pela tela e dono da plataforma

- **Status:** aprovada pelo Thiago em 28/10/2026 ("aprovado" à spec 025)
- **Contexto:** as chaves da Anthropic (decisão 010) e da OpenAI (decisão 012) só entravam pelo `.env` da VPS, por ssh.
  A spec 025 traz a troca para uma tela; isso pede um papel acima do escritório e um dado que não é de tenant
  (AGENTS.md, princípio 7).

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Quem troca | Dono da plataforma: e-mails em `DONOS_PLATAFORMA` (env), conferidos na sessão | Coluna nova em `usuarios`: papel global num usuário que é de um tenant |
| Onde guarda | `chaves_plataforma`, sem `tenant_id`, cifrada com `plataforma/cifra` (dado associado `plataforma:<provedor>`) | Chave por escritório (BYOK, decisão 010) |
| Precedência | Tela vence o `.env`; sem linha na tabela, vale o `.env` | Só tela (o `.env` vira a reserva quando a `CHAVE_CIFRA` falha) |
| Leitura | Cache em memória de até 60 s; trocar não reinicia a API | Ler o banco a cada chamada ao provedor |
| Escopo | Só `anthropic` e `openai` | Meta, `CHAVE_CIFRA` e `MIDIA_CHAVE_URL` (Thiago, 28/10: "as 2") |

## Consequências

- `chaves_plataforma` é a única tabela sem `tenant_id`; o teste de isolamento a ignora com este motivo.
- A rota de dono responde 404 a qualquer outro usuário, inclusive admin de escritório.
- A chave nunca volta pela API nem vai para log; só os 4 últimos caracteres.
