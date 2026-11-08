# 027 — Captcha do formulário público: Cloudflare Turnstile

- **Status:** aceita (orquestradora, 08/11/2026, parte 055-F2); dependência nova (AGENTS.md, princípio 7)
- **Contexto:** a spec 055-F (item 44, cenário de falha "formulário com spam") pede captcha no envio público, além do
  limite por IP que a F1 já tem. O projeto não tinha nenhuma integração de captcha.

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Provedor | Cloudflare Turnstile | reCAPTCHA (Google): mais pesado, perfil de rastreio; a stack já não depende de Google |
| Onde verifica | Back, `POST https://challenges.cloudflare.com/turnstile/v0/siteverify` com `context.WithTimeout` (5 s) e `TURNSTILE_SECRET_KEY` do env | Verificar no front (o segredo não pode ir pro navegador) |
| Chave pública | `VITE_TURNSTILE_SITE_KEY`, env do build do front (a site key do Turnstile já é pública por natureza) | Rota para o front buscar a site key: uma variável de build resolve sem rota nova |
| Quando exige | Só quando `config.captchaLigado` do formulário é `true`; o gestor liga por formulário | Captcha sempre ligado: a F1 já tinha formulário sem captcha funcionando, e nem todo formulário é alvo de spam |
| Falha | Token ausente, inválido ou Turnstile fora do ar → 422 (nunca cria a tarefa); o 429 do limite por IP continua valendo antes do captcha | Deixar passar quando o Turnstile está fora do ar (abriria a porta que o captcha existe para fechar) |

## Consequências

- Config nova por env: `TURNSTILE_SECRET_KEY` (back) e `VITE_TURNSTILE_SITE_KEY` (front), as duas opcionais — formulário
  sem `captchaLigado` não precisa delas. `/readyz` não depende disso (só formulário com captcha ligado usa).
- Dependência externa nova: Cloudflare Turnstile pode ficar fora do ar; o envio desse formulário específico fica
  bloqueado enquanto isso (cenário de falha aceito, como qualquer serviço externo da spec).
