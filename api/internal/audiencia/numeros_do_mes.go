package audiencia

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// formatoMes é o pattern do parâmetro mes no contrato.
var formatoMes = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

// NumerosDoMes é o painel de /audiencias (schema NumerosDoMesAudiencias, spec 080).
type NumerosDoMes struct {
	Mes                  string    `json:"mes"`
	Total                int       `json:"total"`
	Faltam               int       `json:"faltam"`
	Realizadas           int       `json:"realizadas"`
	Canceladas           int       `json:"canceladas"`
	ComLink              int       `json:"comLink"`
	SoLocal              int       `json:"soLocal"`
	SemLocalNemLink      int       `json:"semLocalNemLink"`
	ClienteCiente        int       `json:"clienteCiente"`
	ClienteNaoCiente     int       `json:"clienteNaoCiente"`
	TestemunhasPendentes int64     `json:"testemunhasPendentes"`
	PreparoMedio         int       `json:"preparoMedio"`
	PreparoCompleto      int       `json:"preparoCompleto"`
	PorTipo              []PorTipo `json:"porTipo"`
	PorDia               []PorDia  `json:"porDia"`
	somaPreparo          int       // média só no fim
	tipos                map[string]int
}

// PorTipo é uma barra do gráfico por tipo.
type PorTipo struct {
	Tipo    string `json:"tipo"`
	Quantas int    `json:"quantas"`
}

// PorDia é uma barra do gráfico por dia (dia em AAAA-MM-DD).
type PorDia struct {
	Dia     string `json:"dia"`
	Quantas int    `json:"quantas"`
}

// ContarMes conta as audiências do mês no fuso de São Paulo; "faltam" são as agendadas de agora até o fim do mês.
func ContarMes(ctx context.Context, b Banco, tenantID pgtype.UUID, inicio, agora time.Time) (NumerosDoMes, error) {
	fim := inicio.AddDate(0, 1, 0)
	linhas, err := db.New(b).LinhasDoMes(ctx, db.LinhasDoMesParams{
		TenantID: tenantID, De: pgtype.Timestamptz{Time: inicio, Valid: true}, Ate: pgtype.Timestamptz{Time: fim, Valid: true},
	})
	if err != nil {
		return NumerosDoMes{}, fmt.Errorf("números do mês das audiências: %w", err)
	}
	n := NumerosDoMes{Mes: inicio.Format("2006-01"), tipos: map[string]int{}}
	for d := inicio; d.Before(fim); d = d.AddDate(0, 0, 1) {
		n.PorDia = append(n.PorDia, PorDia{Dia: d.Format(time.DateOnly)})
	}
	for _, l := range linhas {
		n.contar(l, agora)
	}
	if n.Faltam > 0 {
		n.PreparoMedio = (n.somaPreparo + n.Faltam/2) / n.Faltam
	}
	n.PorTipo = make([]PorTipo, 0, len(n.tipos))
	for t, q := range n.tipos {
		n.PorTipo = append(n.PorTipo, PorTipo{t, q})
	}
	slices.SortFunc(n.PorTipo, func(a, b PorTipo) int { return cmp.Or(b.Quantas-a.Quantas, cmp.Compare(a.Tipo, b.Tipo)) })
	return n, nil
}

func (n *NumerosDoMes) contar(l db.LinhasDoMesRow, agora time.Time) {
	if l.Status == "cancelada" || l.Status == "redesignada" {
		n.Canceladas++
		return
	}
	n.Total++
	n.tipos[l.Tipo]++
	n.PorDia[l.DataHora.Time.In(fuso).Day()-1].Quantas++
	if l.Status == "realizada" {
		n.Realizadas++
	}
	if l.Status != "agendada" || l.DataHora.Time.Before(agora) {
		return
	}
	n.Faltam++
	switch {
	case l.Link.String != "":
		n.ComLink++
	case l.Local.String != "":
		n.SoLocal++
	default:
		n.SemLocalNemLink++
	}
	if l.ClienteCientePendente {
		n.ClienteNaoCiente++
	} else {
		n.ClienteCiente++
	}
	n.TestemunhasPendentes += l.TestemunhasPendentes
	pct := preparo(l.TotalItens, l.ItensFeitos)
	n.somaPreparo += pct
	if pct == 100 {
		n.PreparoCompleto++
	}
}

// inicioDoMes lê o AAAA-MM do contrato como a meia-noite do dia 1 no fuso do escritório.
func inicioDoMes(mes string) (time.Time, bool) {
	if !formatoMes.MatchString(mes) {
		return time.Time{}, false
	}
	t, err := time.ParseInLocation("2006-01", mes, fuso)
	return t, err == nil
}

func numerosDoMesHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		inicio, ok := inicioDoMes(r.URL.Query().Get("mes"))
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, "Mês inválido: use AAAA-MM")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		n, err := ContarMes(r.Context(), b, tenant, inicio, time.Now())
		if err != nil {
			falhar(w, r, "números do mês das audiências", err)
			return
		}
		responder(w, http.StatusOK, n)
	}
}
