package conhecimento

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

// Reindexação das fontes divididas por um fragmentador anterior (spec 091, item 9; spec 105, item 5): roda sozinha ao
// subir e a cada 10 minutos, 20 fontes por vez (VPS de 2 GB; o embedding é o mesmo job conhecimento.indexar, que não
// embeda de novo a fonte cujo corte não mudou). Fonte já no
// fragmentador atual, arquivada ou que falhou não entra: quando todas passam, a rodada não acha nada.
const (
	refragmentarIntervalo = 10 * time.Minute
	refragmentarLote      = 20
)

// RefragmentarArgs é o job que põe na fila as fontes no fragmentador antigo.
type RefragmentarArgs struct{}

// Kind identifica o job no River.
func (RefragmentarArgs) Kind() string { return "conhecimento.refragmentar" }

// RefragmentarPeriodico agenda o job; o único por período evita duas rodadas juntas.
func RefragmentarPeriodico() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(refragmentarIntervalo), func() (river.JobArgs, *river.InsertOpts) {
		return RefragmentarArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: refragmentarIntervalo}}
	}, &river.PeriodicJobOpts{RunOnStart: true})
}

// Refragmentador é o worker do job conhecimento.refragmentar.
type Refragmentador struct {
	river.WorkerDefaults[RefragmentarArgs]
	servico *Servico
}

// NewRefragmentador liga o worker ao serviço.
func NewRefragmentador(s *Servico) *Refragmentador { return &Refragmentador{servico: s} }

// Work reenfileira um lote; a indexação de cada fonte segue no próprio job.
func (w *Refragmentador) Work(ctx context.Context, _ *river.Job[RefragmentarArgs]) error {
	n, err := w.servico.Refragmentar(ctx, refragmentarLote)
	if n > 0 {
		slog.InfoContext(ctx, "conhecimento.refragmentar", "fontes", n)
	}
	return errors.Join(err, w.servico.VencerEnsinamentos(ctx)) // de carona: o vencido sai em até 10 minutos (spec 112, item 6)
}

// Refragmentar põe na fila até limite fontes prontas com fragmentador anterior; devolve quantas.
func (s *Servico) Refragmentar(ctx context.Context, limite int) (int, error) {
	fontes, err := db.New(s.pool).ListarParaRefragmentar(ctx, db.ListarParaRefragmentarParams{
		Fragmentador: fragmentadorAtual, Limite: int32(limite)}) //nolint:gosec // lote pequeno e fixo
	if err != nil {
		return 0, fmt.Errorf("listar fontes para refragmentar: %w", err)
	}
	for i, f := range fontes {
		if _, err := s.Reindexar(ctx, f.TenantID, f.ID); err != nil {
			return i, fmt.Errorf("reindexar fonte %s: %w", f.ID.String(), err)
		}
	}
	return len(fontes), nil
}
