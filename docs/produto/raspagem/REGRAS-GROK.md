# Regras para o Grok: migração do NM ONE para o NM 2.0

**Rascunho v2, para aprovação.** Base: decisões 005 (front), 015 (NM ONE vira o front, aprovada pelo Thiago em 29/10/2026), 001 (comunicação), 003 (dados), 004 (padrões de escrita) e `AGENTS.md`. Quando este arquivo e a decisão divergirem, vale a decisão, e o divergente deve ser reportado.

## 1. O que é fixo e o que se reescreve

- **Fixo: a aparência e o comportamento que o usuário vê.** Layout, cores, textos, ícones, espaçamentos, fluxos, estados visuais. Diferença visual é erro, mesmo que pareça melhoria.
- **Reescrito: a estrutura do código.** Como a 015 manda, cada módulo é reescrito para o padrão do NM 2.0 (005): features, `api/` por feature, TanStack Router e Query, login por cookie.
- **Trocado: a fonte dos dados.** Supabase (PostgREST, RLS, edge functions, storage, auth) sai inteiro. Vira chamada à API do NM 2.0, com tipos gerados do `contrato/openapi.yaml`.
- **Fora de escopo:** tudo que a raspagem marca como **"sai"** (as 13 edge functions da uazapi e o `ai-sales-agent`). A 015 manda o chat e a conexão de WhatsApp falarem com a **API oficial da Meta**, nunca com a uazapi.

## 2. Onde o código vai

- Em `web/src/features/<feature>/`, seguindo a 005. Não há pasta `nmone/` separada: a 015 manda entrar no `web/`.
- Cada feature tem `api/` (queries e mutations), `componentes/` e `index.ts`, que é a única porta de entrada.
- Nada de `@supabase/*` nem de variável `SUPABASE_*` no front.

## 3. Comunicação entre pastas (001, 003, 005)

- **Feature não importa outra.** Quem junta duas features é a rota. Import só pela `index.ts` da feature.
- **Componente não chama `fetch`.** Usa o hook da `api/` da própria feature.
- **Tipos vêm do contrato.** Tipo redeclarado à mão é reprovado. Se a API não tem o endpoint que a tela precisa, o Grok para e reporta; não inventa rota.
- **Tempo real pelo SSE único.** Não abre conexão por tela. Mensagem nova atualiza o cache do Query; o resto invalida. Ao reconectar, relê tudo pela API.
- **Dado pessoal e tenant:** o tenant vem da sessão, nunca de parâmetro da tela.

## 4. Padrões de escrita (004)

- Domínio em pt-BR sem acento nos identificadores. Componente em `PascalCase`, arquivo em `kebab-case`, hook com prefixo `use`, feature em `kebab-case` com o nome que o usuário vê.
- JSON da API em `camelCase`.
- Comentário só para o porquê, em pt-BR.
- Mensagem de erro para o usuário em pt-BR, dizendo o que aconteceu e o que fazer.

## 5. Estados e qualidade da tela (005)

- Toda tela trata os quatro estados: carregando, vazio, erro e com dados.
- Erro de rota cai num error boundary da rota, nunca em tela branca.
- Sem `any`, `as unknown as` nem `@ts-ignore`.
- Zod só na borda: formulário e evento do SSE, não toda resposta da API.

## 6. Limites de tamanho (015, `telas.md`)

- A tela entra no `web/` só quando está quebrada para passar nas travas: **250 linhas por arquivo** e **40 linhas por função** (80 em teste), lint e a trava de "cara de IA" de `telas.md`. Essas travas valem para `nmone/` também, porque não há pasta separada.
- Quebrar um arquivo grande não muda a aparência. Se quebrar mudar o visual, parar e reportar.

## 7. Verificação antes de entregar

- Rodar a tela e compará-la com o NM ONE original, lado a lado, nos estados vazio, carregando e com erro. Anexar as capturas ao PR.
- Testes do módulo com Vitest, Testing Library e MSW; build, `tsc --noEmit` e lint. Se algo não rodou, dizer o que e por quê.
- No PR, dizer o que foi testado e o que não foi.

## 8. Ordem e escopo do módulo

- **Ordem aprovada (015):** primeiro login, depois `/whatsapp` (WhatsAppCRM) com a conexão e o agente de `/settings`. Depois os outros módulos, na ordem que o Thiago escolher pelo `docs/produto/raspagem/INDICE.md`.
- Um módulo por PR, até cerca de 400 linhas alteradas. O corpo do PR segue o template: "O que muda e por quê", "Riscos e impactos" e "Como testei".
- Antes de começar um módulo: existir uma spec aprovada pelo Thiago em `docs/specs/`. Sem spec aprovada, não há código.
- Usar o inventário da raspagem para saber quais tabelas, rpcs, edge functions e buckets a tela usa, e nada além disso.

## 9. Papéis

- **Grok:** escreve o código do módulo, seguindo a spec e este arquivo.
- **Claude Code:** faz a raspagem, escreve a spec, revisa e faz o merge.
- O Grok não faz merge, não altera a `main`, não mexe nas travas do CI nem em `.claude/`.

## 10. Segurança e dados

- Nenhum segredo no código. Chaves e URLs vêm de variável de ambiente.
- Nenhum dado real do escritório em fixture ou teste. O NM ONE tem só dado mock.
- Nenhuma chamada à API da Meta ou a serviço de IA a partir do front.

## 11. Quando parar e perguntar

- A tela não pode ficar igual sem mexer em algo fora da feature.
- O inventário da raspagem não bate com o que o código realmente chama.
- Um endpoint necessário não existe no contrato.
- A spec não diz o comportamento de algum estado da tela.
- A revisão devolveu o mesmo módulo mais de duas vezes (aí o Thiago decide se troca de modelo).

## Pendências de aprovação

- [ ] **Merge do PR #145.** O script de raspagem e o `INDICE.md` ainda estão só no branch dele. Sem o merge, o Grok não tem o inventário na `main`.
- [ ] **Trava nova** que reprova PR que mexa fora de `web/src/features/<módulo>/`. Não está na 015; é sugestão minha, pode recusar.
