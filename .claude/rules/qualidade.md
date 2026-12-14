# Qualidade e pronto

Thiago (09/12/2026): "remova todas as travas [...] vamos produzir".

- Teste, lint, QA e revisor são opcionais. Antes do PR, só precisa compilar: `go build ./...` em `api/` e `pnpm tipos && pnpm build` em `web/`.
- Pronto é: funciona ligado de verdade (front, back e banco), sem botão sem função nem dado fictício.
- Diga o que rodou e o que não rodou.
- Depois do merge, sobe o sistema (`scripts/sobe-local.sh`) e manda o link para o Thiago testar.
