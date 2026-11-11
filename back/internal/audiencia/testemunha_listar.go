package audiencia

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// ListarTestemunhas devolve as testemunhas da audiência em ordem de cadastro; audiência de outro escritório é
// ErrNaoEncontrada (cenário 13), não lista vazia.
func ListarTestemunhas(ctx context.Context, b Banco, tenantID, audienciaID pgtype.UUID) ([]Testemunha, error) {
	q := db.New(b)
	existe, err := q.AudienciaExiste(ctx, db.AudienciaExisteParams{TenantID: tenantID, ID: audienciaID})
	if err != nil {
		return nil, fmt.Errorf("conferir audiência: %w", err)
	}
	if !existe {
		return nil, ErrNaoEncontrada
	}
	linhas, err := q.ListarTestemunhas(ctx, db.ListarTestemunhasParams{TenantID: tenantID, AudienciaID: audienciaID})
	if err != nil {
		return nil, fmt.Errorf("listar testemunhas: %w", err)
	}
	itens := make([]Testemunha, 0, len(linhas))
	for _, l := range linhas {
		itens = append(itens, testemunha(l))
	}
	return itens, nil
}

func listarTestemunhasHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		audienciaID, ok := idDoCaminho(w, r, tituloNaoEncontrada)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		itens, err := ListarTestemunhas(r.Context(), b, tenant, audienciaID)
		switch {
		case errors.Is(err, ErrNaoEncontrada):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		case err != nil:
			falhar(w, r, "listar testemunhas", err)
		default:
			responder(w, http.StatusOK, map[string]any{"itens": itens})
		}
	}
}
