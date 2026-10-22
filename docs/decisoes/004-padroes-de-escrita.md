# 004 — Padrões de escrita

- **Status:** aprovada em 21/10/2026
- **Princípio:** quem lê um arquivo deve adivinhar o nome do próximo. Domínio em pt-BR, igual nas
  quatro pontas (Go, banco, API, tela); termos técnicos como a linguagem usa.

## Nomes

| Onde | Padrão | Exemplo |
|---|---|---|
| Idioma | Domínio em pt-BR **sem acento** nos identificadores; nomes técnicos de costume ficam como a linguagem usa | `conversa.Atribuir(ctx, ...)`, `err`, `ctx`, `http.Handler` |
| Pacote Go | Um domínio por pacote, no singular; a função não repete o nome do pacote | `conversa.Atribuir`, não `conversa.AtribuirConversa` |
| Arquivo Go | Um arquivo por caso de uso, teste ao lado | `atribuir.go`, `atribuir_test.go`, `listar.go` |
| Erro Go | Variável `Err` + motivo; mensagem minúscula, sem ponto, embrulhada com `%w` | `ErrJaAtribuida`, `fmt.Errorf("atribuir conversa: %w", err)` |
| Teste Go | O nome diz o cenário da spec; casos em tabela quando forem variações | `TestAtribuir_DoisAtendentesAoMesmoTempo` |
| Tabela | Plural, `snake_case` | `conversas`, `mensagens` |
| Coluna | `snake_case`; data termina em `_em`; chave estrangeira `<coisa>_id` | `criada_em`, `contato_id` |
| Índice e constraint | `idx_` / `uq_` + tabela + colunas | `idx_conversas_tenant_id_ultima_mensagem_em`, `uq_mensagens_tenant_id_wamid` |
| Migration | Número sequencial + o que faz | `0003_cria_conversas.sql` |
| Rota | Recurso no plural, ação como subrota, `kebab-case` | `POST /v1/conversas/{id}/atribuir` |
| JSON da API | **`camelCase`**; o Go converte com a tag do struct | `{"ultimaMensagemEm": "..."}` |
| Evento | `<entidade>.<fato no particípio>.v<N>` | `conversa.atribuida.v1` |
| Componente React | `PascalCase`; arquivo em `kebab-case` | `ListaConversas` em `lista-conversas.tsx` |
| Hook | `use` + o que entrega | `useConversas`, `useAtribuirConversa` |
| Feature do front | `kebab-case`, nome do que o usuário vê | `caixa-de-entrada/` |

## Texto

| Onde | Padrão | Exemplo |
|---|---|---|
| Comentário | pt-BR; explica **por quê**, nunca repete o que o código diz | `// timeout não reenvia: a mensagem pode ter ido` |
| Log | Mensagem curta em pt-BR; chaves `snake_case`; telefone e nome mascarados | `slog.Info("mensagem recebida", "tenant_id", t, "wamid", w)` |
| Mensagem para o usuário | pt-BR, diz o que aconteceu e o que fazer | "Essa conversa já foi assumida por Ana." |
| Branch | `tipo/assunto`: `feat/`, `fix/`, `docs/`, `ci/`, `chore/` | `feat/webhook-meta` |
| Commit | Uma frase em pt-BR do que muda | "Webhook da Meta grava e enfileira" |
| PR | Título igual ao assunto; corpo pelo modelo (riscos, gate, como testei) | — |

## Fora, de propósito

| Descartado | Por quê | Rever quando |
|---|---|---|
| Conventional Commits (`feat: ...`) | O prefixo do branch já diz o tipo e o PR resume no merge | Houver changelog automático |
| JSON em `snake_case` | No TypeScript os tipos gerados ficariam fora do padrão da linguagem | — |
| Identificadores em inglês | O domínio é brasileiro (atendimento, funil, escritório); traduzir cria dois vocabulários | — |
