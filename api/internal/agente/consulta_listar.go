package agente

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
)

// ListarConsultas traz as consultas da conversa, a aberta primeiro e depois as fechadas, com os eventos (cenário 12).
// A conversa de outro escritório dá ErrConversaNaoEncontrada.
func ListarConsultas(ctx context.Context, b DBTX, tenant, conv pgtype.UUID) ([]Consulta, error) {
	if err := conversaDoTenant(ctx, b, tenant, conv); err != nil {
		return nil, err
	}
	q := db.New(b)
	linhas, err := q.ListarConsultasDaConversa(ctx, db.ListarConsultasDaConversaParams{TenantID: tenant, ConversaID: conv})
	if err != nil {
		return nil, fmt.Errorf("listar consultas: %w", err)
	}
	ids := make([]pgtype.UUID, len(linhas))
	for i, l := range linhas {
		ids[i] = l.ID
	}
	eventos, err := q.ListarEventosDasConsultas(ctx, db.ListarEventosDasConsultasParams{TenantID: tenant, ConsultaIds: ids})
	if err != nil {
		return nil, fmt.Errorf("eventos das consultas: %w", err)
	}
	porConsulta := map[pgtype.UUID][]db.EventoConsulta{}
	for _, e := range eventos {
		porConsulta[e.ConsultaID] = append(porConsulta[e.ConsultaID], e)
	}
	cs := make([]Consulta, len(linhas))
	for i, l := range linhas {
		if cs[i], err = consultaDe(l, porConsulta[l.ID]); err != nil {
			return nil, err
		}
	}
	return cs, nil
}
