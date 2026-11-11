package financeiro

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
)

// ResumoDoPainel é a parte do financeiro no Meu Painel Empresarial (spec 049-A): a mesma conta do 038-B, com a curva
// por dia e o atraso em parcelas. O módulo painel só junta; a fórmula fica aqui.
type ResumoDoPainel struct {
	Inicio, Fim, Hoje time.Time
	Recebido          int64
	Variacao          *int64
	Fio               []int64
	AtrasoCentavos    int64
	AtrasoParcelas    int64
	Curva             []DiaDaCurva
	ProximosSeteDias  []DiaAReceber
}

// DiaDaCurva é o acumulado do dia no período e no mesmo dia do período anterior; nulo depois de hoje (item 3).
type DiaDaCurva struct {
	Data      time.Time
	Acumulado *int64
	Anterior  int64
}

// DiaAReceber é um dia de hoje a hoje + 7 com parcela aberta (item 6).
type DiaAReceber struct {
	Data     time.Time
	Centavos int64
	Parcelas int64
}

// ResumirParaPainel monta a parte financeira do Meu Painel no período que contém hoje em São Paulo.
func ResumirParaPainel(ctx context.Context, b Banco, tenant pgtype.UUID, periodo string, agora time.Time) (ResumoDoPainel, error) {
	q := db.New(b)
	hoje := hojeSP(agora)
	atual := periodoDe(periodo, hoje)
	serie, err := serieDoPainel(ctx, q, tenant, serieAte(periodo, atual, periodosDaSerie+1))
	if err != nil {
		return ResumoDoPainel{}, err
	}
	aberto, err := q.EmAbertoDoPainel(ctx, db.EmAbertoDoPainelParams{TenantID: tenant, Hoje: dia(hoje), SemanaFim: dia(hoje.AddDate(0, 0, 6))})
	if err != nil {
		return ResumoDoPainel{}, fmt.Errorf("em aberto do painel: %w", err)
	}
	parcelas, err := q.ParcelasEmAtraso(ctx, db.ParcelasEmAtrasoParams{TenantID: tenant, Hoje: dia(hoje)})
	if err != nil {
		return ResumoDoPainel{}, fmt.Errorf("parcelas em atraso: %w", err)
	}
	curva, err := curvaDoPeriodo(ctx, q, tenant, atual, atual.anterior(periodo), hoje)
	if err != nil {
		return ResumoDoPainel{}, err
	}
	proximos, err := proximosSeteDias(ctx, q, tenant, hoje)
	if err != nil {
		return ResumoDoPainel{}, err
	}
	fio := make([]int64, 0, periodosDaSerie)
	for _, p := range serie[1:] {
		fio = append(fio, p.EntrouCentavos)
	}
	corrente, antes := serie[len(serie)-1], serie[len(serie)-2]
	return ResumoDoPainel{Inicio: atual.Inicio, Fim: atual.Fim, Hoje: hoje, Recebido: corrente.EntrouCentavos,
		Variacao: variacaoPercentual(corrente.EntrouCentavos, antes.EntrouCentavos), Fio: fio,
		AtrasoCentavos: aberto.AtrasadoCentavos, AtrasoParcelas: parcelas, Curva: curva, ProximosSeteDias: proximos}, nil
}

// curvaDoPeriodo acumula o recebido dia a dia; o anterior é comparado pelo n-ésimo dia (o mês anterior mais curto
// repete o último acumulado).
func curvaDoPeriodo(ctx context.Context, q *db.Queries, tenant pgtype.UUID, atual, antes Intervalo, hoje time.Time) ([]DiaDaCurva, error) {
	agoraDias, err := acumuladoPorDia(ctx, q, tenant, atual)
	if err != nil {
		return nil, err
	}
	antesDias, err := acumuladoPorDia(ctx, q, tenant, antes)
	if err != nil {
		return nil, err
	}
	curva := make([]DiaDaCurva, len(agoraDias))
	for i, v := range agoraDias {
		d := DiaDaCurva{Data: atual.Inicio.AddDate(0, 0, i), Anterior: antesDias[min(i, len(antesDias)-1)]}
		if !d.Data.After(hoje) {
			d.Acumulado = &v
		}
		curva[i] = d
	}
	return curva, nil
}

// acumuladoPorDia devolve, para cada dia do intervalo, o recebido somado até ele.
func acumuladoPorDia(ctx context.Context, q *db.Queries, tenant pgtype.UUID, i Intervalo) ([]int64, error) {
	linhas, err := q.RecebidoPorDia(ctx, db.RecebidoPorDiaParams{TenantID: tenant,
		De: pgtype.Timestamptz{Time: i.pagoDe(), Valid: true}, Ate: pgtype.Timestamptz{Time: i.pagoAte(), Valid: true}})
	if err != nil {
		return nil, fmt.Errorf("recebido por dia: %w", err)
	}
	porDia := make(map[string]int64, len(linhas))
	for _, l := range linhas {
		porDia[l.Dia.Time.Format(time.DateOnly)] = l.Centavos
	}
	var soma int64
	out := []int64{}
	for d := i.Inicio; !d.After(i.Fim); d = d.AddDate(0, 0, 1) {
		soma += porDia[d.Format(time.DateOnly)]
		out = append(out, soma)
	}
	return out, nil
}

// proximosSeteDias reusa a agenda (038-B) de hoje a hoje + 7, só os dias com parcela aberta.
func proximosSeteDias(ctx context.Context, q *db.Queries, tenant pgtype.UUID, hoje time.Time) ([]DiaAReceber, error) {
	linhas, err := q.AgendaDoMes(ctx, db.AgendaDoMesParams{TenantID: tenant, De: dia(hoje), Ate: dia(hoje.AddDate(0, 0, 7))})
	if err != nil {
		return nil, fmt.Errorf("próximos 7 dias: %w", err)
	}
	out := []DiaAReceber{}
	for _, l := range linhas {
		if l.Abertas > 0 {
			out = append(out, DiaAReceber{Data: l.Vencimento.Time, Centavos: l.AbertoCentavos, Parcelas: l.Abertas})
		}
	}
	return out, nil
}
