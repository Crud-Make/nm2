# 009 — Xavi atualiza sozinho a cada merge na main

- **Status:** aprovada pelo Thiago em 25/10/2026 ("aprovado pode montar no xavi"). **Parcialmente superada pela 011 (VPS Locaweb), em 01/11/2026:** a produção e o webhook da Meta vão para a VPS. Continua valendo o papel de **teste**: o Xavi atualiza sozinho a cada merge e é onde o Thiago testa antes da produção.
- **Contexto:** hoje o `scripts/sobe-local.sh` roda API e front no Mac e só o Postgres no Xavi (Docker remoto, contexto
  `xavi`). O merge na `main` não muda nada em máquina nenhuma: o CI (`.github/workflows/ci.yml`) não tem deploy. O
  Thiago (24/10/2026): "eu atualizar e ja ver aqui no mac mesmo ele tando la maquina xavi".

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Onde roda | O sistema inteiro no Xavi: Postgres (compose de hoje), API e front, em `~/Projetos/trabalho/nm2-main` (worktree que já tinha o `.env` e as mídias; substitui a instância aberta à mão) | Mac rodando API/front (é o que existe; some quando o Mac dorme) |
| Como atualiza | Timer do systemd do usuário `thygas` a cada 2 min: `git fetch`; se a `origin/main` mudou, `git pull --ff-only`, migrations (`nm migrar`), build da API e do front, reinício dos serviços | Runner do GitHub Actions no Xavi (instala agente de terceiro na máquina, precisa do escopo `workflow`, CI ganha caminho para dentro da rede); webhook do GitHub (porta aberta para a internet) |
| Serviços | Dois serviços `systemd --user`: `nm-api` (binário `nm servidor`) e `nm-web` (`vite preview` do build, não o `dev`) | Docker para API e front agora (não há Dockerfile no repo; seria peça a mais para o mesmo resultado) |
| Acesso pelo Mac | `https://posto-arch.tail3d1346.ts.net` (`tailscale serve` → 127.0.0.1:5173, HTTPS só na tailnet), porque o cookie `__Host-nm_sessao` é `Secure` e o navegador o descarta em `http://xavi.local`; o `xavi.local:5173` fica só para conferir se está no ar | Porta aberta para a internet ou túnel público |
| Falha | Build ou migration falhou: os serviços continuam na versão anterior (troca do binário e do `dist/` só depois do build ok), e o erro fica no `journalctl --user -u nm-atualiza` | Derrubar o serviço no meio da atualização |
| Segredos | `.env` só no Xavi (`chmod 600`, fora do git), lido pelos serviços; nada no CI | Segredo em secret do GitHub para deploy |

## Consequências

- Arquivos novos: `scripts/atualiza-xavi.sh` (o passo de atualização, idempotente) e as units em `infra/xavi/`
  (`nm-api.service`, `nm-web.service`, `nm-atualiza.service`, `nm-atualiza.timer`), instaladas por um passo único
  com `systemctl --user enable --now` e `loginctl enable-linger thygas` para rodar sem sessão aberta.
- Node vem do fnm (regra da máquina; `/usr/bin/fnm`, versões em `~/.local/share/fnm/node-versions/`). O fnm entra no
  PATH pelo `.bashrc`, que serviço do systemd não lê; por isso os comandos do front rodam com
  `fnm exec --using="$(cat .node-version)" pnpm ...`, na versão fixada no projeto, e o `pnpm` vem do corepack desse Node.
- Merge na `main` aparece no Xavi em até ~2 min + o tempo do build (medir na primeira vez).
- Migration roda sozinha no Xavi: a trava de migration (não editar migration da `main`) passa a proteger também esse banco.
- O `sobe-local.sh` continua valendo para testar um branch antes do merge.
- Voltar atrás: `systemctl --user disable --now nm-atualiza.timer nm-api nm-web`.
- Isto é ambiente de teste do Thiago, não produção: sem backup novo, sem HTTPS, sem domínio.
