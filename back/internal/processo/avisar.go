package processo

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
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

// Avisar marca e abre, na mesma transação, os avisos de prazo (3 dias úteis antes e no dia) e de parado, e publica
// os fatos no barramento junto (spec 045): transação desfeita não deixa evento sem aviso.
func Avisar(ctx context.Context, pool *pgxpool.Pool, agora time.Time) error {
	hoje := HojeSP(agora)
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var lote []eventos.Lancamento
		if err := avisarPrazosAntes(ctx, tx, hoje, &lote); err != nil {
			return err
		}
		if err := avisarPrazosNoDia(ctx, tx, hoje, &lote); err != nil {
			return err
		}
		if err := avisarParados(ctx, tx, hoje, &lote); err != nil {
			return err
		}
		if err := eventos.PublicarLote(ctx, tx, lote); err != nil {
			return fmt.Errorf("publicar avisos do processo: %w", err)
		}
		return nil
	})
}

// vencendo é o prazo.vencendo.v1 de um prazo; tipo diz qual aviso saiu ("antes" ou "no_dia").
func vencendo(tenant, prazo, processo pgtype.UUID, tipo string) eventos.Lancamento {
	dados := eventos.Dados{"prazoId": prazo.String(), "processoId": processo.String(), "tipo": tipo}
	return eventos.Lancamento{TenantID: tenant, Evento: eventos.Evento{Nome: EventoPrazoVencendo, Chave: prazo.String() + "|" + tipo, Dados: dados}}
}

func avisarPrazosAntes(ctx context.Context, tx pgx.Tx, hoje time.Time, lote *[]eventos.Lancamento) error {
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
		*lote = append(*lote, vencendo(l.TenantID, l.ID, l.ProcessoID, VencendoAntes))
	}
	return nil
}

// avisarPrazosNoDia troca o aviso de antes pelo do dia, crítico: o índice único deixa um aberto por processo. O
// ResolverLote é por escritório, então resolve uma vez por tenant do lote, nunca uma vez por prazo.
func avisarPrazosNoDia(ctx context.Context, tx pgx.Tx, hoje time.Time, lote *[]eventos.Lancamento) error {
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
		*lote = append(*lote, vencendo(l.TenantID, l.ID, l.ProcessoID, VencendoNoDia))
	}
	return nil
}

func avisarParados(ctx context.Context, tx pgx.Tx, hoje time.Time, lote *[]eventos.Lancamento) error {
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
		*lote = append(*lote, eventos.Lancamento{TenantID: l.TenantID, Evento: eventos.Evento{Nome: EventoProcessoParado,
			Chave: l.ID.String() + "|" + hoje.Format(time.DateOnly), Dados: eventos.Dados{"processoId": l.ID.String()}}})
	}
	return nil
}
