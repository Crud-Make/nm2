package servidor

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// capasDoGate nunca chega ao disco: o gate só alcança a conversa do próprio escritório.
type capasDoGate struct{}

var errCapaDoGate = errors.New("o gate não grava capa")

func (capasDoGate) GuardarAvulsa(context.Context, pgx.Tx, pgtype.UUID, []byte, string, string) (pgtype.UUID, error) {
	return pgtype.UUID{}, errCapaDoGate
}
func (capasDoGate) ApagarAvulsa(context.Context, pgx.Tx, pgtype.UUID, pgtype.UUID) error {
	return errCapaDoGate
}
func (capasDoGate) RemoverArquivo(pgtype.UUID, pgtype.UUID) error { return nil }
func (capasDoGate) ServirAvulsa(w http.ResponseWriter, _ *http.Request, _, _ pgtype.UUID, _ bool) {
	sessao.Problema(w, http.StatusNotFound, "midia nao encontrada")
}

func (capasDoGate) ConverterVoz(context.Context, pgtype.UUID, *midia.Parcial) (*midia.Parcial, string, error) {
	return nil, "", errCapaDoGate
}
func (capasDoGate) GravarParcial(pgtype.UUID, io.Reader, int64) (*midia.Parcial, error) {
	return nil, errCapaDoGate
}
func (capasDoGate) GuardarParcial(context.Context, pgx.Tx, pgtype.UUID, *midia.Parcial, string, string) (pgtype.UUID, error) {
	return pgtype.UUID{}, errCapaDoGate
}

// Capa do chat (spec 041-B, itens 8 e 9), como o api/cmd/nm/rotas_chat.go; o grupo do B dá 404 antes de ler o corpo.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return chat.RotasCapa(b.usuarios.Validador(), b.pool, b.usuarios.Nomes, capasDoGate{})
	})
	fabricas["/v1/chat/conversas/{id}/capa"] = chatDoB
	// Anexo do chat (spec 041-B, item 12): a conversa e o anexo do B dão 404 antes de ler o corpo ou o disco.
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return chat.RotasAnexo(b.usuarios.Validador(), b.pool, b.usuarios.Nomes, capasDoGate{}, nil)
	})
	fabricas["/v1/chat/conversas/{id}/mensagens/anexo"] = chatDoB
	fabricas["/v1/chat/anexos/{id}"] = anexoDoChatDoB
	// Conversa com o agente da equipe (spec 057), como o api/cmd/nm/rotas_chat_agente.go; sem {id}, cada pessoa abre a sua.
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return chat.RotasAgente(b.usuarios.Validador(), b.pool, b.usuarios.Nomes)
	})
}

// anexoDoChatDoB cria um grupo do escritório B com uma mensagem de arquivo e o anexo dela.
func anexoDoChatDoB(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	return idDoB(t, pool, `WITH t AS (INSERT INTO tenants (nome) VALUES ('gate B') RETURNING id),
		u AS (INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
			SELECT id, uuidv7()::text || '@gate.invalid', 'B', 'atendente', 'x' FROM t RETURNING tenant_id, id),
		c AS (INSERT INTO chat_conversas (tenant_id, tipo, nome) SELECT tenant_id, 'grupo', 'Grupo B' FROM u RETURNING tenant_id, id),
		p AS (INSERT INTO chat_participantes (tenant_id, conversa_id, usuario_id) SELECT c.tenant_id, c.id, u.id FROM c, u),
		m AS (INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, tipo, id_cliente)
			SELECT c.tenant_id, c.id, u.id, 'arquivo', uuidv7() FROM c, u RETURNING tenant_id, id)
		INSERT INTO chat_anexos (tenant_id, mensagem_id, caminho, nome_arquivo, mime, tamanho, sha256)
		SELECT tenant_id, id, uuidv7()::text, 'b.pdf', 'application/pdf', 1, 'x' FROM m RETURNING id`)
}
