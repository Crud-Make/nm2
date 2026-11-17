## O que muda e por quê

<!-- Um assunto por PR, até ~400 linhas. -->

## Riscos e impactos

<!-- Obrigatório. O que pode quebrar, quem é afetado, como volta atrás. -->

## Integração agêntica

<!-- Obrigatório quando o PR mexe em api/ ou contrato/. Por rota nova: ferramenta, autonomia e evento (x-agente), ou por que o agente não deve usá-la. -->

## API Quality Gate

<!-- Obrigatório quando o PR mexe em api/ ou contrato/. Cada nível: [x] + onde está a prova. -->

- [ ] **Contrato**: entradas, saídas, erros e compatibilidade documentados (contrato/openapi.yaml; quebra de compatibilidade = nova versão)
- [ ] **Segurança**: endpoint no inventário (contrato/openapi.yaml com x-auth, x-papel, x-tenant) e API Security Gate verde (401/403/404 entre tenants/413/429)
- [ ] **Confiabilidade**: timeouts, duplicações (idempotência) e falhas tratados (arquivo:linha + teste)
- [ ] **Operação**: testes automatizados, logs, métricas e limites configurados (quais)

## Testes do Go

<!-- Obrigatório quando o PR mexe em Go (decisão 029). Comando: bash scripts/testa-go.sh. Cole a duração e o resultado; o que não rodou, diga. -->

## Como testei
