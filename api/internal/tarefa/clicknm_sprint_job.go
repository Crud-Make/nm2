package tarefa

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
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
	estadoAtual       = "atual"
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
	vencidas, err := db.New(pool).SprintsAFechar(ctx, hoje)
	if err != nil {
		return fmt.Errorf("sprints a fechar: %w", err)
	}
	var erros []error
	for _, v := range vencidas {
		if err := fecharPasta(ctx, pool, v.TenantID, v.PastaID, hoje); err != nil {
			slog.ErrorContext(ctx, "tarefa: fechamento de sprint falhou", "tenant_id", v.TenantID.String(),
				"pasta_id", v.PastaID.String(), "erro", err)
			erros = append(erros, err)
		}
	}
	return errors.Join(erros...)
}

// fecharPasta trava a config da pasta (dois jobs ao mesmo tempo fazem fila aqui, e o segundo não acha mais vencida)
// e fecha as vencidas em sequência.
func fecharPasta(ctx context.Context, pool *pgxpool.Pool, tenant, pasta pgtype.UUID, hoje pgtype.Date) error {
	return eventos.EmTransacao(ctx, pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		cfg, err := q.TravarSprintsConfig(ctx, db.TravarSprintsConfigParams{TenantID: tenant, PastaID: pasta})
		if err != nil {
			return fmt.Errorf("config das sprints: %w", err)
		}
		for range maxFechamentosPorPasta {
			fechou, err := fecharUma(ctx, tx, tenant, pasta, hoje, cfg)
			if err != nil || !fechou {
				return err
			}
		}
		return nil
	})
}

// fecharUma fecha a atual vencida (se houver), promove a futura, cria a nova futura e trata as abertas.
func fecharUma(ctx context.Context, tx pgx.Tx, tenant, pasta pgtype.UUID, hoje pgtype.Date, cfg db.TravarSprintsConfigRow) (bool, error) {
	q := db.New(tx)
	fechada, err := q.FecharSprintVencida(ctx, db.FecharSprintVencidaParams{TenantID: tenant, PastaID: pasta, Hoje: hoje})
	if semLinha(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("fechar sprint: %w", err)
	}
	atual, err := promoverFutura(ctx, tx, tenant, pasta, cfg.PainelPorSprint)
	if err != nil {
		return false, err
	}
	if err := TravarPrevisaoSeSolta(ctx, tx, tenant, atual); err != nil {
		return false, fmt.Errorf("travar previsão: %w", err)
	}
	if err := novaSprint(ctx, tx, tenant, pasta, estadoFutura, cfg.PainelPorSprint); err != nil {
		return false, err
	}
	return true, abertasDaFechada(ctx, tx, tenant, fechada, atual, cfg.AoFechar)
}

// promoverFutura passa a futura de menor número a atual; sem futura, cria a atual direto.
func promoverFutura(ctx context.Context, tx pgx.Tx, tenant, pasta pgtype.UUID, painel bool) (pgtype.UUID, error) {
	id, err := db.New(tx).PromoverSprintFutura(ctx, db.PromoverSprintFuturaParams{TenantID: tenant, PastaID: pasta})
	if err == nil {
		return id, nil
	}
	if !semLinha(err) {
		return id, fmt.Errorf("promover sprint: %w", err)
	}
	id, err = CriarSprintSeguinte(ctx, tx, tenant, pasta, estadoAtual)
	if err != nil {
		return id, fmt.Errorf("criar sprint atual: %w", err)
	}
	return id, painelDaSprint(ctx, tx, tenant, id, painel)
}

func novaSprint(ctx context.Context, tx pgx.Tx, tenant, pasta pgtype.UUID, estado string, painel bool) error {
	id, err := CriarSprintSeguinte(ctx, tx, tenant, pasta, estado)
	if err != nil {
		return fmt.Errorf("criar sprint %s: %w", estado, err)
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
func abertasDaFechada(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, fechada db.FecharSprintVencidaRow, atual pgtype.UUID, aoFechar string) error {
	switch aoFechar {
	case aoFecharMover:
		if _, err := MoverAbertasDaSprint(ctx, tx, IdentidadeDoSistema(tenant), fechada.ID, atual); err != nil {
			return fmt.Errorf("mover abertas: %w", err)
		}
	case aoFecharPerguntar:
		abertas, err := db.New(tx).ContarAbertasDaLista(ctx, db.ContarAbertasDaListaParams{TenantID: tenant, ListaID: fechada.ID})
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

func avisoSprintFechou(tenant pgtype.UUID, fechada db.FecharSprintVencidaRow, abertas int64) aviso.Novo {
	titulo := "A sprint " + strconv.Itoa(int(fechada.SprintNumero.Int32)) + " fechou com " +
		strconv.FormatInt(abertas, 10) + " tarefa aberta"
	if abertas > 1 {
		titulo = "A sprint " + strconv.Itoa(int(fechada.SprintNumero.Int32)) + " fechou com " +
			strconv.FormatInt(abertas, 10) + " tarefas abertas"
	}
	return aviso.Novo{TenantID: tenant, Tipo: aviso.SprintFechou, Gravidade: aviso.Atencao, RefTipo: "lista",
		RefID: fechada.ID, Titulo: titulo, Corpo: "Escolha entre mover para a sprint atual ou manter onde estão."}
}
