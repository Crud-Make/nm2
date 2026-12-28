package processos

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/producao"
)

// limiteRedacao cobre os 120 s do modelo no Redigir mais a leitura da pasta e a gravação.
const limiteRedacao = 3 * time.Minute

// Redator é o Caco da Produção que redige e grava o rascunho ((*producao.IAJuridica).Redigir).
type Redator interface {
	Redigir(ctx context.Context, tenant pgtype.UUID, p producao.PedidoRedigir) (producao.Documento, error)
}

// RedigirArgs é o job do documento pedido ao Caco, um por pessoa de cada vez.
type RedigirArgs struct {
	TenantID  pgtype.UUID            `json:"tenant_id" river:"unique"`
	UsuarioID pgtype.UUID            `json:"usuario_id" river:"unique"`
	Pedido    producao.PedidoRedigir `json:"pedido"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (RedigirArgs) Kind() string { return "processos.redigir_documento" }

// Redacao é o worker do job processos.redigir_documento.
type Redacao struct {
	river.WorkerDefaults[RedigirArgs]
	pool    *pgxpool.Pool
	redator Redator
	avisar  equipe.Avisar
}

// NovaRedacao liga o worker ao Caco da Produção e à conversa da pessoa com o agente.
func NovaRedacao(pool *pgxpool.Pool, r Redator, av equipe.Avisar) *Redacao {
	return &Redacao{pool: pool, redator: r, avisar: av}
}

// Timeout dá ao job o prazo da redação; o padrão da fila é outro.
func (*Redacao) Timeout(*river.Job[RedigirArgs]) time.Duration { return limiteRedacao }

// Work redige e avisa a pessoa; a chave do job faz a repetição achar o rascunho já gravado em vez de redigir outro.
func (r *Redacao) Work(ctx context.Context, job *river.Job[RedigirArgs]) error {
	a := job.Args
	p := a.Pedido
	p.ChaveIdempotencia = fmt.Sprintf("%s:%d", a.Kind(), job.ID)
	quem := sessao.Identidade{TenantID: a.TenantID, UsuarioID: a.UsuarioID}
	return equipe.Demorada(ctx, r.pool, job, quem, r.avisar, func() (string, bool, error) {
		d, err := r.redator.Redigir(ctx, a.TenantID, p)
		if err != nil {
			slog.WarnContext(ctx, "processos.redigir_documento", "tenant_id", a.TenantID.String(), "erro", err)
		}
		texto, repete := textoDaRedacao(p, d, err)
		return texto, repete, err
	})
}
