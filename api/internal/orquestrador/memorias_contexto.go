package orquestrador

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
)

// Memoria é o que o Caco lembra: tipo (pendencia, combinado...) e o texto.
type Memoria struct {
	Tipo, Texto string
}

// MemoriasContexto devolve as memórias da pessoa e do escritório, mais recentes primeiro (spec 078).
func MemoriasContexto(ctx context.Context, b db.DBTX, tenant, usuario pgtype.UUID, limite int32) ([]Memoria, error) {
	ms, err := db.New(b).ListarCacoMemoriasContexto(ctx, db.ListarCacoMemoriasContextoParams{
		TenantID: tenant, UsuarioID: usuario, Limite: limite,
	})
	if err != nil {
		return nil, fmt.Errorf("listar memórias do caco: %w", err)
	}
	r := make([]Memoria, len(ms))
	for i, m := range ms {
		r[i] = Memoria{Tipo: m.Tipo, Texto: m.Texto}
	}
	return r, nil
}
