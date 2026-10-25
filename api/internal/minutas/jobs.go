package minutas

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// tentativasGerar: o erro de banco tenta de novo poucas vezes; a falha da IA já vira falhou na primeira.
const tentativasGerar = 3

// GerarArgs é o job que escreve a minuta (spec 019).
type GerarArgs struct {
	TenantID string `json:"tenant_id"`
	MinutaID string `json:"minuta_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (GerarArgs) Kind() string { return "minutas.gerar" }

// InsertOpts limita as tentativas de todo job de geração.
func (GerarArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: tentativasGerar} }

// Gerador é o worker do job minutas.gerar.
type Gerador struct {
	river.WorkerDefaults[GerarArgs]
	modulo *Modulo
}

// NewGerador liga o worker ao módulo.
func NewGerador(m *Modulo) *Gerador { return &Gerador{modulo: m} }

// Work gera; na última tentativa, o erro que sobrou vira falhou para a minuta não ficar presa em gerando.
func (w *Gerador) Work(ctx context.Context, job *river.Job[GerarArgs]) error {
	var tenant, minuta pgtype.UUID
	if tenant.Scan(job.Args.TenantID) != nil || minuta.Scan(job.Args.MinutaID) != nil {
		return river.JobCancel(fmt.Errorf("minutas.gerar: ids inválidos"))
	}
	err := w.modulo.Gerar(ctx, tenant, minuta)
	if err != nil && job.Attempt >= job.MaxAttempts {
		return w.modulo.falhar(ctx, tenant, minuta, "Erro interno ao gerar a minuta; tente de novo.", ia.Uso{})
	}
	return err
}
