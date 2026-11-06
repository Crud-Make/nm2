package minutas

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// lerUso soma o uso por pessoa em [inicio, fim); advogado inválido é todos do escritório.
func (m *Modulo) lerUso(ctx context.Context, tenant, advogado pgtype.UUID, inicio, fim time.Time) ([]usoLido, error) {
	linhas, err := db.New(m.pool).PainelUso(ctx, db.PainelUsoParams{
		TenantID:  tenant,
		Inicio:    pgtype.Timestamptz{Time: inicio, Valid: true},
		Fim:       pgtype.Timestamptz{Time: fim, Valid: true},
		UsuarioID: advogado,
	})
	if err != nil {
		return nil, fmt.Errorf("painel de uso: %w", err)
	}
	ids := make([]pgtype.UUID, 0, len(linhas))
	for _, l := range linhas {
		ids = append(ids, l.UsuarioID)
	}
	nomes, err := usuario.New(m.pool).Nomes(ctx, tenant, ids)
	if err != nil {
		return nil, err
	}
	out := make([]usoLido, 0, len(linhas))
	for _, l := range linhas {
		out = append(out, usoLido{
			UsoDoAdvogado: UsoDoAdvogado{PainelUso: PainelUso{
				Minutas: int(l.Minutas), Chats: int(l.Chats), Analises: int(l.Analises), Exportadas: int(l.Exportadas),
				Descartadas: int(l.Descartadas), Revisoes: int(l.Revisoes), CustoCentavos: emFloat(l.CustoCentavos),
			}, AdvogadoID: l.UsuarioID.String(), Nome: nomes[l.UsuarioID]},
			prontas: int(l.TempoMinutas), somaSeg: float64(l.TempoSomaSeg),
		})
	}
	return out, nil
}

// marcarExportada grava a primeira exportação (.docx ou PDF); as seguintes não mudam a data.
func (m *Modulo) marcarExportada(ctx context.Context, tenant, minuta pgtype.UUID) error {
	if _, err := db.New(m.pool).MarcarExportada(ctx, db.MarcarExportadaParams{TenantID: tenant, ID: minuta}); err != nil {
		return fmt.Errorf("marcar exportada: %w", err)
	}
	return nil
}

func emFloat(n pgtype.Numeric) float64 {
	if f, err := n.Float64Value(); err == nil && f.Valid {
		return f.Float64
	}
	return 0
}
