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
