package agente

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/api/internal/aviso"
)

// limiarDoAviso é a fração do teto que dispara o primeiro aviso do mês (spec 023, cenário 5).
const limiarDoAviso = 0.8

// Textos do teto (spec 023, cenários 5, 6 e 9): o do teto não promete que as conversas voltam sozinhas.
const (
	motivoLimite    = "O limite mensal do atendimento automático acabou"
	tituloAviso80   = "O atendimento automático usou 80% do limite deste mês"
	corpoAviso80    = "No limite, as conversas novas passam para a equipe e as análises da IA param até o mês virar."
	corpoAvisoLimit = "As conversas novas passam para a equipe e as análises da IA (assinatura, entrevista, minuta, BI) param até o mês virar. " +
		"As conversas que já passaram não voltam sozinhas: " +
		"cada uma volta pelo \"Devolver\" na caixa."
)

// fusoDoMes é o fuso que vira o mês do gasto; sem a base de fusos, São Paulo é -03 o ano todo desde 2019.
var fusoDoMes = func() *time.Location {
	if fuso, err := time.LoadLocation(fusoDoEscritorio); err == nil {
		return fuso
	}
	return time.FixedZone("-03", -3*60*60)
}()

// consumo soma o gasto da IA do escritório no mês e confere o teto (spec 023); o zero vale "sem limite".
type consumo struct {
	pool   *pgxpool.Pool
	padrao float64 // teto da plataforma em centavos; 0 = sem limite
	agora  func() time.Time
}

func novoConsumo(pool *pgxpool.Pool, tetoPadraoDolares float64) consumo {
	return consumo{pool: pool, padrao: tetoPadraoDolares * 100, agora: time.Now}
}

// usoDoMes é o gasto do mês contra o teto que vale para o escritório, ambos em centavos de dólar.
type usoDoMes struct {
	mes            time.Time
	centavos, teto float64
}

// percentual é 0 sem teto; passa de 100 pelo turno que já estava em curso.
func (u usoDoMes) percentual() float64 {
	if u.teto <= 0 {
		return 0
	}
	return math.Round(u.centavos/u.teto*1000) / 10
}

func (u usoDoMes) bloqueado() bool { return u.teto > 0 && u.centavos >= u.teto }

// mes é o primeiro dia do mês corrente em São Paulo: a virada zera o gasto sem apagar nada (cenário 2).
func (c consumo) mes() pgtype.Date {
	a := c.agora().In(fusoDoMes)
	return pgtype.Date{Time: time.Date(a.Year(), a.Month(), 1, 0, 0, 0, 0, time.UTC), Valid: true}
}

// ler devolve o uso do mês com o teto próprio do escritório ou o padrão da plataforma (cenário 3).
func (c consumo) ler(ctx context.Context, tenant pgtype.UUID) (usoDoMes, error) {
	mes := c.mes()
	r, err := db.New(c.pool).LerUsoDoMes(ctx, db.LerUsoDoMesParams{TenantID: tenant, Mes: mes})
	if err != nil {
		return usoDoMes{}, fmt.Errorf("ler uso do mês: %w", err)
	}
	teto, err := c.tetoDe(r.TetoCentavos)
	if err != nil {
		return usoDoMes{}, err
	}
	return usoDoMes{mes: mes.Time, centavos: r.Centavos, teto: teto}, nil
}

// tetoDe é o teto próprio do escritório; sem linha em tetos_ia, o padrão da plataforma.
func (c consumo) tetoDe(proprio pgtype.Numeric) (float64, error) {
	if !proprio.Valid {
		return c.padrao, nil
	}
	teto, err := proprio.Float64Value()
	if err != nil {
		return 0, fmt.Errorf("teto do escritório: %w", err)
	}
	return teto.Float64, nil
}

// bloqueado diz se o teto acabou; falha ao ler segue sem bloquear e loga (cenário 11, falha aberta).
func (c consumo) bloqueado(ctx context.Context, tenant pgtype.UUID) bool {
	u, err := c.ler(ctx, tenant)
	if err != nil {
		slog.ErrorContext(ctx, "agente: ler o gasto do mês falhou; segue sem teto", "erro", err)
		return false
	}
	if u.bloqueado() {
		c.avisar(ctx, tenant, u)
	}
	return u.bloqueado()
}

// somar põe o custo de uma chamada no mês, inclusive a que falhou (cenário 1); roda mesmo com o job no fim do prazo.
// Falha aqui só loga: a conta do mês não derruba o atendimento.
func (c consumo) somar(ctx context.Context, tenant pgtype.UUID, centavos float64) {
	c.somarDe(ctx, tenant, "atendimento", centavos)
}

// somarDe é o somar com a função que gastou, para o detalhe por dia da tela de custos.
func (c consumo) somarDe(ctx context.Context, tenant pgtype.UUID, funcao string, centavos float64) {
	if centavos <= 0 {
		return
	}
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoGravar)
	defer cancelar()
	mes := c.mes()
	q := db.New(c.pool)
	total, err := q.SomarConsumo(ctx, db.SomarConsumoParams{TenantID: tenant, Mes: mes, Centavos: centavos})
	if err != nil {
		slog.ErrorContext(ctx, "agente: somar o gasto do mês falhou", "erro", err)
		return
	}
	if err := somarNoDia(ctx, c.pool, tenant, c.agora().In(fusoDoMes), funcao, centavos); err != nil {
		slog.ErrorContext(ctx, "agente: somar o gasto do dia falhou", "erro", err)
	}
	// O total do mês vem da soma; da leitura só se usa o teto (não há query só do teto).
	r, err := q.LerUsoDoMes(ctx, db.LerUsoDoMesParams{TenantID: tenant, Mes: mes})
	if err == nil {
		var teto float64
		if teto, err = c.tetoDe(r.TetoCentavos); err == nil {
			c.avisar(ctx, tenant, usoDoMes{mes: mes.Time, centavos: total, teto: teto})
			return
		}
	}
	slog.ErrorContext(ctx, "agente: conferir o teto depois de somar falhou", "erro", err)
}

// avisar manda o aviso de 80% e o do teto, cada um uma vez por mês: só quem vira o flag avisa (cenário 12).
func (c consumo) avisar(ctx context.Context, tenant pgtype.UUID, u usoDoMes) {
	if u.teto <= 0 {
		return
	}
	switch {
	case u.bloqueado():
		c.avisarUmaVez(ctx, tenant, true, aviso.Novo{
			TenantID: tenant, Tipo: aviso.AgenteLimite, Gravidade: aviso.Critico, Titulo: motivoLimite, Corpo: corpoAvisoLimit,
		})
	case u.centavos >= u.teto*limiarDoAviso:
		c.avisarUmaVez(ctx, tenant, false, aviso.Novo{
			TenantID: tenant, Tipo: aviso.AgenteLimite, Gravidade: aviso.Atencao, Titulo: tituloAviso80, Corpo: corpoAviso80,
		})
	}
}

// avisarUmaVez vira o flag e abre o aviso na mesma transação. O aviso de gasto ainda aberto sai antes, porque a
// Central guarda um aberto por tipo e referência, e o de agora substitui o anterior.
func (c consumo) avisarUmaVez(ctx context.Context, tenant pgtype.UUID, teto bool, n aviso.Novo) {
	mes := c.mes()
	virou := false
	err := pgx.BeginFunc(ctx, c.pool, func(tx pgx.Tx) error {
		linhas, err := marcarAviso(ctx, db.New(tx), tenant, mes, teto)
		if err != nil || linhas == 0 {
			return err
		}
		if err := aviso.Resolver(ctx, tx, tenant, aviso.AgenteLimite, pgtype.UUID{}); err != nil {
			return err
		}
		virou = true
		return aviso.Abrir(ctx, tx, n)
	})
	if err != nil {
		slog.ErrorContext(ctx, "agente: aviso do gasto do mês falhou", "teto", teto, "erro", err)
		return
	}
	if !virou {
		return
	}
	evento := "agente.uso.80.v1"
	if teto {
		evento = "agente.uso.teto.v1"
	}
	slog.InfoContext(ctx, evento, "tenant_id", tenant.String(), "mes", mes.Time.Format(time.DateOnly))
}

func marcarAviso(ctx context.Context, q *db.Queries, tenant pgtype.UUID, mes pgtype.Date, teto bool) (int64, error) {
	// O 80% é marcado também no teto: o turno caro que cruza os dois de uma vez manda só o crítico.
	n, err := q.MarcarAviso80(ctx, db.MarcarAviso80Params{TenantID: tenant, Mes: mes})
	if err == nil && teto {
		n, err = q.MarcarAvisoTeto(ctx, db.MarcarAvisoTetoParams{TenantID: tenant, Mes: mes})
	}
	if err != nil {
		return 0, fmt.Errorf("marcar aviso do gasto: %w", err)
	}
	return n, nil
}
