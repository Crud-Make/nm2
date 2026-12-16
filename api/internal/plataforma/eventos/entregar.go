package eventos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos/internal/db"
)

// EntregarArgs é o job de um assinante para um evento; único por (evento, assinante), para o retry não duplicar.
type EntregarArgs struct {
	TenantID  pgtype.UUID `json:"tenantId"`
	EventoID  pgtype.UUID `json:"eventoId"`
	Assinante string      `json:"assinante"`
	PorRegra  bool        `json:"porRegra,omitempty"`
}

// Kind identifica o job no River.
func (EntregarArgs) Kind() string { return "eventos.entregar" }

// InsertOpts faz o job único pelos args, que já são (tenant, evento, assinante).
func (EntregarArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

// Entregador é o worker que roda um assinante; o erro volta ao River, que tenta de novo com espera crescente.
type Entregador struct {
	river.WorkerDefaults[EntregarArgs]
	pool *pgxpool.Pool
}

// NewEntregador recebe o pool do main.
func NewEntregador(pool *pgxpool.Pool) *Entregador { return &Entregador{pool: pool} }

// Timeout passa do minuto padrão do River: a resposta longa do agente da equipe leva até 100 s (prazoDoAgente).
func (e *Entregador) Timeout(*river.Job[EntregarArgs]) time.Duration { return 110 * time.Second }

// Work entrega o evento ao assinante do job; assinante que saiu do código é ignorado.
func (e *Entregador) Work(ctx context.Context, job *river.Job[EntregarArgs]) error {
	a := job.Args
	var rodar EmJob
	ev, err := db.New(e.pool).BuscarEvento(ctx, db.BuscarEventoParams{TenantID: a.TenantID, ID: a.EventoID})
	if errors.Is(err, pgx.ErrNoRows) { // apagado ou de outro tenant: tentar de novo não muda nada
		return river.JobCancel(fmt.Errorf("assinante %s, evento %s não existe: %w", a.Assinante, a.EventoID, err))
	}
	if err != nil {
		return fmt.Errorf("assinante %s, evento %s: buscar: %w", a.Assinante, a.EventoID, err)
	}
	for _, s := range assinantesDe(Nome(ev.Nome)) {
		if s.nome == a.Assinante && s.emJob != nil {
			rodar = s.emJob
		}
	}
	if rodar == nil {
		return nil
	}
	var dados Dados
	if err := json.Unmarshal(ev.Dados, &dados); err != nil {
		return fmt.Errorf("assinante %s, evento %s: dados: %w", a.Assinante, a.EventoID, err)
	}
	if a.PorRegra {
		ctx = PorRegra(ctx)
	}
	ctx = ComTentativa(ctx, job.Attempt >= job.MaxAttempts)
	r := Recebido{TenantID: ev.TenantID, ID: ev.ID, Nome: Nome(ev.Nome), Chave: ev.Chave, Dados: dados, CriadoEm: ev.CriadoEm.Time}
	if err := rodar(ctx, r); err != nil {
		return fmt.Errorf("assinante %s, evento %s: %w", a.Assinante, a.EventoID, err)
	}
	return nil
}
