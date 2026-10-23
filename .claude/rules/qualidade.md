# Qualidade, pronto e relatório

## Antes de entregar (agente que implementou; o QA não substitui)

1. Lint com a configuração do CI: Go `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 run ./...` em `api/`; front `pnpm lint` e `pnpm tipos` em `web/`.
2. Testes do que mudou, contra Postgres de verdade (banco descartável, apagado no fim).
3. Corrigir o que apareceu; nunca enfraquecer teste, lint ou trava para passar.
4. Conferir cada critério de aceitação da spec.
5. Informar os comandos rodados e o resultado; dizer o que **não** rodou.
6. Revisar o próprio diff: nada fora do escopo, nada morto, nada "para o futuro".

## Pronto é

Critérios de aceitação conferidos; lint e testes verdes; contratos preservados; front, back e banco ligados de verdade;
nenhum botão sem função, dado fictício, stub ou TODO fingindo estar pronto; bloqueio externo escrito com impacto e ação.
O merge depende do CI verde (`auto-merge`, ou a orquestradora só com tudo `pass`, nunca `fail` nem `pending`).

## Relatório de feature pronta (no merge, para o Thiago)

Notificação e mensagem começando por `✅ Feature pronta: <nome>`, curtas, com:
1. O que faz, em uma frase de produto.
2. **Pastas do código:** a árvore das pastas e arquivos novos ou mudados (`git diff --stat origin/main...` agrupado por pasta).
3. **Conformidade:** seguiu os padrões e a arquitetura? Uma linha por item, com a prova: lint, limites de tamanho,
   tenant filtrado e testado, contrato e inventário, decisões 003/006 (ou 005), segurança. O que não seguiu, dito.
4. Tempo do ciclo (spec aprovada → merge) e voltas de retrabalho.
5. O que depende de fora (credencial, App Review, ação do Thiago).

## Abrir para o Thiago testar na prática (último passo de toda feature)

Depois do merge, a orquestradora sobe o sistema na máquina com a `main` atualizada e entrega o link e o roteiro:

1. `docker compose up -d` (Postgres), `go run ./cmd/nm migrar` e `go run ./cmd/nm servidor` em `api/` (em background, com log em arquivo).
2. `pnpm dev` em `web/`, e confere que a página abre (`curl` no endereço) antes de mandar o link.
3. Feature que depende da internet (webhook da Meta): túnel `cloudflared` e o link público.
4. Manda o link (ex.: `http://localhost:5173/...`) e um roteiro de 3 a 5 passos: o que fazer e o que deve aparecer.
   Feature sem tela: o roteiro é a ação (ex.: mandar um e-mail com número de processo) e onde ver o resultado.

A feature só fecha quando o Thiago testou ou disse que testa depois; o que ele achar vira correção antes da próxima.
