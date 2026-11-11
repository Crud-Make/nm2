package bi

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/bi/internal/db"
)

// Beneficio é o acompanhamento do benefício, uma vez por semestre (spec 039, item 16).
type Beneficio struct {
	ClienteID           string     `json:"clienteId"`
	Nome                string     `json:"nome"`
	ContatoID           *string    `json:"contatoId"`
	Origem              string     `json:"origem"`
	TipoBeneficio       *string    `json:"tipoBeneficio"`
	ValorMensalCentavos *int64     `json:"valorMensalCentavos"`
	Desde               *string    `json:"desde"`
	UltimoContato       *time.Time `json:"ultimoContato"`
	Ocasiao             string     `json:"ocasiao"`
}

// Marco é o aniversário da concessão, de 1 ano em diante (item 17).
type Marco struct {
	ClienteID     string  `json:"clienteId"`
	Nome          string  `json:"nome"`
	ContatoID     *string `json:"contatoId"`
	RecebimentoID string  `json:"recebimentoId"`
	TipoBeneficio *string `json:"tipoBeneficio"`
	Desde         string  `json:"desde"`
	Data          string  `json:"data"`
	Dias          int     `json:"dias"`
	Anos          int     `json:"anos"`
	Ocasiao       string  `json:"ocasiao"`
}

// ocasiaoDoSemestre é beneficio:AAAA-S1 até junho e beneficio:AAAA-S2 depois.
func ocasiaoDoSemestre(hoje time.Time) string {
	s := "1"
	if hoje.Month() > time.June {
		s = "2"
	}
	return "beneficio:" + strconv.Itoa(hoje.Year()) + "-S" + s
}

func beneficios(ctx context.Context, q *db.Queries, tenant pgtype.UUID, hoje time.Time) ([]Beneficio, error) {
	ocasiao := ocasiaoDoSemestre(hoje)
	linhas, err := q.BeneficiosDoPosVenda(ctx, db.BeneficiosDoPosVendaParams{TenantID: tenant, Ocasiao: ocasiao})
	if err != nil {
		return nil, fmt.Errorf("benefícios do pós-venda: %w", err)
	}
	out := make([]Beneficio, 0, len(linhas))
	for _, l := range linhas {
		b := Beneficio{ClienteID: l.ID.String(), Nome: l.Nome, ContatoID: uuidOpcional(l.ContatoID),
			Origem: "pasta_encerrada", TipoBeneficio: textoOpcional(l.TipoBeneficio), Desde: dataOpcional(l.Desde), Ocasiao: ocasiao}
		if l.TemBeneficio {
			b.Origem = "beneficio"
		}
		if l.ValorMensalCentavos.Valid {
			b.ValorMensalCentavos = &l.ValorMensalCentavos.Int64
		}
		if l.UltimoContato.Valid {
			b.UltimoContato = &l.UltimoContato.Time
		}
		out = append(out, b)
	}
	return out, nil
}

// marcos acha o próximo aniversário da concessão a partir de 7 dias atrás, até a janela, sem o que já foi registrado.
func marcos(ctx context.Context, q *db.Queries, tenant pgtype.UUID, hoje time.Time, janela int) ([]Marco, error) {
	linhas, err := q.ConcessoesDoPosVenda(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("concessões do pós-venda: %w", err)
	}
	out := []Marco{}
	for _, l := range linhas {
		if mc, ok := marcoNaJanela(l, hoje, janela); ok {
			out = append(out, mc)
		}
	}
	ja, err := registradas(ctx, q, tenant, out, func(mc Marco) string { return mc.Ocasiao })
	if err != nil {
		return nil, err
	}
	sem := out[:0]
	for _, mc := range out {
		if !ja[mc.ClienteID+"|"+mc.Ocasiao] {
			sem = append(sem, mc)
		}
	}
	return sem, nil
}

func marcoNaJanela(l db.ConcessoesDoPosVendaRow, hoje time.Time, janela int) (Marco, bool) {
	desde := l.DataDeferimento.Time
	inicio := hoje.AddDate(0, 0, -7)
	data := naData(desde, inicio.Year())
	if data.Before(inicio) {
		data = naData(desde, inicio.Year()+1)
	}
	anos := data.Year() - desde.Year()
	dias := int(math.Round(data.Sub(hoje).Hours() / 24))
	if anos < 1 || dias > janela {
		return Marco{}, false
	}
	return Marco{
		ClienteID: l.ID.String(), Nome: l.Nome, ContatoID: uuidOpcional(l.ContatoID), RecebimentoID: l.RecebimentoID.String(),
		TipoBeneficio: textoOpcional(l.TipoBeneficio), Desde: desde.Format(time.DateOnly), Data: data.Format(time.DateOnly),
		Dias: dias, Anos: anos, Ocasiao: "marco:" + l.RecebimentoID.String() + ":" + strconv.Itoa(anos),
	}, true
}

// registradas devolve "cliente|ocasião" das ocasiões dos itens que alguém já registrou (item 19).
func registradas[T any](ctx context.Context, q *db.Queries, tenant pgtype.UUID, itens []T, ocasiao func(T) string) (map[string]bool, error) {
	if len(itens) == 0 {
		return map[string]bool{}, nil
	}
	ocasioes := make([]string, 0, len(itens))
	for _, it := range itens {
		ocasioes = append(ocasioes, ocasiao(it))
	}
	feitas, err := q.OcasioesRegistradas(ctx, db.OcasioesRegistradasParams{TenantID: tenant, Ocasioes: ocasioes})
	if err != nil {
		return nil, fmt.Errorf("ocasiões registradas: %w", err)
	}
	ja := make(map[string]bool, len(feitas))
	for _, f := range feitas {
		ja[f.ClienteID.String()+"|"+f.Ocasiao] = true
	}
	return ja, nil
}

func uuidOpcional(u pgtype.UUID) *string {
	if !u.Valid {
		return nil
	}
	s := u.String()
	return &s
}

func textoOpcional(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func dataOpcional(d pgtype.Date) *string {
	if !d.Valid {
		return nil
	}
	s := d.Time.Format(time.DateOnly)
	return &s
}
