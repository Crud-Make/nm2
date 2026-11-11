# 025 — Filtro das visualizações do ClickNM montado em Go

- **Status:** proposta da orquestradora (spec 055-D, item 29); o Thiago pediu a D em 06/11/2026 ("pode seguir")
- **Contexto:** a visualização do ClickNM filtra, agrupa e ordena por uma configuração que a pessoa monta. Podem ser
  até 20 condições, ligadas por E ou por OU, sobre campos fixos da tarefa e sobre campos personalizados (spec 055-C).
  O sqlc gera consultas fixas e não monta WHERE variável. É padrão novo (AGENTS.md, princípio 7).

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Montagem | `back/internal/tarefa/clicknm_consulta_sql.go` monta o WHERE, o ORDER BY e o agrupamento a partir da config já validada. A config tem uma lista fechada de campos, operadores e direções (enum do contrato), e cada campo vira um trecho de SQL escrito no código | Concatenar texto vindo do pedido; ORM ou construtor de query de terceiros |
| Valores | sempre como parâmetro posicional (`$n`) do pgx, nunca no texto do SQL; os ids de campo personalizado também vão como parâmetro | Interpolar valor |
| Base fixa | o FROM e o filtro de `tenant_id`, de tarefa visível (espaço privado, 055-A1) e de não arquivada são uma consulta base fixa; a parte variável só acrescenta AND/OR dentro de um parêntese | Montar o filtro de tenant junto com a parte variável |
| Campo personalizado | `EXISTS (SELECT 1 FROM tarefas_campos_valores v WHERE v.tenant_id = t.tenant_id AND v.tarefa_id = t.id AND v.campo_id = $n AND <op sobre v.valor>)`, com operador por tipo (jsonb), usando o índice `(tenant_id, campo_id)` | Trazer tudo e filtrar em Go |
| Limites | até 20 condições, 50 valores por condição, 3 ordenações e 200 tarefas por página; tempo de consulta limitado por `statement_timeout` local de 5 s na transação de leitura | Sem limite |
| Teste | cada operador tem teste contra o Postgres, com a garantia de que o tenant e o privado nunca saem do filtro, por mais que a config tente (fuzz da config) | Teste só da string gerada |

## Consequências

- Sem dependência nova; o resto do módulo segue com o sqlc.
- Voltar atrás: a visualização volta a ter só os filtros fixos da A1.
