package calculo

import (
	"math/big"
	"time"
)

// Séries de índice do Bacen (tabela indices_economicos).
const (
	indiceINPC          = "inpc"
	indiceSELIC         = "selic"
	indicePoupanca      = "poupanca"
	indiceSalarioMinimo = "salario_minimo"
)

// Cortes da lei (A8): EC 113/2021 (SELIC única), Lei 11.960/2009 (poupança) e a série variável da poupança.
var (
	inicioSelicUnica      = time.Date(2021, 12, 9, 0, 0, 0, 0, time.UTC)
	fimDoINPC             = competenciaDe(time.Date(2021, 11, 1, 0, 0, 0, 0, time.UTC))
	inicioPoupanca        = time.Date(2009, 6, 30, 0, 0, 0, 0, time.UTC)
	poupancaVariavelDesde = time.Date(2012, 5, 4, 0, 0, 0, 0, time.UTC)
	maximoDeCompetencias  = 600
)

// Series são os índices mensais em porcentagem (salário mínimo em reais), por série e mês, em valor exato.
type Series map[string]map[competencia]*big.Rat

// EntradaAtrasados é o pedido da planilha; datas sem hora, valores em centavos.
type EntradaAtrasados struct {
	DIB                   time.Time
	RMICentavos           int64
	DataFinal             time.Time
	DataAjuizamento       time.Time
	DataCitacao           *time.Time
	IncluirDecimoTerceiro bool
	NoSalarioMinimo       bool
	JaRecebidoCentavos    int64
	SalarioMinimoCentavos int64 // 0 = último valor da série (spec 035, item 12)
}

// Parcela é uma linha da planilha; cada valor já arredondado ao centavo.
type Parcela struct {
	Competencia             string `json:"competencia"`
	Descricao               string `json:"descricao"`
	ValorOriginalCentavos   int64  `json:"valorOriginalCentavos"`
	CorrecaoCentavos        int64  `json:"correcaoCentavos"`
	JurosCentavos           int64  `json:"jurosCentavos"`
	ValorAtualizadoCentavos int64  `json:"valorAtualizadoCentavos"`
	Prescrita               bool   `json:"prescrita"`
}

// ResultadoAtrasados é a planilha: os totais somam as linhas arredondadas, para bater na conferência.
type ResultadoAtrasados struct {
	Parcelas               []Parcela `json:"parcelas"`
	SomaOriginalCentavos   int64     `json:"somaOriginalCentavos"`
	SomaCorrecaoCentavos   int64     `json:"somaCorrecaoCentavos"`
	SomaJurosCentavos      int64     `json:"somaJurosCentavos"`
	TotalBrutoCentavos     int64     `json:"totalBrutoCentavos"`
	JaRecebidoCentavos     int64     `json:"jaRecebidoCentavos"`
	TotalDevidoCentavos    int64     `json:"totalDevidoCentavos"`
	QuantasPrescritas      int       `json:"quantasPrescritas"`
	ValorPrescritoCentavos int64     `json:"valorPrescritoCentavos"`
	TetoRPVCentavos        int64     `json:"tetoRpvCentavos"`
	Enquadramento          string    `json:"enquadramento"`
	Avisos                 []string  `json:"avisos"`
	Fundamentos            []string  `json:"fundamentos"`
	IndicesAte             string    `json:"indicesAte"`
}

// validarAtrasados aplica A18; datas zero são as que não vieram.
func validarAtrasados(e EntradaAtrasados) error {
	obrigatorias := []struct {
		campo string
		d     time.Time
	}{{"dib", e.DIB}, {"dataFinal", e.DataFinal}, {"dataAjuizamento", e.DataAjuizamento}}
	for _, o := range obrigatorias {
		if o.d.IsZero() {
			return &ErroDeCampo{Campo: o.campo, Motivo: "obrigatória"}
		}
	}
	switch {
	case e.RMICentavos <= 0:
		return &ErroDeCampo{Campo: "rmiCentavos", Motivo: "precisa ser maior que zero"}
	case e.DataFinal.Before(e.DIB):
		return &ErroDeCampo{Campo: "dataFinal", Motivo: "não pode ser antes da DIB"}
	case int(competenciaDe(e.DataFinal)-competenciaDe(e.DIB)) >= maximoDeCompetencias:
		return &ErroDeCampo{Campo: "dataFinal", Motivo: "período acima de 50 anos"}
	case e.JaRecebidoCentavos < 0:
		return &ErroDeCampo{Campo: "jaRecebidoCentavos", Motivo: "não pode ser negativo"}
	case e.SalarioMinimoCentavos < 0:
		return &ErroDeCampo{Campo: "salarioMinimoCentavos", Motivo: "não pode ser negativo"}
	}
	return nil
}
