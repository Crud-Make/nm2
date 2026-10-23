-- name: SalvarContaEmail :exec
-- Reconectar a mesma caixa só troca o token; outra caixa recomeça a leitura a partir de agora.
INSERT INTO contas_email (tenant_id, provedor, endereco, token_cifrado)
VALUES ($1, $2, $3, $4)
ON CONFLICT (tenant_id, provedor) DO UPDATE SET
    endereco      = EXCLUDED.endereco,
    token_cifrado = EXCLUDED.token_cifrado,
    cursor_delta  = CASE WHEN contas_email.endereco = EXCLUDED.endereco THEN contas_email.cursor_delta END,
    ler_desde     = CASE WHEN contas_email.endereco = EXCLUDED.endereco THEN contas_email.ler_desde ELSE now() END;

-- name: LerContaEmail :one
SELECT endereco, token_cifrado, cursor_delta, ler_desde FROM contas_email WHERE tenant_id = $1 AND provedor = $2;

-- name: ListarContasEmail :many
-- Única leitura entre escritórios: o job periódico só descobre quem ler, sem token.
SELECT tenant_id, provedor FROM contas_email ORDER BY lido_em NULLS FIRST;

-- name: AvancarCursor :execrows
-- Só avança de onde esta leitura partiu: 0 linhas = outra leitura chegou antes.
UPDATE contas_email SET cursor_delta = sqlc.arg(novo)::text, lido_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND provedor = sqlc.arg(provedor)
  AND cursor_delta IS NOT DISTINCT FROM sqlc.narg(anterior);

-- name: RecomecarLeitura :execrows
-- Cursor vencido no Graph: recomeça da última leitura boa, sem reprocessar a caixa (a UNIQUE do e-mail evita duplicar).
UPDATE contas_email SET cursor_delta = NULL, ler_desde = COALESCE(lido_em - interval '5 minutes', ler_desde)
WHERE tenant_id = sqlc.arg(tenant_id) AND provedor = sqlc.arg(provedor)
  AND cursor_delta IS NOT DISTINCT FROM sqlc.narg(anterior);

-- name: RenovarToken :execrows
-- Só o token, e só da mesma caixa: reconectar outra caixa no meio da leitura não é desfeito; 0 linhas = reconectada.
UPDATE contas_email SET token_cifrado = sqlc.arg(token_cifrado)
WHERE tenant_id = sqlc.arg(tenant_id) AND provedor = sqlc.arg(provedor) AND endereco = sqlc.arg(endereco);

-- name: GarantirProcesso :one
-- DO UPDATE em vez de DO NOTHING: com leituras simultâneas, o id volta sempre (transaction-iso.md:58).
INSERT INTO processos (tenant_id, numero_cnj) VALUES ($1, $2)
ON CONFLICT (tenant_id, numero_cnj) DO UPDATE SET numero_cnj = EXCLUDED.numero_cnj
RETURNING id, contato_id;

-- name: GravarMovimentacao :execrows
INSERT INTO movimentacoes (tenant_id, processo_id, email_id_externo, remetente, assunto, recebido_em, texto)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (tenant_id, email_id_externo) DO NOTHING;

-- name: ListarMovimentacoes :many
SELECT id, email_id_externo, remetente, assunto, recebido_em, texto FROM movimentacoes
WHERE tenant_id = $1 AND processo_id = $2
ORDER BY recebido_em DESC;

-- name: ListarCaixaMovimentacoes :many
-- Sem cursor, a tela manda ('infinity', uuid máximo). O nome do cliente é do módulo contato: vem só o contato_id.
SELECT m.id, m.processo_id, p.numero_cnj, p.contato_id, m.assunto, m.remetente, m.recebido_em
FROM movimentacoes m
JOIN processos p ON p.tenant_id = m.tenant_id AND p.id = m.processo_id
WHERE m.tenant_id = sqlc.arg(tenant_id)
  AND (NOT sqlc.arg(so_sem_cliente)::bool OR p.contato_id IS NULL)
  AND (m.recebido_em, m.id) < (sqlc.arg(cursor_em)::timestamptz, sqlc.arg(cursor_id)::uuid)
ORDER BY m.recebido_em DESC, m.id DESC
LIMIT sqlc.arg(limite);

-- name: VerMovimentacao :one
SELECT m.id, m.processo_id, p.numero_cnj, p.contato_id, m.assunto, m.remetente, m.recebido_em, m.texto
FROM movimentacoes m
JOIN processos p ON p.tenant_id = m.tenant_id AND p.id = m.processo_id
WHERE m.tenant_id = sqlc.arg(tenant_id) AND m.id = sqlc.arg(id);

-- name: LigarProcesso :one
-- Condicional ao tenant; ligar de novo troca o cliente. Quem chama já provou que o contato é do mesmo tenant.
UPDATE processos SET contato_id = sqlc.arg(contato_id)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id)
RETURNING id, numero_cnj;

-- name: AvisarProcessoLigado :exec
SELECT pg_notify('conversas', json_build_object(
           'tenantId', sqlc.arg(tenant_id)::uuid, 'processoId', sqlc.arg(processo_id)::uuid, 'tipo', 'processo.ligado.v1')::text);

-- name: ProcessoExiste :one
SELECT EXISTS (SELECT 1 FROM processos WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id));

-- name: SituacaoEmail :one
-- A caixa ligada e quando chegou o último e-mail que virou movimentação (nulo se nenhum).
SELECT c.endereco,
       (SELECT max(m.recebido_em) FROM movimentacoes m WHERE m.tenant_id = c.tenant_id)::timestamptz AS ultima_em
FROM contas_email c
WHERE c.tenant_id = $1 AND c.provedor = $2;
