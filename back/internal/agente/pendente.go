package agente

import (
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/back/internal/processo"
)

// diasPendente é quanto a movimentação espera o papel parado; mais velha é notícia velha (spec 027, cenário 5).
const diasPendente = 7

// esperaPendente é a volta diária do job parado: a soneca do River não gasta tentativa.
const esperaPendente = 24 * time.Hour

// venceu diz se a movimentação parada passou dos 7 dias e não espera mais o papel.
func venceu(dataMovimento, agora time.Time) bool {
	return dataMovimento.Before(processo.HojeSP(agora).AddDate(0, 0, -diasPendente))
}

// ultimaTentativa diz se o River não repete mais o job depois de um erro.
func ultimaTentativa(j *rivertype.JobRow) bool { return j.Attempt >= j.MaxAttempts }

// idsDoJob lê o escritório e a movimentação do job; id inválido não adianta repetir.
func idsDoJob(tenantID, movimentacaoID string) (pgtype.UUID, pgtype.UUID, error) {
	var tenant, mov pgtype.UUID
	if err := errors.Join(tenant.Scan(tenantID), mov.Scan(movimentacaoID)); err != nil {
		return tenant, mov, river.JobCancel(fmt.Errorf("ids do job inválidos: %w", err))
	}
	return tenant, mov, nil
}
