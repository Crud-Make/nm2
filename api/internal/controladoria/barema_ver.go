package controladoria

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// VerBarema devolve o barema da pasta com quem marcou cada item. Pasta fora do tenant ou arquivada é ErrClienteNaoEncontrado.
func VerBarema(ctx context.Context, b Banco, tenantID, clienteID pgtype.UUID) (Barema, error) {
	q := db.New(b)
	if _, err := q.BuscarCliente(ctx, db.BuscarClienteParams{TenantID: tenantID, ID: clienteID}); err != nil {
		return Barema{}, naoEncontrada(err)
	}
	linhas, err := q.ListarItensBarema(ctx, db.ListarItensBaremaParams{TenantID: tenantID, ClienteID: clienteID})
	if err != nil {
		return Barema{}, fmt.Errorf("listar barema: %w", err)
	}
	br := Barema{Itens: make([]ItemBarema, len(linhas)), Total: len(linhas)}
	for i, l := range linhas {
		br.Itens[i] = ItemBarema{ID: l.ID.String(), ModeloID: idOuVazio(l.ModeloID), ModeloNome: l.ModeloNome, Rotulo: l.Rotulo,
			Status: l.Status, AnexoID: idOuVazio(l.AnexoID), AtualizadoPor: responsavel(l.AtualizadoPor, l.AtualizadoPorNome),
			AtualizadoEm: l.AtualizadoEm.Time.UTC().Format(time.RFC3339)}
		if l.Status == statusRecebido {
			br.Recebidos++
		}
	}
	return br, nil
}

func verBaremaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := idsDoCaminho(r, "id")
		if !ok {
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		br, err := VerBarema(r.Context(), b, tenant, ids[0])
		responderBarema(w, r, br, err)
	}
}

// responderBarema é a resposta comum de ver e atribuir.
func responderBarema(w http.ResponseWriter, r *http.Request, br Barema, err error) {
	switch {
	case errors.Is(err, ErrClienteNaoEncontrado):
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
	case errors.Is(err, ErrModeloNaoEncontrado):
		sessao.Problema(w, http.StatusUnprocessableEntity, tituloModeloNaoEncontrado)
	case err != nil:
		falhar(w, r, "barema da pasta", err)
	default:
		responder(w, http.StatusOK, br)
	}
}
