package calculo

import (
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/calculo/internal/db"
)

type situacaoDaSerie struct {
	Indice      string    `json:"indice"`
	UltimoMes   string    `json:"ultimoMes"`
	ImportadoEm time.Time `json:"importadoEm"`
}

// indicesHTTP é o GET /v1/calculos/indices: último mês de cada série importada.
func indicesHTTP(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		linhas, err := db.New(pool).ListarUltimosMeses(r.Context())
		if err != nil {
			responderErro(w, r, fmt.Errorf("situação dos índices: %w", err))
			return
		}
		series := make([]situacaoDaSerie, 0, len(linhas))
		for _, l := range linhas {
			series = append(series, situacaoDaSerie{Indice: l.Indice, UltimoMes: competenciaDe(l.UltimoMes.Time).String(),
				ImportadoEm: l.ImportadoEm.Time})
		}
		responderCom(w, http.StatusOK, "application/json", map[string]any{"series": series})
	}
}
