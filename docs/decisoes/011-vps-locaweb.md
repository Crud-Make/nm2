# 011 — NM 2.0 numa VPS da Locaweb

- **Status:** aprovada pelo Thiago em 25/10/2026 ("vou contratar uma VPS pra retirar essa gambiarra"; "assinei o
  lacalweb"; servidor de 2 GB, "vamos focar só nesse"; "Copiar do Xavi")
- **Contexto:** a 009 pôs o sistema no Xavi, só na tailnet. A Meta não alcança o Xavi: o webhook dependia de um túnel
  ngrok (`API_URL_PUBLICA` do `.env` de lá) que caiu, e a última mensagem entrou às 03:19 UTC de 25/10. O agente de
  atendimento (spec 018) precisa da Meta entregando mensagens para ser testado.

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Onde roda | VPS da Locaweb, Debian 13, 2 vCPU, 2 GB, IP `191.252.221.161`. Uma instalação para todos os escritórios (multi-tenant, AGENTS.md) | Uma VPS por escritório (N servidores para manter; a arquitetura já isola por `tenant_id`); Hetzner (dados fora do Brasil) |
| Como atualiza | (Na hora do merge desde a 014; o timer fica de reserva.) Igual à 009: timer do systemd do usuário `nm` a cada 2 min, `scripts/atualiza-vps.sh` (fetch, migrations, build, troca só depois do build ok) | Deploy pelo CI (exige segredo do servidor no GitHub) |
| HTTPS | Caddy na frente: certificado automático, serve `web/dist` como estático e passa `/v1`, `/version`, `/healthz`, `/readyz` e `/webhooks` para a API em `127.0.0.1:8080` (`infra/vps/Caddyfile`). Nome provisório `191-252-221-161.sslip.io` até haver domínio | `vite preview` em Node na frente (processo a mais); túnel (Funnel/ngrok) |
| Rede | Firewall (`ufw`) só com 22, 80 e 443; API e Postgres só em `127.0.0.1` | Porta da API aberta |
| Acesso | SSH só por chave; serviços no usuário `nm`, sem root. O código vem do GitHub por deploy key só de leitura | Senha; token com escrita no servidor |
| Dados | Banco, `.env` e mídias copiados do Xavi em 25/10 (os canais da Meta seguem conectados: os tokens estão cifrados com a `CHAVE_CIFRA` do mesmo `.env`) | Começar do zero e reconectar tudo |
| Backup | `pg_dump` diário às 03:30 em `~nm-backup/backups`, guarda 7, pelo usuário de SO `nm-backup` (a API não alcança); com o remoto `drive` do rclone (config só do `nm-backup`), banco e mídias vão por `rclone copy` para o Google Drive; restauração de teste semanal (`scripts/backup-vps.sh`, `scripts/restaura-teste.sh`, `infra/vps/sistema/`, spec 092) | Sem backup |
| Segredos | `.env` só na VPS (`chmod 600`), fora do git; a `ANTHROPIC_API_KEY` entra nele | Segredo no repositório ou no CI |

## Consequências

- Merge na `main` aparece na VPS em até ~2 min + build (medido na instalação: API 48 s, front 13 s, sem apertar os 2 GB).
- O Xavi continua como está (009), como cópia de teste; o webhook da Meta passa a apontar para a VPS, e o Funnel
  provisório do Xavi (porta 8443) sai.
- O backup fica no mesmo disco: protege de erro, não de perder a VPS. Cópia para fora fica para quando entrar escritório real.
- Domínio: trocar o nome no `Caddyfile` e o `API_URL_PUBLICA` do `.env`, e reapontar o webhook da Meta.
- Instalação (`scripts/instala-vps.sh`): pacotes (Docker, Caddy, ffmpeg para a nota de voz, Go do `go.mod`, Node do `.node-version` pelo fnm), usuário `nm` com linger,
  units de `infra/vps/` em `~/.config/systemd/user/`, `Caddyfile` em `/etc/caddy/`.
- Voltar atrás: `systemctl --user disable --now nm-atualiza.timer nm-api` e `sudo systemctl disable --now nm-backup.timer nm-restaura-teste.timer` e reapontar o webhook.

## Papel do banco da API (spec 092)
A API conecta como `nm_app` (LOGIN, sem superuser, sem ser dona: só DML e uso de sequências, com default privileges
para as tabelas futuras), criado por `scripts/cria-papel-app.sh`. `nm migrar` (goose e River) roda com o dono pelo
`DATABASE_URL_MIGRACAO` no `scripts/atualiza-vps.sh`. Voltar atrás: `DATABASE_URL` do `.env` de volta ao `nm`.
