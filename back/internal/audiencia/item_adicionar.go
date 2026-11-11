package audiencia

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// AdicionarItem põe o item no fim do grupo Geral (cenário 7); audiência de outro escritório é ErrNaoEncontrada.
func AdicionarItem(ctx context.Context, b Banco, tenantID, audienciaID pgtype.UUID, rotulo string) (Item, error) {
	i, err := db.New(b).AdicionarItemBarema(ctx, db.AdicionarItemBaremaParams{TenantID: tenantID, AudienciaID: audienciaID, Rotulo: rotulo})
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23503" {
		return Item{}, ErrNaoEncontrada // FK composta
	}
	if err != nil {
		return Item{}, fmt.Errorf("adicionar item do barema: %w", err)
	}
	return item(db.VerItemBaremaRow{ID: i.ID, Categoria: i.Categoria, Rotulo: i.Rotulo, Ordem: i.Ordem, Status: i.Status}), nil
}

func adicionarItemHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, tituloNaoEncontrada)
		if !ok {
			return
		}
		var c struct {
			Rotulo string `json:"rotulo"`
		}
		if err := lerCorpo(r, &c); err != nil || utf8.RuneCountInString(c.Rotulo) > 200 {
			recusarCorpo(w, err)
			return
		}
		rotulo := strings.TrimSpace(c.Rotulo)
		if rotulo == "" {
			sessao.Problema(w, http.StatusUnprocessableEntity, "Informe o item")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		i, err := AdicionarItem(r.Context(), b, tenant, id, rotulo)
		switch {
		case errors.Is(err, ErrNaoEncontrada):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		case err != nil:
			falhar(w, r, "adicionar item do barema", err)
		default:
			responder(w, http.StatusCreated, i)
		}
	}
}
