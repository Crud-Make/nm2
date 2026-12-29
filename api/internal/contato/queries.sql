-- name: Garantir :one
INSERT INTO contatos (tenant_id, canal, id_externo, nome)
VALUES ($1, $2, $3, $4)
ON CONFLICT (tenant_id, canal, id_externo)
    DO UPDATE SET nome = CASE WHEN EXCLUDED.nome <> '' THEN EXCLUDED.nome ELSE contatos.nome END
RETURNING id;

-- name: TravarNumero :exec
-- Um por vez no mesmo celular, até o fim da transação: o UNIQUE não vê que com e sem o 9 é a mesma pessoa.
SELECT pg_advisory_xact_lock(hashtextextended('contato:' || sqlc.arg(tenant_id)::uuid::text || ':' || sqlc.arg(numero)::text, 0));

-- name: GarantirPelaOutraForma :one
-- Spec 011, item 4a: o contato guardado com a outra forma do celular. Sem linha: não há, ou a forma exata também existe
-- e vale ela.
UPDATE contatos c
SET id_externo = CASE WHEN sqlc.arg(da_meta)::bool THEN sqlc.arg(id_externo)::text ELSE c.id_externo END,
    nome = CASE WHEN sqlc.arg(nome)::text <> '' THEN sqlc.arg(nome)::text ELSE c.nome END
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.canal = 'whatsapp' AND c.id_externo = sqlc.arg(outra_forma)::text
  AND NOT EXISTS (SELECT 1 FROM contatos e
                  WHERE e.tenant_id = c.tenant_id AND e.canal = c.canal AND e.id_externo = sqlc.arg(id_externo)::text)
RETURNING c.id;

-- name: BuscarContatos :many
-- Spec 060: nome sem acento e sem caixa (nome_normalizado, 0060) contém o texto, com % e _ já escapados pelo chamador,
-- ou o número de um contato WhatsApp contém uma das variantes de dígitos (nula: só pelo nome).
SELECT c.id, c.nome, c.canal FROM contatos c
WHERE c.tenant_id = sqlc.arg(tenant_id)
  AND (nome_normalizado(c.nome) LIKE '%' || nome_normalizado(sqlc.arg(busca)::text) || '%'
       OR (c.canal = 'whatsapp' AND EXISTS (SELECT 1 FROM unnest(sqlc.narg(digitos)::text[]) d WHERE strpos(c.id_externo, d) > 0)))
ORDER BY c.nome, c.id
LIMIT 10;

-- name: ListarContatos :many
-- Spec 060: a lista de contatos, da atividade mais recente para a mais antiga; cursor (ultima_atividade, id) opcional.
-- Busca como a BuscarContatos; busca e digitos nulos: sem filtro. O chamador pede limite+1 para saber se há próxima.
-- Lê conversas, contatos_funil e etapas_funil (módulos conversa e funil) como a ListarConversas lê contatos: só leitura.
-- A conversa mais recente vem pelo UNIQUE (tenant_id, contato_id, canal, canal_whatsapp_id): poucas por contato.
-- shortcut: cada página monta a lista do tenant inteiro antes do cursor (22 ms com 10 mil contatos, QA 20/11/2026); passando de ~50 mil por escritório, aplicar cursor e LIMIT antes das etiquetas e da etapa.
WITH lista AS (
    SELECT c.id, c.nome, c.canal, c.id_externo, (c.bloqueado_em IS NOT NULL)::bool AS bloqueado,
           COALESCE(ult.ultima_mensagem_em, c.criado_em)::timestamptz AS ultima_atividade,
           ult.id AS conversa_id,
           ARRAY(SELECT DISTINCT t FROM conversas x, unnest(x.etiquetas) t
                 WHERE x.tenant_id = c.tenant_id AND x.contato_id = c.id ORDER BY t)::text[] AS etiquetas,
           e.rotulo AS etapa
    FROM contatos c
    LEFT JOIN LATERAL (
        SELECT x.id, x.ultima_mensagem_em FROM conversas x
        WHERE x.tenant_id = c.tenant_id AND x.contato_id = c.id
        ORDER BY x.ultima_mensagem_em DESC, x.id DESC
        LIMIT 1
    ) ult ON true
    LEFT JOIN contatos_funil f ON f.tenant_id = c.tenant_id AND f.contato_id = c.id AND f.triagem = 'lead'
    LEFT JOIN etapas_funil e ON e.tenant_id = f.tenant_id AND e.id = f.etapa_id
    WHERE c.tenant_id = sqlc.arg(tenant_id)
      AND ((sqlc.narg(busca)::text IS NULL AND sqlc.narg(digitos)::text[] IS NULL)
           OR nome_normalizado(c.nome) LIKE '%' || nome_normalizado(sqlc.narg(busca)::text) || '%'
           OR (c.canal = 'whatsapp' AND EXISTS (SELECT 1 FROM unnest(sqlc.narg(digitos)::text[]) d WHERE strpos(c.id_externo, d) > 0)))
)
SELECT id, nome, canal, id_externo, bloqueado, ultima_atividade, conversa_id, etiquetas, etapa FROM lista
WHERE sqlc.narg(cursor_em)::timestamptz IS NULL OR (ultima_atividade, id) < (sqlc.narg(cursor_em)::timestamptz, sqlc.narg(cursor_id)::uuid)
ORDER BY ultima_atividade DESC, id DESC
LIMIT sqlc.arg(limite);

-- name: OpcoesPorNome :many
-- Spec 038, critério 9: seletor de cliente do honorário, até 500 do tenant por nome; sem nome não dá para escolher.
SELECT id, nome FROM contatos
WHERE tenant_id = sqlc.arg(tenant_id) AND nome <> ''
ORDER BY nome, id
LIMIT 500;

-- name: NomesPorIds :many
SELECT id, nome FROM contatos WHERE tenant_id = sqlc.arg(tenant_id) AND id = ANY(sqlc.arg(ids)::uuid[]);

-- name: BloquearContato :exec
-- Quem já estava bloqueado mantém a data e o motivo do primeiro pedido; cada pedido novo vai para a auditoria.
UPDATE contatos
SET bloqueado_em    = COALESCE(bloqueado_em, now()),
    bloqueio_motivo = COALESCE(bloqueio_motivo, sqlc.arg(motivo)::text)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: RegistrarBloqueio :exec
INSERT INTO bloqueios_contato (tenant_id, contato_id, motivo, mensagem_id, usuario_id)
VALUES (sqlc.arg(tenant_id), sqlc.arg(contato_id), sqlc.arg(motivo), sqlc.narg(mensagem_id), sqlc.narg(usuario_id));

-- name: ContatoBloqueado :one
SELECT (bloqueado_em IS NOT NULL)::bool AS bloqueado FROM contatos WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: DesbloquearContato :one
-- Sem linha de volta: o contato não é do tenant. estava_bloqueado vem do valor de antes do update.
UPDATE contatos c
SET bloqueado_em = NULL, bloqueio_motivo = NULL
FROM contatos antes
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.id = sqlc.arg(id)
  AND antes.tenant_id = c.tenant_id AND antes.id = c.id
RETURNING (antes.bloqueado_em IS NOT NULL)::bool AS estava_bloqueado;

-- name: PreencherNomeSeVazio :execrows
-- O nome que o cliente disse na conversa (spec 018) só entra se o contato ainda não tem nome; 0 linhas: já tinha.
UPDATE contatos SET nome = sqlc.arg(nome)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND nome = '';

-- name: Ficha :one
-- Contexto da minuta (spec 019). Sem linha: contato de outro tenant ou inexistente.
SELECT id, canal, id_externo, nome FROM contatos WHERE tenant_id = @tenant_id AND id = @id;

-- name: DefinirCpf :one
-- Spec 026, cenário 11: só o HMAC e os 2 últimos dígitos. Sem linha de volta: o contato não é do tenant.
-- CPF trocado derruba a confirmação das conversas do contato no mesmo comando: a confirmação velha valia para o CPF
-- antigo. conversas é do módulo conversa, que importa contato (chamar conversa daqui faria ciclo); como o JOIN em
-- contatos da ListarConversas (conversa), a exceção é declarada e fica só nas três colunas do CPF.
-- antes lê a foto do começo do comando (sem FOR UPDATE: a linha que o próprio UPDATE trava some do FOR UPDATE).
WITH antes AS (
    SELECT a.cpf_hash FROM contatos a WHERE a.tenant_id = sqlc.arg(tenant_id) AND a.id = sqlc.arg(id)
), limpa AS (
    UPDATE conversas cv SET cpf_confirmado_ate = NULL, tentativas_cpf = 0, cpf_bloqueado_ate = NULL
    WHERE cv.tenant_id = sqlc.arg(tenant_id) AND cv.contato_id = sqlc.arg(id)
      AND (SELECT cpf_hash FROM antes) IS DISTINCT FROM sqlc.arg(cpf_hash)::bytea
)
UPDATE contatos c SET cpf_hash = sqlc.arg(cpf_hash), cpf_final = sqlc.arg(cpf_final)
WHERE c.tenant_id = sqlc.arg(tenant_id) AND c.id = sqlc.arg(id)
RETURNING c.cpf_final;

-- name: ContatosPeloCpf :many
-- Cenário 29a: até 2, para saber se o CPF do texto aponta um contato só.
SELECT id FROM contatos
WHERE tenant_id = sqlc.arg(tenant_id) AND cpf_hash = sqlc.arg(cpf_hash)
ORDER BY id
LIMIT 2;

-- name: ContatosPeloNome :many
-- Cenário 29a: nome completo igual sem acento, sem caixa e com espaços únicos dos dois lados (nome_normalizado, 0060);
-- até 2, para saber se é único. Nome vazio não bate com ninguém.
SELECT id, nome FROM contatos
WHERE tenant_id = sqlc.arg(tenant_id) AND nome_normalizado(nome) = nome_normalizado(sqlc.arg(nome)::text)
  AND nome_normalizado(sqlc.arg(nome)::text) <> ''
ORDER BY id
LIMIT 2;

-- name: ContarContatosNovos :one
-- Spec 039-A, item 3: contatos criados no período [inicio, fim), WhatsApp e Instagram.
SELECT count(*)::bigint FROM contatos
WHERE tenant_id = sqlc.arg(tenant_id) AND criado_em >= sqlc.arg(inicio)::timestamptz AND criado_em < sqlc.arg(fim)::timestamptz;

-- name: NomesComPalavra :many
-- Spec 107, item 2: os nomes (contato e lead) que dividem alguma palavra, sem acento e em minúscula, com o tema que
-- quer sair para a internet.
SELECT DISTINCT nome FROM contatos
WHERE tenant_id = sqlc.arg(tenant_id) AND nome <> ''
  AND regexp_split_to_array(nome_normalizado(nome), '[^[:alnum:]]+') && sqlc.arg(palavras)::text[];
