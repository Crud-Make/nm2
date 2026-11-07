package tarefa

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Job diário das sprints (spec 055-J): às 00:10 de São Paulo fecha a sprint atual vencida, promove a futura e cria a
// nova futura; as abertas da que fechou seguem o ao_fechar da pasta.
const (
	aoFecharMover     = "mover"
	aoFecharPerguntar = "perguntar"
	estadoFutura      = "futura"
	// maxFechamentosPorPasta: com o servidor parado semanas, a pasta fecha as vencidas em sequência numa rodada só.
	maxFechamentosPorPasta = 8
	nomePainelDaSprint     = "Painel da sprint"
)

// FecharSprintsArgs é o job do fechamento diário das sprints.
type FecharSprintsArgs struct{}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (FecharSprintsArgs) Kind() string { return "tarefa.sprints_fechar" }

// FechadorDeSprints é o worker do job tarefa.sprints_fechar.
type FechadorDeSprints struct {
	river.WorkerDefaults[FecharSprintsArgs]
	pool *pgxpool.Pool
}

// NewFechadorDeSprints liga o worker ao banco.
func NewFechadorDeSprints(pool *pgxpool.Pool) *FechadorDeSprints { return &FechadorDeSprints{pool: pool} }

// Work atende a interface do River; o trabalho fica em FecharSprints, testável sem a fila.
func (w *FechadorDeSprints) Work(ctx context.Context, _ *river.Job[FecharSprintsArgs]) error {
	return FecharSprints(ctx, w.pool, time.Now())
}

// diarioSP é o horário fixo do dia em São Paulo.
type diarioSP struct{ hora, minuto int }

// Next devolve o próximo hora:minuto de São Paulo estritamente depois de agora.
func (d diarioSP) Next(agora time.Time) time.Time {
	l := agora.In(FusoSP)
	prox := time.Date(l.Year(), l.Month(), l.Day(), d.hora, d.minuto, 0, 0, FusoSP)
	if !prox.After(l) {
		prox = time.Date(l.Year(), l.Month(), l.Day()+1, d.hora, d.minuto, 0, 0, FusoSP)
	}
	return prox
}

// FechamentoDeSprintsPeriodico roda às 00:10 de São Paulo e na subida (para não perder o dia com o servidor fora);
// o fechamento é idempotente, então a rodada extra não repete nada.
func FechamentoDeSprintsPeriodico() *river.PeriodicJob {
	return river.NewPeriodicJob(diarioSP{hora: 0, minuto: 10}, func() (river.JobArgs, *river.InsertOpts) {
		return FecharSprintsArgs{}, &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByPeriod: time.Hour}}
	}, &river.PeriodicJobOpts{RunOnStart: true})
}

// FecharSprints fecha as sprints vencidas de todas as pastas; cada pasta numa transação própria, e a que falha não
// para as outras (o erro volta junto no fim para o River tentar de novo).
func FecharSprints(ctx context.Context, pool *pgxpool.Pool, agora time.Time) error {
	l := agora.In(FusoSP)
	hoje := pgtype.Date{Time: time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, time.UTC), Valid: true}
	vencidas, err := db.New(pool).SprintsVencidas(ctx, hoje)
	if err != nil {
		return fmt.Errorf("sprints vencidas: %w", err)
	}
	var erros []error
	for _, v := range vencidas {
		if err := fecharPasta(ctx, pool, v, hoje); err != nil {
			slog.ErrorContext(ctx, "tarefa: fechamento de sprint falhou", "tenant_id", v.TenantID.String(),
				"pasta_id", v.PastaID.String(), "erro", err)
			erros = append(erros, err)
		}
	}
	return errors.Join(erros...)
}

// fecharPasta trava a config da pasta (dois jobs ao mesmo tempo fazem fila aqui, e o segundo não acha mais a atual
// vencida) e fecha em sequência enquanto a promovida também já venceu.
func fecharPasta(ctx context.Context, pool *pgxpool.Pool, v db.SprintsVencidasRow, hoje pgtype.Date) error {
	return eventos.EmTransacao(ctx, pool, func(tx pgx.Tx) error {
		cfg, err := db.New(tx).TravarSprintsConfig(ctx, db.TravarSprintsConfigParams{TenantID: v.TenantID, PastaID: v.PastaID})
		if err != nil {
			return fmt.Errorf("config das sprints: %w", err)
		}
		atual := v.ID
		for range maxFechamentosPorPasta {
			nova, fim, fechou, err := fecharUma(ctx, tx, v.TenantID, v.PastaID, atual, hoje, cfg)
			if err != nil || !fechou || !fim.Time.Before(hoje.Time) {
				return err
			}
			atual = nova
		}
		return nil
	})
}

// fecharUma fecha a atual vencida, promove a futura, cria a nova futura e trata as abertas; devolve a nova atual e o
// fim dela, e fechou falso quando a atual já não estava vencida (outro job chegou antes).
func fecharUma(ctx context.Context, tx pgx.Tx, tenant, pasta, atual pgtype.UUID, hoje pgtype.Date, cfg db.TravarSprintsConfigRow) (pgtype.UUID, pgtype.Date, bool, error) {
	fechada, err := db.New(tx).FecharSprintAtual(ctx, db.FecharSprintAtualParams{TenantID: tenant, ListaID: atual, Hoje: hoje})
	if semLinha(err) {
		return pgtype.UUID{}, pgtype.Date{}, false, nil
	}
	if err != nil {
		return pgtype.UUID{}, pgtype.Date{}, false, fmt.Errorf("fechar sprint: %w", err)
	}
	nova, err := promoverFutura(ctx, tx, tenant, pasta, cfg.PainelPorSprint)
	if err != nil {
		return pgtype.UUID{}, pgtype.Date{}, false, err
	}
	if err := novaSprint(ctx, tx, tenant, pasta, cfg.PainelPorSprint); err != nil {
		return pgtype.UUID{}, pgtype.Date{}, false, err
	}
	return nova.ID, nova.Fim, true, abertasDaFechada(ctx, tx, tenant, fechada, nova.ID, cfg.AoFechar)
}

// promoverFutura passa a futura de menor número a atual (a previsão trava sozinha na query); sem futura, cria uma e
// promove.
func promoverFutura(ctx context.Context, tx pgx.Tx, tenant, pasta pgtype.UUID, painel bool) (db.PromoverProximaSprintRow, error) {
	q := db.New(tx)
	p := db.PromoverProximaSprintParams{TenantID: tenant, PastaID: pasta}
	nova, err := q.PromoverProximaSprint(ctx, p)
	if semLinha(err) {
		if err := novaSprint(ctx, tx, tenant, pasta, painel); err != nil {
			return nova, err
		}
		nova, err = q.PromoverProximaSprint(ctx, p)
	}
	if err != nil {
		return nova, fmt.Errorf("promover sprint: %w", err)
	}
	return nova, nil
}

// novaSprint cria a próxima futura da pasta, com o painel quando a pasta pede.
func novaSprint(ctx context.Context, tx pgx.Tx, tenant, pasta pgtype.UUID, painel bool) error {
	id, err := CriarSprintSeguinte(ctx, tx, tenant, pasta, estadoFutura)
	if err != nil {
		return fmt.Errorf("criar sprint futura: %w", err)
	}
	return painelDaSprint(ctx, tx, tenant, id, painel)
}

// painelDaSprint dá à sprint nova a visualização painel do modelo simples (055-I) quando a pasta pede.
func painelDaSprint(ctx context.Context, tx pgx.Tx, tenant, lista pgtype.UUID, painel bool) error {
	if !painel {
		return nil
	}
	n := NovaVisualizacao{Tipo: tipoPainel, Nome: nomePainelDaSprint, Dono: &DonoVisualizacao{Tipo: noLista, ID: lista.String()}}
	if _, err := criarVisualizacao(ctx, db.New(tx), IdentidadeDoSistema(tenant), n, pgtype.UUID{}); err != nil {
		return fmt.Errorf("painel da sprint: %w", err)
	}
	return nil
}

// abertasDaFechada: mover leva as abertas à atual (histórico e tarefa.movida.v1 com fonte sistema), perguntar abre o
// aviso sprint_fechou para os gestores e manter não faz nada.
func abertasDaFechada(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, fechada db.FecharSprintAtualRow, atual pgtype.UUID, aoFechar string) error {
	switch aoFechar {
	case aoFecharMover:
		if _, err := MoverAbertasDaSprint(ctx, tx, IdentidadeDoSistema(tenant), fechada.ID, atual); err != nil {
			return fmt.Errorf("mover abertas: %w", err)
		}
	case aoFecharPerguntar:
		abertas, err := db.New(tx).ContarAbertasDaSprint(ctx, db.ContarAbertasDaSprintParams{TenantID: tenant, ListaID: fechada.ID})
		if err != nil {
			return fmt.Errorf("contar abertas: %w", err)
		}
		if abertas == 0 {
			return nil
		}
		return aviso.Abrir(ctx, tx, avisoSprintFechou(tenant, fechada, abertas))
	}
	return nil
}

func avisoSprintFechou(tenant pgtype.UUID, fechada db.FecharSprintAtualRow, abertas int64) aviso.Novo {
	plural := "tarefa aberta"
	if abertas > 1 {
		plural = "tarefas abertas"
	}
	titulo := fmt.Sprintf("A sprint %d fechou com %d %s", fechada.Numero, abertas, plural)
	return aviso.Novo{TenantID: tenant, Tipo: aviso.SprintFechou, Gravidade: aviso.Atencao, RefTipo: "lista",
		RefID: fechada.ID, Titulo: titulo, Corpo: "Escolha entre mover para a sprint atual ou manter onde estão."}
}
