package financeiro

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Painel é a resposta de GET /v1/financeiro/painel (itens 10 a 17): cartões, agenda do mês e série vêm da
// mesma conta. A meta e o "falta para a meta" chegam com a 038-C (tabela metas_financeiras).
type Painel struct {
	Periodo            string        `json:"periodo"`
	Inicio             string        `json:"inicio"`
	Fim                string        `json:"fim"`
	RecebidoCentavos   int64         `json:"recebidoCentavos"`
	PrevistoCentavos   int64         `json:"previstoCentavos"`
	VariacaoPercentual *int64        `json:"variacaoPercentual"`
	ProximosSeteDias   int64         `json:"proximosSeteDiasCentavos"`
	AtrasadoCentavos   int64         `json:"atrasadoCentavos"`
	AtrasadoClientes   int64         `json:"atrasadoClientes"`
	Agenda             []DiaDaAgenda `json:"agenda"`
	Serie              []PontoSerie  `json:"serie"`
}

// DiaDaAgenda é um dia do mês com parcela (item 14): atrasado se sobra aberta antes de hoje; quitado se tudo pago.
type DiaDaAgenda struct {
	Data           string `json:"data"`
	AbertoCentavos int64  `json:"abertoCentavos"`
	Abertas        int64  `json:"abertas"`
	Pagas          int64  `json:"pagas"`
	Atrasado       bool   `json:"atrasado"`
	Quitado        bool   `json:"quitado"`
}

// PontoSerie é um período do gráfico entrou × previsto (item 16).
type PontoSerie struct {
	Inicio           string `json:"inicio"`
	Fim              string `json:"fim"`
	EntrouCentavos   int64  `json:"entrouCentavos"`
	PrevistoCentavos int64  `json:"previstoCentavos"`
}

// VerPainel monta o painel do período que contém a data, com o "hoje" de São Paulo em agora.
func VerPainel(ctx context.Context, b Banco, tenant pgtype.UUID, periodo string, data, agora time.Time) (Painel, error) {
	q := db.New(b)
	atual := periodoDe(periodo, data)
	serie, err := serieDoPainel(ctx, q, tenant, serieAte(periodo, atual, periodosDaSerie+1))
	if err != nil {
		return Painel{}, err
	}
	hoje := hojeSP(agora)
	aberto, err := q.EmAbertoDoPainel(ctx, db.EmAbertoDoPainelParams{TenantID: tenant, Hoje: dia(hoje), SemanaFim: dia(hoje.AddDate(0, 0, 6))})
	if err != nil {
		return Painel{}, fmt.Errorf("em aberto do painel: %w", err)
	}
	agenda, err := agendaDoMes(ctx, q, tenant, periodoDe(Mensal, atual.Inicio), hoje)
	if err != nil {
		return Painel{}, err
	}
	corrente, antes := serie[len(serie)-1], serie[len(serie)-2]
	return Painel{
		Periodo: periodo, Inicio: corrente.Inicio, Fim: corrente.Fim,
		RecebidoCentavos: corrente.EntrouCentavos, PrevistoCentavos: corrente.PrevistoCentavos,
		VariacaoPercentual: variacaoPercentual(corrente.EntrouCentavos, antes.EntrouCentavos),
		ProximosSeteDias:   aberto.ProximosSeteDiasCentavos, AtrasadoCentavos: aberto.AtrasadoCentavos,
		AtrasadoClientes: aberto.AtrasadoClientes, Agenda: agenda, Serie: serie[1:],
	}, nil
}

// serieDoPainel soma entrou e previsto de cada intervalo numa consulta só.
func serieDoPainel(ctx context.Context, q *db.Queries, tenant pgtype.UUID, intervalos []Intervalo) ([]PontoSerie, error) {
	p := db.SerieDoPainelParams{TenantID: tenant}
	for _, i := range intervalos {
		p.Inicios, p.Fins = append(p.Inicios, dia(i.Inicio)), append(p.Fins, dia(i.Fim))
		p.PagosDe = append(p.PagosDe, pgtype.Timestamptz{Time: i.pagoDe(), Valid: true})
		p.PagosAte = append(p.PagosAte, pgtype.Timestamptz{Time: i.pagoAte(), Valid: true})
	}
	linhas, err := q.SerieDoPainel(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("série do painel: %w", err)
	}
	serie := make([]PontoSerie, len(linhas))
	for k, l := range linhas {
		i := intervalos[l.Ordem-1]
		serie[k] = PontoSerie{Inicio: i.Inicio.Format(time.DateOnly), Fim: i.Fim.Format(time.DateOnly),
			EntrouCentavos: l.EntrouCentavos, PrevistoCentavos: l.PrevistoCentavos}
	}
	return serie, nil
}

func agendaDoMes(ctx context.Context, q *db.Queries, tenant pgtype.UUID, mes Intervalo, hoje time.Time) ([]DiaDaAgenda, error) {
	linhas, err := q.AgendaDoMes(ctx, db.AgendaDoMesParams{TenantID: tenant, De: dia(mes.Inicio), Ate: dia(mes.Fim)})
	if err != nil {
		return nil, fmt.Errorf("agenda do mês: %w", err)
	}
	agenda := make([]DiaDaAgenda, len(linhas))
	for k, l := range linhas {
		agenda[k] = DiaDaAgenda{Data: l.Vencimento.Time.Format(time.DateOnly), AbertoCentavos: l.AbertoCentavos,
			Abertas: l.Abertas, Pagas: l.Pagas, Atrasado: l.Abertas > 0 && l.Vencimento.Time.Before(hoje),
			Quitado: l.Abertas == 0 && l.Pagas > 0}
	}
	return agenda, nil
}

func dia(t time.Time) pgtype.Date { return pgtype.Date{Time: t, Valid: true} }

func painelHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		consulta := r.URL.Query()
		periodo := consulta.Get("periodo")
		if periodo == "" {
			periodo = Mensal
		}
		data := hojeSP(time.Now())
		if s := consulta.Get("inicio"); s != "" {
			d, err := time.Parse(time.DateOnly, s)
			if err != nil {
				sessao.Problema(w, http.StatusBadRequest, "Data de início inválida")
				return
			}
			data = d
		}
		if periodo != Mensal && periodo != Semanal {
			sessao.Problema(w, http.StatusBadRequest, "Período inválido")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		p, err := VerPainel(r.Context(), b, tenant, periodo, data, time.Now())
		if err != nil {
			falhar(w, r, "ver painel", err)
			return
		}
		responder(w, http.StatusOK, p)
	}
}
