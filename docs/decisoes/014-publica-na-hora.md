# 014 — A VPS publica na hora do merge

- **Status:** aprovada pelo Thiago em 28/10/2026 ("faz a atualização instantânea pelo GitHub")
- **Contexto:** pela 011, a VPS confere a `origin/main` a cada 2 min; entre o merge e o sistema no ar passavam até
  ~2 min + build. O Thiago quer o merge no ar na hora.
- **Muda a 011** só na linha "Como atualiza"; o resto continua.

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Gatilho | Job `publica` no CI, só em `push` na `main` e só se nenhum job anterior falhou: entra na VPS por SSH e dispara `nm-atualiza.service`, o mesmo do timer | Webhook do GitHub num endpoint da VPS (código novo exposto na internet); runner próprio na VPS (consome os 2 GB) |
| Chave | Par ed25519 só para isso: a privada fica no segredo `VPS_PUBLICA_SSH` do repositório; a pública entra no `authorized_keys` do usuário `nm` com `command="systemctl --user start --no-block nm-atualiza.service",no-pty,no-port-forwarding,no-agent-forwarding,no-X11-forwarding` | Chave com shell; usuário root |
| O que a chave alcança | Só disparar a atualização, que puxa a `origin/main` pela deploy key só de leitura; quem rouba o segredo só consegue publicar o que já está na `main` | — |
| Host da VPS | `known_hosts` fixo no workflow (chave ed25519 do servidor), sem `StrictHostKeyChecking=no` | Aceitar qualquer host |
| Reserva | O timer de 2 min continua: se o SSH falhar, a VPS se atualiza sozinha como antes | Tirar o timer |

## Consequências

- O merge aparece na VPS em segundos + build (API ~48 s, front ~13 s, medidos na 011).
- O job `publica` não falha o CI se a VPS estiver fora: avisa no resumo do job e o timer cobre.
- Trocar a chave: gerar outro par, trocar a linha no `authorized_keys` e o segredo (`gh secret set VPS_PUBLICA_SSH`).
