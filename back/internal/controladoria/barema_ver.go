package controladoria

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// VerBarema devolve o checklist da pasta com recebidos, total e percentual (cenários 3 e 28).
func VerBarema(ctx context.Context, b Banco, tenantID, clienteID pgtype.UUID) (Barema, error) {
	q := db.New(b)
	if _, err := q.BuscarCliente(ctx, db.BuscarClienteParams{TenantID: tenantID, ID: clienteID}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Barema{}, ErrClienteNaoEncontrado
		}
		return Barema{}, fmt.Errorf("buscar cliente: %w", err)
	}
	linhas, err := q.ListarItensBarema(ctx, db.ListarItensBaremaParams{TenantID: tenantID, ClienteID: clienteID})
	if err != nil {
		return Barema{}, fmt.Errorf("listar itens do barema: %w", err)
	}
	itens := make([]ItemBarema, 0, len(linhas))
	var recebidos int64
	for _, l := range linhas {
		if l.Status == statusItemRecebido {
			recebidos++
		}
		it := ItemBarema{ID: l.ID.String(), Modelo: l.ModeloNome, Rotulo: l.Rotulo, Ordem: l.Ordem, Status: l.Status,
			AtualizadoEm: l.AtualizadoEm.Time}
		if l.AtualizadoPor.Valid {
			it.AtualizadoPor = l.AtualizadoPor.String()
		}
		itens = append(itens, it)
	}
	return Barema{Progresso: progresso(recebidos, int64(len(itens))), Itens: itens}, nil
}

func verBaremaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := uuidDoCaminho(r.PathValue("id"))
		if !ok {
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		bar, err := VerBarema(r.Context(), b, tenant, id)
		switch {
		case errors.Is(err, ErrClienteNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
		case err != nil:
			falhar(w, r, "ver barema", err)
		default:
			responder(w, http.StatusOK, bar)
		}
	}
}
