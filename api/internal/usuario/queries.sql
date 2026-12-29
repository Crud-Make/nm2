-- name: CriarTenant :one
INSERT INTO tenants (nome) VALUES (sqlc.arg(nome)) RETURNING id;

-- name: CriarUsuario :one
-- E-mail já usado não insere: sem linha de volta (pgx.ErrNoRows) vira 409.
INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
VALUES (sqlc.arg(tenant_id), sqlc.arg(email), sqlc.arg(nome), sqlc.arg(papel), sqlc.arg(senha_hash))
ON CONFLICT (email) DO NOTHING
RETURNING id;

-- name: BuscarUsuarioPorEmail :one
-- Sem tenant de propósito: o login descobre o tenant pelo e-mail, único no sistema (spec 002).
SELECT id, tenant_id, nome, papel, senha_hash, ativo FROM usuarios WHERE email = sqlc.arg(email);

-- name: CriarSessao :one
-- Só nasce se a senha conferida ainda é a atual: o login no meio de uma troca de senha fica sem linha de volta. O FOR
-- SHARE espera a troca em andamento, e a troca que vier depois já acha esta sessão para encerrar (spec 002, item 14).
INSERT INTO sessoes (tenant_id, usuario_id, token_hash, expira_em, expira_absoluta_em, ip)
SELECT u.tenant_id, u.id, sqlc.arg(token_hash), now() + interval '12 hours', now() + interval '30 days', sqlc.arg(ip)
FROM usuarios u
WHERE u.tenant_id = sqlc.arg(tenant_id) AND u.id = sqlc.arg(usuario_id) AND u.senha_hash = sqlc.arg(senha_hash)
FOR SHARE
RETURNING id, expira_em, expira_absoluta_em;

-- name: ValidarSessao :one
-- Sem tenant de propósito: o token_hash é o que diz de qual tenant é a sessão.
SELECT s.id, s.tenant_id, s.usuario_id, u.papel, u.email, u.areas
FROM sessoes s
JOIN usuarios u ON u.tenant_id = s.tenant_id AND u.id = s.usuario_id AND u.ativo
WHERE s.token_hash = sqlc.arg(token_hash)
  AND s.revogada_em IS NULL
  AND s.expira_em > now()
  AND s.expira_absoluta_em > now();

-- name: TocarSessao :execrows
UPDATE sessoes
SET ultimo_uso_em = now(), expira_em = least(now() + interval '12 hours', expira_absoluta_em)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND ultimo_uso_em < now() - interval '1 minute';

-- name: RevogarSessao :execrows
UPDATE sessoes SET revogada_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND revogada_em IS NULL;

-- name: RevogarOutrasSessoes :exec
-- Spec 002, item 14: trocar a senha encerra as outras sessões da pessoa; a atual continua.
UPDATE sessoes SET revogada_em = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND usuario_id = sqlc.arg(usuario_id) AND id <> sqlc.arg(atual) AND revogada_em IS NULL;

-- name: BuscarUsuario :one
SELECT u.id, u.nome, u.email, u.papel, u.ativo, u.foto_midia, u.avatar, u.areas, t.id AS tenant_id, t.nome AS tenant_nome, t.logo_midia
FROM usuarios u
JOIN tenants t ON t.id = u.tenant_id
WHERE u.tenant_id = sqlc.arg(tenant_id) AND u.id = sqlc.arg(id);

-- name: NomesDeUsuarios :many
SELECT id, nome FROM usuarios WHERE tenant_id = sqlc.arg(tenant_id) AND id = ANY(sqlc.arg(ids)::uuid[]);

-- name: ListarEquipe :many
-- Responsáveis que a Controladoria oferece (spec 031): só quem ainda entra no sistema.
-- O e-mail é do avatar do chat (spec 041, "Pessoas da equipe").
SELECT id, nome, papel, email, areas FROM usuarios WHERE tenant_id = sqlc.arg(tenant_id) AND ativo ORDER BY nome, id;

-- name: EmailTemConta :one
-- Sem tenant de propósito: o e-mail é único no sistema todo (spec 002); convite para e-mail com conta dá 409.
SELECT EXISTS (SELECT 1 FROM usuarios WHERE email = sqlc.arg(email));

-- name: ApagarConviteVencido :exec
-- Libera o e-mail do índice de convite vivo quando o anterior venceu sem uso.
DELETE FROM convites
WHERE tenant_id = sqlc.arg(tenant_id) AND email = sqlc.arg(email) AND usado_em IS NULL AND expira_em <= now();

-- name: CriarConvite :one
-- Convite vivo para o mesmo e-mail não insere: sem linha de volta, a repetição lê o que existe.
INSERT INTO convites (tenant_id, nome, email, papel, token_hash, criado_por, expira_em)
VALUES (sqlc.arg(tenant_id), sqlc.arg(nome), sqlc.arg(email), sqlc.arg(papel), sqlc.arg(token_hash),
        sqlc.arg(criado_por), now() + interval '72 hours')
ON CONFLICT (tenant_id, email) WHERE usado_em IS NULL DO NOTHING
RETURNING id, email, papel, expira_em;

-- name: BuscarConviteVivo :one
SELECT id, email, papel, expira_em FROM convites
WHERE tenant_id = sqlc.arg(tenant_id) AND email = sqlc.arg(email) AND usado_em IS NULL;

-- name: ConviteValido :one
-- Sem tenant de propósito: o hash do token é o que diz de qual escritório é o convite.
SELECT email FROM convites WHERE token_hash = sqlc.arg(token_hash) AND usado_em IS NULL AND expira_em > now();

-- name: UsarConvite :one
-- Uso único: a condição no UPDATE faz dois aceites ao mesmo tempo acharem uma linha só.
UPDATE convites SET usado_em = now()
WHERE token_hash = sqlc.arg(token_hash) AND usado_em IS NULL AND expira_em > now()
RETURNING tenant_id, nome, email, papel;

-- name: TrocarNome :execrows
UPDATE usuarios SET nome = sqlc.arg(nome) WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: SenhaDoUsuario :one
SELECT email, senha_hash FROM usuarios WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: TrocarSenha :execrows
-- Só sobre a senha que foi conferida: de duas trocas ao mesmo tempo, a segunda não grava.
UPDATE usuarios SET senha_hash = sqlc.arg(senha_hash)
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) AND senha_hash = sqlc.arg(senha_conferida);

-- name: FotoDoUsuario :one
-- FOR UPDATE: quem troca a foto segura a linha até gravar a nova.
SELECT foto_midia FROM usuarios WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id) FOR UPDATE;

-- name: GravarFoto :exec
UPDATE usuarios SET foto_midia = sqlc.narg(foto_midia) WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: TrocarAvatar :execrows
-- Spec 097: o CHECK da coluna recusa o que não está na lista; nulo tira o avatar.
UPDATE usuarios SET avatar = sqlc.narg(avatar) WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: VerFoto :one
SELECT foto_midia FROM usuarios WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: TrocarNomeEscritorio :exec
UPDATE tenants SET nome = sqlc.arg(nome) WHERE id = sqlc.arg(tenant_id);

-- name: LogoDoEscritorio :one
SELECT logo_midia FROM tenants WHERE id = sqlc.arg(tenant_id) FOR UPDATE;

-- name: GravarLogo :exec
UPDATE tenants SET logo_midia = sqlc.narg(logo_midia) WHERE id = sqlc.arg(tenant_id);

-- name: VerLogo :one
SELECT logo_midia FROM tenants WHERE id = sqlc.arg(tenant_id);

-- name: CerebroSenha :one
SELECT usuario_id, senha_hash FROM cerebro_senhas WHERE tenant_id = $1;

-- name: DefinirCerebroSenha :execrows
INSERT INTO cerebro_senhas (tenant_id, usuario_id, senha_hash) VALUES ($1, $2, $3)
ON CONFLICT (tenant_id) DO NOTHING;

-- name: TrocarCerebroSenha :execrows
UPDATE cerebro_senhas SET senha_hash = $3, atualizada_em = now() WHERE tenant_id = $1 AND usuario_id = $2;

-- name: DestravarCerebro :exec
INSERT INTO cerebro_destravas (sessao_id, tenant_id, expira_em) VALUES ($1, $2, $3)
ON CONFLICT (sessao_id) DO UPDATE SET expira_em = EXCLUDED.expira_em;

-- name: CerebroDestravadoAte :one
SELECT expira_em FROM cerebro_destravas WHERE sessao_id = $1 AND tenant_id = $2 AND expira_em > now();

-- name: CerebroTravadoPorToken :one
-- Senha definida no escritório da sessão e nenhuma destrava viva dela; sessão desconhecida dá false (o 401 é do Proteger).
SELECT EXISTS (
    SELECT 1 FROM sessoes s JOIN cerebro_senhas c ON c.tenant_id = s.tenant_id
    WHERE s.token_hash = $1
      AND NOT EXISTS (SELECT 1 FROM cerebro_destravas d WHERE d.sessao_id = s.id AND d.expira_em > now())
)::boolean AS travado;

-- name: CerebroTravadoPorSessao :one
SELECT EXISTS (
    SELECT 1 FROM sessoes s JOIN cerebro_senhas c ON c.tenant_id = s.tenant_id
    WHERE s.id = $1 AND s.tenant_id = $2
      AND NOT EXISTS (SELECT 1 FROM cerebro_destravas d WHERE d.sessao_id = s.id AND d.expira_em > now())
)::boolean AS travado;

-- name: TrocarAreas :one
-- Só a direção (rota admin) troca as áreas de alguém do próprio tenant.
UPDATE usuarios SET areas = sqlc.arg(areas)::text[]
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id)
RETURNING id, nome, papel, email, areas;

-- name: NomesDeUsuariosComPalavra :many
-- Spec 107, item 2: os nomes da equipe, também de quem saiu, que dividem alguma palavra com o tema da pesquisa.
SELECT DISTINCT nome FROM usuarios
WHERE tenant_id = sqlc.arg(tenant_id)
  AND regexp_split_to_array(nome_normalizado(nome), '[^[:alnum:]]+') && sqlc.arg(palavras)::text[];
