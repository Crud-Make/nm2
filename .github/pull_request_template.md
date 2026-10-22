## O que muda e por quê

<!-- Um assunto por PR, até ~400 linhas. -->

## API Quality Gate

<!-- Obrigatório quando o PR mexe em api/ ou contrato/. Cada nível: [x] + onde está a prova. -->

- [ ] **Contrato**: entradas, saídas, erros e compatibilidade documentados (contrato/openapi.yaml; quebra de compatibilidade = nova versão)
- [ ] **Segurança**: autenticação, autorização e isolamento entre tenants testados (nome do teste)
- [ ] **Confiabilidade**: timeouts, duplicações (idempotência) e falhas tratados (arquivo:linha + teste)
- [ ] **Operação**: testes automatizados, logs, métricas e limites configurados (quais)

## Como testei
