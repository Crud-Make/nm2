package servidor

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Spec 041-A: conversa do chat do B dá 404 igual à inexistente, antes de ler o corpo. Registrada aqui, e não no mapa
// de seguranca_tenant_test.go, para o chat não disputar linha com os outros módulos.
func init() {
	fabricas["/v1/chat/conversas/{id}/lida"] = chatDoB
	fabricas["/v1/chat/conversas/{id}/mensagens"] = chatDoB
	for _, c := range []string{"participantes", "participantes/eu", "silenciado", "arquivar", "digitando"} {
		fabricas["/v1/chat/conversas/{id}/"+c] = chatDoB // spec 041-C
	}
	fabricas["/v1/clientes/{id}/chat"] = clienteDoB
	fabricas["/v1/chat/mensagens/{id}/reacoes/{emoji}"] = mensagemDoChatDoB // spec 041-B: 404 antes de olhar o emoji
}

// mensagemDoChatDoB cria um grupo do escritório B com uma mensagem do participante.
func mensagemDoChatDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@gate.invalid', 'B', 'atendente', 'x' FROM t RETURNING tenant_id, id),
		c AS (INSERT INTO chat_conversas (tenant_id, tipo, nome) SELECT tenant_id, 'grupo', 'Grupo B' FROM u RETURNING tenant_id, id),
		p AS (INSERT INTO chat_participantes (tenant_id, conversa_id, usuario_id) SELECT c.tenant_id, c.id, u.id FROM c, u)
		INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, texto, id_cliente)
		SELECT c.tenant_id, c.id, u.id, 'oi', uuidv7() FROM c, u RETURNING id`)
}

// chatDoB cria tenant, usuário e um grupo do chat do escritório B, com o usuário como participante.
func chatDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@gate.invalid', 'B', 'atendente', 'x' FROM t RETURNING tenant_id, id),
		c AS (INSERT INTO chat_conversas (tenant_id, tipo, nome) SELECT tenant_id, 'grupo', 'Grupo B' FROM u RETURNING tenant_id, id),
		p AS (INSERT INTO chat_participantes (tenant_id, conversa_id, usuario_id) SELECT c.tenant_id, c.id, u.id FROM c, u)
		SELECT id FROM c`)
}
