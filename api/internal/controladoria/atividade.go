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

// EventoDaPasta é o schema EventoDaPasta do contrato: uma mudança na pasta (spec 070, cenário 8).
type EventoDaPasta struct {
	ID       string       `json:"id"`
	Tipo     string       `json:"tipo"`
	De       string       `json:"de,omitempty"`
	Para     string       `json:"para,omitempty"`
	Autor    *Responsavel `json:"autor,omitempty"`
	CriadoEm time.Time    `json:"criadoEm"`
}

// Atividade devolve até 100 eventos da pasta ativa do tenant, do mais novo ao mais velho; de outro tenant é 404.
func Atividade(ctx context.Context, b Banco, tenant, cliente pgtype.UUID) ([]EventoDaPasta, error) {
	if err := pastaDoTenant(ctx, b, tenant, cliente); err != nil {
		return nil, err
	}
	linhas, err := db.New(b).ListarEventosDaPasta(ctx, db.ListarEventosDaPastaParams{TenantID: tenant, ClienteID: cliente})
	if err != nil {
		return nil, fmt.Errorf("listar eventos da pasta: %w", err)
	}
	itens := make([]EventoDaPasta, 0, len(linhas))
	for _, l := range linhas {
		itens = append(itens, EventoDaPasta{ID: l.ID.String(), Tipo: l.Tipo, De: l.De.String, Para: l.Para.String,
			Autor: responsavel(l.AutorID, l.AutorNome), CriadoEm: l.CriadoEm.Time})
	}
	return itens, nil
}

func atividadeHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cliente, ok := idDoCaminho(w, r, tituloNaoEncontrado)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		itens, err := Atividade(r.Context(), b, tenant, cliente)
		switch {
		case errors.Is(err, ErrClienteNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrado)
		case err != nil:
			falhar(w, r, "atividade da pasta", err)
		default:
			responder(w, http.StatusOK, map[string]any{"itens": itens})
		}
	}
}
