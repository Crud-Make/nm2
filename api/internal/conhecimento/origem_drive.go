package conhecimento

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// prefixoDrive é o que a importação do Drive põe no nome da fonte (drive.nomeDaFonte).
const prefixoDrive = "Drive · "

// OrigemNoDrive é a pasta e o link do arquivo que virou fonte.
type OrigemNoDrive struct{ Caminho, Link string }

// OrigensNoDrive acha, pelo nome da fonte, o caminho e o link das que vieram do Drive (spec 089, item 3): uma consulta
// por resposta, só fontes vivas do tenant.
func OrigensNoDrive(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, fontes []string) (map[string]OrigemNoDrive, error) {
	var nomes []string
	for _, f := range fontes {
		if strings.HasPrefix(f, prefixoDrive) {
			nomes = append(nomes, f)
		}
	}
	if len(nomes) == 0 {
		return nil, nil
	}
	linhas, err := db.New(pool).OrigensNoDrive(ctx, db.OrigensNoDriveParams{TenantID: tenant, Nomes: nomes})
	if err != nil {
		return nil, fmt.Errorf("links do drive: %w", err)
	}
	achadas := make(map[string]OrigemNoDrive, len(linhas))
	for _, l := range linhas {
		achadas[l.Nome] = OrigemNoDrive{Caminho: l.Caminho, Link: "https://drive.google.com/file/d/" + l.ArquivoID + "/view"}
	}
	return achadas, nil
}
