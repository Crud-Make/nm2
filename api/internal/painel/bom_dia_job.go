package painel

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
)

// horaDoBomDia: o Bom dia sai a partir das 07:00 de São Paulo.
const horaDoBomDia = 7

// BomDiaArgs é o job diário do Bom dia do Caco.
type BomDiaArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (BomDiaArgs) Kind() string { return "painel.bom_dia" }

// BomDiaJob gera o Bom dia de cada tenant com o Caco ligado e não suspenso.
type BomDiaJob struct {
	river.WorkerDefaults[BomDiaArgs]
	Caco    *Caco
	Tenants func(ctx context.Context) ([]pgtype.UUID, error)
}

// Work atende a interface do River.
func (w *BomDiaJob) Work(ctx context.Context, _ *river.Job[BomDiaArgs]) error {
	return w.Caco.GerarDoDia(ctx, w.Tenants, time.Now())
}

// BomDiaPeriodico roda de hora em hora; a primeira rodada depois das 07:00 gera, as outras acham a linha do dia e passam.
func BomDiaPeriodico() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(time.Hour), func() (river.JobArgs, *river.InsertOpts) {
		return BomDiaArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: time.Hour}}
	}, &river.PeriodicJobOpts{RunOnStart: true})
}

// GerarDoDia gera o Bom dia de hoje dos tenants que ainda não têm; falha de um não para os outros.
func (c *Caco) GerarDoDia(ctx context.Context, tenants func(ctx context.Context) ([]pgtype.UUID, error), agora time.Time) error {
	if agora.In(fusoSP).Hour() < horaDoBomDia {
		return nil
	}
	ts, err := tenants(ctx)
	if err != nil {
		return fmt.Errorf("tenants do bom dia: %w", err)
	}
	var falhas []error
	for _, t := range ts {
		_, ok, err := c.Guarda.Ler(ctx, t, DiaSP(agora))
		if err == nil && !ok {
			_, err = c.Gerar(ctx, t, agora)
		}
		if err != nil {
			falhas = append(falhas, fmt.Errorf("bom dia do tenant %s: %w", t.String(), err))
		}
	}
	return errors.Join(falhas...)
}
