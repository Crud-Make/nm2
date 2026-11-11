package recrutamento

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/recrutamento/internal/db"
)

// porPagina é o máximo do x-limites.
const porPagina = 50

var escaparLike = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// Listar devolve a página pedida (50 por vez), mais novos primeiro; a busca olha nome e vaga sem diferença de caixa.
func (s *Servico) Listar(ctx context.Context, tenant pgtype.UUID, status, busca string, pagina int) ([]Candidato, error) {
	if pagina < 1 {
		pagina = 1
	}
	p := db.ListarCandidatosParams{TenantID: tenant, Limite: porPagina, Deslocamento: int32((pagina - 1) * porPagina)}
	if status != "" {
		p.Status = pgtype.Text{String: status, Valid: true}
	}
	if b := strings.TrimSpace(busca); b != "" {
		p.Busca = pgtype.Text{String: escaparLike.Replace(b), Valid: true}
	}
	cs, err := s.q.ListarCandidatos(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("listar candidatos: %w", err)
	}
	ids := make([]pgtype.UUID, len(cs))
	for i, c := range cs {
		ids[i] = c.ID
	}
	notas, err := s.q.NotasCandidatos(ctx, db.NotasCandidatosParams{TenantID: tenant, CandidatoIds: ids})
	if err != nil {
		return nil, fmt.Errorf("notas dos candidatos: %w", err)
	}
	nota := make(map[pgtype.UUID]*float64, len(notas))
	for _, n := range notas {
		nota[n.CandidatoID] = numeroOuNada(n.NotaGeral)
	}
	out := make([]Candidato, len(cs))
	for i, c := range cs {
		out[i] = paraCandidato(c)
		out[i].NotaGeral = nota[c.ID]
	}
	return out, nil
}
