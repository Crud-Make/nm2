package calculo

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/calculo/internal/db"
)

type pedidoAtrasados struct {
	DIB                   string  `json:"dib"`
	RMICentavos           int64   `json:"rmiCentavos"`
	DataFinal             string  `json:"dataFinal"`
	DataAjuizamento       string  `json:"dataAjuizamento"`
	DataCitacao           *string `json:"dataCitacao"`
	IncluirDecimoTerceiro bool    `json:"incluirDecimoTerceiro"`
	NoSalarioMinimo       bool    `json:"noSalarioMinimo"`
	JaRecebidoCentavos    int64   `json:"jaRecebidoCentavos"`
	SalarioMinimoCentavos int64   `json:"salarioMinimoCentavos"`
}

// atrasadosHTTP é o POST /v1/calculos/atrasados-previdenciarios: lê as séries guardadas e calcula sem chamar o Bacen.
func atrasadosHTTP(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var p pedidoAtrasados
		if !lerCorpo(w, r, &p) {
			return
		}
		e, err := p.entrada()
		if err == nil {
			err = validarAtrasados(e)
		}
		if err != nil {
			responderErro(w, r, err)
			return
		}
		s, err := carregarSeries(r.Context(), db.New(pool), e)
		if err != nil {
			responderErro(w, r, err)
			return
		}
		res, err := CalcularAtrasados(e, s)
		if err != nil {
			responderErro(w, r, err)
			return
		}
		responderCom(w, http.StatusOK, "application/json", res)
	}
}

func (p pedidoAtrasados) entrada() (EntradaAtrasados, error) {
	e := EntradaAtrasados{RMICentavos: p.RMICentavos, IncluirDecimoTerceiro: p.IncluirDecimoTerceiro,
		NoSalarioMinimo: p.NoSalarioMinimo, JaRecebidoCentavos: p.JaRecebidoCentavos, SalarioMinimoCentavos: p.SalarioMinimoCentavos}
	var err error
	for _, c := range []struct {
		campo, valor string
		destino      *time.Time
	}{{"dib", p.DIB, &e.DIB}, {"dataFinal", p.DataFinal, &e.DataFinal}, {"dataAjuizamento", p.DataAjuizamento, &e.DataAjuizamento}} {
		if *c.destino, err = dataDoCampo(c.campo, c.valor); err != nil {
			return e, err
		}
	}
	if p.DataCitacao != nil {
		citacao, err := dataDoCampo("dataCitacao", *p.DataCitacao)
		if err != nil {
			return e, err
		}
		e.DataCitacao = &citacao
	}
	return e, nil
}
