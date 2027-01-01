# Qualidade e pronto

Thiago (09/12/2026): "remova todas as travas [...] vamos produzir".

- Todo código passa pelo `supervisor` antes do merge (Thiago, 30/12/2026; `orquestracao.md`), menos ajuste de poucas linhas que não toca Caco, permissão nem dado de cliente.
- **O teste da mudança é obrigatório:** falha antes, passa depois, e cobre o caso errado. Mudança só de aparência se prova com a tela aberta.
  Suíte inteira, lint, QA e revisor são opcionais. Antes do PR, precisa compilar: `go build ./...` em `api/` e `pnpm tipos && pnpm build` em `web/`.
- Pronto é o passo 6 do `AGENTS.md`: publicado, conferido no ar e funcionando ligado de verdade (front, back e banco), sem botão sem função nem dado fictício.
- **No Caco, pronto é medido:** bateria inteira com o modelo real, antes e depois (skill `caco-7`). Sem isso, "falta medir", e não publica.
- O CI roda na máquina, em todo `git push` (`scripts/ci-local.sh`, decisão 041): segredo e compilar barram, o medidor só avisa. Nunca `--no-verify`.
- Diga o que rodou e o que não rodou. **"Não testado" que é da própria mudança barra o merge** (Thiago, 31/12/2026): testa antes, ou para e conta a ele.
- Depois do merge, publica (`scripts/deploy-rapido.sh`), confere no ar e manda o link para o Thiago testar.
