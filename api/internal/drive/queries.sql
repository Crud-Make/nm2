-- Dono: módulo drive (spec 076).

-- name: SalvarConta :exec
-- Reconectar troca o token e limpa o erro, sem perder o cursor.
INSERT INTO drive_contas (tenant_id, endereco, token_cifrado)
VALUES (sqlc.arg(tenant_id), sqlc.arg(endereco), sqlc.arg(token_cifrado))
ON CONFLICT (tenant_id) DO UPDATE SET endereco = EXCLUDED.endereco, token_cifrado = EXCLUDED.token_cifrado, erro = NULL;

-- name: LerConta :one
SELECT tenant_id, endereco, token_cifrado, cursor, erro FROM drive_contas WHERE tenant_id = sqlc.arg(tenant_id);

-- name: ListarContas :many
SELECT tenant_id FROM drive_contas WHERE erro IS NULL;

-- name: MarcarErro :exec
UPDATE drive_contas SET erro = sqlc.arg(erro) WHERE tenant_id = sqlc.arg(tenant_id);

-- name: ApagarConta :exec
DELETE FROM drive_contas WHERE tenant_id = sqlc.arg(tenant_id);

-- name: LerArquivo :one
SELECT modificado_em, fonte_id FROM drive_arquivos WHERE tenant_id = sqlc.arg(tenant_id) AND arquivo_id = sqlc.arg(arquivo_id);

-- name: GravarArquivo :exec
INSERT INTO drive_arquivos (tenant_id, arquivo_id, modificado_em, fonte_id, nome, motivo, mime, caminho)
VALUES (sqlc.arg(tenant_id), sqlc.arg(arquivo_id), sqlc.arg(modificado_em), sqlc.narg(fonte_id), sqlc.arg(nome), sqlc.narg(motivo),
    sqlc.arg(mime), sqlc.narg(caminho))
ON CONFLICT (tenant_id, arquivo_id) DO UPDATE SET modificado_em = EXCLUDED.modificado_em, fonte_id = EXCLUDED.fonte_id,
    nome = EXCLUDED.nome, motivo = EXCLUDED.motivo, mime = EXCLUDED.mime, caminho = EXCLUDED.caminho;

-- name: AdminMaisAntigo :one
-- A fonte precisa de um autor (criada_por): o admin mais antigo do escritório.
SELECT id FROM usuarios WHERE tenant_id = sqlc.arg(tenant_id) AND papel = 'admin' AND ativo ORDER BY criado_em LIMIT 1;

-- name: ArquivosSemFonte :many
-- Pulados pelo importador, para o `nm drive-reprocessar` tentar de novo.
SELECT arquivo_id FROM drive_arquivos WHERE tenant_id = sqlc.arg(tenant_id) AND fonte_id IS NULL ORDER BY arquivo_id;

-- name: ArquivosForaDaRodada :many
-- Importados com a fonte ainda na base que a rodada completa não viu, para conferir um a um no Google. Fica de fora a
-- fonte que um arquivo visto também usa (apagou e subiu outro com o mesmo nome). Sorteados, para o limite não parar
-- sempre nos mesmos. da_conta: a conta ligada agora já enxergou o arquivo; sem isso, "não existe" pode ser só outra conta.
SELECT a.arquivo_id, coalesce(a.conta = c.endereco, false)::boolean AS da_conta FROM drive_arquivos a
JOIN drive_contas c ON c.tenant_id = a.tenant_id
JOIN fontes_conhecimento f ON f.tenant_id = a.tenant_id AND f.id = a.fonte_id
WHERE a.tenant_id = sqlc.arg(tenant_id) AND f.estado <> 'arquivada'
  AND NOT EXISTS (SELECT 1 FROM drive_arquivos v WHERE v.tenant_id = a.tenant_id AND v.fonte_id = a.fonte_id
    AND v.arquivo_id = ANY(sqlc.arg(vistos)::text[]))
ORDER BY random() LIMIT sqlc.arg(maximo);

-- name: MarcarVistos :exec
-- A conta ligada agora enxerga estes arquivos: se um dia disser que um deles não existe, ele foi apagado.
UPDATE drive_arquivos a SET conta = c.endereco FROM drive_contas c
WHERE a.tenant_id = sqlc.arg(tenant_id) AND c.tenant_id = a.tenant_id AND a.arquivo_id = ANY(sqlc.arg(vistos)::text[])
  AND a.conta IS DISTINCT FROM c.endereco;

-- name: MarcarApagados :many
-- Devolve as fontes a arquivar; a que um arquivo fora da lista também usa fica. A data 'epoch' faz o restaurado da lixeira
-- entrar de novo, e a linha segue ligada à fonte para a versão nova herdar as marcas de acesso.
UPDATE drive_arquivos a SET motivo = 'apagado do Drive', modificado_em = 'epoch'
WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.arquivo_id = ANY(sqlc.arg(apagados)::text[]) AND a.fonte_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM drive_arquivos o WHERE o.tenant_id = a.tenant_id AND o.fonte_id = a.fonte_id
    AND o.arquivo_id <> ALL(sqlc.arg(apagados)::text[]))
RETURNING a.fonte_id;

-- name: NomeDaFonte :one
-- O Drive aceita dois arquivos com o mesmo nome na pasta, e cada um tem a própria fonte. Escolhe, entre "x", "x (2)"...,
-- o nome da versão anterior ou o primeiro que não é fonte ativa de outro arquivo; fonte ativa de ninguém é reaproveitada.
-- homonima: a fonte de "x", de quem o nome com sufixo nunca usado herda as marcas de acesso. dividida: a fonte anterior
-- também é de outro arquivo (importado antes de 28/12/2026), então não pode ser arquivada.
SELECT c.nome::text AS nome,
    (SELECT x.id FROM fontes_conhecimento x WHERE x.tenant_id = sqlc.arg(tenant_id) AND x.estado <> 'arquivada'
        AND lower(x.nome) = lower((sqlc.arg(nomes)::text[])[1])
        AND NOT EXISTS (SELECT 1 FROM fontes_conhecimento u WHERE u.tenant_id = x.tenant_id AND lower(u.nome) = lower(c.nome))) AS homonima,
    EXISTS (SELECT 1 FROM drive_arquivos d WHERE d.tenant_id = sqlc.arg(tenant_id) AND d.fonte_id = sqlc.narg(anterior)
        AND d.arquivo_id <> sqlc.arg(arquivo_id)) AS dividida
FROM unnest(sqlc.arg(nomes)::text[]) WITH ORDINALITY AS c(nome, ordem)
WHERE NOT EXISTS (SELECT 1 FROM fontes_conhecimento f JOIN drive_arquivos a ON a.tenant_id = f.tenant_id AND a.fonte_id = f.id
    WHERE f.tenant_id = sqlc.arg(tenant_id) AND f.estado <> 'arquivada' AND lower(f.nome) = lower(c.nome)
        AND a.arquivo_id <> sqlc.arg(arquivo_id))
ORDER BY EXISTS (SELECT 1 FROM fontes_conhecimento v WHERE v.tenant_id = sqlc.arg(tenant_id) AND v.id = sqlc.narg(anterior)
    AND lower(v.nome) = lower(c.nome)) DESC, c.ordem
LIMIT 1;
