---
paths:
  - "web/**"
---

# Front

Consulta antes de escrever: `documentacao-e-mcps.md`: `consultor-front`.

- API e padrão de biblioteca pelo `consultor-front` (`docs/referencia/front/`) e pelos tipos em `web/node_modules`, nunca de memória nem pela internet.
- Só o cliente gerado do contrato (`pnpm gerar:api`); sem tipo temporário nem dado fictício.
- Uma feature não importa outra (`web/src/features/<feature>/`).
- Toda tela trata carregando, vazio, erro e sucesso; nenhum botão sem função.
- TypeScript sem `any`, `as unknown as`, `@ts-ignore`; regras `typescript`, `react` e `react-hooks` do Oxlint.
- Tamanho igual ao Go: função até 40 linhas, arquivo até 250 (teste 80/400).
- Antes de entregar: `pnpm tipos`, `pnpm lint` e `pnpm test` em `web/`.
