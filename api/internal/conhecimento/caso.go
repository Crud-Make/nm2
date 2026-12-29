package conhecimento

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// CitaCaso diz se algum texto cita cliente, número de processo ou tarefa de espaço privado: conhecimento é do escritório,
// não de um caso (spec 112, item 7).
func (s *Servico) CitaCaso(ctx context.Context, tenant pgtype.UUID, textos ...string) (bool, error) {
	for _, t := range textos {
		if len(processo.ExtrairCNJs(t)) > 0 || len(controladoria.CNJsDoTexto(t)) > 0 {
			return true, nil
		}
	}
	if cita, err := controladoria.CitaCliente(ctx, s.pool, tenant, textos...); cita || err != nil {
		return cita, err
	}
	privados, err := tarefa.TitulosPrivadosDo(ctx, s.pool, tenant)
	if err != nil {
		return false, fmt.Errorf("conferir ensinamento: %w", err)
	}
	return privados.Citado(textos...), nil
}
