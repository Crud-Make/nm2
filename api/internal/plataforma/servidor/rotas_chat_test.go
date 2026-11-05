package servidor

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat"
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

// Capa do chat (spec 041-B, itens 8 e 9), como o api/cmd/nm/rotas_chat.go; o grupo do B dá 404 antes de ler o corpo.
func init() {
	registrar(func(_ *testing.T, b baseDoGate) []rota.Rota {
		return chat.RotasCapa(b.usuarios.Validador(), b.pool, b.usuarios.Nomes, capasDoGate{})
	})
	fabricas["/v1/chat/conversas/{id}/capa"] = chatDoB
}
