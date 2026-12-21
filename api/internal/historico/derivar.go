package historico

import (
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"
)

// Estados de cada dimensão da permissão.
const (
	identificada    = "identificada"
	naoIdentificada = "nao_identificada"
)

// derivarPermissoes propõe só o determinístico (spec 094, cenário 16): espaço e cliente pelo mapa da importação;
// área e direção ficam nao_identificada até o admin decidir. Nome de espaço do arquivo não identifica nada.
func derivarPermissoes(tenant, fotografia pgtype.UUID, regs []registro, mapa map[string]TarefaDoMapa) []db.InserirPermissoesHistoricasParams {
	out := make([]db.InserirPermissoesHistoricasParams, 0, len(regs))
	for _, r := range regs {
		p := db.InserirPermissoesHistoricasParams{
			TenantID: tenant, FotografiaID: fotografia, IDExterno: r.idExterno,
			EspacoEstado: naoIdentificada, AreaEstado: naoIdentificada, Areas: []string{},
			ClienteEstado: naoIdentificada, DirecaoEstado: naoIdentificada, ARevisar: r.aRevisar,
		}
		if t, ok := mapa[r.idExterno]; ok {
			if t.EspacoID.Valid {
				p.EspacoEstado, p.EspacoID = identificada, t.EspacoID
			}
			if t.ClienteID.Valid {
				p.ClienteEstado, p.ClienteID = identificada, t.ClienteID
			}
		}
		out = append(out, p)
	}
	return out
}
