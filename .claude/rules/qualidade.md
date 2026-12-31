# Qualidade e pronto

Thiago (09/12/2026): "remova todas as travas [...] vamos produzir".

- Todo código passa pelo `supervisor` antes do merge (Thiago, 30/12/2026; `orquestracao.md`), menos ajuste de poucas linhas fora do Caco.
- Teste, lint, QA e revisor são opcionais. Antes do PR, precisa compilar: `go build ./...` em `api/` e `pnpm tipos && pnpm build` em `web/`.
- Pronto é: funciona ligado de verdade (front, back e banco), sem botão sem função nem dado fictício.
- Diga o que rodou e o que não rodou.
- Depois do merge, sobe o sistema (`scripts/sobe-local.sh`) e manda o link para o Thiago testar.
