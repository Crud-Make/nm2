package processo

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// AvisarArgs é o job que abre os avisos de prazo e de processo parado (spec 026, cenários 9 e 10).
type AvisarArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (AvisarArgs) Kind() string { return "processo.avisar" }

// Avisador é o worker do job processo.avisar.
type Avisador struct {
	river.WorkerDefaults[AvisarArgs]
	pool *pgxpool.Pool
}

// NewAvisador liga o worker ao banco.
func NewAvisador(pool *pgxpool.Pool) *Avisador { return &Avisador{pool: pool} }

// Work atende a interface do River; o trabalho fica em Avisar, testável sem a fila.
func (w *Avisador) Work(ctx context.Context, _ *river.Job[AvisarArgs]) error {
	return Avisar(ctx, w.pool, time.Now())
}

// AvisoPeriodico roda de hora em hora: cada aviso sai uma vez pela marca no banco, então o primeiro da madrugada de
// São Paulo já avisa o dia e os outros não repetem; reiniciar o servidor também não.
func AvisoPeriodico() *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(time.Hour), func() (river.JobArgs, *river.InsertOpts) {
		return AvisarArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: time.Hour}}
	}, &river.PeriodicJobOpts{RunOnStart: true})
}

// evento é uma linha de log que só sai depois do commit: transação desfeita não deixa evento sem aviso.
type evento struct {
	nome  string
	attrs []any
}

// Avisar marca e abre, na mesma transação, os avisos de prazo (3 dias úteis antes e no dia) e de parado.
func Avisar(ctx context.Context, pool *pgxpool.Pool, agora time.Time) error {
	hoje := HojeSP(agora)
	var eventos []evento
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := avisarPrazosAntes(ctx, tx, hoje, &eventos); err != nil {
			return err
		}
		if err := avisarPrazosNoDia(ctx, tx, hoje, &eventos); err != nil {
			return err
		}
		return avisarParados(ctx, tx, hoje, &eventos)
	})
	if err != nil {
		return err
	}
	for _, e := range eventos {
		slog.InfoContext(ctx, e.nome, e.attrs...)
	}
	return nil
}

// EventoPrazoVencendo sai uma vez por aviso de prazo; quando diz qual: "antes" (3 dias úteis) ou "no_dia".
const EventoPrazoVencendo = "prazo.vencendo.v1"

func avisarPrazosAntes(ctx context.Context, tx pgx.Tx, hoje time.Time, eventos *[]evento) error {
	ate := DataLimite(hoje, diasUteisDoAviso, false)
	linhas, err := db.New(tx).AvisarPrazosAntes(ctx, db.AvisarPrazosAntesParams{Hoje: diaPG(hoje), Ate: diaPG(ate)})
	if err != nil {
		return fmt.Errorf("prazos a avisar: %w", err)
	}
	novos := make([]aviso.Novo, len(linhas))
	for i, l := range linhas {
		novos[i] = aviso.Novo{
			TenantID: l.TenantID, Tipo: aviso.PrazoVencendo, Gravidade: aviso.Atencao, RefTipo: "processo", RefID: l.ProcessoID,
			Titulo: fmt.Sprintf("Prazo vence em %d dias úteis", diasUteisAte(hoje, l.DataLimite.Time)),
			Corpo:  fmt.Sprintf("Processo %s, data limite %s.", FormatarCNJ(l.NumeroCnj), l.DataLimite.Time.Format("02/01/2006")),
		}
	}
	if err := aviso.AbrirLote(ctx, tx, novos); err != nil {
		return err
	}
	for _, l := range linhas {
		*eventos = append(*eventos, evento{EventoPrazoVencendo, []any{"tenant_id", l.TenantID.String(), "prazo_id", l.ID.String(), "quando", "antes"}})
	}
	return nil
}

// avisarPrazosNoDia troca o aviso de antes pelo do dia, crítico: o índice único deixa um aberto por processo. O
// ResolverLote é por escritório, então resolve uma vez por tenant do lote, nunca uma vez por prazo.
func avisarPrazosNoDia(ctx context.Context, tx pgx.Tx, hoje time.Time, eventos *[]evento) error {
	linhas, err := db.New(tx).AvisarPrazosNoDia(ctx, diaPG(hoje))
	if err != nil {
		return fmt.Errorf("prazos do dia: %w", err)
	}
	porTenant := map[pgtype.UUID][]pgtype.UUID{}
	novos := make([]aviso.Novo, len(linhas))
	for i, l := range linhas {
		porTenant[l.TenantID] = append(porTenant[l.TenantID], l.ProcessoID)
		titulo := "Prazo vence hoje"
		if l.DataLimite.Time.Before(hoje) {
			titulo = "Prazo venceu sem ser cumprido"
		}
		novos[i] = aviso.Novo{
			TenantID: l.TenantID, Tipo: aviso.PrazoVencendo, Gravidade: aviso.Critico, RefTipo: "processo", RefID: l.ProcessoID,
			Titulo: titulo,
			Corpo:  fmt.Sprintf("Processo %s, data limite %s.", FormatarCNJ(l.NumeroCnj), l.DataLimite.Time.Format("02/01/2006")),
		}
	}
	for tenant, processos := range porTenant {
		if err := aviso.ResolverLote(ctx, tx, tenant, aviso.PrazoVencendo, processos); err != nil {
			return err
		}
	}
	if err := aviso.AbrirLote(ctx, tx, novos); err != nil {
		return err
	}
	for _, l := range linhas {
		*eventos = append(*eventos, evento{EventoPrazoVencendo, []any{"tenant_id", l.TenantID.String(), "prazo_id", l.ID.String(), "quando", "no_dia"}})
	}
	return nil
}

func avisarParados(ctx context.Context, tx pgx.Tx, hoje time.Time, eventos *[]evento) error {
	linhas, err := db.New(tx).AvisarParados(ctx, diaPG(hoje))
	if err != nil {
		return fmt.Errorf("processos parados: %w", err)
	}
	novos := make([]aviso.Novo, len(linhas))
	for i, l := range linhas {
		novos[i] = aviso.Novo{
			TenantID: l.TenantID, Tipo: aviso.ProcessoParado, Gravidade: aviso.Atencao, RefTipo: "processo", RefID: l.ID,
			Titulo: fmt.Sprintf("Processo parado há %d dias", l.DiasParado),
			Corpo:  fmt.Sprintf("Processo %s sem movimentação.", FormatarCNJ(l.NumeroCnj)),
		}
	}
	if err := aviso.AbrirLote(ctx, tx, novos); err != nil {
		return err
	}
	for _, l := range linhas {
		*eventos = append(*eventos, evento{"processo.parado.v1", []any{"tenant_id", l.TenantID.String(), "processo_id", l.ID.String()}})
	}
	return nil
}
