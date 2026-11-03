package recrutamento

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/recrutamento/internal/db"
)

// porPagina é o máximo do x-limites.
const porPagina = 50

// Listar devolve os 50 mais novos do status pedido; a busca filtra nome e vaga sem diferença de caixa.
func (s *Servico) Listar(ctx context.Context, tenant pgtype.UUID, status, busca string) ([]Candidato, error) {
	p := db.ListarCandidatosParams{TenantID: tenant, Limite: porPagina}
	if status != "" {
		p.Status = pgtype.Text{String: status, Valid: true}
	}
	cs, err := s.q.ListarCandidatos(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("listar candidatos: %w", err)
	}
	b := strings.ToLower(strings.TrimSpace(busca))
	out := make([]Candidato, 0, len(cs))
	for _, c := range cs {
		if b == "" || strings.Contains(strings.ToLower(c.Nome+" "+c.Vaga), b) {
			out = append(out, paraCandidato(c))
		}
	}
	return out, nil
}
