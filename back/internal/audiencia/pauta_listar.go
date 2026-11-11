package audiencia

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// ListarPautas devolve as 10 pautas mais recentes do escritório (033-D, item 25).
func (p *Pautas) ListarPautas(ctx context.Context, tenantID pgtype.UUID) ([]Pauta, error) {
	ls, err := db.New(p.pool).ListarPautas(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("listar pautas: %w", err)
	}
	itens := make([]Pauta, 0, len(ls))
	for _, l := range ls {
		itens = append(itens, linhaPauta(l.ID, l.EnviadaPor, l.Sistema, l.MesReferencia, l.NomeArquivo, l.Tamanho, l.Status,
			l.CriadaEm, l.EnviadaPorNome))
	}
	return itens, nil
}

func (p *Pautas) listarHTTP(w http.ResponseWriter, r *http.Request) {
	tenant, _ := sessao.TenantID(r.Context())
	itens, err := p.ListarPautas(r.Context(), tenant)
	if err != nil {
		falhar(w, r, "listar pautas", err)
		return
	}
	responder(w, http.StatusOK, map[string][]Pauta{"itens": itens})
}
